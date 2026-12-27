// Syntax check of the page's JavaScript (internal/ui): the inline script of
// index.html and the files in internal/ui/js; a syntax error is named with its
// file and line, and the check fails. Of the page only the guide's Markdown
// functions, the saving of a person and the loading of the views are run (below).
//
//   node scripts/check-js.mjs
import { readFileSync, readdirSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { join } from "node:path";
import vm from "node:vm";

const ui = join(import.meta.dirname, "..", "internal", "ui");
let failed = 0;

// The inline scripts of the page, compiled as classic scripts.
const page = join(ui, "index.html");
const html = readFileSync(page, "utf8");
for (const m of html.matchAll(/<script>([\s\S]*?)<\/script>/g)) {
  const line = html.slice(0, m.index).split("\n").length - 1;
  try {
    new vm.Script(m[1], { filename: page, lineOffset: line });
  } catch (e) {
    console.error(`${page}: ${e.stack.split("\n").slice(0, 3).join("\n")}`);
    failed++;
  }
}

// The script files; Node tells a module by its import and export.
const dir = join(ui, "js");
for (const name of readdirSync(dir).filter((n) => n.endsWith(".js"))) {
  const r = spawnSync(process.execPath, ["--check", join(dir, name)], { encoding: "utf8" });
  if (r.status !== 0) {
    console.error(r.stderr.trim());
    failed++;
  }
}

// The guide as the page renders it (docs/guide): the page's own Markdown
// functions, taken from index.html and run on both languages. No picture may
// stay as text, every picture's file must exist, and a picture indented under
// a numbered step stays in that step, so the numbers go on.
const fn = (name) => {
  const start = html.search(new RegExp(`^function ${name}\\(`, "m"));
  if (start < 0) throw new Error(`index.html has no function ${name}`);
  const end = html.indexOf("\n}\n", start);
  return html.slice(start, end + 2);
};
const escLine = html.match(/^const esc = .*$/m)[0];
const render = new vm.Script(`${escLine}\nconst url = p => p;\n${fn("inline")}\n${fn("markdown")}\n${fn("media")}\nmarkdown`)
  .runInNewContext({});
const guideDir = join(import.meta.dirname, "..", "docs", "guide");
const guideFail = (msg) => { console.error(`guide: ${msg}`); failed++; };
for (const lang of ["de", "en"]) {
  const out = render(readFileSync(join(guideDir, `${lang}.md`), "utf8"));
  for (const m of out.replace(/<pre[\s\S]*?<\/pre>/g, "").matchAll(/!\[[^\]]*\]\([^)]*\)/g)) {
    guideFail(`${lang}.md shows a picture as text: ${m[0].slice(0, 80)}`);
  }
  for (const m of out.matchAll(/src="\/ui\/guide\/(img\/[^"]+)"/g)) {
    try { readFileSync(join(guideDir, m[1])); } catch { guideFail(`${lang}.md shows ${m[1]}, which does not exist`); }
  }
}
const steps = render("1. One\n   ![First](img/a/one.png)\n2. Two");
if (!/^<ol>\n<li>One<figure>[\s\S]*<\/figure><\/li>\n<li>Two<\/li>\n<\/ol>$/.test(steps)) {
  guideFail(`a picture under a step breaks the list: ${steps}`);
}

// Saving the persons list keeps what its form does not show (the voice
// threshold of the person's card) and takes the form's fields, an empty one
// removed.
const personEntry = new vm.Script(`${fn("personEntry")}\npersonEntry`).runInNewContext({});
const entry = personEntry(
  { entity: "person.ben", voice_threshold: 0.62, channels: ["notify.a"], alone_is_me: true },
  { channels: [], accept_from: "persons", alone_is_me: false, calendars: ["calendar.ben"] },
);
const want = { entity: "person.ben", voice_threshold: 0.62, accept_from: "persons", calendars: ["calendar.ben"] };
if (JSON.stringify(entry, Object.keys(want).sort()) !== JSON.stringify(want, Object.keys(want).sort())
  || Object.keys(entry).length !== Object.keys(want).length) {
  console.error(`persons: saving the list changes a person's entry wrongly: ${JSON.stringify(entry)}`);
  failed++;
}

// A view's answer that comes after its tab was left (issue 27): neither the
// answer nor its error is shown in the tab opened meanwhile. Every view that
// draws after a request is run on a stand-in page, the tab changed at each of
// its requests, answered or failed; called with another tab open, as after an
// action, it draws nothing; and with the tab kept it draws its answer.
const asyncFn = (name) => {
  const start = html.search(new RegExp(`^(async )?function ${name}\\(`, "m"));
  if (start < 0) throw new Error(`index.html has no function ${name}`);
  return html.slice(start, html.indexOf("\n}\n", start) + 2);
};
const lists = ["runs", "connections", "memories", "items", "bots", "planning", "plans", "unplaced"];
const answer = () => ({ ...Object.fromEntries(lists.map((k) => [k, []])), person: "ben", facts: [], talking_points: [], supported: true,
  line: true, persons: [], can_compact: true, text: () => Promise.resolve("# Guide") });
