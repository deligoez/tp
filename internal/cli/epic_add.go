package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/deligoez/tp/internal/engine"
	"github.com/deligoez/tp/internal/model"
	"github.com/deligoez/tp/internal/output"
)

// epicWriteRefusedHint answers a write that would add a lint error whose
// rule has no hint of its own (epicRuleRefusedHints).
const epicWriteRefusedHint = "fix the payload so it adds no lint error; tp epic lint shows the errors the file already holds"

// epicWriteResult is every epic writer's payload: the file it wrote, the
// number of epics the file holds after the write, the paths of the keys
// outside the schema it did not carry into the file, the file's revision
// after the write, and for link and unlink what the write did.
type epicWriteResult struct {
	File        string   `json:"file"`
	Epics       int      `json:"epics"`
	DroppedKeys []string `json:"dropped_keys"`
	Revision    string   `json:"revision"`
	Action      string   `json:"action,omitempty"`
	// AncestryChanged is tp epic set opens_after= and milestones='s report of
	// the milestones whose ancestry the write changed; absent elsewhere.
	AncestryChanged *[]engine.AncestryChange `json:"ancestry_changed,omitempty"`
	// Rows is tp epic apply --dry-run's report of what each payload row did;
	// absent elsewhere.
	Rows *[]epicApplyRowAction `json:"rows,omitempty"`
	// Renamed, TaskFiles and Mentions are a rename's report (tp epic rename,
	// an apply rename row): the renames in order, the task files rebound
	// (named only, under --dry-run) and the text still naming an old id.
	Renamed   []epicRename         `json:"renamed,omitempty"`
	TaskFiles []string             `json:"task_files,omitempty"`
	Mentions  []engine.EpicMention `json:"mentions,omitempty"`
}

func newEpicAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add [epic-json]",
		Short: "Add an epic to .tp/epics.json; a write that adds a lint error exits 1 and writes nothing",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runEpicAdd,
	}
	cmd.Flags().Bool("stdin", false, "read the epic JSON from stdin")
	cmd.Flags().String("bulk", "", "add one epic per NDJSON line; a row whose id exists replaces that epic")
	epicIfRevisionFlag(cmd)
	return cmd
}

// runEpicAdd implements tp epic add (spec/1.3.0.md §3).
func runEpicAdd(cmd *cobra.Command, args []string) error {
	fenceEpicWrite("tp epic add")
	refuseTwoEpicInputs(cmd, args)
	bulk, _ := cmd.Flags().GetString("bulk")
	opts := epicWriteOpts{ifRevision: epicIfRevision(cmd)}
	var epics []model.Epic
	if bulk != "" {
		epics, opts.bulkLines = readBulkEpics(bulk)
	} else {
		epics = []model.Epic{decodeEpicArg(cmd, args)}
	}
	writeEpicGraphWith(opts, func(g *model.EpicGraph) error {
		engine.AddEpics(g, epics, bulk != "")
		return nil
	})
	return nil
}

// refuseTwoEpicInputs exits 2 when more than one of the argument, --stdin and
// --bulk is given: reading one would silently drop the other epic.
func refuseTwoEpicInputs(cmd *cobra.Command, args []string) {
	stdin, _ := cmd.Flags().GetBool("stdin")
	bulk, _ := cmd.Flags().GetString("bulk")
	sources := []struct {
		on   bool
		name string
	}{
		{len(args) > 0, "an epic JSON argument"},
		{stdin, "--stdin"},
		{bulk != "", "--bulk"},
	}
	for i := range sources {
		for j := i + 1; j < len(sources); j++ {
			if sources[i].on && sources[j].on {
				output.Error(ExitUsage, sources[i].name+" cannot be combined with "+sources[j].name,
					"pass the epic exactly one way: as an argument, via --stdin, or as --bulk <ndjson>")
				os.Exit(ExitUsage)
			}
		}
	}
}

// decodeEpicArg reads the single epic from the argument or stdin; invalid
// JSON is a usage error.
func decodeEpicArg(cmd *cobra.Command, args []string) model.Epic {
	stdin, _ := cmd.Flags().GetBool("stdin")
	var raw []byte
	switch {
	case len(args) > 0:
		raw = []byte(args[0])
	case stdin:
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			output.Error(ExitFile, fmt.Sprintf("read stdin: %v", err), runtimeFailureHint)
			os.Exit(ExitFile)
		}
		raw = data
	default:
		output.Error(ExitUsage, "epic JSON required as argument, via --stdin, or as --bulk <ndjson>")
		os.Exit(ExitUsage)
	}
	e, err := decodeEpic(raw)
	if err != nil {
		output.Error(ExitUsage, "invalid epic JSON", err.Error())
		os.Exit(ExitUsage)
	}
	return e
}

