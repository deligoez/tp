package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/deligoez/tp/internal/model"
)

// EpicNotFoundError reports a write naming an epic id the graph does not hold.
type EpicNotFoundError struct {
	ID string
}

func (e *EpicNotFoundError) Error() string {
	return fmt.Sprintf("epic %q not found", e.ID)
}

// EpicGraphSetKeys are the top-level keys tp epic set replaces whole (§3).
var EpicGraphSetKeys = []string{"milestones", "opens_after", "gates", "tag_checks", "owners"}

// EpicFieldSetKeys are the epic fields tp epic set <id> writes. title,
// milestone, acceptance and description take the value as written, a blank
// description unsetting it; tags, depends_on, live_after and owner take JSON,
// an empty owner or live_after list unsetting it; root and condition take
// true or false. The id is not settable: it is the epic's identity.
var EpicFieldSetKeys = []string{"title", "milestone", "tags", "depends_on", "live_after", "acceptance", "description", "root", "condition", "owner"}

// ParseEpicGraphSet decodes value for one of EpicGraphSetKeys and returns the
// mutation that replaces that whole object, or for gates.<m>.<field> the one
// that edits a single gate (spec/1.6.0.md B1). A bad key or value is an error
// before any lock is taken.
func ParseEpicGraphSet(key, value string) (func(*model.EpicGraph) error, error) {
	if rest, ok := strings.CutPrefix(key, "gates."); ok {
		return parseGateFieldSet(rest, value)
	}
	switch key {
	case "milestones":
		var m [][]string
		if err := decodeStrict(value, &m); err != nil {
			return nil, err
		}
		return func(g *model.EpicGraph) error { g.Milestones = m; return nil }, nil
	case "opens_after":
		var after map[string][]string
		if err := decodeStrict(value, &after); err != nil {
			return nil, err
		}
		if err := CheckOpensAfterLists(after); err != nil {
			return nil, err
		}
		return func(g *model.EpicGraph) error { g.OpensAfter = after; return nil }, nil
	case "gates":
		return parseGatesSet(value)
	case "tag_checks":
		var checks map[string]model.EpicTagCheck
		if err := decodeStrict(value, &checks); err != nil {
			return nil, err
		}
		return func(g *model.EpicGraph) error { g.TagChecks = checks; return nil }, nil
	case "owners":
		var owners []model.EpicOwner
		if err := decodeStrict(value, &owners); err != nil {
			return nil, err
		}
		return func(g *model.EpicGraph) error { g.Owners = owners; return nil }, nil
	}
	return nil, fmt.Errorf("unknown key %q: one of %v", key, EpicGraphSetKeys)
}

// parseGatesSet decodes a gates= value and returns the mutation replacing the
// gates whole. A payload naming met is refused: tp epic gate --met and tp
// epic import write it, and the mutation keeps the met record of every gate
// the payload still names (§8).
func parseGatesSet(value string) (func(*model.EpicGraph) error, error) {
	var gates map[string]model.EpicGate
	if err := decodeStrict(value, &gates); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(gates))
	for name := range gates {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if gates[name].Met != nil {
			return nil, fmt.Errorf("gate %q names met: tp epic gate --met writes it, and set gates= keeps the existing one", name)
		}
	}
	return func(g *model.EpicGraph) error {
		for _, name := range names {
			if old, ok := g.Gates[name]; ok && old.Met != nil {
				gate := gates[name]
				gate.Met = old.Met
				gates[name] = gate
			}
		}
		g.Gates = gates
		return nil
	}, nil
}

// EpicGateFieldSetKeys are the gate fields tp epic set gates.<m>.<field>
// writes: threshold and purpose take the text as written, deferrable and
// members a comma-separated id list or a JSON array of ids, empty to clear
// (members [] is the implicit list); live_holds_on takes a condition's id,
// empty to unset.
var EpicGateFieldSetKeys = []string{"threshold", "purpose", "deferrable", "members", "live_holds_on"}

// parseGateFieldSet decodes value for gates.<m>.<field>, rest being
// <m>.<field>, and returns the mutation editing that one gate: it creates the
// entry when gates has none and carries its met and other fields. The
// mutation returns an *EpicMilestoneNotFoundError when no track lists m.
func parseGateFieldSet(rest, value string) (func(*model.EpicGraph) error, error) {
	dot := strings.LastIndex(rest, ".")
	if dot <= 0 {
		return nil, fmt.Errorf("expected gates.<milestone>.<field>, got gates.%s", rest)
	}
	milestone, field := rest[:dot], rest[dot+1:]
	apply, err := gateFieldSetter(field, value)
	if err != nil {
		return nil, err
	}
	return func(g *model.EpicGraph) error {
		if _, tracked := milestonePositions(g)[milestone]; !tracked {
			return NewEpicMilestoneNotFoundError(g, milestone)
		}
		gate := g.Gates[milestone]
		if gate.Members == nil {
			gate.Members = []string{}
		}
		apply(&gate)
		if g.Gates == nil {
			g.Gates = map[string]model.EpicGate{}
		}
		g.Gates[milestone] = gate
		return nil
	}, nil
}