async function open(view, { args = [], change = -1, fail = false, elsewhere = false }) {
  const OTHER = "the tab opened meanwhile";
  const said = [];
  const waiting = [];
  const place = (inner) => ({ innerHTML: inner, isConnected: true, parts: {}, insertAdjacentHTML(_, h) { this.innerHTML += h; } });
  let page = place("");
  const part = () => ({ innerHTML: "", insertAdjacentHTML() {}, scrollIntoView() {}, remove() {} });
  // An element is there when the open view drew its id.
  const find = (sel) => {
    if (sel === "#view") return page;
    const id = sel.match(/^#([\w-]+)/)?.[1];
    return id && page.innerHTML.includes(`id="${id}"`) ? (page.parts[sel] ??= part()) : null;
  };
  const request = () => new Promise((ok, no) => { waiting.push({ ok, no }); });
  const own = { me: null, meAnchor: "", guideAt: null, runTimer: null, planTimer: null, planShown: "", characterModels: null, cardNotify: [], cardOwn: [],
    embedded: true, isAdmin: true, openOnly: false, messagePage: 0, lang: "de", HA_BASE: "", config: {}, cardPerson: "ben",
    tab: elsewhere ? "schedules" : view.tab, $: find, api: request, haApi: request, fetch: request, message: (m) => said.push(m),
    setTimeout: () => 0, clearTimeout: () => {}, // the next round of a view that follows itself is not run
    document: { querySelector: () => null, getElementById: () => null }, openIds: () => new Set(), peopleList: () => [], managed: () => true,
    val: () => undefined, list: () => [], T: new Proxy({}, { get: (_, k) => Object.assign(() => String(k), { toString: () => String(k) }) }) };
  // What a view uses besides these (its little builders of HTML) gives an empty text.
  const scope = new Proxy(own, { has: () => true, get: (o, k) => k === Symbol.unscopables ? undefined : k in o ? o[k] : k in globalThis ? globalThis[k] : () => "" });
  const code = ["opened", "whoAmI", "urgentCard", "personsView", "personList", "personCard", ...view.uses ?? [], view.fn].map(asyncFn).join("\n");
  const run = new Function("scope", `with (scope) { ${code}\nreturn ${view.fn}; }`)(scope);
  if (elsewhere) page.innerHTML = OTHER;
  const settle = () => new Promise((r) => { setImmediate(r); }); // every promise that can go on has gone on
  const thrown = Promise.resolve(run(...args)).catch((e) => { said.push(`thrown: ${e.message}`); });
  let requests = 0;
  for (await settle(); waiting.length; await settle()) {
    if (requests === change) {
      page.isConnected = false;
      page = place(OTHER);
      own.tab = "schedules";
    }
    for (const w of waiting.splice(0)) fail && requests === change ? w.no(new Error("failed")) : w.ok(answer());
    requests++;
  }
  await thrown;
  return { requests, said, text: page.innerHTML, drawn: page.innerHTML + Object.values(page.parts).map((x) => x.innerHTML).join(""), clean: page.innerHTML === OTHER };
}
const loaders = [
  { tab: "messages", fn: "messages" }, { tab: "connections", fn: "connections" }, { tab: "characters", fn: "characters" },
  { tab: "me", fn: "mine" }, { tab: "person", fn: "personTab" }, { tab: "persons", fn: "persons" }, { tab: "rooms", fn: "haSettings", args: ["satellites"] },
  { tab: "memory", fn: "memory" }, { tab: "agents", fn: "agents" }, { tab: "plans", fn: "plans" }, { tab: "tasks", fn: "tasks" },
  { tab: "diagnose", fn: "diagnose" }, { tab: "guide", fn: "guide" },
];
const lateFail = (view, what, r) => { console.error(`${view.fn}: ${what}: ${JSON.stringify(r)}`.slice(0, 600)); failed++; };
for (const view of loaders) {
  const args = view.args;
  const stay = await open(view, { args });
  if (stay.said.length || stay.requests === 0 || stay.drawn === "") lateFail(view, "does not draw its answer", stay);
  for (let change = 0; change < stay.requests; change++) {
    for (const fail of [false, true]) {
      const r = await open(view, { args, change, fail });
      if (!r.clean || r.said.length) lateFail(view, `tab left at request ${change + 1}, ${fail ? "failed" : "answered"}, shows in the new tab`, r);
    }
  }
  const r = await open(view, { args, elsewhere: true });
  if (!r.clean || r.said.length) lateFail(view, "draws over another open tab", r);
}

if (failed) {
  console.error(`${failed} problem(s) in the page scripts or the guide`);
  process.exit(1);
}
console.log("page scripts: syntax ok; guide renders; persons list keeps unshown fields; no late answer in another tab");
