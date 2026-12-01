// tp dashboard's page (spec/1.8.0.md §2, §3). It draws what tp pushes and
// computes no figure a tp command reports: every count and state below
// arrives computed in a payload.
(function () {
  "use strict";

  // pure.js loads before this script and defines tpPure; without it the page
  // says so in its banner instead of failing on the first call and staying
  // blank.
  if (!window.tpPure) {
    document.getElementById("banners").innerHTML = '<div class="banner"><b>pure.js did not load</b><span>Reload the page; if it stays, check that tp dashboard is still running.</span></div>';
    return;
  }

  // ---------- the page's language (1.17.0) ----------
  // Every word the page writes is t(key, params), read from i18n/<lang>.json
  // through tpPure.translator; the API serves state as values and the page
  // words them, so no payload carries a translated word. tk marks a key a
  // table holds, so the key check finds it. The choice is kept in this
  // browser, else read from the browser's language, and set on <html lang>.
  const LANG_KEY = "tp-dashboard-lang";
  const tk = (key) => key;
  // words is a table of keys, each worded in the page's language.
  const words = (table) => Object.fromEntries(Object.entries(table).map(([k, key]) => [k, t(key)]));
  let t = tpPure.translator({}, "en");
  function storedLang() {
    try { return localStorage.getItem(LANG_KEY); } catch (e) { return null; }
  }
  function storeLang(lang) {
    try { localStorage.setItem(LANG_KEY, lang); } catch (e) { /* the choice lasts this load */ }
  }
  // The words are asked for with the page's stamp, as its scripts are, so
  // a browser never reads an older tp's words.
  async function loadLang(lang) {
    const res = await fetch("i18n/" + lang + ".json?v=" + document.documentElement.dataset.v);
    if (!res.ok) throw new Error("i18n/" + lang + ".json: " + res.status);
    t = tpPure.translator(await res.json(), lang);
    document.documentElement.lang = lang;
    applyStatic();
  }
  // CONN_TEXT words the connection's state, which the stream sets.
  const CONN_TEXT = { connecting: tk("conn.connecting"), live: tk("conn.live"), lost: tk("conn.lost"), paused: tk("conn.paused") };
  // applyStatic words the page's own markup: an element's data-i18n is its
  // text, data-i18n-html its markup from the dictionary, and data-i18n-<attr>
  // that attribute.
  function applyStatic() {
    document.querySelectorAll("[data-i18n]").forEach((el) => { el.textContent = t(el.dataset.i18n); });
    document.querySelectorAll("[data-i18n-html]").forEach((el) => { el.innerHTML = t(el.dataset.i18nHtml); });
    ["title", "placeholder", "aria-label", "aria-roledescription"].forEach((attr) => {
      document.querySelectorAll("[data-i18n-" + attr + "]").forEach((el) => el.setAttribute(attr, t(el.getAttribute("data-i18n-" + attr))));
    });
    document.querySelectorAll("[data-lang]").forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.lang === t.locale)));
    $("conn").textContent = t(CONN_TEXT[$("conn").dataset.state]);
    themeLabel();
    fullScreenLabels();
  }
  // The header's EN | TR switch loads the language picked, keeps the
  // choice and draws the page again in it.
  document.addEventListener("click", (ev) => {
    const b = ev.target.closest && ev.target.closest("[data-lang]");
    if (!b || b.dataset.lang === t.locale) return;
    storeLang(b.dataset.lang);
    loadLang(b.dataset.lang).then(() => {
      closeInfo();
      showPushed();
      if (state.tab !== null) render();
    }, () => { /* the page stays in the language it has */ });
  });

  // The event stream and the payloads it pushes, by event name (§2).
  const STREAM = "/api/events";
  const EVENTS = ["epic-export", "export-list", "summary"];
  const SOURCE_LABEL = {
    "epic-export": tk("source.epicExport"),
    "export-list": tk("source.exportList"),
    "summary": tk("source.summary"),
  };

  // The three tabs, in the lifecycle's order (§3). A stage and a phase are
  // the values the API serves, each with the key that words it.
  const TABS = ["epics", "specs", "work"];
  const STAGES = [["planned", tk("stage.planned")], ["claimed", tk("stage.claimed")], ["specced", tk("stage.specced")], ["in_progress", tk("stage.in_progress")], ["done", tk("stage.done")]];
  const PHASES = [["review", tk("phase.review")], ["decompose", tk("phase.decompose")], ["implement", tk("phase.implement")], ["audit", tk("phase.audit")], ["release", tk("phase.release")]];
  // word is a served value in the page's language through table, its key
  // for each value, or the value itself when the table does not hold it.
  const word = (table, v) => (table[v] ? t(table[v]) : v);

  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
  // descHTML draws an epic's description, markdown, through tpPure.markdown,
  // which escapes everything it does not draw.
  const descHTML = (s) => '<div><h4>' + esc(t("drawer.description")) + '</h4><div class="ddesc">' + tpPure.markdown(s) + "</div></div>";

  // ---------- the theme ----------
  // The header's Auto, Light and Dark set <html data-theme>, keep an
  // explicit Light or Dark in this browser (Auto clears it) and tell the
  // graph card (tp-theme). On Auto the page follows the system's setting
  // live: a change there restyles the page and the graph without a reload.
  const THEME_KEY = "tp-dashboard-theme";
  function storedTheme() {
    try { return localStorage.getItem(THEME_KEY); } catch (e) { return null; }
  }
  const SYSTEM_DARK = window.matchMedia("(prefers-color-scheme: dark)");
  const themeLabel = () => {
    const chosen = tpPure.themeChoice(storedTheme());
    document.querySelectorAll("[data-theme-pick]").forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.themePick === chosen)));
  };
  function applyTheme(theme) {
    if (theme) document.documentElement.dataset.theme = theme;
    else delete document.documentElement.dataset.theme;
    themeLabel();
    document.dispatchEvent(new Event("tp-theme"));
  }
  applyTheme(tpPure.pickTheme(storedTheme()));
  SYSTEM_DARK.addEventListener("change", () => applyTheme(tpPure.pickTheme(storedTheme())));
  $("theme").addEventListener("click", (ev) => {
    const b = ev.target.closest("[data-theme-pick]");
    if (!b) return;
    const store = tpPure.themeStore(b.dataset.themePick);
    if (store) {
      try { localStorage.setItem(THEME_KEY, store); } catch (e) { /* the choice lasts this load */ }
    } else {
      try { localStorage.removeItem(THEME_KEY); } catch (e) { /* the stored choice stays */ }
    }
    applyTheme(store);
  });

  // live holds, per event, the last good payload and the error pushed after
  // it, if any; graph records whether tp pushed the epic export at all.
  const live = {};
  EVENTS.forEach((name) => { live[name] = { data: null, error: null }; });
  const state = { graph: false, tab: null, spec: null, wantTab: null };

  // panels draw the tabs: each names the payloads it reads and draws from
  // their last good state. A later view registers its own with panel().
  const panels = [];
  function panel(sources, draw) { panels.push({ sources, draw }); }
  const data = (name) => live[name].data;

  // isError tells tp's error, as the stream pushes it, from a payload.
  function isError(p) {
    return p !== null && typeof p === "object" && typeof p.error === "string" && "hint" in p;
  }

  function receive(name, payload) {
    const entry = live[name];
    if (isError(payload)) {
      entry.error = payload;
    } else {
      entry.data = payload;
      entry.error = null;
    }
    if (name === "epic-export") state.graph = true;
    // The server replays the current state in derivation order, the graph's
    // export before the list, so the list's arrival settles where to open.
    if (name === "export-list" && state.tab === null) {
      setTab(state.wantTab || (state.graph ? "epics" : "specs"));
      address.landed = true;
      const now = seenNow();
      lastLook.counts = sinceCounts(readSeen(), now);
      storeSeen(now);
    }
    pushedAt = new Date();
    showPushed();
    render();
  }

  // The header says how long ago tp last pushed, kept current by a timer,
  // with the clock time in its title.
  let pushedAt = null;
  function showPushed() {
    if (!pushedAt) return;
    $("pushed").textContent = t("app.updated", { ago: tpPure.relTime(Date.now() - pushedAt.getTime(), t) });
    $("pushed").title = pushedAt.toLocaleTimeString(t.locale, { hour: "2-digit", minute: "2-digit", second: "2-digit" });
  }
  setInterval(showPushed, 5000);

  function setTab(tab) {
    state.tab = tab;
    document.body.dataset.tab = tab;
    $("loading").hidden = true;
    TABS.forEach((t) => {
      $("tab-" + t).setAttribute("aria-selected", String(t === tab));
      $("view-" + t).hidden = t !== tab;
    });
    // The Spec tab with nothing open draws its empty state, or its one spec.
    if (tab === "work" && !work.path) drawWork();
    // The drawer shows only what belongs to the tab open (tpPure.drawerKind).
    drawDrawer();
    syncURL();
  }

  function render() {
    renderBanners();
    panels.forEach((p) => p.draw());
    document.querySelectorAll("[data-src]").forEach((el) => {
      const stale = el.dataset.src.split(" ").some((name) => live[name] && live[name].error && live[name].data);
      el.classList.toggle("stale", stale);
      el.setAttribute("aria-disabled", String(stale));
    });
  }

  // ---------- since you last looked (§17) ----------
  // This browser's memory of the last state it saw: each file's done tasks
  // and recorded review and audit rounds from tp export --list, each epic's
  // status and each slice's round from tp epic export. Each load compares
  // its first state with the one the previous load stored, then stores its
  // own; tp stores nothing, and a browser that refuses storage shows no strip.
  const SEEN_KEY = "tp-dashboard-seen";
  const lastLook = { counts: null };
  function seenNow() {
    const files = {};
    ((data("export-list") || {}).files || []).forEach((f) => {
      files[f.path] = { done: (f.tasks || {}).done || 0, rounds: ((f.review || {}).round || 0) + ((f.audit || {}).round || 0) };
    });
    const g = data("epic-export") || {};
    const epics = {};
    (g.epics || []).forEach((e) => { epics[e.id] = e.status; });
    const slices = {};
    (g.slices || []).forEach((s) => { slices[s.dir] = s.round; });
    return { at: Date.now(), files, epics, slices };
  }
  function readSeen() {
    try { return JSON.parse(localStorage.getItem(SEEN_KEY)); } catch (e) { return null; }
  }
  function storeSeen(seen) {
    try { localStorage.setItem(SEEN_KEY, JSON.stringify(seen)); } catch (e) { /* the strip is lost, nothing else */ }
  }
  // sinceCounts counts what moved from prev to now, never which: tasks
  // closed and rounds recorded (a file or slice prev did not hold counts
  // from zero), and epics both hold whose status differs. Null without prev.
  function sinceCounts(prev, now) {
    if (!prev || typeof prev !== "object" || !prev.files) return null;
    const grew = (was, is) => Math.max(0, is - (was || 0));
    let tasks = 0;
    let rounds = 0;
    Object.keys(now.files).forEach((p) => {
      const was = prev.files[p] || {};
      tasks += grew(was.done, now.files[p].done);
      rounds += grew(was.rounds, now.files[p].rounds);
    });
    Object.keys(now.slices).forEach((d) => { rounds += grew((prev.slices || {})[d], now.slices[d]); });
    const epics = Object.keys(now.epics).filter((id) => prev.epics && id in prev.epics && prev.epics[id] !== now.epics[id]).length;
    return { at: prev.at, tasks, rounds, epics };
  }

  panel(["export-list"], () => {
    const c = lastLook.counts;
    const box = $("since");
    box.hidden = !c || !(c.tasks || c.rounds || c.epics);
    if (box.hidden) return;
    const ago = tpPure.relTime(Date.now() - c.at, t);
    box.innerHTML = "<b>" + esc(t("since.title")) + "</b><span class=\"ago\">" + esc(ago) + "</span><ul>" +
      [[c.tasks, tk("since.tasks")], [c.rounds, tk("since.rounds")], [c.epics, tk("since.epics")]]
        .filter((x) => x[0]).map((x) => "<li>" + esc(t(x[1], { n: x[0] })) + "</li>").join("") + "</ul>" + info("since", t("since.title"));
  });

  // renderBanners shows each failed derivation's error and hint, and says
  // when the page keeps the last good state under it.
  function renderBanners() {
    $("banners").innerHTML = EVENTS.filter((name) => live[name].error).map((name) => {
      const e = live[name].error;
      const kept = live[name].data ? '<span class="kept">' + esc(t("banner.kept")) + "</span>" : "";
      return '<div class="banner"><b>' + esc(t("banner.failed", { source: t(SOURCE_LABEL[name]) })) + "</b><span>" + esc(e.error) + "</span>" +
        (e.hint ? '<span class="hint">' + esc(e.hint) + "</span>" : "") + kept + "</div>";
    }).join("");
  }

  // totalsOf is the one totals sentence (tpPure.epicTotals) of the export
  // g, which the tab, the share card and the Lifecycle all show; empty
  // without a graph.
  const totalsOf = (g) => (g && Array.isArray(g.epics) ? tpPure.epicTotals(g.epics, t) : "");

  // The tab labels name what each tab holds, with its unit; below 600px
  // the count is its number alone (style.css hides .cl and shows .cs), so a
  // narrow tab never cuts it short.
  const tabCount = (n, words) => '<span class="cl">' + esc(words) + '</span><span class="cs">' + esc(t.num(n)) + "</span>";
  panel(["epic-export", "export-list"], () => {
    const g = data("epic-export");
    $("c-epics").innerHTML = g && Array.isArray(g.epics) ? tabCount(g.epics.length, t("count.epics", { n: g.epics.length })) : state.tab && !state.graph ? esc(t("tabs.noGraph")) : "";
    // The tab counts every epic, the share and the Lifecycle work epics:
    // one sentence names the conditions between them wherever both show.
    const totals = totalsOf(g);
    $("tab-epics").title = totals;
    $("totals").textContent = totals ? totals + "." : "";
    $("totals").hidden = !totals;
    const list = data("export-list");
    $("c-specs").innerHTML = list && Array.isArray(list.files) ? tabCount(list.files.length, t("count.taskFiles", { n: list.files.length })) : "";
  });

  // With no graph the Epics tab says so and names the command that starts one.
  panel(["epic-export"], () => { $("epics-none").hidden = state.graph || state.tab === null; });

  // The lifecycle band (§6): epic stages when the phases count epics, and the
  // spec phases, which count task files when the repository has no graph. A
  // stage dims the graph card's epics outside it, as tp epic export reports
  // them; a phase opens Specs at that phase.
  panel(["summary"], () => {
    const sum = data("summary");
    if (!sum || !sum.band) {
      $("band").innerHTML = "";
      return;
    }
    const band = sum.band;
    const cell = (attr, k, label, n, pressed) => '<button type="button" class="pcell" ' + attr + '="' + esc(k) + '"' +
      (pressed === undefined ? "" : ' aria-pressed="' + pressed + '"') + '><b class="num">' + esc(t.num(n)) + '</b><span class="pl">' + esc(t(label)) + "</span></button>";
    const lane = (title, cells) => '<div class="plane"><span class="plab">' + esc(title) + '</span><div class="pcells">' + cells + "</div></div>";
    const byEpics = band.phases_of === "epics";
    const stages = band.stages || {};
    const phases = band.phases || {};
    $("band").innerHTML = (byEpics ? lane(t("band.lane.epics"), STAGES.map(([k, label]) => cell("data-stage", k, label, stages[k] || 0, mapView.stage === k)).join("")) : "") +
      lane(byEpics ? t("band.lane.epicPhases") : t("band.lane.filePhases"), PHASES.map(([k, label]) => cell("data-phase", k, label, phases[k] || 0)).join(""));
    // Without a graph the Lifecycle is the tab's content, so it opens; a
    // stage filter it holds opens it too, so the filter is never out of view.
    const f = sum.plan && sum.plan.figures;
    setFold("band", { dflt: !state.graph, alarm: !!mapView.stage, sum: f ? t("fold.done", { done: f.done, n: f.work }) : "" });
    fitAllRows();
  });
  $("band").addEventListener("click", (ev) => {
    const st = ev.target.closest("[data-stage]");
    const ph = ev.target.closest("[data-phase]");
    if (st) {
      mapView.stage = mapView.stage === st.dataset.stage ? null : st.dataset.stage;
      render();
      syncURL();
      if (mapView.stage) $("graphcard").scrollIntoView({ block: "nearest" });
    } else if (ph) {
      specsView.phase = ph.dataset.phase;
      setTab("specs");
      drawSpecs();
    }
  });

  // Milestone state (§6): one card per milestone in track order, read from
  // the export's milestones: open or closed with what it waits on, its gate's
  // members done of members (deferrable members in neither), and one line
  // (tpPure.msLine), the gate's purpose when it has one, else its threshold,
  // cut to the card's width with the whole text in its title. A card is a
  // button that opens its milestone in the drawer (milestoneHTML), where the
  // threshold and the purpose read in full; msView.detail is the one shown.
  const THRESHOLD_LABEL = {"written": tk("threshold.written"), "absent": tk("threshold.absent"), "placeholder": tk("threshold.placeholder"), "met": tk("threshold.met")};
  const msView = { detail: null };
  const gateOf = (g, id) => (((g.graph || {}).gates || {})[id]) || {};
  panel(["epic-export"], () => {
    const g = data("epic-export");
    const box = $("msstate");
    const ms = (state.graph && g && g.milestones) || [];
    box.hidden = !ms.length;
    if (box.hidden) return;
    const described = tpPure.describedCounts((g.graph && g.graph.epics) || []);
    box.innerHTML = '<span class="plab">' + esc(t("ms.title")) + '</span><div class="mscells">' + ms.map((m) => {
      const s = m.state || {};
      const waits = m.waiting_on && m.waiting_on.length ? t("ms.waitsOn", { on: m.waiting_on.join(", ") }) : "";
      const line = tpPure.msLine(gateOf(g, m.milestone).purpose, tpPure.thresholdLine(m, gateOf(g, m.milestone), words(THRESHOLD_LABEL), t));
      const dc = described[m.milestone] || { described: 0, all: 0 };
      return '<button type="button" class="ms" data-ms="' + esc(m.milestone) + '" data-open="' + !!m.open + '" aria-expanded="false" aria-controls="drawer"><b>' + esc(m.milestone) + '</b><span class="st" data-s="' + (m.open ? "done" : "stale") + '">' +
        esc(m.open ? t("ms.open") : t("ms.closed")) + "</span>" + (waits ? '<span class="sm muted">' + esc(waits) + "</span>" : "") +
        '<span class="sm">' + esc(t("ms.gate", { done: s.members_done || 0, n: s.members || 0 })) + "</span>" +
        '<span class="sm line ' + (line.kind === "purpose" ? 'purpose"' : 'th" data-th="' + esc(s.threshold || "absent") + '"') + ' title="' + esc(line.text) + '">' + esc(line.text) + "</span>" +
        '<span class="sm muted">' + esc(t("ms.described", { done: dc.described, n: dc.all })) + "</span></button>";
    }).join("") + "</div>";
    fitAllRows();
  });
  $("msstate").addEventListener("click", (ev) => {
    const b = ev.target.closest("[data-ms]");
    if (b) openMilestone(b.dataset.ms);
  });

  // Lifecycle over time (§17): the summary's series, one band per stage after
  // planned, stacked from done up, and the unknown band for epics whose stage
  // time tp did not record, drawn hatched so it never reads as a stage.
  const CFD_BANDS = [["done", "done", tk("cfd.band.done")], ["in_progress", "active", tk("cfd.band.in_progress")], ["specced", "ready", tk("cfd.band.specced")], ["claimed", "held", tk("cfd.band.claimed")], ["unknown", "waiting", tk("cfd.band.unknown")]];
  const HATCH = '<pattern id="cfd-hatch" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)"><rect width="6" height="6" fill="var(--waiting)"/><path d="M0 0V6" stroke="var(--muted)" stroke-width="1.4"/></pattern>';
  const cfdFill = (k, v) => (k === "unknown" ? "url(#cfd-hatch)" : "var(--" + v + ")");
  panel(["summary"], () => {
    const sum = data("summary");
    $("cfdcard").hidden = !state.graph || !sum;
    if ($("cfdcard").hidden) return;
    setFold("cfd", { dflt: false });
    const days = sum.series || [];
    if (!days.length) {
      $("cfd").innerHTML = none(t("cfd.none"));
      return;
    }
    // Each day is a step of its own width: the counts hold for the whole day
    // and change at its edge, so nothing is drawn between two recorded days.
    const W = Math.max(480, $("cfd").clientWidth || 960);
    const H = 180, L = 40, R = 8, T = 8, B = 24;
    const top = Math.max(1, ...days.map((d) => CFD_BANDS.reduce((a, [k]) => a + (d[k] || 0), 0)));
    const step = (W - L - R) / days.length;
    const edges = (i) => [L + i * step, L + (i + 1) * step];
    const y = (v) => H - B - (v / top) * (H - B - T);
    const line = (vals) => vals.map((v, i) => edges(i).map((ex) => ex + "," + y(v)).join(" "));
    let base = days.map(() => 0);
    let areas = "";
    CFD_BANDS.forEach(([k, v, l]) => {
      const up = days.map((d, i) => base[i] + (d[k] || 0));
      areas += '<polygon points="' + line(up).join(" ") + " " + line(base).reverse().map((p) => p.split(" ").reverse().join(" ")).join(" ") +
        '" fill="' + cfdFill(k, v) + '" opacity=".8"><title>' + esc(t(l)) + "</title></polygon>";
      base = up;
    });
    const first = days[0].date;
    const lastDay = days[days.length - 1];
    const axis = '<line class="ax" x1="' + L + '" x2="' + (W - R) + '" y1="' + (H - B) + '" y2="' + (H - B) + '"/>' +
      '<text x="' + (L - 6) + '" y="' + (T + 10) + '" text-anchor="end">' + t.num(top) + '</text><text x="' + (L - 6) + '" y="' + (H - B) + '" text-anchor="end">0</text>' +
      '<text x="' + L + '" y="' + (H - 6) + '">' + esc(first) + "</text>" +
      (days.length > 1 ? '<text x="' + (W - R) + '" y="' + (H - 6) + '" text-anchor="end">' + esc(lastDay.date) + "</text>" : "");
    const today = CFD_BANDS.map(([k, , l]) => t("cfd.count", { band: t(l), n: lastDay[k] || 0 })).join(", ");
    const swatch = (k, v) => '<svg viewBox="0 0 14 14" aria-hidden="true"><rect width="14" height="14" rx="3" fill="' + cfdFill(k, v) + '"/></svg>';
    $("cfd").innerHTML = '<svg class="cfd" viewBox="0 0 ' + W + " " + H + '" role="img" aria-label="' + esc(t("cfd.aria", { from: first, to: lastDay.date, today })) + '"><defs>' + HATCH + "</defs>" + areas + axis + "</svg>" +
      '<div class="cfdkey">' + CFD_BANDS.map(([k, v, l]) => "<span>" + swatch(k, v) + esc(t("cfd.key", { band: t(l), n: lastDay[k] || 0, day: lastDay.date })) + "</span>").join("") +
      "<span>" + esc(t("cfd.planned", { n: lastDay.planned || 0, day: lastDay.date })) + "</span></div>";
  });

  // What each panel and figure lists and where it comes from (§4), each
  // help a key.
  const INFO = {
    band: tk("info.band"),
    share: tk("info.share"),
    ready: tk("info.ready"),
    critical: tk("info.critical"),
    blocked: tk("info.blocked"),
    held: tk("info.held"),
    operator: tk("info.operator"),
    loops: tk("info.loops"),
    lint: tk("info.lint"),
    throughput: tk("info.throughput"),
    waiting: tk("info.waiting"),
    most: tk("info.most"),
    since: tk("info.since"),
    cfd: tk("info.cfd"),
    nograph: tk("info.nograph"),
  };

  // The ⓘ buttons open one note at a time beside themselves: a heading
  // naming what it is about, then its bullets (1.17.1), each a key's
  // array of strings whose only markup is kbd, code and b.
  let openInfo = null;
  // infoTitle is what an ⓘ is about: the title beside it in its card's
  // heading, its figure's label, the drawer's kind, else its own label.
  function infoTitle(btn) {
    const head = btn.closest("h2, .kpi, .dhead");
    const el = head && head.querySelector("h2 > span, .l, #dkind");
    return (el && el.textContent.trim()) || btn.getAttribute("aria-label") || "";
  }
  // closeInfo closes the open note; back gives focus back to its ⓘ, as Esc
  // and the note's × do.
  function closeInfo(back) {
    const was = openInfo;
    if (was) was.setAttribute("aria-expanded", "false");
    openInfo = null;
    $("pop").hidden = true;
    if (back && was && was.isConnected) was.focus({ preventScroll: true });
  }
  document.addEventListener("click", (ev) => {
    if (ev.target.closest && ev.target.closest("#pop-x")) {
      closeInfo(true);
      return;
    }
    const btn = ev.target.closest && ev.target.closest(".info");
    if (!btn) {
      if (!(ev.target.closest && ev.target.closest("#pop"))) closeInfo();
      return;
    }
    if (openInfo === btn) {
      closeInfo();
      return;
    }
    closeInfo();
    const pop = $("pop");
    // A help is a key, or a function that gives its bullets with live
    // figures. The note is named by its heading, has one × and takes
    // focus, so Esc or × hand it back to the ⓘ.
    const help = INFO[btn.dataset.info];
    const items = typeof help === "function" ? help() : help ? t.list(help) : [];
    pop.innerHTML = '<div class="pophead"><h3 id="pop-h">' + esc(infoTitle(btn)) + '</h3><button type="button" class="popx" id="pop-x" aria-label="' + esc(t("pop.close")) + '">×</button></div>' +
      "<ul>" + items.map((s) => "<li>" + s + "</li>").join("") + "</ul>";
    pop.setAttribute("aria-labelledby", "pop-h");
    pop.scrollTop = 0;
    pop.hidden = false;
    const r = btn.getBoundingClientRect();
    pop.style.top = (r.bottom + window.scrollY + 6) + "px";
    pop.style.left = Math.max(16, Math.min(r.left + window.scrollX - 8, document.documentElement.clientWidth - pop.offsetWidth - 16)) + "px";
    btn.setAttribute("aria-expanded", "true");
    openInfo = btn;
    $("pop-x").focus({ preventScroll: true });
  });
  // Esc closes an open note first and stops there, so the drawer beside it
  // stays open for the next Esc.
  document.addEventListener("keydown", (ev) => {
    if (ev.key !== "Escape" || !openInfo) return;
    ev.stopImmediatePropagation();
    closeInfo(true);
  }, true);

  // info is the ⓘ button of the help INFO[key], labelled for what it is about.
  const info = (key, label) => '<button class="info" type="button" data-info="' + key + '" aria-label="' + esc(t("about.label", { label })) + '" aria-expanded="false">i</button>';
  const kpi = (key, value, label, cls, title) => '<div class="card kpi' + (cls ? " " + cls : "") + '"' + (title ? ' title="' + esc(title) + '"' : "") + ">" + info(key, label) +
    '<span class="v">' + value + '</span><span class="l">' + esc(label) + "</span></div>";

  // Folds (spec/backlog/dashboard-simplify.md): a card the operator digs
  // into rather than glances at is drawn folded, its heading, ⓘ and a
  // one-line summary still showing. folds holds this page's presses and
  // foldOpts each fold's last default, alarm and summary, so a press redraws
  // it; tpPure.foldOpen decides between them and the stored choice.
  const folds = {};
  const foldOpts = {};
  function foldStored(id) {
    try { return localStorage.getItem(tpPure.foldKey(id)); } catch (e) { return null; }
  }
  function applyFold(id) {
    const o = foldOpts[id] || {};
    folds[id] = tpPure.foldPress(folds[id], o.alarm);
    const open = tpPure.foldOpen({ dflt: o.dflt, alarm: o.alarm, stored: foldStored(id), touched: folds[id] });
    document.querySelector('[data-fold="' + id + '"]').setAttribute("aria-expanded", String(open));
    $("fold-" + id).hidden = !open;
    $("fsum-" + id).textContent = open ? "" : o.sum || "";
  }
  function setFold(id, opts) {
    foldOpts[id] = opts;
    applyFold(id);
  }
  document.addEventListener("click", (ev) => {
    const btn = ev.target.closest && ev.target.closest(".fold");
    if (!btn) return;
    const id = btn.dataset.fold;
    const open = btn.getAttribute("aria-expanded") !== "true";
    folds[id] = { open, alarm: !!(foldOpts[id] || {}).alarm };
    try { localStorage.setItem(tpPure.foldKey(id), open ? "open" : "closed"); } catch (e) { /* the choice lasts this load */ }
    applyFold(id);
  });

  // The plan as the page reads it: the summary's plan and the export's
  // epics by id, or null while either is missing.
  function planView() {
    const sum = data("summary");
    const g = data("epic-export");
    if (!state.graph || !sum || !sum.plan || !g) return null;
    const epics = {};
    (g.epics || []).forEach((e) => { epics[e.id] = e; });
    return { plan: sum.plan, g, epics };
  }

  // The KPI strip opens the Epics tab (§4); every figure arrives computed.
  panel(["summary", "epic-export"], () => {
    const v = planView();
    $("kpis").hidden = !v;
    $("kpimore").hidden = !v;
    if (!v) return;
    const f = v.plan.figures;
    const lint = v.g.lint || { errors: 0, warnings: 0 };
    const weeks = f.throughput || [];
    const last = weeks.length ? weeks[weeks.length - 1] : null;
    // The plan's queue, plus the bound specs' escalations the task file list
    // carries (§7), so the figure counts the rows the list draws.
    const queue = f.operator_queue + escalationRows().length;
    const totals = totalsOf(v.g);
    // Four headline figures answer "is the plan moving, does anything need
    // me"; the plan's health figures sit in the More figures fold, which an
    // alarm among them (a held epic, a lint error, a stale loop) opens.
    $("kpis").innerHTML = [
      kpi("share", esc(t.pct(f.share_done)) + "<small> " + esc(t("kpi.shareOf", { done: f.done, n: f.work })) + "</small>", t("kpi.share"), "", totals),
      kpi("ready", esc(t.num(f.ready)), t("kpi.ready")),
      kpi("blocked", esc(t.num(f.blocked)), t("kpi.blocked"), f.blocked ? "warn" : ""),
      kpi("operator", esc(t.num(queue)), t("kpi.operator"), queue ? "op" : ""),
    ].join("");
    const loops = f.open_loops - (f.stale_loops || 0);
    const sum = [t("fold.critical", { n: f.critical_path })];
    if (f.held) sum.push(t("fold.held", { n: f.held }));
    if (loops > 0) sum.push(t("fold.loops", { n: loops }));
    if (lint.errors) sum.push(t("fold.lint", { n: lint.errors }));
    setFold("kpimore", { dflt: false, alarm: f.held > 0 || lint.errors > 0 || (f.stale_loops || 0) > 0, sum: sum.join(", ") });
    const more = [
      kpi("critical", esc(t.num(f.critical_path)), t("kpi.critical"), "crit"),
      kpi("held", esc(t.num(f.held)), t("kpi.held"), f.held ? "op" : ""),
      kpi("loops", esc(t.num(loops)) + (f.stale_loops ? "<small> " + esc(t("kpi.stale", { n: f.stale_loops })) + "</small>" : ""), t("kpi.loops")),
      kpi("lint", esc(t.num(lint.errors)) + "<small> / " + esc(t.num(lint.warnings)) + "</small>", t("kpi.lint"), lint.errors ? "warn" : ""),
      kpi("throughput", last ? esc(t.num(last.done)) + "<small> " + esc(t("kpi.inWeek", { week: tpPure.weekRange(last.week, t.locale) })) + "</small>" : "0", t("kpi.throughput")).replace("</div>", spark(weeks) + "</div>"),
    ];
    // The disclosure under the KPI row counts the tiles it opens in place.
    $("kpis2").innerHTML = more.join("");
    $("kpimore-n").textContent = "(" + t.num(more.length) + ")";
    fitAllRows();
  });

  // fitRows spreads a grid's cards, each at least minCard px wide, over the
  // fewest rows its width allows (tpPure.balancedColumns), as evenly as they
  // divide, every row filling the width (tpPure.cardSpans): nine KPI cards
  // at 1200 px read five on the first row and four stretched across the
  // second. With no width yet, in a hidden tab, the CSS's own columns hold
  // until the grid is laid out and changes size.
  function fitRows(box, minCard) {
    const cards = [...box.children];
    const cols = tpPure.balancedColumns(cards.length, box.clientWidth, minCard, parseFloat(getComputedStyle(box).columnGap) || 0);
    const grid = cols === null ? null : tpPure.cardSpans(cards.length, cols);
    if (!grid) {
      delete box.dataset.cols;
      cards.forEach((c) => { c.style.gridColumn = ""; });
      return;
    }
    // Only what changed is written, so the ResizeObserver this feeds settles.
    if (box.dataset.cols !== String(grid.columns)) {
      box.dataset.cols = String(grid.columns);
      box.style.setProperty("--cols", String(grid.columns));
    }
    cards.forEach((c, i) => {
      const span = "span " + grid.spans[i];
      if (c.style.gridColumn !== span) c.style.gridColumn = span;
    });
  }
  // The grids that spread their cards so, each with its narrowest card: the
  // KPI row, the Lifecycle's stage and phase cells, its milestone cards.
  const ROWS = [["#kpis", 140], ["#kpis2", 140], ["#band .pcells", 120], ["#msstate .mscells", 170]];
  function fitAllRows() {
    ROWS.forEach(([sel, min]) => document.querySelectorAll(sel).forEach((box) => fitRows(box, min)));
  }
  const rowsSeen = new ResizeObserver(fitAllRows);
  ["kpis", "band", "msstate"].forEach((id) => rowsSeen.observe($(id)));
  rowsSeen.observe($("kpis2"));

  // spark draws the weekly throughput as bars, scaled to the busiest week.
  function spark(weeks) {
    if (!weeks.length) return "";
    const top = Math.max(...weeks.map((w) => w.done));
    const w = 100 / weeks.length;
    return '<svg viewBox="0 0 100 32" preserveAspectRatio="none" role="img" aria-label="' + esc(t("kpi.throughput")) + '">' + weeks.map((x, i) => {
      const h = Math.max(2, (x.done / top) * 30);
      return '<rect x="' + (i * w + w * 0.15) + '" y="' + (32 - h) + '" width="' + w * 0.7 + '" height="' + h + '"><title>' + esc(x.week + ": " + t.num(x.done)) + "</title></rect>";
    }).join("") + "</svg>";
  }

  // row draws one list row; an epic's row names it with a link that
  // selects it.
  // act, a Copy command, ends the title's line so it never takes one of its own.
  const row = (id, title, meta, why, epic, act) => '<div class="row"><span class="id">' + (epic ? epicLink(id) : esc(id)) + '</span><span class="t">' + esc(title) + (act ? " " + act : "") +
    '</span><span class="m">' + esc(meta || "") + "</span>" + (why ? '<div class="why">' + why + "</div>" : "") + "</div>";
  const none = (text) => '<p class="empty">' + esc(text) + "</p>";
  // sliceRow is a row with no id: label is one phrase in the title column,
  // its Copy command act after it, meta beside both.
  const sliceRow = (label, meta, act) => '<div class="row rwide"><span class="t">' + esc(label) + " " + act + '</span><span class="m">' + esc(meta) + "</span></div>";
  const titleOf = (v, id) => (v.epics[id] ? v.epics[id].title : "");
  const dependents = (v, id) => {
    const d = v.epics[id] && v.epics[id].downstream;
    return d ? t("list.dependents", { n: d.dependents }) : "";
  };

  // escalationRows are the escalations tp export --list names on the task
  // files bound to an epic, one row each (§7).
  const escalationRows = () => ((data("export-list") || {}).files || []).filter((f) => f.epic).flatMap((f) =>
    (f.escalations || []).map((b) => row(f.epic, f.title || f.path, t("op.specWaits"), blockerHTML(b), true)));
  // blockerHTML is an escalation in plain words (tpPure.blockerText), the
  // engine's message only in its tooltip and its commands behind Copy
  // command, so no command shows in plain view.
  const BLOCKER_TEXT = { "spec-stale": tk("blocker.code.spec-stale"), "spec-stale-at-cap": tk("blocker.code.spec-stale-at-cap"),
    "review-budget-exhausted": tk("blocker.code.review-budget-exhausted"),
    "audit-budget-exhausted": tk("blocker.code.audit-budget-exhausted"), "review-carried-blocking": tk("blocker.code.review-carried-blocking"),
    "epic-blocked": tk("blocker.code.epic-blocked"), "no-ready-task": tk("blocker.code.no-ready-task"),
    "unexplained-changes": tk("blocker.code.unexplained-changes"), other: tk("blocker.code.other") };
  const blockerHTML = (b) => {
    const cmds = tpPure.blockerCommands(b);
    return '<span title="' + esc(b.message || "") + '">' + esc(tpPure.blockerText(tpPure.blockerKey(b), BLOCKER_TEXT, t)) + "</span>" + (cmds.length ? " " + copyCmd(cmds.join("\n")) : "");
  };

  // operatorRows is §7's list, each row with the command that settles it:
  // the actionable conditions, the any-of groups as their choices, the gates
  // awaiting --met, each placeholder threshold once as its rewrite, the
  // slices that may take --grant-round, and the bound specs' escalations.
  // Agents run tp, so a person never reads a command in plain view: each
  // one is a Copy command button, the command in its tooltip and clipboard.
  // label, when given, is the button's accessible name, as when several sit
  // side by side and each must say which option it copies.
  const copyCmd = (cmd, label) => '<button type="button" class="copy" data-copy="' + esc(cmd) + '" title="' + esc(label || t("copy.command")) + '" aria-label="' + esc(label || t("copy.command")) + '"></button>';
  // conditionRows are the conditions waiting on a decision. With owners
  // declared they are grouped by whose decision it is (tpPure.ownerGroups):
  // a line stating the distinct conditions, then one counted "waiting on
  // <owner>" heading per owner, a two-owner condition under each, the
  // unowned last (spec/backlog/epic-owner.md at edeebda0); without, one plain list.
  function conditionRows(v, done) {
    const rows = (list) => list.map((id) => row(id, titleOf(v, id), t("op.condition"), "", false, done(id)));
    const owners = (v.g.graph && v.g.graph.owners) || [];
    const ids = v.plan.operator_conditions;
    if (!owners.length || !ids.length) return rows(ids);
    const by = tpPure.ownerGroups(owners, ids, (id) => (graphEpic(v.g, id) || {}).owner);
    return ['<p class="ohead sm muted">' + esc(t("op.toDecide", { n: by.total })) + "</p>"].concat(...by.groups.map((gr) =>
      ['<h3 class="ogroup">' + esc(gr.owner === null ? t("op.unowned") : t("op.waitingOn", { owner: gr.label })) +
        ' <span class="num muted">' + esc(t.num(gr.ids.length)) + "</span></h3>"].concat(rows(gr.ids))));
  }
  // ownerGrouped says whether conditionRows groups the conditions by owner:
  // the graph declares owners and some condition waits on a decision.
  const ownerGrouped = (v) => ((v.g.graph && v.g.graph.owners) || []).length > 0 && v.plan.operator_conditions.length > 0;
  // operatorRows lists the conditions, then every other decision; with the
  // conditions grouped by owner, the others start under their own counted
  // heading so none reads as the last owner's.
  function operatorRows(v) {
    const evidence = ' --evidence "<' + t("op.evidence") + '>"';
    const done = (id, label) => copyCmd("tp epic done " + id + evidence, label);
    const grouped = ownerGrouped(v);
    const conds = conditionRows(v, done);
    const rest = [];
    // A choose-one group runs its options inline, "or" a quiet word between
    // them: each its id, its title when that says more (tpPure.optionTitle),
    // and its own Copy command.
    const option = (m) => {
      const ot = tpPure.optionTitle(m, titleOf(v, m));
      return '<li class="opt">' + epicLink(m) + (ot ? '<span class="ot" title="' + esc(ot) + '">' + esc(ot) + "</span>" : "") + done(m, t("op.copyFor", { id: m })) + "</li>";
    };
    (v.plan.operator_groups || []).forEach((c) => rest.push(row(c.epic, titleOf(v, c.epic), t("op.chooseOne", { n: c.any_of.length }),
      '<ul class="opts">' + c.any_of.map((m, i) => (i ? '<li class="or">' + esc(t("op.or")) + "</li>" : "") + option(m)).join("") + "</ul>")));
    (v.g.milestones || []).forEach((m) => {
      const o = m.operator || {};
      (o.gates || []).forEach((gate) => rest.push(row(gate.milestone, gate.threshold, t("op.gate"), "", false, copyCmd("tp epic gate " + gate.milestone + " --met" + evidence))));
      (o.threshold_rewrites || []).forEach((r) => rest.push(row(r.milestone, r.threshold, t("op.threshold"), "", false, copyCmd(r.command))));
    });
    (v.g.slices || []).filter((s) => s.grantable).forEach((s) => rest.push(sliceRow(t("op.sliceOf", { what: sliceTitle(s) }), roundText(s) + " · " + t("op.staleAtCap"),
      copyCmd("tp epic review " + tpPure.sliceArgs(s) + " --grant-round"))));
    rest.push(...escalationRows());
    return grouped && rest.length ? conds.concat(['<h3 class="ogroup">' + esc(t("op.other")) + ' <span class="num muted">' + esc(t.num(rest.length)) + "</span></h3>"], rest) : conds.concat(rest);
  }

  // Waiting epics (dashboard-ux.md §2) answers what is blocked and by what:
  // the waiting epics of open milestones grouped under each direct blocker
  // (tpPure.waitingGroups), the groups in one section per blocker's
  // milestone in the graph file's order (tpPure.waitingSections), each
  // section folding on its own, its largest groups first and the rest
  // behind its own "show all"; those of milestones not yet open in one
  // counted row. Its total is the KPI's blocked epics, the parts named.
  const WAIT_SHOWN = 3;
  const BLOCKER_LABEL = { startable: tk("blocker.startable"), claimed: tk("blocker.claimed"), specced: tk("blocker.specced"), in_progress: tk("blocker.in_progress"), decision: tk("blocker.decision"), waiting: tk("blocker.waiting") };
  let waitView = { all: new Set(), folded: new Set() };
  // waitGroupHTML draws one group; wg keys it for focus to come back to a
  // link inside it after a redraw.
  function waitGroupHTML(gr, wg) {
    return '<div class="wgroup" data-wg="' + esc(wg) + '"><div class="wh">' + (gr.blocker ? epicLink(gr.blocker) : '<span class="muted">' + esc(t("wait.oneOf")) + "</span> " + gr.any_of.map(epicLink).join(", ")) +
      '<span class="bst" data-b="' + esc(gr.state) + '">' + esc(word(BLOCKER_LABEL, gr.state)) + "</span>" +
      (gr.critical ? '<span class="bcrit">' + esc(t("wait.critical")) + "</span>" : "") +
      '<span class="wn num" title="' + esc(t("wait.hereTitle")) + '">' + esc(t("wait.here", { n: gr.epics.length })) + "</span></div>" +
      '<div class="wids">' + gr.epics.map(epicLink).join(" ") + "</div></div>";
  }
  // waitSectionHTML draws a section as tpPure.waitSection decides it under
  // waitView.
  function waitSectionHTML(s) {
    const w = tpPure.waitSection(s, waitView, WAIT_SHOWN, t);
    return '<section class="wsec"><button type="button" class="wsh" data-wsec="' + esc(w.key) + '" aria-expanded="' + w.expanded + '"><b>' + esc(w.title) + "</b>" +
      '<span class="muted num">' + esc(t("wait.blockers", { n: s.groups.length }) + ", " + t("wait.onThem", { n: s.epics })) + "</span></button>" +
      w.groups.map((gr, i) => waitGroupHTML(gr, w.key + ":" + i)).join("") +
      (w.more ? '<button type="button" class="chip wall" data-wall="' + esc(w.key) + '" aria-expanded="' + w.more.expanded + '">' + esc(w.more.text) + "</button>" : "") + "</section>";
  }
  function waitingHTML(v) {
    const open = {};
    (v.g.milestones || []).forEach((m) => { open[m.milestone] = !!m.open; });
    const w = tpPure.waitingGroups(v.plan.waiting, v.epics, v.plan.ready, open);
    const blocked = v.plan.figures.blocked;
    if (!blocked) return none(t("wait.none"));
    const deferred = blocked - v.plan.waiting.length;
    const byMs = {};
    w.closed.forEach((id) => { const m = (v.epics[id] || {}).milestone; byMs[m] = (byMs[m] || 0) + 1; });
    const parts = [t("wait.partOpen", { n: w.open })];
    if (w.closed.length) parts.push(t("wait.partClosed", { n: w.closed.length }));
    if (deferred) parts.push(t("wait.partDeferred", { n: deferred }));
    const order = [].concat(...((v.g.graph && v.g.graph.milestones) || []));
    const crit = (v.g.critical_path && v.g.critical_path.by_count) || [];
    return '<p class="wsum"><b class="num">' + esc(t("wait.blocked", { n: blocked })) + "</b>: " + esc(parts.join("; ")) + ".</p>" +
      tpPure.waitingSections(w.groups, v.epics, order, crit).map(waitSectionHTML).join("") +
      (w.closed.length ? '<div class="wgroup wclosed"><div class="wh"><span>' + esc(t("wait.closedRow", { n: w.closed.length })) +
        '</span></div><div class="wids muted">' + esc(Object.keys(byMs).map((m) => m + " " + t.num(byMs[m])).join(", ")) + "</div></div>" : "");
  }
  // A section's header folds it and its button shows all of its groups,
  // each section on its own.
  $("waitcard").addEventListener("click", (ev) => {
    const b = ev.target.closest("[data-wall], [data-wsec]");
    if (!b) return;
    const key = focusKey(b);
    waitView = tpPure.flipWait(waitView, b.dataset.wall !== undefined ? "all" : "folded", b.dataset.wall !== undefined ? b.dataset.wall : b.dataset.wsec);
    render();
    refocus(key);
  });

  // nowList is a now list's rows: the first NOW_SHOWN, then the rest behind
  // a "Show all N" disclosure kept open across redraws (dfolds), or the
  // empty text. Operator decisions are not folded: each row is a decision
  // to act on, and their owner headings would split a count.
  const NOW_SHOWN = 5;
  function nowList(key, rows, empty) {
    if (!rows.length) return none(empty);
    const [shown, rest] = tpPure.foldAt(rows, NOW_SHOWN);
    return shown.join("") + (rest.length ? '<details class="dmore nmore" data-dfold="' + key + '"' + (dfolds.has(key) ? " open" : "") + "><summary>" +
      esc(t("list.showAll", { n: rows.length })) + "</summary>" + rest.join("") + "</details>" : "");
  }
  // The now lists (§4): what can start, what waits on the operator, what
  // waits on other work, and what the most work waits on.
  panel(["summary", "epic-export"], () => {
    const v = planView();
    $("now").hidden = !v;
    $("waitcard").hidden = !v;
    if (!v) return;
    $("now-ready").innerHTML = nowList("now-ready", v.plan.ready.map((id) => row(id, titleOf(v, id), dependents(v, id), "", true)), t("list.noReady"));
    $("now-operator").innerHTML = operatorRows(v).join("") || none(t("list.noOperator"));
    // Both open by default; a decision waiting keeps Operator decisions open
    // as an alarm, as a held epic does More figures.
    const queue = v.plan.figures.operator_queue + escalationRows().length;
    setFold("ready", { dflt: true, sum: t("fold.ready", { n: v.plan.ready.length }) });
    setFold("operator", { dflt: true, alarm: queue > 0, sum: t("fold.decisions", { n: queue }) });
    $("now-waiting").innerHTML = waitingHTML(v);
    setFold("waiting", { dflt: false, sum: t("wait.blocked", { n: v.plan.figures.blocked }) });
    $("now-most").innerHTML = nowList("now-most", v.plan.most_waited_on.slice(0, 10).map((id) => row(id, titleOf(v, id), dependents(v, id), "", true)), t("list.noMost"));
  });

  INFO.slices = tk("info.slices");

  // sliceTitle names a slice for reading: a set by its name, or as unnamed,
  // and its size; any other slice in words (tpPure.sliceLabel).
  function sliceTitle(s) {
    const k = s.key;
    if (!k || k.kind !== "epics") return tpPure.sliceLabel(s, t);
    return (k.name ? t("slice.set", { name: k.name }) : t("slice.unnamed")) + ", " + t("count.epics", { n: (k.ids || []).length });
  }

  // roundText says the round against the cap and the grants spent.
  function roundText(s) {
    const parts = [t("slice.round", { n: s.round })];
    if (s.max_rounds !== null && s.max_rounds !== undefined) parts.push(t("slice.cap", { n: s.max_rounds }));
    return parts.join(", ") + (s.grants_spent ? " + " + t("slice.grants", { n: s.grants_spent }) : "");
  }

  // LOOP_LABEL words a loop's state as tp export and tp epic export serve it.
  const LOOP_LABEL = { none: tk("loop.state.none"), open: tk("loop.state.open"), stale: tk("loop.state.stale"), cap_reached: tk("loop.state.cap_reached"),
    in_flight: tk("loop.state.in_flight"), done: tk("loop.state.done"), complete: tk("loop.state.complete") };

  // curve draws each recorded round's finding count, so a converging slice
  // reads as a falling line.
  function curve(rounds) {
    if (!rounds || !rounds.length) return "";
    const top = Math.max(1, ...rounds.map((r) => r.total));
    const step = rounds.length > 1 ? 88 / (rounds.length - 1) : 0;
    const pts = rounds.map((r, i) => [4 + i * step, 21 - (r.total / top) * 18]);
    const label = rounds.map((r) => t("slice.roundCount", { round: r.round, n: r.total })).join(", ");
    return '<svg class="curve" viewBox="0 0 96 24" role="img" aria-label="' + esc(t("slices.curveAria", { rounds: label })) + '"><title>' + esc(label) + "</title>" +
      (pts.length > 1 ? '<polyline points="' + pts.map((p) => p.join(",")).join(" ") + '"/>' : "") +
      pts.map((p) => '<circle cx="' + p[0] + '" cy="' + p[1] + '" r="2"/>').join("") + "</svg>";
  }

  // Plan review (§5): one row per slice. It follows the KPI strip while no
  // epic has a bound spec, a planning-stage project's work (§3), and closes
  // the tab in §4's order once one does.
  panel(["epic-export", "summary"], () => {
    const g = data("epic-export");
    const sum = data("summary");
    const box = $("plan-review");
    box.hidden = !state.graph || !g;
    if (box.hidden) return;
    const bound = (g.epics || []).some((e) => e.files && e.files.length);
    if (bound) $("view-epics").appendChild(box);
    else $("kpis").after(box);
    const slices = g.slices || [];
    // A planning-stage project's work, so open; folded once an epic is bound.
    setFold("slices", { dflt: !bound, alarm: !!hist.dir, sum: slices.length ? t("fold.slices", { n: slices.length }) : t("fold.noSlices") });
    if (!slices.length) {
      $("slices").innerHTML = '<p class="empty">' + t.html("slices.none_html") + "</p>";
      return;
    }
    const col = { slice: t("slices.col.slice"), round: t("slices.col.round"), state: t("slices.col.state"), open: t("slices.col.open"), curve: t("slices.col.curve") };
    $("slices").innerHTML = '<table class="loops"><thead><tr><th>' + esc(col.slice) + "</th><th>" + esc(col.round) + "</th><th>" + esc(col.state) + "</th><th>" + esc(col.open) + "</th><th>" + esc(col.curve) + "</th></tr></thead><tbody>" +
      slices.map((s) => {
        const stale = s.state === "stale" && s.stale_units && s.stale_units.length ? ' title="' + esc(t("slices.staleTitle", { round: s.round, units: s.stale_units.join(", ") })) + '"' : "";
        const open = Object.keys(s.open_by_role || {}).sort().map((r) => esc(r) + " " + esc(t.num(s.open_by_role[r]))).join(", ") || esc(t("slices.noOpen"));
        const on = s.dir === hist.dir;
        return '<tr class="' + (on ? "on" : "") + '"><td class="k"><button type="button" class="slink" data-slice="' + esc(s.dir) + '" aria-pressed="' + on +
          '" title="' + esc(t("slices.showHistory")) + '">' + esc(sliceTitle(s)) + "</button>" +
          (s.key && s.key.kind === "epics" ? '<small class="scmd">' + esc((s.key.ids || []).join(", ")) + "</small>" : "") + '</td><td data-l="' + esc(col.round) + '">' + esc(roundText(s)) + '</td><td data-l="' + esc(col.state) + '"><span class="st" data-s="' + esc(s.state) + '"' + stale + ">" +
          esc(word(LOOP_LABEL, s.state)) + '</span></td><td class="n" data-l="' + esc(col.open) + '">' + open + '</td><td data-l="' + esc(col.curve) + '">' + curve(sum ? sum.rounds[s.dir] : null) + "</td></tr>";
      }).join("") + "</tbody></table>";
  });

  // ---------- a slice's graph history (§11) ----------
  // One slice at a time, from tp epic review <slice> --history: its rounds in
  // order with their findings by role and what changed since the round
  // before, then what changed since its last round. Two chosen rounds are
  // fetched with from and to, their difference drawn beside the earlier
  // round's findings. Fetched when the slice is shown and again on every push.
  const hist = { dir: null, pair: null, data: null, pairData: null, error: null, seq: 0, seen: null };
  INFO.history = tk("info.history");

  const selectedSlice = () => (((data("epic-export") || {}).slices) || []).find((s) => s.dir === hist.dir) || null;
  const csvField = (id) => (/[",\s]/.test(id) ? '"' + id.replace(/"/g, '""') + '"' : id);

  // sliceQuery names the slice as /api/history takes it, or null for a slice
  // whose key tp does not know yet.
  function sliceQuery(s) {
    const k = s && s.key;
    if (!k) return null;
    const p = new URLSearchParams();
    if (k.kind === "epics") {
      p.set("epics", (k.ids || []).map(csvField).join(","));
      if (k.name) p.set("name", k.name);
    } else {
      p.set(k.kind, k.value);
    }
    return p;
  }

  async function getHistory(p) {
    try {
      const res = await fetch("/api/history?" + p.toString(), { cache: "no-store" });
      return await res.json();
    } catch (err) {
      return { error: t("err.fetch", { what: t("src.sliceHistory"), message: err.message }), hint: t("err.stillRunning") };
    }
  }

  // shownPair is the two rounds compared: the chosen ones, else the last two.
  function shownPair() {
    const n = hist.data && hist.data.rounds ? hist.data.rounds.length : 0;
    if (hist.pair && hist.pair[1] <= n) return hist.pair;
    return n >= 2 ? [n - 1, n] : null;
  }

  async function fetchHistory() {
    const s = selectedSlice();
    const q = sliceQuery(s);
    const seq = ++hist.seq;
    if (!q) {
      Object.assign(hist, { data: null, pairData: null, error: s ? { error: t("hist.noKey"), hint: t("hist.noKeyHint") } : null });
      drawHistory();
      return;
    }
    const full = await getHistory(q);
    if (seq !== hist.seq) return;
    if (isError(full)) {
      hist.error = full;
      drawHistory();
      return;
    }
    Object.assign(hist, { data: full, error: null });
    const pair = shownPair();
    let pairData = null;
    if (pair) {
      const pq = new URLSearchParams(q);
      pq.set("from", pair[0]);
      pq.set("to", pair[1]);
      pairData = await getHistory(pq);
      if (seq !== hist.seq) return;
    }
    hist.pairData = pairData;
    drawHistory();
  }

  // diffParts says what a difference holds, one phrase per kind of change.
  function diffParts(d) {
    if (!d) return [];
    const parts = [];
    const n = (list, key) => { if (list && list.length) parts.push(t(key, { n: list.length })); };
    n(d.units_added, tk("diff.unitsAdded"));
    n(d.units_removed, tk("diff.unitsRemoved"));
    n(d.edges_added, tk("diff.edgesAdded"));
    n(d.edges_removed, tk("diff.edgesRemoved"));
    n(d.whys_changed, tk("diff.whysChanged"));
    n(d.fields_changed, tk("diff.fieldsChanged"));
    if (d.hashes_only) n(d.units_changed, tk("diff.unitsChanged"));
    return parts;
  }
  const diffLine = (d) => (d ? diffParts(d).join(", ") || t("diff.none") : t("diff.first"));

  function findingsLine(byRole) {
    const roles = Object.keys(byRole || {}).sort();
    return roles.length ? roles.map((r) => esc(r) + " " + esc(t.num(byRole[r].length))).join(", ") : '<span class="muted">' + esc(t("hist.clean")) + "</span>";
  }

  // diffDetail draws every change of a difference: units, edges, whys with
  // both texts, and fields with both values.
  function diffDetail(d) {
    if (!d) return none(t("diff.noDifference"));
    const out = [];
    const code = (s) => "<code>" + esc(s) + "</code>";
    const list = (title, items) => { if (items.length) out.push('<div class="dpart"><h4>' + esc(title) + "</h4>" + items.join("") + "</div>"); };
    const units = (xs) => (xs || []).map((u) => '<div class="dl">' + code(u) + "</div>");
    list(t("diff.head.unitsAdded"), units(d.units_added));
    list(t("diff.head.unitsRemoved"), units(d.units_removed));
    list(t("diff.head.edgesAdded"), (d.edges_added || []).map((e) => '<div class="dl ins">' + code(e.unit) + " → " + code(e.to) + (e.why ? '<span class="dwhy">' + esc(e.why) + "</span>" : "") + "</div>"));
    list(t("diff.head.edgesRemoved"), (d.edges_removed || []).map((e) => '<div class="dl del">' + code(e.unit) + " → " + code(e.to) + (e.why ? '<span class="dwhy">' + esc(e.why) + "</span>" : "") + "</div>"));
    list(t("diff.head.whysChanged"), (d.whys_changed || []).map((w) => '<div class="dl">' + code(w.unit) + " → " + code(w.to) +
      '<div class="was">' + esc(w.before) + '</div><div class="now">' + esc(w.after) + "</div></div>"));
    list(t("diff.head.fieldsChanged"), (d.fields_changed || []).map((f) => '<div class="dl">' + code(f.unit) + " " + esc(f.field) +
      (f.before ? '<div class="was">' + esc(f.before) + "</div>" : "") + (f.after ? '<div class="now">' + esc(f.after) + "</div>" : "") + "</div>"));
    if (d.hashes_only) list(t("diff.head.unitsChanged"), units(d.units_changed));
    return out.join("") || none(t("diff.nothing"));
  }

  // SEVERITY and DISPOSITION word a finding's severity and its resolution's
  // status, as the round files record them.
  const SEVERITY = { critical: tk("sev.critical"), high: tk("sev.high"), medium: tk("sev.medium"), low: tk("sev.low") };
  const DISPOSITION = { fixed: tk("disp.fixed"), wontfix: tk("disp.wontfix"), duplicate: tk("disp.duplicate") };

  // findingsList draws a round's findings under their role, each with its
  // severity, place and disposition.
  function findingsList(byRole) {
    const roles = Object.keys(byRole || {}).sort();
    if (!roles.length) return none(t("hist.nothingFound"));
    return roles.map((r) => '<div class="dpart"><h4>' + esc(r) + ' <span class="muted num">' + esc(t.num(byRole[r].length)) + "</span></h4>" +
      byRole[r].map((f) => {
        const res = f.resolved && f.resolved.status ? '<span class="sm muted">' + esc(word(DISPOSITION, f.resolved.status)) + "</span>" : "";
        return '<div class="fnd"><span class="sev" data-sev="' + esc(f.severity || "") + '">' + esc(word(SEVERITY, f.severity || "")) + "</span><code>" + esc(f.location || "") + "</code>" + res +
          "<p>" + esc(f.finding || "") + "</p></div>";
      }).join("") + "</div>").join("");
  }

  function drawHistory() {
    const box = $("slice-history");
    const s = selectedSlice();
    box.hidden = !s;
    if (!s) return;
    const head = '<div class="hhead"><h3>' + esc(t("hist.title")) + " " + esc(sliceTitle(s)) + "</h3>" + info("history", t("hist.about")) +
      '<span class="spacer"></span><button type="button" class="chip" data-hclose>' + esc(t("hist.close")) + "</button></div>";
    if (hist.error) {
      box.innerHTML = head + '<div class="banner"><b>' + esc(t("hist.failed")) + "</b><span>" + esc(hist.error.error) + "</span>" +
        (hist.error.hint ? '<span class="hint">' + esc(hist.error.hint) + "</span>" : "") + "</div>";
      return;
    }
    const h = hist.data;
    if (!h) {
      box.innerHTML = head + none(t("hist.reading"));
      return;
    }
    const rounds = h.rounds || [];
    if (!rounds.length) {
      box.innerHTML = head + none(t("hist.noRound"));
      return;
    }
    const pair = shownPair();
    const since = (from, d) => t("hist.since", { round: from, change: diffLine(d) });
    const rows = rounds.map((r) => '<tr class="' + (pair && pair.includes(r.round) ? "on" : "") + '"><td>' + esc(t("hist.round", { n: r.round })) + "</td><td>" + findingsLine(r.findings_by_role) +
      "</td><td>" + esc(r.diff_from ? since(r.diff_from, r.diff) : diffLine(null)) + "</td></tr>").join("") +
      (h.current ? "<tr><td>" + esc(t("hist.now")) + '</td><td class="muted">' + esc(t("hist.notReviewed")) + "</td><td>" + esc(since(h.current.from_round, h.current.diff)) + "</td></tr>" : "");
    const opts = (sel) => rounds.map((r) => '<option value="' + r.round + '"' + (r.round === sel ? " selected" : "") + ">" + esc(t("slice.round", { n: r.round })) + "</option>").join("");
    let compare = none(t("hist.needTwo"));
    if (pair) {
      const pd = hist.pairData;
      const pick = '<div class="hpick"><label>' + esc(t("hist.compare")) + ' <select data-hr="0" aria-label="' + esc(t("hist.earlier")) + '">' + opts(pair[0]) + "</select></label>" +
        "<label>" + esc(t("hist.with")) + ' <select data-hr="1" aria-label="' + esc(t("hist.later")) + '">' + opts(pair[1]) + "</select></label></div>";
      let body = none(t("hist.readingTwo"));
      if (isError(pd)) body = '<div class="banner"><b>' + esc(t("hist.compareFailed")) + "</b><span>" + esc(pd.error) + "</span></div>";
      else if (pd && pd.rounds && pd.rounds.length === 2) {
        const [a, b] = pd.rounds;
        body = '<div class="hcmp"><div><h4 class="hsub">' + esc(t("hist.roundFindings", { n: a.round })) + "</h4>" + findingsList(a.findings_by_role) + "</div>" +
          '<div><h4 class="hsub">' + esc(t("hist.fromTo", { from: a.round, to: b.round })) + '<span class="muted sm"> ' + esc(diffLine(b.diff)) + "</span></h4>" + diffDetail(b.diff) + "</div></div>";
      }
      compare = pick + body;
    }
    box.innerHTML = head + '<div class="scroll"><table class="loops hrounds"><thead><tr><th>' + esc(t("hist.col.round")) + "</th><th>" + esc(t("hist.col.findings")) + "</th><th>" + esc(t("hist.col.changed")) + "</th></tr></thead><tbody>" +
      rows + "</tbody></table></div>" + compare;
  }

  // The history follows tp: a picked slice is fetched, and fetched again on
  // every push while it is shown.
  panel(["epic-export", "summary"], () => {
    const pushed = [data("epic-export"), data("summary")];
    if (!hist.dir || state.tab === null) {
      drawHistory();
      return;
    }
    const seen = hist.seen;
    if (!seen || seen.dir !== hist.dir || seen.p[0] !== pushed[0] || seen.p[1] !== pushed[1]) {
      hist.seen = { dir: hist.dir, p: pushed };
      fetchHistory();
    }
    drawHistory();
  });

  function showSlice(dir) {
    hist.dir = hist.dir === dir ? null : dir;
    Object.assign(hist, { pair: null, data: null, pairData: null, error: null, seen: null });
    render();
    syncURL();
    if (hist.dir) $("slice-history").scrollIntoView({ block: "nearest" });
  }
  $("plan-review").addEventListener("click", (ev) => {
    const b = ev.target.closest("[data-slice]");
    if (b) showSlice(b.dataset.slice);
    else if (ev.target.closest("[data-hclose]")) showSlice(hist.dir);
  });
  $("plan-review").addEventListener("change", (ev) => {
    const sel = ev.target.closest("[data-hr]");
    if (!sel) return;
    const pair = (shownPair() || [1, 2]).slice();
    pair[Number(sel.dataset.hr)] = Number(sel.value);
    if (pair[0] === pair[1]) return drawHistory();
    hist.pair = pair.sort((x, y) => x - y);
    hist.pairData = null;
    syncURL();
    fetchHistory();
  });

  // ---------- the plan's epics: marks, search, edges ----------
  // The graph card (graph.js) draws the plan; the page keeps what the
  // drawer, the lists and the text chain read: each mark's words, the
  // selection, the lifecycle's stage filter, and the graph's edges both ways.
  const MARK_LABEL = { done: tk("mark.done"), ready: tk("mark.ready"), claimed: tk("mark.claimed"), specced: tk("mark.specced"), in_progress: tk("mark.in_progress"),
    blocked: tk("mark.blocked"), held: tk("mark.held"), waiting: tk("mark.waiting"), moot: tk("mark.moot") };
  const mapView = { selected: null, deps: {}, dependents: {}, stage: null };
  // The graph card's help ends with graph.js's note, a gate closure's
  // described count, as one more bullet.
  INFO.graph = () => t.list(tk("info.graph")).concat([window.tpApp && window.tpApp.graphNote ? esc(window.tpApp.graphNote()) : ""].filter(Boolean));

  // FOLD maps the letters the epic search folds before Unicode decomposition:
  // the Turkish dotless and dotted i, which decomposition and lower-casing do
  // not bring to a plain i, and the Turkish letters with a cedilla, breve or
  // diaeresis, spelled out so a test can read them.
  const FOLD = {"ı": "i", "İ": "i", "ş": "s", "Ş": "s", "ğ": "g", "Ğ": "g", "ç": "c", "Ç": "c", "ö": "o", "Ö": "o", "ü": "u", "Ü": "u"};
  const FOLD_RE = new RegExp("[" + Object.keys(FOLD).join("") + "]", "g");
  // fold reduces s to what the epic search compares: case and diacritics
  // gone, so isik matches IŞIK and ışık alike.
  const fold = (s) => String(s).replace(FOLD_RE, (c) => FOLD[c]).normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
  // markOf reads an epic's mark (tpPure.markState) given its milestone's
  // report from the export.
  const markOf = (e, report) => tpPure.markState(e, !!report && !report.open);

  // The graph's edges, both ways, as stored: an any-of group names each member.
  function mapEdges(g) {
    const deps = {};
    const dependents = {};
    ((g.graph && g.graph.epics) || []).forEach((e) => {
      deps[e.id] = [];
      (e.depends_on || []).forEach((d) => {
        (d.any_of || [d.id]).forEach((x) => {
          deps[e.id].push({ id: x, why: d.why, group: d.any_of || null });
          (dependents[x] = dependents[x] || []).push(e.id);
        });
      });
    });
    mapView.deps = deps;
    mapView.dependents = dependents;
  }

  // Full screen (dashboard-ux.md §2): a card's button asks the Fullscreen
  // API for the page and marks the card to fill it, so the drawer still opens
  // beside it; Esc, which the browser handles, leaves it. Where the API is
  // missing the card fills the window alone and Esc unmarks it. While a card
  // fills the screen the plain wheel pans it.
  function setFullScreen(card) {
    document.querySelectorAll(".card.fs").forEach((c) => { if (c !== card) c.classList.remove("fs"); });
    if (card) card.classList.add("fs");
    document.body.classList.toggle("mapfs", !!card);
    document.querySelectorAll("[data-fs]").forEach((b) => b.setAttribute("aria-pressed", String(!!card && b.dataset.fs === card.id)));
    fullScreenLabels();
    document.dispatchEvent(new Event("tp-fs"));
  }
  // fullScreenLabels words each full-screen button by its pressed state.
  function fullScreenLabels() {
    document.querySelectorAll("[data-fs]").forEach((b) => {
      b.textContent = b.getAttribute("aria-pressed") === "true" ? t("graph.exitFullScreen") : t("graph.fullScreen");
    });
  }
  document.addEventListener("click", (ev) => {
    const b = ev.target.closest && ev.target.closest("[data-fs]");
    if (!b) return;
    const card = $(b.dataset.fs);
    if (card.classList.contains("fs")) {
      if (document.fullscreenElement) document.exitFullscreen();
      setFullScreen(null);
      return;
    }
    setFullScreen(card);
    const root = document.documentElement;
    if (root.requestFullscreen && !document.fullscreenElement) root.requestFullscreen().catch(() => { /* the card fills the window alone */ });
  });
  // The browser takes Esc in full screen, so a change of full screen closes
  // an open note, which would sit where the old layout put it.
  document.addEventListener("fullscreenchange", () => { closeInfo(); if (!document.fullscreenElement) setFullScreen(null); });
  // viewMenuOpen says whether the graph's View menu is open: document
  // keydown handlers run before the browser closes it on Esc, so each Esc
  // handler leaves that press to the menu.
  function viewMenuOpen() {
    const p = $("gc-viewpop");
    return !!p && p.matches(":popover-open");
  }
  document.addEventListener("keydown", (ev) => { if (ev.key === "Escape" && !viewMenuOpen() && !document.fullscreenElement && document.body.classList.contains("mapfs") && $("drawer").hidden) setFullScreen(null); });

  // ---------- the selected epic: its chain, its drawer (§4, §11) ----------
  // Selecting an epic on the graph, in a now list or in the drawer draws its
  // chain with every edge's why and opens its drawer: its fields, what it
  // depends on and what depends on it with the whys, downstream, its bound
  // specs, its own stepper and its graph history, fetched from
  // /api/epic-history when it opens and again on every push.
  const epicHist = { id: null, data: null, error: null, seq: 0 };
  INFO.matrix = tk("info.matrix");
  INFO.drawer = tk("info.drawer");
  const ESTEPS = [["claimed", tk("estep.claimed")], ["bound", tk("estep.bound")], ["done", tk("estep.done")]];
  const PHASE_NAME = Object.fromEntries(PHASES);

  // selectEpic selects id, or clears the selection when id is the selected
  // epic or null; centre asks the graph card to take its view to it, as a
  // selection made outside the card does.
  // opener is what held focus when a selection opens the drawer, read before
  // the redraws below replace it; drawDrawer takes it. keepFocus, set by the
  // graph's search, leaves focus where it is when the drawer opens, so the
  // next Enter there steps to the next match.
  let opener = null;
  let keepFocusOnce = false;
  // noteOpener records what held focus for a selection made outside the
  // drawer, whether the drawer is closed or already open, so Esc gives
  // focus back to where the last selection came from (1.17.1).
  function noteOpener() {
    const el = document.activeElement;
    if ($("drawer").contains(el)) return;
    const from = { el, key: focusKey(el) };
    if ($("drawer").hidden) opener = from;
    else drawerReturn = { el: from.el, keys: [from.key].filter(Boolean) };
  }
  function selectEpic(id, centre, keepFocus) {
    noteOpener();
    // An epic takes the drawer over from a milestone shown in it.
    moveDrawer({ type: "epic", id });
    keepFocusOnce = !!keepFocus;
    drawSelected();
    keepFocusOnce = false;
    syncURL();
    if (window.tpApp && window.tpApp.onSelect) window.tpApp.onSelect(mapView.selected, !!centre);
  }

  // openMilestone shows milestone id in the drawer, or closes the drawer
  // when id is the milestone it shows; a selected epic gives way to it.
  function openMilestone(id) {
    noteOpener();
    const had = mapView.selected;
    moveDrawer({ type: "milestone", id });
    drawSelected();
    syncURL();
    if (had && window.tpApp && window.tpApp.onSelect) window.tpApp.onSelect(mapView.selected, false);
  }

  // The drawer's state is the milestone shown and the epic selected; it
  // moves only by tpPure.drawerNext.
  function drawerState() {
    return { detail: msView.detail, selected: mapView.selected };
  }
  function moveDrawer(act) {
    const next = tpPure.drawerNext(drawerState(), act);
    msView.detail = next.detail;
    mapView.selected = next.selected;
  }

  const graphEpic = (g, id) => ((g.graph && g.graph.epics) || []).find((e) => e.id === id) || null;
  const epicLink = (id) => '<button type="button" class="link" data-epic="' + esc(id) + '">' + esc(id) + "</button>";
  const stamp = (iso) => (iso ? String(iso).replace("T", " ").replace(/\..*$|Z$/, "").slice(0, 16) + " UTC" : "");

  // chainEdges walks the selected epic's edges one way, breadth first: up,
  // to what it depends on, or down, to what depends on it, each edge with
  // its level, 1 for the epic's own.
  function chainEdges(id, up) {
    const seen = new Set([id]);
    const out = [];
    let front = [id];
    for (let level = 1; front.length; level++) {
      const next = [];
      front.forEach((x) => {
        const edges = up ? (mapView.deps[x] || []).map((d) => ({ from: x, to: d.id, why: d.why, group: d.group }))
          : [...new Set(mapView.dependents[x] || [])].flatMap((y) => (mapView.deps[y] || []).filter((d) => d.id === x).map((d) => ({ from: y, to: x, why: d.why, group: d.group })));
        edges.forEach((e) => {
          out.push({ ...e, level });
          const n = up ? e.to : e.from;
          if (!seen.has(n)) { seen.add(n); next.push(n); }
        });
      });
      front = next;
    }
    return out;
  }

  // whyHTML is an edge's why, or that none was recorded.
  const whyHTML = (why) => '<span class="dwhy">' + esc(why || t("chain.noWhy")) + "</span>";
  // groupHTML names the any-of group an edge belongs to.
  const groupHTML = (group) => (group ? ' <span class="esub">' + esc(t("chain.group", { ids: group.join(", ") })) + "</span>" : "");

  function edgeList(edges, empty) {
    if (!edges.length) return none(empty);
    return '<ul class="elist">' + edges.map((e) => "<li>" + epicLink(e.from) + ' <span class="muted">' + esc(t("chain.dependsOn")) + "</span> " + epicLink(e.to) +
      groupHTML(e.group) + whyHTML(e.why) + "</li>").join("") + "</ul>";
  }

  // chainHTML lists one side of a chain: the epic's own edges, then the
  // deeper ones folded into a details element, so a chain of thousands is
  // a handful of tab stops until it is opened.
  function chainHTML(edges, empty) {
    const direct = edges.filter((e) => e.level === 1);
    const deeper = edges.filter((e) => e.level > 1);
    return edgeList(direct, empty) + (deeper.length ? '<details class="deeper"><summary>' + esc(t("chain.deeper", { n: deeper.length })) + "</summary>" + edgeList(deeper, "") + "</details>" : "");
  }

  // drawChain draws the selected epic's chain as text, the collapsible view
  // under the graph card: every edge it waits on and every edge waiting on
  // it, transitively, each with its why, so a keyboard user has the
  // dependency picture the canvas cannot give them.
  function drawChain(g) {
    $("chaintext").hidden = !g;
    if (!g) return;
    const id = mapView.selected;
    $("chain").innerHTML = id && mapView.deps ? '<p class="note">' + esc(id) + ": " + esc((graphEpic(g, id) || {}).title || "") + "</p>" +
      '<div class="two-col"><div><h3 class="hsub">' + esc(t("chain.waitsOn")) + "</h3>" + chainHTML(chainEdges(id, true), t("chain.noDeps")) + "</div>" +
      '<div><h3 class="hsub">' + esc(t("chain.waitedOn")) + "</h3>" + chainHTML(chainEdges(id, false), t("chain.noDependents")) + "</div></div>"
      : none(t("chain.pick"));
  }

  // drawMatrix draws the summary's milestone matrix in track order.
  function drawMatrix(g, sum) {
    const card = $("matrixcard");
    card.hidden = !g || !sum || !sum.matrix;
    if (card.hidden) return;
    const order = [].concat(...((g.graph && g.graph.milestones) || []));
    setFold("matrix", { dflt: false, sum: t("fold.milestones", { n: order.length }) });
    const rep = {};
    (g.milestones || []).forEach((m) => { rep[m.milestone] = m; });
    const cell = {};
    sum.matrix.forEach((c) => { cell[c.from + "\u0000" + c.to] = c; });
    const tint = (v, p) => "background:color-mix(in srgb, var(--" + v + ") " + p + "%, var(--surface))";
    const mst = (m) => { const r = rep[m] || {}; return r.share_done === 1 ? "done" : r.open ? "active" : "waiting"; };
    const share = (m) => (rep[m] || {}).share_done || 0;
    const head = (m) => ' style="' + tint(mst(m), 24) + '" title="' + esc(t("matrix.head", { ms: m, state: (rep[m] || {}).open === false ? t("ms.closed") : t("ms.open"), share: t.pct(share(m)) })) + '"';
    if (!order.length) {
      $("matrix").innerHTML = none(t("matrix.none"));
      return;
    }
    $("matrix").innerHTML = '<table class="matrix"><tr><th></th>' + order.map((m) => "<th" + head(m) + ">" + esc(m) + "</th>").join("") + "</tr>" +
      order.map((m) => '<tr><th class="r"' + head(m) + ">" + esc(m) + "</th>" + order.map((o) => {
        if (m === o) return '<td class="diag" style="' + tint(mst(m), 40) + '" title="' + esc(t("matrix.diag", { ms: m, share: t.pct(share(m)) })) + '">' + esc(t.num(Math.round(share(m) * 100))) + "</td>";
        const c = cell[m + "\u0000" + o];
        if (!c) return "<td></td>";
        const v = c.done === c.edges ? "done" : c.done ? "active" : (rep[m] || {}).open ? "blocked" : "waiting";
        return '<td style="' + tint(v, Math.min(58, 26 + c.edges * 3)) + '" title="' + esc(t("matrix.cell", { from: m, to: o, n: c.edges, done: c.done })) + '">' + esc(t.num(c.edges)) + "</td>";
      }).join("") + "</tr>").join("") + "</table>" +
      '<div class="mkey">' + [["done", tk("matrix.key.done")], ["active", tk("matrix.key.some")], ["blocked", tk("matrix.key.open")], ["waiting", tk("matrix.key.closed")]]
        .map(([v, key]) => '<span><i style="' + tint(v, 50) + '"></i>' + esc(t(key)) + "</span>").join("") + "<span>" + esc(t("matrix.key.diag")) + "</span></div>";
  }

  // epicStepper is the epic's own stepper: claimed (who claimed it, or
  // skipped when it was bound or done unclaimed), bound, done.
  function epicStepper(e, ge) {
    const claim = ge && ge.claimed;
    const bound = (e.files || []).filter((f) => f.bound_at).map((f) => f.bound_at).sort()[0] || null;
    const reached = { claimed: !!claim || ["specced", "in_progress", "done"].includes(e.status), bound: (e.files || []).length > 0, done: e.status === "done" };
    const at = (iso) => (iso ? ", " + stamp(iso) : "");
    const sub = {
      claimed: claim ? t("estep.by", { who: claim.by }) + at(claim.at) : reached.claimed ? t("estep.skipped") : t("estep.notClaimed"),
      bound: reached.bound ? t("count.specs", { n: e.files.length }) + at(bound) : t("estep.noSpec"),
      done: reached.done ? (e.done_at ? stamp(e.done_at) : t("mark.done")) : reached.bound ? t("estep.whenReleased") : t("estep.notYet"),
    };
    // A done epic has no current step: a step it never reached was skipped.
    const cur = reached.done ? -1 : ESTEPS.findIndex(([k]) => !reached[k]);
    return '<ol class="stepper e3" aria-label="' + esc(t("estep.label")) + '">' + ESTEPS.map(([k, label], i) => {
      let st = reached[k] ? "done" : i === cur ? "cur" : "todo";
      if (k === "claimed" && st === "done" && !claim) st = "skip";
      if (st === "todo" && reached.done) st = "skip";
      const mk = st === "done" ? CHECK : st === "skip" ? "–" : String(i + 1);
      return '<li class="' + st + '" title="' + esc(sub[k]) + '"' + (st === "cur" ? ' aria-current="step"' : "") + '><span class="sn">' + mk + '</span><span class="sl">' + esc(t(label)) + '</span><span class="sd">' + esc(sub[k]) + "</span></li>";
    }).join("") + "</ol>";
  }

  // epicHistoryHTML draws the --of-epic payload: per slice, each recorded
  // round's edges of the epic with their whys, as that round's snapshot kept
  // them.
  function epicHistoryHTML(id) {
    if (epicHist.id !== id || (!epicHist.data && !epicHist.error)) return none(t("ehist.reading"));
    if (epicHist.error) return '<div class="banner"><b>' + esc(t("ehist.failed")) + "</b><span>" + esc(epicHist.error.error) + "</span>" + (epicHist.error.hint ? '<span class="hint">' + esc(epicHist.error.hint) + "</span>" : "") + "</div>";
    const h = epicHist.data;
    const known = (x) => (((data("epic-export") || {}).epics) || []).some((e) => e.id === x);
    if (!(h.slices || []).length) return none(h.message || t("ehist.none"));
    return h.slices.map((s) => '<div class="ehs"><h5>' + esc(sliceTitle({ key: s.key, dir: s.state_dir })) + "</h5><ol class=\"ehr\">" + (s.rounds || []).map((r) => "<li><b>" + esc(t("hist.round", { n: r.round })) + "</b>" +
      (r.hashes_only ? '<span class="muted sm">' + esc(t("ehist.hashesOnly")) + "</span>"
        : (r.edges || []).length ? '<ul class="elist">' + r.edges.map((x) => "<li>" + esc(t("chain.dependsOn")) + " " + (known(x.to) ? epicLink(x.to) : esc(x.to)) + whyHTML(x.why) + "</li>").join("") + "</ul>"
          : '<span class="muted sm">' + esc(t("ehist.noDependency")) + "</span>") + "</li>").join("") + "</ol></div>").join("");
  }

  async function fetchEpicHistory(id) {
    const seq = ++epicHist.seq;
    let body;
    try {
      const res = await fetch("/api/epic-history?epic=" + encodeURIComponent(id), { cache: "no-store" });
      body = await res.json();
    } catch (err) {
      body = { error: t("err.fetch", { what: t("src.epicHistory"), message: err.message }), hint: t("err.stillRunning") };
    }
    if (seq !== epicHist.seq) return;
    Object.assign(epicHist, isError(body) ? { id, error: body } : { id, data: body, error: null });
    drawDrawer();
  }

  function fileLine(f) {
    const tasks = f.tasks || {};
    const loop = (key, l) => (l && l.round ? t(key, { n: l.round, state: word(LOOP_LABEL, l.state) }) : "");
    return '<li><button type="button" class="link" data-spec="' + esc(f.path) + '">' + esc(f.path) + "</button><small>" + esc([word(PHASE_NAME, f.phase),
      t("file.tasksDone", { done: tasks.done || 0, n: (tasks.open || 0) + (tasks.wip || 0) + (tasks.done || 0) }), loop(tk("file.ground"), f.ground), loop(tk("file.review"), f.review), loop(tk("file.audit"), f.audit)].filter(Boolean).join(", ")) + "</small></li>";
  }

  // focusKey names a focusable element so a redraw's replacement is found
  // again: a toggle by its data key (tpPure.toggleKey), a waiting group's
  // link by its group, or a list link by its box; null for anything else.
  // The graph card draws on a canvas and has no focusable node.
  const FOCUSABLE = "[data-epic], [data-ms], [data-wsec], [data-wall]";
  function focusKey(el) {
    if (!el || !el.closest) return null;
    const toggle = el.dataset ? tpPure.toggleKey(el.dataset) : null;
    if (toggle) return "toggle:" + toggle;
    // A task on the Tasks view, found again after its redraw.
    if (el.dataset && el.dataset.t && el.closest("#sv-tasks")) return "task:" + el.dataset.t;
    if (!el.dataset || !el.dataset.epic) return null;
    const wg = el.closest("[data-wg]");
    if (wg) return "wait:" + wg.dataset.wg + ":" + el.dataset.epic;
    const box = el.closest("[id]");
    return box ? "link:" + box.id + ":" + el.dataset.epic : null;
  }

  // drawerReturn is what held focus when the drawer opened: the element and
  // its key, to find it again when a redraw replaced it. Null while the
  // drawer is closed.
  let drawerReturn = null;
  // dfolds are the drawer's folds left open, by key, so a redraw keeps them
  // open. A details element's toggle does not bubble, so it is caught on the
  // way down.
  const dfolds = new Set();
  document.addEventListener("toggle", (ev) => {
    const d = ev.target;
    if (!d.dataset || !d.dataset.dfold) return;
    if (d.open) dfolds.add(d.dataset.dfold);
    else dfolds.delete(d.dataset.dfold);
  }, true);
  // refocus puts focus on the element focusKey names key, as after a
  // toggle's redraw replaced the button that held it.
  function refocus(key) {
    const el = key && [...document.querySelectorAll(FOCUSABLE)].find((x) => focusKey(x) === key);
    if (el) el.focus({ preventScroll: true });
  }
  function returnFocus() {
    const r = drawerReturn;
    drawerReturn = null;
    const els = [...document.querySelectorAll(FOCUSABLE)];
    const key = tpPure.focusAfterClose({ connected: !!r.el && r.el.isConnected && r.el !== document.body, keys: r.keys }, els.map(focusKey));
    if (key === "same") r.el.focus({ preventScroll: true });
    else if (key) els.find((x) => focusKey(x) === key).focus({ preventScroll: true });
  }

  // DRAWER_WORDS names the drawer for what it shows: its kind, its label,
  // its close button and its info button.
  const DRAWER_WORDS = {
    epic: [tk("drawer.epic"), tk("drawer.epicLabel"), tk("drawer.epicClose"), tk("drawer.epicAbout")],
    milestone: [tk("drawer.milestone"), tk("drawer.msLabel"), tk("drawer.msClose"), tk("drawer.msAbout")],
    task: [tk("drawer.task"), tk("drawer.taskLabel"), tk("drawer.taskClose"), tk("drawer.taskAbout")],
  };
  function drawDrawer() {
    const g = data("epic-export");
    const id = mapView.selected;
    const e = g && id ? (g.epics || []).find((x) => x.id === id) : null;
    // A milestone a push dropped closes for good, so a later push that
    // brings it back does not reopen the drawer and take focus.
    if (g) moveDrawer({ type: "present", milestones: (g.milestones || []).map((m) => m.milestone) });
    const msd = !e && msView.detail && g ? (g.milestones || []).find((m) => m.milestone === msView.detail) : null;
    // The same drawer shows a task of the open spec (tpPure.drawerKind).
    const task = work.data && work.task ? (work.data.tasks || []).find((x) => x.id === work.task) : null;
    const kind = tpPure.drawerKind({ tab: state.tab, view: work.view, task: task && task.id, epic: e && id, milestone: msd && msd.milestone });
    const open = !!kind;
    document.querySelectorAll("#msstate [data-ms]").forEach((b) => b.setAttribute("aria-expanded", String(kind === "milestone" && tpPure.cardExpanded(drawerState(), b.dataset.ms))));
    $("drawer").hidden = !open;
    // The drawer covers the page; its backdrop dims the rest and closes it,
    // unless a graph behind it draws the selection's chain (tpPure.drawerDims).
    $("scrim").hidden = !open || !tpPure.drawerDims(kind, work.tview);
    document.body.classList.toggle("dopen", open);
    // Opening takes focus to the close button, unless the graph's search
    // opened it; closing gives it back.
    const keepFocus = keepFocusOnce;
    if (open && !drawerReturn) {
      const from = opener || { el: document.activeElement, key: focusKey(document.activeElement) };
      drawerReturn = { el: from.el, keys: [from.key].filter(Boolean) };
      opener = null;
      if (!keepFocus) $("dclose").focus({ preventScroll: true });
    }
    if (!open && drawerReturn) returnFocus();
    if (!open) return;
    const labels = DRAWER_WORDS[kind];
    $("dkind").textContent = t(labels[0]);
    $("drawer").setAttribute("aria-label", t(labels[1]));
    $("dclose").setAttribute("aria-label", t(labels[2]));
    $("dinfo").setAttribute("aria-label", t(labels[3]));
    $("dinfo").dataset.info = kind === "task" ? "tasks" : "drawer";
    setWide(wide, false);
    if (kind === "task") {
      const ix = taskIndex(work.data);
      $("dbody").innerHTML = taskDetail(work.data, task, ix);
      return;
    }
    if (msd) {
      const dc = tpPure.describedCounts((g.graph && g.graph.epics) || [])[msd.milestone] || { described: 0, all: 0 };
      // Its epics as links and the way to its gate's closure on the graph.
      const members = (g.epics || []).filter((x) => x.milestone === msd.milestone).map((x) => x.id);
      $("dbody").innerHTML = '<div class="dmain">' + tpPure.milestoneHTML(msd, gateOf(g, msd.milestone), dc, words(THRESHOLD_LABEL), t) +
        '<p><button type="button" class="key" data-closure="' + esc(msd.milestone) + '">' + esc(t("drawer.showClosure")) + "</button></p>" +
        "<div><h4>" + esc(t("drawer.members", { n: members.length })) + '</h4><div class="wids">' + members.map(epicLink).join(" ") + "</div></div></div>";
      return;
    }
    const ge = graphEpic(g, id) || {};
    const owners = (g.graph && g.graph.owners) || [];
    const ms = (g.milestones || []).find((m) => m.milestone === e.milestone) || {};
    const crit = ((g.critical_path && g.critical_path.by_count) || []).includes(id);
    const down = e.downstream;
    // A dependency row is its id and its why on one or two lines, the full
    // why its tooltip. A done dependency is muted and carries a tick named
    // done; an open one carries nothing, so what still blocks reads first.
    const doneMark = CHECK.replace('aria-hidden="true"', 'role="img" aria-label="' + esc(t("mark.done")) + '"');
    const isDone = (x) => ((g.epics || []).find((y) => y.id === x) || {}).status === "done";
    const why = (w) => (w ? '<span class="dwhy" title="' + esc(w) + '">' + esc(w) + "</span>" : "");
    const row = (ids, inner) => "<li" + (ids.every(isDone) ? ' class="dn"' : "") + ">" + inner + "</li>";
    const deps = (ge.depends_on || []).map((d) => row(d.any_of || [d.id], (d.any_of ? '<span class="muted">' + esc(t("wait.oneOf")) + "</span> " : "") +
      (d.any_of || [d.id]).map((x) => epicLink(x) + (isDone(x) ? " " + doneMark : "")).join(", ") + why(d.why)));
    // What must be done before the epic goes live, though not before it is
    // built (spec/backlog/live-after.md): drawn only when the epic has any.
    const live = (ge.live_after || []).map((d) => row([d.id], epicLink(d.id) + (isDone(d.id) ? " " + doneMark : "") + why(d.why)));
    // What a condition still waits on to go live: its own dependencies' and,
    // through live_holds_on, a gate's members' holds (spec/backlog/live-holds-on.md).
    const liveHeld = e.condition ? tpPure.conditionLiveHeld(g.graph || {}, g.epics || [], id) : [];
    const needs = [...new Set(mapView.dependents[id] || [])].map((y) => {
      const d = (mapView.deps[y] || []).find((x) => x.id === id) || {};
      return row([y], epicLink(y) + (isDone(y) ? " " + doneMark : "") + groupHTML(d.group) + why(d.why));
    });
    // A list past five rows folds the rest; what is open stays open across
    // the redraws a push or the history's fetch brings.
    const fold = (key, inner) => '<details class="dmore" data-dfold="' + key + '"' + (dfolds.has(key) ? " open" : "") + ">" + inner + "</details>";
    const rows = (key, list) => {
      if (!list.length) return none(t("drawer.nothing"));
      const [shown, rest] = tpPure.foldAt(list, 5);
      return '<ul class="elist drows">' + shown.join("") + "</ul>" +
        (rest.length ? fold(key, "<summary>" + esc(t("drawer.more", { n: rest.length })) + '</summary><ul class="elist drows">' + rest.join("") + "</ul>") : "");
    };
    const msLine = e.milestone + ", " + (ms.open === false ? t("ms.closed") : t("ms.open"));
    const fields = [
      [t("drawer.f.milestone"), ms.state ? t("drawer.msGate", { ms: msLine, done: ms.state.members_done, n: ms.state.members }) : msLine],
      [t("drawer.f.status"), word(STAGE_LABEL, e.status)],
      owners.length && (ge.owner || []).length ? [t("drawer.f.owner"), tpPure.ownerNamesHTML(owners, ge.owner), true] : null,
      [t("drawer.f.downstream"), down ? t("drawer.downstream", { n: down.dependents, open: down.dependents_open, chain: down.longest_chain }) : t("drawer.noDownstream")],
      ge.estimate_minutes ? [t("drawer.f.estimate"), t.dur(ge.estimate_minutes)] : null,
      (ge.tags || []).length ? [t("drawer.f.tags"), ge.tags.map((x) => '<span class="dtag">' + esc(x) + "</span>").join(" "), true] : null,
      // Acceptance is markdown, drawn as the description is.
      ge.acceptance ? [t("drawer.f.acceptance"), '<div class="ddesc">' + tpPure.markdown(ge.acceptance) + "</div>", true] : null,
      ge.done ? [t("drawer.f.done"), stamp(ge.done.at) + (ge.done.evidence ? ": " + ge.done.evidence : "")] : null,
    ].filter(Boolean);
    // The epic itself in a main column, what it links to in a side one: one
    // column narrow, two side by side when the drawer is wide.
    $("dbody").innerHTML = '<div class="dmain">' + '<div><div class="dmeta"><code>' + esc(id) + "</code>" + (e.condition ? "<span>" + esc(t("drawer.condition")) + "</span>" : "") + (crit ? '<span class="critpill">' + esc(t("wait.critical")) + "</span>" : "") + "</div><h3>" + esc(e.title) + "</h3></div>" +
      (e.condition ? '<div class="cmdline"><span class="sum">' + t.html("drawer.conditionNote_html", { id }) + "</span>" +
        copyCmd("tp epic done " + id + ' --evidence "<' + t("op.evidence") + '>"') + "</div>" : epicStepper(e, ge.claimed !== undefined ? ge : null)) +
      // The description reads first, above the fields and their Acceptance.
      (String(ge.description || "").trim() ? descHTML(ge.description) : "") +
      "<dl>" + fields.map(([k, v, html]) => "<dt>" + esc(k) + "</dt><dd>" + (html ? v : esc(v)) + "</dd>").join("") + "</dl></div>" + '<div class="dside">' +
      ((e.files || []).length ? "<div><h4>" + esc(t("drawer.specs")) + '</h4><ul class="elist">' + e.files.map(fileLine).join("") + "</ul></div>" : "") +
      "<div><h4>" + esc(t("drawer.dependsOn")) + "</h4>" + rows("deps", deps) + "</div>" +
      (live.length ? "<div><h4>" + esc(t("drawer.liveAfter")) + "</h4>" + rows("live", live) + "</div>" : "") +
      (liveHeld.length ? "<div><h4>" + esc(t("drawer.waitsLive")) + "</h4>" + rows("waitslive", liveHeld.map((h) => "<li>" + epicLink(h.id) + ' <span class="muted">' + esc(t("drawer.waitsLiveOn")) + "</span> " + h.by.map(epicLink).join(", ") + "</li>")) + "</div>" : "") +
      "<div><h4>" + esc(t("drawer.dependedOnBy")) + "</h4>" + rows("needs", needs) + "</div>" +
      fold("history", "<summary><h4>" + esc(t("drawer.history")) + "</h4></summary>" + info("ehistory", t("drawer.history")) + epicHistoryHTML(id)) + "</div>";
  }
  INFO.ehistory = tk("info.ehistory");

  // drawSelected draws what follows the selection: the chain, the drawer and
  // its history, fetched again on every push while the drawer is open.
  function drawSelected() {
    const g = data("epic-export");
    if (g) mapEdges(g);
    if (mapView.selected && g && !graphEpic(g, mapView.selected)) mapView.selected = null;
    drawChain(state.graph && g ? g : null);
    drawMatrix(state.graph ? g : null, data("summary"));
    if (mapView.selected && epicHist.id !== mapView.selected) Object.assign(epicHist, { id: mapView.selected, data: null, error: null });
    drawDrawer();
    if (mapView.selected && state.tab === "epics" && g) fetchEpicHistory(mapView.selected);
  }
  panel(["epic-export", "summary"], drawSelected);

  // closeDrawer closes whatever the drawer shows: a task, or an epic or a
  // milestone.
  function closeDrawer() {
    if (state.tab === "work" && work.task) {
      work.task = null;
      drawWork();
    } else selectEpic(null);
  }
  $("dclose").addEventListener("click", closeDrawer);
  // A task named in a task's drawer moves the drawer to it and picks it on
  // the graph; its spec section opens the spec there.
  $("dbody").addEventListener("click", (ev) => {
    if (state.tab !== "work") return;
    const g = ev.target.closest("[data-goto]");
    const b = ev.target.closest("[data-t]");
    if (g) gotoSection(g.dataset.goto);
    else if (b) {
      work.task = b.dataset.t;
      drawWork();
      $("dclose").focus({ preventScroll: true });
    }
  });
  // The drawer's width is the viewer's choice, Large over a modal so the
  // plan stays beside it: kept in localStorage, its button named for what a
  // press does. Toggling it neither redraws the drawer nor moves focus.
  const WIDE_KEY = "tp.drawer.wide";
  function storedWide() {
    try { return localStorage.getItem(WIDE_KEY); } catch (e) { return null; }
  }
  let wide = tpPure.drawerWide(storedWide());
  function setWide(on, store) {
    wide = on;
    $("drawer").classList.toggle("wide", on);
    const label = on ? t("drawer.narrow") : t("drawer.widen");
    $("dwide").setAttribute("aria-label", label);
    $("dwide").title = label;
    if (store) {
      try { localStorage.setItem(WIDE_KEY, on ? "wide" : "narrow"); } catch (e) { /* the choice lasts this load */ }
    }
  }
  $("dwide").addEventListener("click", () => setWide(!wide, true));
  $("scrim").addEventListener("click", closeDrawer);
  document.addEventListener("keydown", (ev) => { if (ev.key === "Escape" && !viewMenuOpen() && !$("drawer").hidden && $("pop").hidden) closeDrawer(); });
  document.addEventListener("click", (ev) => {
    const a = ev.target.closest && ev.target.closest("[data-epic]");
    if (a) {
      // An epic named on the Specs tab or a spec's header opens the Epics
      // tab with its drawer.
      if (state.tab !== "epics") {
        setTab("epics");
        render();
      }
      mapView.selected = null;
      selectEpic(a.dataset.epic, true);
      return;
    }
    const gm = ev.target.closest && ev.target.closest("[data-closure]");
    if (gm && window.tpApp && window.tpApp.showClosure) window.tpApp.showClosure(gm.dataset.closure);
    const s = ev.target.closest && ev.target.closest("#dbody [data-spec]");
    if (s) openSpec(s.dataset.spec);
  });

  // ---------- the Specs tab (§12) ----------
  // One row per task file, as tp export --list lists them: already in the
  // loop's order, the rows an escalation stops first within a phase. The page
  // groups them under their phase and keeps that order.
  const specsView = { phase: "all", q: "" };
  const STAGE_LABEL = Object.fromEntries(STAGES);
  const PAUSE = '<svg class="ic" viewBox="0 0 16 16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M6 4v8M10 4v8"/></svg>';
  // WARN marks a blocker about another step than the one running.
  const WARN = '<svg class="ic" viewBox="0 0 16 16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2.5l6 11H2z"/><path d="M8 6.5v3M8 11.5v.01"/></svg>';
  const waitsOp = (f) => !!(f.escalations && f.escalations.length);
  INFO.specs = tk("info.specs");

  // specMatches is the filter: a case-insensitive substring of the title, the
  // path or the epic.
  function specMatches(f, q) {
    return !q || [f.title, f.path, f.epic].some((s) => s && s.toLowerCase().includes(q));
  }

  function loopCell(label, l) {
    const v = l && l.state && l.state !== "none"
      ? '<span class="st" data-s="' + esc(l.state) + '">' + esc(t("slice.round", { n: l.round }) + ", " + word(LOOP_LABEL, l.state)) + "</span>"
      : '<span class="muted">' + esc(t("loop.state.none")) + "</span>";
    return '<span class="lc"><span>' + esc(label) + "</span>" + v + "</span>";
  }

  function specRow(f) {
    const ops = f.escalations || [];
    const counts = f.tasks || {};
    const total = (counts.open || 0) + (counts.wip || 0) + (counts.done || 0);
    const tasks = total
      ? '<span class="pm"><span class="meter" aria-hidden="true"><i style="width:' + Math.round((counts.done || 0) / total * 100) + '%"></i></span><span class="num">' +
        esc(t.num(counts.done || 0)) + "/" + esc(t.num(total)) + "</span></span>" + (counts.wip ? '<span class="sm muted">' + esc(t("specs.wip", { n: counts.wip })) + "</span>" : "")
      : '<span class="muted">' + esc(t("specs.noTasks")) + "</span>";
    const epic = f.epic
      ? epicLink(f.epic) + (f.epic_state ? '<span class="sm muted">' + esc(word(STAGE_LABEL, f.epic_state)) + "</span>" : "")
      : '<span class="muted">' + esc(t("specs.noEpic")) + "</span>";
    // The next step in plain words: an escalation's, or the engine's own
    // when it carries no command, else the phase it is in; the engine's
    // sentence stays in the tooltip.
    const next = ops.length ? ops.map((b) => '<span class="stat" title="' + esc(b.message) + '">' + (tpPure.blockerStep(b.code, f.phase) === f.phase ? PAUSE : WARN) +
      esc(tpPure.blockerText(tpPure.blockerKey(b), BLOCKER_TEXT, t)) + "</span>").join("")
      : f.error ? '<span class="snext err">' + esc(f.error) + "</span>"
        : '<span class="snext" title="' + esc(f.next_step || "") + '">' + esc(tpPure.plainStep(f.next_step, t("specs.nextIn", { phase: word(STEP_LABEL, f.phase) }))) + "</span>";
    return '<tr class="srow' + (f.path === state.spec ? " on" : "") + '" tabindex="0" data-path="' + esc(f.path) + '">' +
      '<td class="sname"><span class="pt">' + (ops.length ? '<span class="mk" title="' + esc(t("specs.waitsOp")) + '">' + PAUSE + "</span>" : "") +
      "<span>" + esc(f.title || f.path) + "</span></span><code>" + esc(f.path) + "</code></td>" +
      '<td class="sepic">' + epic + "</td><td>" + tasks + '</td><td class="sloop">' + loopCell(t("phase.review"), f.review) + loopCell(t("phase.audit"), f.audit) +
      '</td><td class="snextc">' + next + "</td></tr>";
  }

  function drawSpecs() {
    const list = data("export-list");
    const files = (list && list.files) || [];
    const groups = PHASES.concat([["", tk("specs.unreadable")]]);
    // A chip that counts no spec hides unless it is the one chosen.
    const chip = (v, label, n) => !tpPure.phaseChipShown(v, n, specsView.phase) ? "" :
      '<button type="button" class="chip" data-phase="' + v + '" aria-pressed="' + (specsView.phase === v) + '">' +
      esc(label) + ' <span class="num muted">' + esc(t.num(n)) + "</span></button>";
    $("phasechips").innerHTML = chip("all", t("specs.all"), files.length) + chip("op", t("now.operator"), files.filter(waitsOp).length) +
      PHASES.map(([p, label]) => chip(p, t(label), files.filter((f) => f.phase === p).length)).join("");
    const q = specsView.q.trim().toLowerCase();
    const ph = specsView.phase;
    const focused = document.activeElement && document.activeElement.closest && document.activeElement.closest("#specs-body .srow");
    let n = 0;
    const body = groups.map(([p, label]) => {
      if (ph !== "all" && ph !== "op" && ph !== p) return "";
      const rows = files.filter((f) => (f.phase || "") === p && (ph !== "op" || waitsOp(f)) && specMatches(f, q));
      n += rows.length;
      return rows.length ? '<tbody><tr class="sgroup"><th colspan="5" scope="rowgroup">' + esc(t(label)) + ' <span class="num muted">' + esc(t.num(rows.length)) + "</span></th></tr>" +
        rows.map(specRow).join("") + "</tbody>" : "";
    }).join("");
    const col = (key) => '<th scope="col">' + esc(t(key)) + "</th>";
    $("specs-body").innerHTML = n
      ? '<table class="stable"><thead><tr>' + col(tk("specs.col.spec")) + col(tk("specs.col.epic")) + col(tk("specs.col.tasks")) + col(tk("specs.col.loops")) + col(tk("specs.col.next")) + "</tr></thead>" + body + "</table>"
      : none(list ? (q ? t("specs.noMatchQ", { q: specsView.q.trim() }) : t("specs.noMatch")) : "");
    $("specs-n").textContent = list ? t.num(n) : "";
    if (focused) {
      const again = $("specs-body").querySelector('.srow[data-path="' + CSS.escape(focused.dataset.path) + '"]');
      if (again) again.focus();
    }
    syncURL();
  }
  panel(["export-list"], drawSpecs);

  // ---------- the Spec tab (§13) ----------
  // One task file at a time, from tp export of that file: fetched when it is
  // opened, and again each time tp pushes a changed list.
  const work = { path: null, data: null, error: null, view: null, task: null, sec: null, tview: "steps", seq: 0 };
  const VIEWS = [["read", tk("spec.view.read")], ["tasks", tk("spec.view.tasks")], ["history", tk("spec.view.history")]];
  const STEPS = ["ground", "review", "decompose", "implement", "audit", "release"];
  const STEP_LABEL = { ground: tk("step.ground"), review: tk("phase.review"), decompose: tk("phase.decompose"), implement: tk("phase.implement"), audit: tk("phase.audit"), release: tk("phase.release") };
  const CHECK = '<svg class="ic" viewBox="0 0 16 16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8.5l3 3 6-7"/></svg>';
  const listRow = (path) => ((data("export-list") || {}).files || []).find((x) => x.path === path) || null;
  const escalations = (d) => ((d.resume && d.resume.blockers) || []).filter((b) => b.class === "escalate");
  INFO.loop = tk("info.loop");

  // A spec in review or decompose opens on its text, one with tasks on them.
  const defaultView = (d) => ((d.tasks || []).length && !["review", "decompose"].includes(d.resume.phase) ? "tasks" : "read");

  // openSpec takes one task file to the Spec tab.
  function openSpec(path) {
    if (work.path !== path) Object.assign(work, { path, data: null, error: null, view: null, task: null, sec: null });
    state.spec = path;
    setTab("work");
    drawSpecs();
    drawWork();
    fetchSpec();
  }

  async function fetchSpec() {
    const path = work.path;
    const seq = ++work.seq;
    let body;
    try {
      const res = await fetch("/api/export?file=" + encodeURIComponent(path), { cache: "no-store" });
      body = await res.json();
    } catch (err) {
      body = { error: t("err.fetch", { what: t("src.spec", { path }), message: err.message }), hint: t("err.stillRunning") };
    }
    if (seq !== work.seq) return;
    if (isError(body)) {
      work.error = body;
    } else {
      work.data = body;
      work.error = null;
      if (work.view === null) {
        work.view = defaultView(body);
        address.quiet = true;
      }
    }
    drawWork();
  }

  // stepLines says, per step, what happened in it or when it comes.
  function stepLines(d, f) {
    const L = d.loops || {};
    const phase = d.resume.phase;
    const past = (step) => STEPS.indexOf(phase) > STEPS.indexOf(step);
    const last = (l) => (l && l.rounds && l.rounds.length ? l.rounds[l.rounds.length - 1] : null);
    const loopLine = (l, r, step) => {
      // A carried blocking finding holds the loop open whatever the streak says.
      if (l.carried_blocking > 0) return t("step.carried", { n: l.carried_blocking });
      if (l.streak >= l.clean_rounds_needed) return t("step.converged", { n: r.round });
      if (past(step)) return t("step.ended", { n: r.round });
      const p = { n: r.round, cap: l.cap, streak: l.streak, need: l.clean_rounds_needed };
      return l.cap ? t("step.progressCap", p) : t("step.progress", p);
    };
    const g = last(L.ground);
    const r = last(L.review);
    const a = last(L.audit);
    const counts = (f && f.tasks) || { open: 0, wip: 0, done: 0 };
    const n = counts.open + counts.wip + counts.done;
    return {
      ground: g ? (g.fails ? t("step.groundFails", { round: g.round, n: g.fails }) : t("step.groundOk", { n: g.round })) : t("step.notRun"),
      review: r ? loopLine(L.review, r, "review") : phase === "review" ? t("step.firstNext") : t("step.noRound"),
      decompose: n ? t("step.written", { n }) : phase === "decompose" ? t("step.writing") : t("step.afterReview"),
      implement: n ? t("spec.tasksDone", { done: counts.done, n }) : t("step.afterDecompose"),
      audit: a ? loopLine(L.audit, a, "audit") : phase === "audit" ? t("step.firstNext") : t("step.afterImplement"),
      release: phase === "release" ? t("step.released") : t("step.afterAudit"),
    };
  }

  // stepper marks the phase tp resume reports; ground, which tp resume never
  // reports, and review are skipped, not ticked, when they have no round.
  // Each escalation holds the step it stops (tpPure.blockerStep): the
  // current step pauses only for its own, and one about another step, as
  // spec-stale is about review while implement runs, rings that step gold.
  function stepper(d, f) {
    const lines = stepLines(d, f);
    const phase = d.resume.phase;
    const cur = phase === "release" ? STEPS.length : STEPS.indexOf(phase);
    const held = new Set(escalations(d).map((b) => tpPure.blockerStep(b.code, phase)));
    return '<ol class="stepper">' + STEPS.map((p, i) => {
      let st = i < cur ? "done" : i === cur ? "cur" : "todo";
      if ((p === "ground" || p === "review") && st === "done" && !((d.loops[p] || {}).rounds || []).length) st = "skip";
      const paused = st === "cur" && held.has(p);
      const warn = st !== "cur" && held.has(p);
      const mark = st === "done" ? CHECK : paused ? PAUSE : String(i + 1);
      return '<li class="' + st + (paused ? " op" : warn ? " warn" : "") + '"' + (st === "cur" ? ' aria-current="step"' : "") + '><span class="sn">' + mark +
        '</span><span class="sl">' + esc(word(STEP_LABEL, p)) + '</span><span class="sd">' + esc(lines[p]) + "</span></li>";
    }).join("") + "</ol>";
  }

  // impactText says what releasing the spec does to the plan, from the
  // summary's release_impact, as markup: its ids in code, every value
  // escaped by t.html, and the parts set into the sentence's {parts} slot.
  function impactText(d) {
    if (d.resume.phase === "release") return esc(t("impact.released"));
    if (!d.epic) return esc(t("impact.noEpic"));
    const sum = data("summary");
    const imp = sum && sum.release_impact && sum.release_impact[d.path];
    if (!imp) return "";
    const parts = [];
    if (imp.frees.length) parts.push(t.html("impact.frees_html", { ids: imp.frees.join(", ") }));
    imp.gates.forEach((gt) => parts.push(t.html("impact.gate_html", { ms: gt.milestone, from: gt.members_done, to: gt.members_done_after, n: gt.members })));
    if (!parts.length) return esc(t("impact.none"));
    return t.html("impact.completes_html", { epic: d.epic }).replace("{parts}", parts.join(" " + esc(t("impact.and")) + " "));
  }

  // opNote is an escalation under the stepper: a pause for the running
  // step's own, or a warning that names the step it is about.
  function opNote(b, phase) {
    const step = tpPure.blockerStep(b.code, phase);
    if (step === phase) return '<div class="opnote"><span class="mk">' + PAUSE + "</span><div>" + blockerHTML(b) + "</div></div>";
    return '<div class="opnote warn"><span class="mk">' + WARN + "</span><div><strong>" + esc(word(STEP_LABEL, step)) + "</strong> " + blockerHTML(b) + "</div></div>";
  }

  function specHead(d, f) {
    const na = d.resume.next_action || {};
    const cmd = na.command || na.brief_command;
    const epic = d.epic
      ? '<span class="sh-epic">' + esc(t("spec.epicLabel")) + " " + epicLink(d.epic) + (f && f.epic_state ? " " + esc(word(STAGE_LABEL, f.epic_state)) : "") + "</span>"
      : '<span class="sh-epic">' + esc(t("spec.noEpic")) + "</span>";
    return '<div class="sh-row"><h1>' + esc((f && f.title) || d.spec) + "</h1>" + epic + "</div>" +
      '<div class="loophead"><h2>' + esc(t("spec.loop")) + "</h2>" + info("loop", t("spec.loop")) + "</div>" + stepper(d, f) +
      '<p class="impact">' + impactText(d) + "</p>" +
      escalations(d).map((b) => opNote(b, d.resume.phase)).join("") +
      '<div class="cmdline"><span class="lab">' + t.html("spec.next_html") + '</span><span class="sum" title="' + esc(na.summary || "") + '">' +
      esc(tpPure.plainStep(na.summary, t("specs.nextIn", { phase: word(STEP_LABEL, d.resume.phase) }))) + "</span>" +
      (cmd ? copyCmd(cmd) : "") + "</div>";
  }

  function drawWork() {
    $("work-none").hidden = !!work.path;
    $("work-body").hidden = !work.path;
    // The full path, and its file name for a phone-width tab row.
    $("c-work").innerHTML = work.path ? '<span class="cl">' + esc(work.path || "") + '</span><span class="cs">' + esc(tpPure.pathTail(work.path || "")) + "</span>" : "";
    $("tab-work").title = work.path || "";
    if (!work.path) {
      // A project with one spec opens it; with more, the Specs tab is a link.
      const only = tpPure.onlySpec((data("export-list") || {}).files);
      if (only && state.tab === "work") {
        openSpec(only);
        return;
      }
      $("work-none").innerHTML = t.html("spec.none_html");
      syncURL();
      return;
    }
    const d = work.data;
    const f = listRow(work.path);
    const e = work.error;
    const banner = e ? '<div class="banner"><b>' + esc(t("spec.readFailed", { path: work.path })) + "</b><span>" + esc(e.error) + "</span>" +
      (e.hint ? '<span class="hint">' + esc(e.hint) + "</span>" : "") + (d ? '<span class="kept">' + esc(t("spec.kept")) + "</span>" : "") + "</div>" : "";
    const crumb = '<div class="crumb"><button type="button" class="link" id="crumb-specs">' + esc(t("tabs.specs")) + '</button><span aria-hidden="true">/</span><code>' + esc(work.path) + "</code></div>";
    $("spechead").innerHTML = crumb + banner + (d ? specHead(d, f) : e ? "" : none(t("spec.reading", { path: work.path })));
    const total = f && f.tasks ? f.tasks.open + f.tasks.wip + f.tasks.done : 0;
    const counts = {
      read: d ? t("count.sections", { n: (d.sections || []).filter((s) => s.anchor !== "§0").length }) : "",
      tasks: total ? t("spec.tasksDone", { done: f.tasks.done, n: total }) : t("specs.noTasks"),
      history: d ? t("count.rounds", { n: ["ground", "review", "audit"].reduce((s, k) => s + ((d.loops[k] && d.loops[k].rounds) || []).length, 0) }) : "",
    };
    $("subnav").innerHTML = d ? VIEWS.map(([v, label]) => '<button type="button" role="tab" data-view="' + v + '" aria-controls="sv-' + v + '" aria-selected="' + (work.view === v) + '">' +
      esc(t(label)) + '<span class="muted num">' + esc(counts[v]) + "</span></button>").join("") : "";
    VIEWS.forEach(([v]) => { $("sv-" + v).hidden = !d || work.view !== v; });
    if (d && work.view === "read") drawRead(d);
    if (d && work.view === "tasks") drawTasks(d);
    if (d && work.view === "history") drawSpecHistory(d);
    syncURL();
  }

  // ---------- the Spec tab's Read view (§13) ----------
  // The spec's text from tp export's sections, each section and paragraph
  // under the anchor tp gave it; a section's task count opens Tasks with the
  // tasks written from it picked out.
  INFO.reader = tk("info.reader");

  // A paragraph of the spec draws through tpPure.mdBlock: a fence, a table,
  // a list, a heading that opens no section, or prose.
  // secKey is a section's anchor without its sign: the address's sec value.
  const secKey = (sec) => String(sec.anchor).replace(/^§/, "");
  const secTitle = (sec) => sec.heading.replace(/^\d+(?:\.\d+)*\.?\s+/, "");

  // tasksBySection counts, per section key, the tasks written from it.
  function tasksBySection(d) {
    const by = {};
    (d.tasks || []).forEach((t) => new Set((t.source_sections || []).map((s) => sectionOf(d, s)).filter(Boolean).map(secKey)).forEach((k) => { (by[k] = by[k] || []).push(t.id); }));
    return by;
  }

  function drawRead(d) {
    const secs = d.sections || [];
    const pre = secs.find((s) => secKey(s) === "0");
    const numbered = secs.filter((s) => s !== pre);
    const by = tasksBySection(d);
    const reviews = ((d.loops.review && d.loops.review.rounds) || []).length;
    const blk = (k, p) => '<div class="blk" id="p-' + esc(k) + "-" + esc(p.anchor.split("¶")[1] || "") + '"><span class="anc">' + esc(p.anchor) + "</span>" + tpPure.mdBlock(p.text) + "</div>";
    const section = (s) => {
      const k = secKey(s);
      const n = (by[k] || []).length;
      return '<section class="sec" id="sec-' + esc(k) + '"><h2 class="sth"><span class="n">' + esc(s.anchor) + "</span><span>" + esc(secTitle(s)) + "</span>" +
        (n ? '<button type="button" class="tc" data-sec="' + esc(k) + '" aria-label="' + esc(t("read.showTasks", { n, anchor: s.anchor })) + '">' + esc(t("count.tasks", { n })) + "</button>" : "") + "</h2>" +
        (s.paragraphs || []).map((p) => blk(k, p)).join("") + "</section>";
    };
    $("sv-read").innerHTML = '<div class="doc"><div class="rmeta"><span>' + esc(reviews ? t("read.reviewed", { n: reviews }) : t("read.notReviewed")) + "</span><span>" +
      esc((d.tasks || []).length ? t("read.tasksNamed") : t("read.tasksLater")) + "</span>" + info("reader", t("read.about")) + "</div>" +
      "<h1>" + esc((pre && pre.heading) || d.spec) + "</h1>" + (pre && pre.paragraphs ? pre.paragraphs.map((p) => blk("0", p)).join("") : "") +
      (numbered.length ? '<nav class="toc" aria-label="' + esc(t("read.sections")) + '">' + numbered.map((s) => '<button type="button" data-goto="' + esc(secKey(s)) + '">' + esc(s.anchor + " " + secTitle(s)) + "</button>").join("") + "</nav>" : "") +
      (numbered.map(section).join("") || none(t("read.noSection"))) + "</div>";
  }

  // gotoSection shows the Read view at one section.
  function gotoSection(k) {
    work.view = "read";
    drawWork();
    const el = $("sec-" + k);
    if (!el) return;
    el.scrollIntoView({ block: "start" });
    el.classList.add("flash");
    setTimeout(() => el.classList.remove("flash"), 1400);
  }

  $("sv-read").addEventListener("click", (ev) => {
    const c = ev.target.closest("[data-sec]");
    const g = ev.target.closest("[data-goto]");
    if (c) {
      Object.assign(work, { sec: c.dataset.sec, view: "tasks", task: null });
      drawWork();
      window.scrollTo(0, $("subnav").offsetTop);
    } else if (g) {
      gotoSection(g.dataset.goto);
    }
  });

  // ---------- the Spec tab's History view (§13) ----------
  // From tp export's loops: every recorded round on a time axis, the round
  // table per loop, and each review round's snapshot difference from the
  // round before beside that round's findings.
  const LOOPS = [["ground", tk("step.ground")], ["review", tk("phase.review")], ["audit", tk("phase.audit")]];
  INFO.spechistory = tk("info.spechistory");
  // roundCount words a round's findings, or a ground round's FAILs.
  const roundCount = (r) => (r.fails !== undefined ? t("count.fails", { n: r.fails }) : t("count.findings", { n: r.findings || 0 }));
  const recorded = (iso) => iso.replace("T", " ").replace("Z", " UTC");

  // roundAxis draws each loop's rounds as dots on one time axis, a clean
  // round filled.
  function roundAxis(L) {
    const all = [];
    LOOPS.forEach(([k]) => ((L[k] && L[k].rounds) || []).forEach((r) => all.push(Date.parse(r.recorded_at))));
    const times = all.filter((x) => !isNaN(x));
    if (!times.length) return "";
    const lo = Math.min(...times);
    const span = Math.max(1, Math.max(...times) - lo);
    const x = (iso) => 90 + ((Date.parse(iso) - lo) / span) * 490;
    const day = (ms) => new Date(ms).toISOString().slice(0, 10);
    const lanes = LOOPS.map(([k, label], i) => {
      const y = 16 + i * 26;
      return '<text x="0" y="' + (y + 4) + '">' + esc(t(label)) + '</text><line class="ax" x1="90" x2="580" y1="' + y + '" y2="' + y + '"/>' +
        ((L[k] && L[k].rounds) || []).filter((r) => !isNaN(Date.parse(r.recorded_at))).map((r) => {
          const title = t("spechist.dot", { loop: t(label), n: r.round, at: recorded(r.recorded_at), count: roundCount(r) }) + (r.clean ? ", " + t("hist.clean") : "");
          return '<circle class="' + (r.clean ? "clean" : "dirty") + '" cx="' + x(r.recorded_at) + '" cy="' + y + '" r="5"><title>' + esc(title) + "</title></circle>";
        }).join("");
    }).join("");
    return '<svg class="raxis" viewBox="0 0 600 ' + (LOOPS.length * 26 + 22) + '" role="img" aria-label="' + esc(t("spechist.axis")) + '">' + lanes +
      '<text x="90" y="' + (LOOPS.length * 26 + 18) + '">' + day(lo) + '</text><text x="580" y="' + (LOOPS.length * 26 + 18) + '" text-anchor="end">' + day(lo + span) + "</text></svg>";
  }

  // roundTable lists each loop's rounds under a line naming its cap and its
  // current run of clean rounds against the run it needs.
  function roundTable(L) {
    const body = LOOPS.map(([k, label]) => {
      const l = L[k];
      if (!l || !(l.rounds || []).length) return "";
      const cap = l.cap ? t("slice.cap", { n: l.cap }) : t("spechist.uncapped");
      const head = '<tr class="lgroup"><th colspan="4">' + esc(t(label)) + ' <span class="muted">' + esc(t("spechist.streak", { cap, streak: l.streak, need: l.clean_rounds_needed })) + "</span></th></tr>";
      return head + l.rounds.map((r) => "<tr><td>" + esc(t("hist.round", { n: r.round })) + "</td><td>" + esc(recorded(r.recorded_at)) + '</td><td class="n">' +
        esc(roundCount(r)) + "</td><td>" + (r.clean ? CHECK + " " + esc(t("hist.clean")) : '<span class="muted">' + esc(t("spechist.notClean")) + "</span>") + "</td></tr>").join("");
    }).join("");
    const col = (key) => "<th>" + esc(t(key)) + "</th>";
    return '<div class="scroll"><table class="loops"><thead><tr>' + col(tk("hist.col.round")) + col(tk("spechist.col.recorded")) + col(tk("spechist.col.findings")) + col(tk("spechist.col.clean")) + "</tr></thead><tbody>" + body + "</tbody></table></div>";
  }

  // SECTION_STATUS words a section's status in a snapshot difference.
  const SECTION_STATUS = { added: tk("secstat.added"), changed: tk("secstat.changed"), removed: tk("secstat.removed"), unchanged: tk("secstat.unchanged") };

  // snapshotDiff draws the sections a round's snapshot changed, added or
  // removed against the round before's.
  function snapshotDiff(d) {
    if (!d) return none(t("spechist.firstRound"));
    const changed = (d.changed || []).map((s) => '<div class="dl ins"><code>' + esc(s.heading) + '</code> <span class="muted sm">' + esc(word(SECTION_STATUS, s.status)) + "</span>" +
      (s.content && s.content.trim() ? '<div class="now sectext">' + esc(s.content.trim()) + "</div>" : "") + "</div>");
    const removed = (d.removed || []).map((s) => '<div class="dl del"><code>' + esc(s.heading) + "</code></div>");
    return (changed.length ? '<div class="dpart"><h4>' + esc(t("spechist.changed")) + "</h4>" + changed.join("") + "</div>" : "") +
      (removed.length ? '<div class="dpart"><h4>' + esc(t("spechist.removed")) + "</h4>" + removed.join("") + "</div>" : "") || none(t("spechist.noChange"));
  }

  function drawSpecHistory(d) {
    const L = d.loops || {};
    const review = ((L.review && L.review.rounds) || []).slice().reverse();
    const unattributed = t("spechist.unattributed");
    const pairs = review.map((r) => {
      const byRole = {};
      (r.finding_rows || []).forEach((f) => { (byRole[f.role || unattributed] = byRole[f.role || unattributed] || []).push({ severity: f.severity, location: f.location, finding: f.finding, resolved: f.disposition ? { status: f.disposition } : null }); });
      return '<div class="rpair"><h3 class="hsub">' + esc(t("spechist.reviewRound", { n: r.round })) + ' <span class="muted sm">' + esc(t("count.findings", { n: r.findings || 0 }) + (r.clean ? ", " + t("hist.clean") : "")) + "</span></h3>" +
        '<div class="hcmp"><div><h4 class="hsub">' + esc(r.round > 1 ? t("spechist.changedSince", { n: r.round - 1 }) : t("spechist.whatChanged")) + "</h4>" + snapshotDiff(r.snapshot_diff) + "</div>" +
        '<div><h4 class="hsub">' + esc(t("hist.roundFindings", { n: r.round })) + "</h4>" + findingsList(byRole) + "</div></div></div>";
    }).join("");
    const any = LOOPS.some(([k]) => L[k] && (L[k].rounds || []).length);
    $("sv-history").innerHTML = '<div class="hhead"><h2>' + esc(t("spec.view.history")) + "</h2>" + info("spechistory", t("spechist.about")) + "</div>" +
      (any ? roundAxis(L) + roundTable(L) + pairs : none(t("spechist.none")));
  }

  // ---------- the Spec tab's Tasks view (§13) ----------
  // BOARD is the Board's columns: key, label and the task states tp export
  // reports that each one holds. Ready and waiting hold the open tasks, so the
  // columns count what tp status counts as open, wip and done.
  const BOARD = [["ready", tk("board.ready"), ["ready"]], ["wip", tk("board.wip"), ["wip"]], ["waiting", tk("board.waiting"), ["waits_on_task", "waits_on_epic", "held"]], ["done", tk("board.done"), ["done"]]];
  const TASK_LABEL = { ready: tk("task.state.ready"), wip: tk("task.state.wip"), waits_on_task: tk("task.state.waits_on_task"), waits_on_epic: tk("task.state.waits_on_epic"), held: tk("task.state.held"), done: tk("task.state.done") };
  const TASK_COLOR = { ready: "ready", wip: "active", waits_on_task: "waiting", waits_on_epic: "held", held: "held", done: "done" };
  const WIP_MARK = '<svg class="ic" viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="5.5" fill="none" stroke="currentColor" stroke-width="1.6"/><path d="M8 2.5a5.5 5.5 0 0 1 0 11z" fill="currentColor"/></svg>';
  const TASK_MARK = { done: CHECK, wip: WIP_MARK, waits_on_epic: PAUSE, held: PAUSE, waits_on_task: "", ready: "" };
  INFO.tasks = tk("info.tasks");
  INFO.progress = tk("info.progress");

  // ago says how long ago an RFC 3339 time was, as tpPure.relTime words it.
  const ago = (iso) => tpPure.relTime(Date.now() - Date.parse(iso), t);

  // taskIndex holds this file's tasks by id and, for each, the tasks that
  // depend on it.
  function taskIndex(d) {
    const by = {};
    const dependents = {};
    (d.tasks || []).forEach((t) => { by[t.id] = t; });
    (d.tasks || []).forEach((t) => (t.depends_on || []).forEach((x) => { if (by[x]) (dependents[x] = dependents[x] || []).push(t.id); }));
    return { by, dependents };
  }

  // stepsOf puts each task one step below the last task it waits on.
  function stepsOf(d, ix) {
    const depth = {};
    const of = (id, trail) => {
      if (depth[id] !== undefined) return depth[id];
      if (trail.has(id)) return 0;
      trail.add(id);
      const ds = (ix.by[id].depends_on || []).filter((x) => ix.by[x]);
      depth[id] = ds.length ? 1 + Math.max(...ds.map((x) => of(x, trail))) : 0;
      return depth[id];
    };
    const steps = [];
    (d.tasks || []).forEach((t) => { const k = of(t.id, new Set()); (steps[k] = steps[k] || []).push(t); });
    return steps;
  }

  function taskMeta(task, ix) {
    if (task.state === "done") return task.closed_at ? t("task.closedAgo", { ago: ago(task.closed_at) }) : t("task.state.done");
    if (task.state === "wip") return task.started_at ? t("task.startedAgo", { ago: ago(task.started_at) }) : t("task.state.wip");
    if (task.state === "waits_on_task" || task.state === "waits_on_epic") return t("task.after", { ids: (task.waits_on || []).join(", ") });
    if (task.state === "held") return t("task.heldBy", { why: task.waiting || "" });
    const n = (ix.dependents[task.id] || []).length;
    return n ? t("task.unblocks", { n }) : t("task.unblocksNothing");
  }

  function taskCard(task, ix) {
    const dim = work.secIds && !work.secIds.has(task.id);
    return '<button type="button" class="tcard' + (dim ? " dim" : "") + '" data-s="' + esc(task.state) + '" data-t="' + esc(task.id) + '" aria-pressed="' + (task.id === work.task) + '">' +
      '<span class="tt">' + (TASK_MARK[task.state] || "") + "<span>" + esc(task.title) + '</span></span><code class="tid">' + esc(task.id) +
      '</code><span class="tm">' + esc(taskMeta(task, ix)) + "</span></button>";
  }

  // stepsHTML is the Steps layout as HTML: the graph lays it out unseen and
  // draws what it measures (taskgraph.js), so it is never shown itself.
  function stepsHTML(d, ix) {
    return stepsOf(d, ix).map((g, i) => '<div class="step"><div class="step-h"><b>' + esc(t("tasks.step", { n: i + 1 })) +
      "</b><span>" + esc(i ? t("tasks.afterStep", { n: i }) : t("tasks.noneBefore")) + '</span></div><div class="cards">' + g.map((task) => taskCard(task, ix)).join("") + "</div></div>").join("");
  }

  // graphHTML is the Steps or Map view's slot, which taskgraph.js or the
  // task map (graph.js) fills with its canvas, and the tasks as a list for
  // the keyboard and the screen reader, visually hidden until it takes focus.
  function graphHTML(d, slot) {
    const item = (task) => '<li><button type="button" data-t="' + esc(task.id) + '" aria-pressed="' + (task.id === work.task) + '">' + esc(task.title) + " (" + esc(task.id) + "), " +
      esc(word(TASK_LABEL, task.state)) + ((task.depends_on || []).length ? ", " + esc(t("task.after", { ids: task.depends_on.join(", ") })) : "") + "</button></li>";
    return '<div id="' + slot + '"></div><ul class="tglist" aria-label="' + esc(t("tasks.graphList")) + '">' + (d.tasks || []).map(item).join("") + "</ul>";
  }

  function boardHTML(d, ix) {
    return BOARD.map(([key, label, states]) => {
      const ts = (d.tasks || []).filter((task) => states.includes(task.state));
      return '<section class="bcol" data-col="' + key + '" aria-label="' + esc(t(label)) + '"><div class="step-h"><b>' + esc(t(label)) + '</b><span class="num">' + esc(t.num(ts.length)) + "</span></div>" +
        '<div class="bcards">' + (ts.map((task) => taskCard(task, ix)).join("") || none(t("tasks.noneInColumn"))) + "</div></section>";
    }).join("");
  }

  // stepsBoxes measures a laid-out Steps body, box: every card's box by id,
  // each { x, y, w, h } from box's top left, and the rect function that
  // measured them. The graph (taskgraph.js) draws Steps on them.
  function stepsBoxes(box) {
    const br = box.getBoundingClientRect();
    const rect = (el) => {
      const r = el.getBoundingClientRect();
      return { x: r.left - br.left + box.scrollLeft, y: r.top - br.top + box.scrollTop, w: r.width, h: r.height };
    };
    const R = {};
    box.querySelectorAll(".tcard").forEach((el) => { R[el.dataset.t] = rect(el); });
    return { R, rect };
  }

  // closedOverTime draws the running count of closed tasks per day, from the
  // first close to today, against the dashed line where every task is done.
  function closedOverTime(tasks) {
    const closed = tasks.filter((task) => task.state === "done" && task.closed_at).map((task) => Date.parse(task.closed_at)).sort((a, b) => a - b);
    if (!closed.length) return none(t("progress.noneClosed"));
    const day = 86400000;
    const first = Math.floor(closed[0] / day);
    const days = Math.max(1, Math.floor(Date.now() / day) - first);
    const W = 320;
    const H = 72;
    const pts = [];
    for (let i = 0; i <= days; i++) pts.push(closed.filter((c) => Math.floor(c / day) <= first + i).length);
    const xy = pts.map((v, i) => (i / days * W).toFixed(1) + "," + (H - 4 - v / tasks.length * (H - 8)).toFixed(1)).join(" ");
    const date = (ms) => new Date(ms).toISOString().slice(0, 10);
    return '<svg class="burn" viewBox="0 0 ' + W + " " + H + '" preserveAspectRatio="none" role="img" aria-label="' + esc(t("progress.burnAria", { done: closed.length, n: tasks.length, since: date(closed[0]) })) + '">' +
      '<line x1="0" x2="' + W + '" y1="4" y2="4" class="goal"/><polyline points="' + xy + '" class="line"/></svg>' +
      '<div class="burnx"><span>' + esc(date(closed[0])) + "</span><span>" + esc(t("progress.goal", { n: tasks.length })) + "</span><span>" + esc(t("progress.today")) + "</span></div>";
  }

  // running says how long a task in progress has run against its estimate.
  function running(task) {
    if (!task.started_at) return esc(t("task.state.wip"));
    const ran = Math.max(0, Math.round((Date.now() - Date.parse(task.started_at)) / 60000));
    const over = task.estimate_minutes && ran > task.estimate_minutes;
    const line = task.estimate_minutes ? t("task.running", { ran: t.dur(ran), est: t.dur(task.estimate_minutes) }) : t("task.runningNoEst", { ran: t.dur(ran) });
    return '<span class="' + (over ? "over" : "") + '">' + esc(line) + "</span>";
  }

  function progressHTML(d) {
    const tasks = d.tasks || [];
    if (!tasks.length) {
      return '<div class="pv"><h3>' + esc(t("progress.noTasks")) + "</h3>" + none(d.resume.phase === "decompose" ? t("progress.decomposing") : t("progress.inReview")) + "</div>";
    }
    const count = (states) => tasks.filter((task) => states.includes(task.state)).length;
    const seg = BOARD.map(([key, label, states]) => [key, t(label).toLocaleLowerCase(t.locale), count(states)]);
    const color = { ready: "ready", wip: "active", waiting: "moot", done: "done" };
    const order = ["done", "wip", "ready", "waiting"].map((k) => seg.find((s) => s[0] === k));
    const left = tasks.filter((task) => task.state !== "done");
    const est = left.reduce((s, task) => s + (task.estimate_minutes || 0), 0);
    const noEst = left.filter((task) => !task.estimate_minutes).length;
    const wip = tasks.filter((task) => task.state === "wip").map((task) => '<li><button class="link" type="button" data-t="' + esc(task.id) + '">' + esc(task.title) + "</button><small>" + running(task) + "</small></li>").join("");
    const leftLine = left.length ? t("progress.left", { est: t.dur(est) }) + (noEst ? ", " + t("progress.noEstimate", { n: noEst }) : "") + "." : t("progress.allDone");
    // One row: the bar and its counts, the estimate and the tasks in
    // progress, the closed-over-time chart; it stacks on a narrow screen.
    return '<div class="pv"><div class="pv-main"><div class="pv-h"><h3>' + t.html("progress.head_html", { done: count(["done"]), n: tasks.length }) + "</h3>" + info("progress", t("progress.about")) + "</div>" +
      '<div class="pbar" role="img" aria-label="' + esc(order.map((s) => t.num(s[2]) + " " + s[1]).join(", ")) + '">' + order.map((s) => (s[2] ? '<i style="flex:' + s[2] + ";background:var(--" + color[s[0]] + ')"></i>' : "")).join("") + "</div>" +
      '<div class="pkey">' + order.map((s) => '<span><i style="background:var(--' + color[s[0]] + ')"></i><b class="num">' + esc(t.num(s[2])) + "</b>&nbsp;" + esc(s[1]) + "</span>").join("") + "</div></div>" +
      '<div class="pv-mid"><p class="note">' + esc(leftLine) + "</p>" +
      (wip ? "<h4>" + esc(t("progress.inProgress")) + '</h4><ul class="wiplist">' + wip + "</ul>" : "") + "</div>" +
      '<div class="pv-chart"><h4>' + esc(t("progress.closedOverTime")) + "</h4>" + closedOverTime(tasks) + "</div></div>";
  }

  // sectionOf finds the export's section for one of a task's source_sections.
  const sectionOf = (d, src) => (d.sections || []).find((s) => s.heading === String(src).replace(/^#+\s*/, "")) || null;

  function taskDetail(d, task, ix) {
    const link = (id) => '<button class="link" type="button" data-t="' + esc(id) + '">' + esc(id) + "</button>";
    const deps = (task.depends_on || []).map((x) => {
      const u = ix.by[x];
      const ok = !u || u.state === "done";
      return '<li><span class="mk" style="color:var(--' + (ok ? "done" : "blocked") + ')">' + (ok ? "✓" : "○") + "</span><span>" + (u ? link(x) + "<small>" + esc(u.title) + "</small>" : "<code>" + esc(x) + "</code>") + "</span></li>";
    }).join("") || '<li class="empty">' + esc(t("task.noDeps")) + "</li>";
    const needs = (ix.dependents[task.id] || []).map((x) => '<li><span class="mk">→</span><span>' + link(x) + "<small>" + esc(word(TASK_LABEL, ix.by[x].state)) + "</small></span></li>").join("") ||
      '<li class="empty">' + esc(t("task.noDependents")) + "</li>";
    const shas = task.commit_shas || (task.commit_sha ? [task.commit_sha] : []);
    const dt = (key) => "<dt>" + esc(t(key)) + "</dt>";
    let time;
    if (task.state === "done") {
      time = dt(tk("task.f.closed")) + "<dd>" + esc(task.closed_at ? ago(task.closed_at) : t("task.state.done")) + (shas.length ? ", " + esc(t("task.commits", { n: shas.length })) + " " + shas.map((s) => "<code>" + esc(s) + "</code>").join(" ") : "") + "</dd>" +
        dt(tk("task.f.evidence")) + '<dd class="ev">' + esc(task.closed_reason || t("task.noEvidence")) + "</dd>";
    } else if (task.state === "wip") {
      time = dt(tk("task.f.progress")) + "<dd>" + running(task) + "</dd>";
    } else {
      time = dt(tk("task.f.estimate")) + "<dd>" + esc(task.estimate_minutes ? t.dur(task.estimate_minutes) : t("task.noEstimate")) + "</dd>" + (task.waits_on && task.waits_on.length ? dt(tk("task.f.waitsOn")) + "<dd>" + esc(task.waits_on.join(", ")) + "</dd>" : "");
    }
    const cmd = task.state === "ready" ? "tp claim " + task.id : task.state === "wip" ? "tp done " + task.id + ' "<' + t("task.evidenceSlot") + '>"' : "";
    const acc = String(task.acceptance || "").split("\n").map((l) => l.replace(/^- /, "").trim()).filter(Boolean);
    const src = (task.source_sections || []).map((s) => {
      const sec = sectionOf(d, s);
      const p = sec && sec.paragraphs && sec.paragraphs[0];
      return '<figure class="excerpt"><figcaption>' + (sec ? '<button type="button" class="link" data-goto="' + esc(secKey(sec)) + '">' + esc(sec.anchor + " " + secTitle(sec)) + "</button>" : esc(String(s).replace(/^#+\s*/, ""))) + "</figcaption>" +
        (p ? "<blockquote>" + esc(p.text) + "</blockquote>" : "") + "</figure>";
    }).join("");
    // The drawer's two columns, as an epic's: what the task is and must do,
    // then what it hangs on and where it comes from, side by side when wide.
    return '<div class="dmain"><div class="td-head"><div><span class="stat" style="color:var(--' + (TASK_COLOR[task.state] || "muted") + ')">' + (TASK_MARK[task.state] || "") + esc(word(TASK_LABEL, task.state)) + "</span>" +
      "<h3>" + esc(task.title) + '</h3><code class="tid">' + esc(task.id) + "</code></div></div>" +
      "<dl>" + time + "</dl>" +
      (cmd ? '<div class="cmdline"><span class="sum">' + esc(task.state === "ready" ? t("task.nextClaim") : t("task.nextDone")) + "</span>" + copyCmd(cmd) + "</div>" : "") +
      (task.state === "waits_on_epic" ? '<p class="opnote">' + t.html("task.epicWaits_html", { epic: d.epic || "" }) + "</p>" : "") +
      (task.state === "held" ? '<p class="opnote">' + esc(t("task.heldNote", { why: task.waiting || "" })) + "</p>" : "") +
      "<div><h4>" + esc(t("task.acceptance")) + '</h4><ul class="deps">' + acc.map((a) => '<li><span class="mk">–</span><span>' + esc(a) + "</span></li>").join("") + "</ul></div></div>" +
      '<div class="dside"><div class="two-col"><div><h4>' + esc(t("task.dependsOn")) + '</h4><ul class="deps">' + deps + "</ul></div><div><h4>" + esc(t("task.neededBy")) + '</h4><ul class="deps">' + needs + "</ul></div></div>" +
      (src ? "<div><h4>" + esc(t("task.fromSpec")) + "</h4>" + src + "</div>" : "") + "</div>";
  }

  // stagesHTML is the Tasks view's body in the view picked: Board, Steps,
  // the graph, or Map, the epic map's card over the tasks.
  function stagesHTML(d, ix) {
    return work.tview === "board" ? boardHTML(d, ix) : graphHTML(d, work.tview === "map" ? "tm-slot" : "tg-slot");
  }

  function drawTasks(d) {
    const ix = taskIndex(d);
    if (work.task && !ix.by[work.task]) work.task = null;
    const focused = document.activeElement && document.activeElement.closest && document.activeElement.closest("#sv-tasks [data-t]");
    const tasks = d.tasks || [];
    const tview = (v, key) => '<button type="button" data-tview="' + v + '" aria-pressed="' + (work.tview === v) + '">' + esc(t(key)) + "</button>";
    const sec = work.sec !== null ? (d.sections || []).find((s) => secKey(s) === work.sec) : null;
    if (!sec) work.sec = null;
    work.secIds = sec ? new Set(tasksBySection(d)[work.sec] || []) : null;
    const chip = sec ? '<span class="secchip">' + esc(t("tasks.fromSection", { n: work.secIds.size })) + ' <button type="button" class="link" data-goto="' + esc(work.sec) + '">' + esc(sec.anchor + " " + secTitle(sec)) + "</button>" +
      '<button type="button" class="key secx" data-secclear aria-label="' + esc(t("tasks.showAll")) + '"></button></span>' : "";
    // The summary is a strip above the panel, which takes the full width; a
    // task's detail opens in the drawer (drawDrawer). The Map's card goes
    // home first, so the redraw does not take its canvas with it.
    if (window.tpTaskMap) window.tpTaskMap.park();
    $("sv-tasks").innerHTML = '<section class="panel tstrip" aria-label="' + esc(t("tasks.summary")) + '">' + progressHTML(d) + "</section>" +
      '<section class="panel tpanel"><div class="toolbar"><h2>' + esc(t("spec.view.tasks")) + " " + info("tasks", t("spec.view.tasks")) + "</h2>" + chip + '<span class="spacer"></span>' +
      '<div class="seg" role="group" aria-label="' + esc(t("tasks.view")) + '">' + tview("steps", tk("tasks.steps")) + tview("map", tk("tasks.map")) + tview("board", tk("tasks.board")) + "</div></div>" +
      '<div class="stages ' + (work.tview === "board" ? "board" : "graph") + '" id="stages">' + (tasks.length ? stagesHTML(d, ix) : none(t("progress.noTasks"))) + "</div>" +
      // The Map's card draws its own legend, the epic map's.
      (work.tview === "map" ? "" : '<div class="legend">' + ["ready", "wip", "waits_on_task", "waits_on_epic", "held", "done"].map((s) => '<span><i class="lg" data-s="' + s + '"></i>' + esc(word(TASK_LABEL, s)) + "</span>").join("") + "</div>") + "</section>";
    if (work.tview === "steps" && tasks.length && window.tpTaskGraph) window.tpTaskGraph.show(d, work.task);
    if (work.tview === "map" && tasks.length && window.tpTaskMap) window.tpTaskMap.show($("tm-slot"), d, work.task);
    if (focused) {
      const id = CSS.escape(focused.dataset.t);
      const again = $("sv-tasks").querySelector('.tcard[data-t="' + id + '"], .tglist [data-t="' + id + '"]');
      if (again) again.focus();
    }
    // After the focus above, so an opening drawer takes it to its close.
    drawDrawer();
  }

  // copyKey copies a command: the live region says whether it did, and a
  // copied key shows a check for a moment.
  function copyKey(b) {
    const done = (ok) => {
      $("announce").textContent = "";
      $("announce").textContent = ok ? t("copy.copied") : t("copy.failed");
      if (!ok) return;
      b.classList.add("done");
      setTimeout(() => b.classList.remove("done"), 1500);
    };
    try {
      navigator.clipboard.writeText(b.dataset.copy).then(() => done(true), () => done(false));
    } catch (err) {
      done(false);
    }
  }

  $("sv-tasks").addEventListener("click", (ev) => {
    // A Copy command button is the document delegate's, not a card press.
    if (ev.target.closest(".copy")) return;
    const v = ev.target.closest("[data-tview]");
    const t = ev.target.closest("[data-t]");
    const g = ev.target.closest("[data-goto]");
    if (g) {
      gotoSection(g.dataset.goto);
      return;
    }
    if (ev.target.closest("[data-secclear]")) work.sec = null;
    else if (v) work.tview = v.dataset.tview;
    else if (t) {
      noteOpener();
      work.task = t.classList.contains("tcard") && work.task === t.dataset.t ? null : t.dataset.t;
    } else return;
    drawWork();
  });

  // The open spec follows tp: a pushed list re-reads its export, and a pushed
  // summary redraws its release impact.
  let seenList = null;
  panel(["export-list", "summary"], () => {
    const l = data("export-list");
    if (l !== seenList) {
      seenList = l;
      if (work.path) fetchSpec();
    }
    drawWork();
  });
  $("subnav").addEventListener("click", (ev) => {
    const b = ev.target.closest("[data-view]");
    if (!b) return;
    work.view = b.dataset.view;
    drawWork();
  });
  $("spechead").addEventListener("click", (ev) => {
    if (ev.target.closest("#crumb-specs")) setTab("specs");
  });
  // One delegate copies every Copy command button, wherever it is drawn:
  // the drawer, the operator list, a task, the spec head.
  document.addEventListener("click", (ev) => {
    const b = ev.target.closest && ev.target.closest("[data-copy]");
    if (b) copyKey(b);
  });
  $("work-none").addEventListener("click", (ev) => { if (ev.target.closest("[data-go-specs]")) openSpecs(); });
  function openSpecs() {
    setTab("specs");
    $("specs-q").focus();
    $("specs-q").select();
  }
  $("specs-q").addEventListener("input", (ev) => { specsView.q = ev.target.value; drawSpecs(); });
  $("specs-q").addEventListener("keydown", (ev) => {
    if (ev.key === "Enter") {
      const r = $("specs-body").querySelector(".srow");
      if (r) openSpec(r.dataset.path);
    } else if (ev.key === "ArrowDown") {
      const r = $("specs-body").querySelector(".srow");
      if (r) { ev.preventDefault(); r.focus(); }
    }
  });
  $("phasechips").addEventListener("click", (ev) => {
    const b = ev.target.closest("[data-phase]");
    if (!b) return;
    specsView.phase = b.dataset.phase;
    drawSpecs();
  });
  $("specs-body").addEventListener("click", (ev) => {
    if (ev.target.closest("[data-epic]")) return;
    const r = ev.target.closest(".srow");
    if (r) openSpec(r.dataset.path);
  });
  $("specs-body").addEventListener("keydown", (ev) => {
    const r = ev.target.closest(".srow");
    if (!r) return;
    if (ev.key === "Enter") {
      openSpec(r.dataset.path);
      return;
    }
    if (ev.key !== "ArrowDown" && ev.key !== "ArrowUp") return;
    ev.preventDefault();
    const rows = [...$("specs-body").querySelectorAll(".srow")];
    const i = rows.indexOf(r) + (ev.key === "ArrowDown" ? 1 : -1);
    if (i < 0) $("specs-q").focus();
    else if (rows[i]) rows[i].focus();
  });
  // "/" reaches the filter from anywhere but a field being typed in.
  document.addEventListener("keydown", (ev) => {
    const tag = (ev.target.tagName || "").toLowerCase();
    if (ev.key !== "/" || ev.metaKey || ev.ctrlKey || ev.altKey || tag === "input" || tag === "textarea" || ev.target.isContentEditable) return;
    ev.preventDefault();
    openSpecs();
  });

  TABS.forEach((t) => { $("tab-" + t).addEventListener("click", () => setTab(t)); });

  // ---------- the address (§14) ----------
  // The page's place lives in the address's fragment, so back and forward and
  // a copied link land where the operator was. URL_KEYS names every key: the
  // tab, the spec, its view, the picked task, the selected epic, the
  // milestone the drawer shows (ms), the slice whose graph history is shown
  // and its two compared rounds, the lifecycle's stage filter, the graph
  // card's mode (gv), gate milestone (gm), depth (gd), cross-edge toggle
  // (cross) and search (q), which graph.js writes through
  // tpApp.graphParams (tpPure.graphParams), the Specs tab's phase and
  // filter, and the Tasks view's Steps or Board and the section whose tasks
  // it picks out, sec, a section anchor without its sign. A change of place
  // (tab, spec, view, task, epic, slice, rounds, the graph's mode and gate
  // milestone) adds a history entry; a filter replaces the current one.
  const URL_KEYS = ["tab", "spec", "view", "task", "epic", "q", "phase", "sq", "tview", "slice", "hr", "stage", "sec", "gv", "gm", "gd", "ms", "cross"];
  const PLACE_KEYS = ["tab", "spec", "view", "task", "epic", "ms", "slice", "hr", "gv", "gm"];
  const address = { landed: false, quiet: false, applying: false };

  function placeParams() {
    const p = new URLSearchParams();
    const put = (k, v) => { if (v) p.set(k, v); };
    put("tab", state.tab);
    put("spec", work.path);
    if (work.path) {
      put("view", work.view);
      put("task", work.task);
      put("sec", work.sec);
      if (work.tview !== "steps") put("tview", work.tview);
    }
    put("epic", mapView.selected);
    put("ms", msView.detail);
    put("stage", mapView.stage);
    if (specsView.phase !== "all") put("phase", specsView.phase);
    put("sq", specsView.q);
    put("slice", hist.dir);
    if (hist.dir && hist.pair) put("hr", hist.pair.join("-"));
    if (window.tpApp && window.tpApp.graphParams) window.tpApp.graphParams().forEach(([k, v]) => put(k, v));
    return p;
  }

  // syncURL writes the page's place into the address: a new history entry
  // when the place changed after the page first landed, else in place.
  function syncURL() {
    if (address.applying || state.tab === null) return;
    const next = placeParams();
    const cur = new URLSearchParams(location.hash.slice(1));
    const quiet = address.quiet;
    address.quiet = false;
    if (next.toString() === cur.toString()) return;
    const moved = PLACE_KEYS.some((k) => (next.get(k) || "") !== (cur.get(k) || ""));
    const url = tpPure.addressURL(next.toString());
    if (moved && address.landed && !quiet) history.pushState(null, "", url);
    else history.replaceState(null, "", url);
  }

  // readURL takes the page's place from the address; a spec it names that is
  // not the open one is opened and fetched.
  function readURL() {
    const p = new URLSearchParams(location.hash.slice(1));
    const tab = p.get("tab");
    state.wantTab = TABS.includes(tab) ? tab : null;
    const spec = p.get("spec");
    if ((spec || null) !== work.path) {
      Object.assign(work, { path: spec || null, data: null, error: null });
      state.spec = work.path;
      if (work.path && state.tab !== null) fetchSpec();
    }
    const view = p.get("view");
    work.view = VIEWS.some(([v]) => v === view) ? view : work.data ? defaultView(work.data) : null;
    work.task = p.get("task");
    work.sec = /^\d+(?:\.\d+)*$/.test(p.get("sec") || "") ? p.get("sec") : null;
    work.tview = tpPure.taskView(p.get("tview"));
    mapView.selected = p.get("epic");
    msView.detail = p.get("ms") || null;
    const stage = p.get("stage");
    mapView.stage = STAGES.some(([k]) => k === stage) ? stage : null;
    const phase = p.get("phase");
    specsView.phase = phase === "op" || PHASES.some(([x]) => x === phase) ? phase : "all";
    specsView.q = p.get("sq") || "";
    const slice = p.get("slice") || null;
    const hr = /^(\d+)-(\d+)$/.exec(p.get("hr") || "");
    const pair = hr && Number(hr[1]) >= 1 && Number(hr[1]) < Number(hr[2]) ? [Number(hr[1]), Number(hr[2])] : null;
    if (slice !== hist.dir || String(pair) !== String(hist.pair)) {
      Object.assign(hist, { dir: slice, pair, data: slice === hist.dir ? hist.data : null, pairData: null, error: null, seen: null });
    }
    if (window.tpApp && window.tpApp.readGraphPlace) window.tpApp.readGraphPlace(p);
    $("specs-q").value = specsView.q;
  }

  // tpApp is what graph.js, the graph card, reads from the page: the last
  // payloads, a panel hook, the selection, the marks, the search fold, the
  // lifecycle's stage filter and the address. onSelect, when graph.js sets
  // it, hears every change of selection and whether to centre it;
  // graphParams and readGraphPlace, when it sets them, write and read the
  // card's own address keys.
  window.tpApp = {
    data, panel, markOf, fold, selectEpic, syncURL, viewMenuOpen,
    tr: () => t,
    selected: () => mapView.selected,
    inStage: (e) => !mapView.stage || e.status === mapView.stage,
    stage: () => mapView.stage,
    markText: (m) => tpPure.markText(m, words(MARK_LABEL)),
    markWord: (k) => word(MARK_LABEL, k),
    // pickTask picks a task in the Tasks view, or clears it when it is the
    // picked one; taskWord names a task's state. taskgraph.js reads both.
    pickTask: (id) => {
      noteOpener();
      work.task = id === work.task ? null : id;
      drawWork();
    },
    taskWord: (s) => word(TASK_LABEL, s),
    // The Map (graph.js, makeTaskMap) reads the picked task and picks one
    // without the toggle, keeping focus in its search when asked, and has
    // the open spec's task file laid out by /api/layout.
    pickedTask: () => work.task,
    taskFile: () => work.path,
    selectTask: (id, keepFocus) => {
      noteOpener();
      work.task = id;
      keepFocusOnce = !!keepFocus;
      drawWork();
      keepFocusOnce = false;
    },
    taskSteps: (d) => stepsOf(d, taskIndex(d)),
    // The Graph draws the Steps layout itself: its markup, laid out and
    // measured (stepsBoxes).
    stepsMarkup: (d) => stepsHTML(d, taskIndex(d)),
    stepsBoxes,
    onSelect: null,
    graphNote: null,
    graphParams: null,
    readGraphPlace: null,
  };

  readURL();
  window.addEventListener("popstate", () => {
    address.applying = true;
    readURL();
    if (state.tab !== null) setTab(state.wantTab || (state.graph ? "epics" : "specs"));
    render();
    address.applying = false;
  });

  // The stream: a page that reconnects gets the current state again (§2).
  // It opens once the page's language is loaded, so the first draw is
  // already in it; a language file that cannot load leaves English, and
  // English failing too is said in English, the one text with no file. A
  // hidden tab closes it and a visible one opens a fresh one, which the
  // server answers with the current state first, so the page resyncs.
  const conn = $("conn");
  const connState = (s) => { conn.dataset.state = s; conn.textContent = t(CONN_TEXT[s]); };
  let source = null;
  let langReady = false;
  function openStream() {
    connState("connecting");
    source = new EventSource(STREAM);
    source.addEventListener("open", () => connState("live"));
    source.addEventListener("error", () => connState("lost"));
    EVENTS.forEach((name) => {
      source.addEventListener(name, (ev) => {
        let payload;
        try {
          payload = JSON.parse(ev.data);
        } catch (err) {
          payload = { error: t("err.notJSON", { name, message: err.message }), hint: t("err.notJSONHint") };
        }
        receive(name, payload);
      });
    });
  }
  document.addEventListener("visibilitychange", () => {
    if (!langReady) return;
    const step = tpPure.streamStep(document.hidden, source !== null);
    if (step === "close") {
      source.close();
      source = null;
      connState("paused");
    } else if (step === "open") {
      openStream();
    }
  });
  const lang = tpPure.pickLang(storedLang(), navigator.language);
  loadLang(lang).catch(() => loadLang("en")).catch(() => {
    $("banners").innerHTML = '<div class="banner"><b>The page\'s language file did not load</b><span>Reload the page; if it stays, check that tp dashboard is still running.</span></div>';
  }).then(() => {
    langReady = true;
    if (!document.hidden) openStream();
  });
})();