// decodeEpic parses one epic, refusing keys outside the schema, anything
// after the one JSON value, and a claimed or done record (§8).
func decodeEpic(raw []byte) (model.Epic, error) {
	var e model.Epic
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return e, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return e, errors.New("trailing data after the epic: pass exactly one JSON object")
	}
	err := engine.RefuseEpicRecords(&e)
	return e, err
}

// epicBulkFileHint answers an unreadable --bulk path. The shared
// ndjsonInputFileHint names the reviewers'/auditors' files, the wrong input
// for epic rows.
const epicBulkFileHint = "check the --bulk path — it takes an NDJSON file, one epic JSON object per line"

// epicBulkLineTooLongHint answers a --bulk line over ndjsonLineCap. The shared
// ndjsonLineTooLongHint asks for one finding per line and a shorter note,
// neither of which a file of epic rows holds.
const epicBulkLineTooLongHint = "a --bulk line exceeded the 1MB NDJSON read cap — write one epic JSON object per line and shorten the oversized one"

// readBulkEpics reads one epic per non-blank NDJSON line; any bad line aborts
// the whole add, naming it. lines maps each id to the 1-based physical lines
// that hold it, so a refused write can point back into the payload.
func readBulkEpics(path string) (epics []model.Epic, lines map[string][]int) {
	lines = map[string][]int{}
	scanNDJSONFile(path, epicBulkFileHint, epicBulkLineTooLongHint, func(lineNum int, line []byte) {
		e, err := decodeEpic(line)
		if err != nil {
			output.Error(ExitUsage, fmt.Sprintf("line %d: invalid epic JSON", lineNum), err.Error())
			os.Exit(ExitUsage)
		}
		epics = append(epics, e)
		lines[e.ID] = append(lines[e.ID], lineNum)
	})
	return epics, lines
}

// scanNDJSONFile calls each with the 1-based number and bytes of every
// non-blank line of the NDJSON file at path; an unreadable file or a line
// over ndjsonLineCap exits 3 with fileHint or tooLongHint.
func scanNDJSONFile(path, fileHint, tooLongHint string, each func(lineNum int, line []byte)) {
	data, err := os.ReadFile(path)
	if err != nil {
		output.Error(ExitFile, err.Error(), fileHint)
		os.Exit(ExitFile)
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), ndjsonLineCap)
	for lineNum := 1; scanner.Scan(); lineNum++ {
		if strings.TrimSpace(scanner.Text()) != "" {
			each(lineNum, scanner.Bytes())
		}
	}
	if err := scanner.Err(); err != nil {
		hint := fileHint
		if errors.Is(err, bufio.ErrTooLong) {
			hint = tooLongHint
		}
		output.Error(ExitFile, fmt.Sprintf("cannot read %s: %v", path, err), hint)
		os.Exit(ExitFile)
	}
}

// epicIfRevisionFlag registers --if-revision on a graph writer.
func epicIfRevisionFlag(cmd *cobra.Command) {
	cmd.Flags().String("if-revision", "", "write only if the graph file's revision (lowercase hex SHA-256 of its bytes; \"\" when absent) is this one")
}

// epicIfRevision returns the --if-revision value when the flag was given,
// the empty string included, and nil when it was not.
func epicIfRevision(cmd *cobra.Command) *string {
	if !cmd.Flags().Changed("if-revision") {
		return nil
	}
	v, _ := cmd.Flags().GetString("if-revision")
	return &v
}

// epicWriteOpts are what a writer adds to the shared write: the revision it
// read, the payload lines of a --bulk write, and the action a link or unlink
// reports, and the ancestry changes a set of opens_after or milestones
// reports, both of which mutate fills in. record marks an operator's done
// record, written without the lint refusal (engine.UpdateEpicRecord).
type epicWriteOpts struct {
	ifRevision *string
	bulkLines  map[string][]int
	action     *string
	ancestry   *[]engine.AncestryChange
	record     bool
	// apply marks a tp epic apply write: bulkLines are its payload lines,
	// rows its dry-run report, and dryRun writes nothing.
	apply  bool
	dryRun bool
	rows   *[]epicApplyRowAction
	// renames collects the renames the write carried out; nil when it can
	// carry none.
	renames *[]epicRename
}