// gateFieldSetter returns the setter of one of EpicGateFieldSetKeys.
func gateFieldSetter(field, value string) (func(*model.EpicGate), error) {
	switch field {
	case "threshold":
		return func(gate *model.EpicGate) { gate.Threshold = value }, nil
	case "purpose":
		return func(gate *model.EpicGate) { gate.Purpose = value }, nil
	case "live_holds_on":
		id := strings.TrimSpace(value)
		return func(gate *model.EpicGate) { gate.LiveHoldsOn = id }, nil
	case "deferrable":
		ids, err := parseGateIDList(value)
		if err != nil {
			return nil, err
		}
		return func(gate *model.EpicGate) { gate.Deferrable = ids }, nil
	case "members":
		ids, err := parseGateIDList(value)
		if err != nil {
			return nil, err
		}
		if ids == nil {
			ids = []string{}
		}
		return func(gate *model.EpicGate) { gate.Members = ids }, nil
	}
	return nil, fmt.Errorf("unknown gate field %q: one of %v", field, EpicGateFieldSetKeys)
}

// parseGateIDList reads a gate list value: a JSON array of ids when it
// starts with [, as tags= takes, else a comma-separated list (SplitEpicIDs).
// Either way each id is trimmed, empty ones are dropped and a repeated one is
// kept at its first place; nil when none is left.
func parseGateIDList(value string) ([]string, error) {
	raw := SplitEpicIDs(value)
	if strings.HasPrefix(strings.TrimSpace(value), "[") {
		raw = nil
		if err := decodeStrict(value, &raw); err != nil {
			return nil, err
		}
	}
	var ids []string
	for _, id := range raw {
		if id = strings.TrimSpace(id); id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// SplitEpicIDs splits a comma-separated id list, trimming each id and
// dropping empty ones; nil when none is left. Gate lists and --any-of share
// it.
func SplitEpicIDs(value string) []string {
	var ids []string
	for id := range strings.SplitSeq(value, ",") {
		if id = strings.TrimSpace(id); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// ParseEpicFieldSet decodes value for one of EpicFieldSetKeys and returns the
// mutation that writes it on epic id; the mutation returns an
// *EpicNotFoundError when the graph holds no such epic.
func ParseEpicFieldSet(id, field, value string) (func(*model.EpicGraph) error, error) {
	apply, err := epicFieldSetter(field, value)
	if err != nil {
		return nil, err
	}
	return func(g *model.EpicGraph) error {
		i := epicIndex(g, id)
		if i < 0 {
			return &EpicNotFoundError{ID: id}
		}
		apply(&g.Epics[i])
		return nil
	}, nil
}

func epicFieldSetter(field, value string) (func(*model.Epic), error) {
	switch field {
	case "title":
		return func(e *model.Epic) { e.Title = value }, nil
	case "milestone":
		return func(e *model.Epic) { e.Milestone = value }, nil
	case "acceptance":
		return func(e *model.Epic) { e.Acceptance = value }, nil
	case "description":
		return func(e *model.Epic) { e.Description = value }, nil
	case "tags":
		var tags []string
		if err := decodeStrict(value, &tags); err != nil {
			return nil, err
		}
		return func(e *model.Epic) { e.Tags = tags }, nil
	case "depends_on":
		var deps []model.EpicDep
		if err := decodeStrict(value, &deps); err != nil {
			return nil, err
		}
		return func(e *model.Epic) { e.DependsOn = deps }, nil
	case "live_after":
		var live []model.EpicLiveEdge
		if err := decodeStrict(value, &live); err != nil {
			return nil, err
		}
		if len(live) == 0 {
			live = nil
		}
		return func(e *model.Epic) { e.LiveAfter = live }, nil
	case "owner":
		var owner []string
		if err := decodeStrict(value, &owner); err != nil {
			return nil, err
		}
		if len(owner) == 0 {
			owner = nil
		}
		return func(e *model.Epic) { e.Owner = owner }, nil
	case "root", "condition":
		return epicFlagSetter(field, value)
	}
	return nil, fmt.Errorf("unknown field %q: one of %v", field, EpicFieldSetKeys)
}

// epicFlagSetter returns the setter of the boolean field root or condition,
// which takes true or false.
func epicFlagSetter(field, value string) (func(*model.Epic), error) {
	if value != "true" && value != "false" {
		return nil, fmt.Errorf("field %q takes true or false, got %q", field, value)
	}
	on := value == "true"
	if field == "root" {
		return func(e *model.Epic) { e.Root = on }, nil
	}
	return func(e *model.Epic) { e.Condition = on }, nil
}

// CheckOpensAfterLists refuses an opens_after entry whose value is JSON null:
// decoded it is a present key with no list, which would read as "opens after
// nothing" while it looks like "absent" (the previous milestone). [] is the
// way to write the first.
func CheckOpensAfterLists(after map[string][]string) error {
	for _, key := range sortedMapKeys(after) {
		if after[key] == nil {
			return fmt.Errorf("opens_after %q is null, not a list: write [] to open it with nothing before it, or drop the key for the previous milestone", key)
		}
	}
	return nil
}

// decodeStrict decodes one JSON value, refusing keys outside the schema.
func decodeStrict(value string, v any) error {
	dec := json.NewDecoder(bytes.NewReader([]byte(value)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid JSON value: %w", err)
	}
	// One value and nothing after it: `["a"] junk` and `["a"]["b"]` are
	// refused rather than read as their first value.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("invalid JSON value: text after the value")
	}
	return nil
}