// writeEpicGraph runs one locked, lint-checked write of .tp/epics.json with
// the command's --if-revision and reports it.
func writeEpicGraph(cmd *cobra.Command, mutate func(*model.EpicGraph) error) {
	writeEpicGraphWith(epicWriteOpts{ifRevision: epicIfRevision(cmd)}, mutate)
}

// writeEpicGraphWith runs one locked, lint-checked write of .tp/epics.json
// and reports it: exit 1 naming the new errors or an epic made a condition
// while claimed or bound, 4 naming an absent epic or a
// stale revision, 3 on a file error.
func writeEpicGraphWith(opts epicWriteOpts, mutate func(*model.EpicGraph) error) {
	count := 0
	var mentions []engine.EpicMention
	var bound map[string][]string
	if opts.renames != nil {
		bound = renameBoundIndex()
	}
	counted := func(g *model.EpicGraph) error {
		conditions := engine.EpicConditions(g)
		if opts.renames != nil {
			*opts.renames = nil
		}
		if err := mutate(g); err != nil {
			return err
		}
		if opts.renames != nil {
			mentions = renameMentions(g, *opts.renames)
		}
		if err := engine.RefuseNewConditions(g, conditions, "."); err != nil {
			return err
		}
		count = len(g.Epics)
		return nil
	}
	out, err := epicUpdater(&opts)(engine.ProjectConfigDir("."), opts.ifRevision, counted)
	if err != nil {
		exitEpicWriteError(err, &opts)
	}
	result := epicWriteResult{File: out.Path, Epics: count, DroppedKeys: out.Dropped, Revision: out.Revision, AncestryChanged: opts.ancestry}
	if opts.action != nil {
		result.Action = *opts.action
	}
	if opts.dryRun {
		result.Rows = opts.rows
	}
	if opts.renames != nil && len(*opts.renames) > 0 {
		result.Renamed, result.Mentions = *opts.renames, mentions
		result.TaskFiles = rebindRenamedFiles(bound, *opts.renames, !opts.dryRun)
	}
	if err := output.JSON(result); err != nil {
		output.Error(ExitFile, err.Error(), internalEncodeHint)
		os.Exit(ExitFile)
	}
}

// exitEpicWriteError maps a refused or failed graph write to its exit code.
func exitEpicWriteError(err error, opts *epicWriteOpts) {
	code, message, hint := classifyEpicWriteError(err, opts)
	output.Error(code, message, hint)
	os.Exit(code)
}

// classifyEpicWriteError names the exit code, message and hint of a refused
// or failed graph write: 4 for a lock, a stale revision or something absent,
// 1 for a refusal, 3 for a file error.
func classifyEpicWriteError(err error, opts *epicWriteOpts) (code int, message, hint string) {
	var lockErr *engine.LockTimeoutError
	if errors.As(err, &lockErr) {
		return ExitState, lockErr.Error(), lockErr.Hint()
	}
	var edge *engine.EpicEdgeNotFoundError
	if errors.As(err, &edge) {
		return ExitState, err.Error(), epicEdgeNotFoundHintOf(edge)
	}
	var refused *engine.EpicWriteRefusedError
	if errors.As(err, &refused) {
		message, hint = epicRefusal(refused, opts)
		return ExitValidation, message, hint
	}
	if epicLiveHeldRefusal(err) {
		return ExitValidation, err.Error(), epicLiveHeldRefusedHint
	}
	for _, c := range []struct {
		target any
		code   int
		hint   string
	}{
		{new(*engine.EpicStaleRevisionError), ExitState, epicStaleRevisionHint},
		{new(*engine.EpicRemoveRefusedError), ExitValidation, epicRemoveRefusedHint},
		{new(*engine.EpicRenameRefusedError), ExitValidation, epicRenameRefusedHint},
		{new(*engine.EpicConditionRefusedError), ExitValidation, epicConditionRefusedHint},
		{new(*engine.GateMetRefusedError), ExitValidation, epicGateMetRefusedHint},
		{new(*engine.EpicDoneRefusedError), ExitValidation, epicDoneRefusedHint},
		{new(*engine.EpicClaimRefusedError), ExitValidation, epicClaimRefusedHint},
		{new(*engine.EpicNotFoundError), ExitState, epicNotFoundHint},
		{new(*engine.EpicMilestoneNotFoundError), ExitState, epicMilestoneNotFoundHint},
		{new(*engine.EpicMilestoneExistsError), ExitValidation, epicMilestoneExistsHint},
		{new(*engine.MalformedConfigError), ExitFile, epicGraphFileHint},
		{new(*engine.UnreadableTaskFileError), ExitFile, epicBoundFileHint},
	} {
		if errors.As(err, c.target) {
			return c.code, err.Error(), c.hint
		}
	}
	return ExitFile, err.Error(), epicGraphWriteHint
}

// epicLiveHeldRefusedHint answers a met or done record refused because an
// epic is built but not yet allowed live.
const epicLiveHeldRefusedHint = "record the live_after targets the message names done first (tp epic done <target> --evidence), or drop the hold with tp epic set <id> live_after=[] if the epic may go live without them; a hold a gate hands a condition goes with tp epic set gates.<m>.live_holds_on="

// epicLiveHeldRefusal reports whether err is a met or done refusal that a
// live_after hold caused.
func epicLiveHeldRefusal(err error) bool {
	var done *engine.EpicDoneRefusedError
	if errors.As(err, &done) {
		return done.LiveHeld
	}
	var met *engine.GateMetRefusedError
	return errors.As(err, &met) && met.LiveHeld
}

// epicConditionRefusedHint answers a write that would make a claimed or bound
// epic a condition.
const epicConditionRefusedHint = "a condition has no bound file and no claim: release the claim or bind the task file to another epic first, or keep the epic a work epic"

// epicStaleRevisionHint answers a write whose --if-revision is stale.
const epicStaleRevisionHint = "re-read .tp/epics.json, redo the edit on what it holds now, and pass the revision of those bytes (or the one the last writer printed)"

// epicBulkRefusedHint answers a refused --bulk write: the fault is in the
// payload rows the message names, not in the file.
const epicBulkRefusedHint = "fix the --bulk payload rows each error names; a row may depend on any other row of the same payload"

// epicBulkRefusedMessage is the refusal's message with, after each error, the
// payload lines of the epics it names.
func epicBulkRefusedMessage(refused *engine.EpicWriteRefusedError, bulkLines map[string][]int, label string) string {
	parts := make([]string, 0, len(refused.New))
	for i := range refused.New {
		f := &refused.New[i]
		part := f.RefusalText()
		var nums []int
		for _, id := range f.Epics {
			nums = append(nums, bulkLines[id]...)
		}
		sort.Ints(nums)
		nums = slices.Compact(nums)
		if len(nums) > 0 {
			strs := make([]string, len(nums))
			for j, n := range nums {
				strs[j] = strconv.Itoa(n)
			}
			plural := ""
			if len(nums) > 1 {
				plural = "s"
			}
			part += " (" + label + " line" + plural + " " + strings.Join(strs, ", ") + ")"
		}
		parts = append(parts, part)
	}
	return "write refused: it adds lint errors the file did not hold: " + strings.Join(parts, "; ")
}

// epicRefusal is the message and hint of a refused write: with payload lines,
// each error followed by the lines of the epics it names.
func epicRefusal(refused *engine.EpicWriteRefusedError, opts *epicWriteOpts) (message, hint string) {
	switch {
	case opts.apply:
		return epicBulkRefusedMessage(refused, opts.bulkLines, "payload"), epicApplyRefusedHint
	case opts.bulkLines != nil:
		return epicBulkRefusedMessage(refused, opts.bulkLines, "--bulk"), epicBulkRefusedHint
	}
	return refused.Error(), epicRefusedHint(refused)
}

// epicUpdater is the engine write opts asks for: a dry run's preview, an
// operator's record, or the lint-refused write.
func epicUpdater(opts *epicWriteOpts) func(string, *string, func(*model.EpicGraph) error) (engine.EpicWriteOutcome, error) {
	switch {
	case opts.dryRun:
		return engine.PreviewEpicGraph
	case opts.record:
		return engine.UpdateEpicRecord
	}
	return engine.UpdateEpicGraph
}
