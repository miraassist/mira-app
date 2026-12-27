// Mira's page, the parts built on Lit (docs/spec/overview.md): the start
// page with its cards, the navigation inside a group, the skills and the
// agents at a glance. The older views are still the page's script; they move
// over one by one. The components render into the page itself (no shadow
// DOM), so the page's styles apply, and they use the page's helpers: T (the
// texts), TABS, GROUPS, go, api, isAdmin, tab.
import { LitElement, html, svg, nothing } from "./lit-core.min.js";

class Light extends LitElement {
  createRenderRoot() { return this; }
}

// groupOf is the group a tab belongs to.
const groupOf = id => GROUPS.find(g => g.tabs.includes(id));
// tabsOf are the tabs of a group this visitor may see.
const tabsOf = g => g.tabs.filter(id => TABS.includes(id));

// ---- Navigation -----------------------------------------------------------
// On the start page nothing; in a group the group's head and, below it, the
// way back and the group's tabs. The header holding it stays at the top while
// the page scrolls, and grows compact then (html.scrolled).
// mePartsOf are the parts of the card "Ich", as its links and its tabs.
const mePartsOf = () => [["me-settings", T.card_settings], ["voice", T.voice_title], ["me-messages", T.me_messages], ["me-memory", T.me_memory]];

class MiraNav extends Light {
  static properties = { tab: {} };
  // updated measures the title's width, where the compact head puts the
  // subtitle beside it (--tw; the title is set once, scaled by transform).
  updated() {
    const h1 = this.querySelector(".page-head h1"), head = this.querySelector(".page-head");
    if (h1 && head) head.style.setProperty("--tw", h1.offsetWidth + "px");
  }
  render() {
    // The start page has its own head (MiraHome); the bar is hidden there.
    if (!this.tab || this.tab === "home") return html`<span class="group-title">${T.tab_home}</span>`;
    // The card "Ich" is a group of its own: the person's name and its parts,
    // which jump to their place on the card.
    if (this.tab === "me") return this.head(avatar(me && (me.name || me.person)), (me && (me.name || me.person)) || T.me_title, T.subtitle_me,
      mePartsOf().map(([id, label]) => html`
        <button @click=${() => { const el = document.getElementById(id); if (el) el.scrollIntoView({ block: "start" }); }}>${label}</button>`));
    // A person's card belongs to the people.
    const group = groupOf(this.tab === "person" ? "persons" : this.tab);
    if (!group) return this.head("person", T.tab_home, "", []);
    const tabs = tabsOf(group);
    // A person's page shows the person: their picture and name.
    const person = this.tab === "person";
    return this.head(person ? avatar(personNameOf(cardPerson), personEntityOf(cardPerson)) : group.id,
      person ? personNameOf(cardPerson) : T["group_" + group.id], T["subtitle_" + group.id], tabs.length > 1 ? tabs.map(id => html`
      <button class=${id === this.tab || (id === "persons" && this.tab === "person") ? "active" : ""} @click=${() => go(id)}>${T["tab_" + id]}</button>`) : []);
  }
  // head is the way back, the group's icon, name and subtitle, and its pages
  // as a switch.
  head(icon, title, subtitle, buttons) {
    return html`
      <div class="page-head">${typeof icon === "string" ? html`<span class="category-icon">${homeIcon(icon)}</span>`
        : html`<span class="category-icon avatar">${icon}</span>`}
        <div class="page-title"><h1>${title}</h1>${subtitle ? html`<p class="sub">${subtitle}</p><p class="sub-inline" aria-hidden="true">${subtitle}</p>` : nothing}</div></div>
      <div class="nav-row"><button class="back" @click=${() => go("home")}>← ${T.tab_home}</button>
        ${buttons.length ? html`<div class="tabs">${buttons}</div>` : nothing}</div>`;
  }
}
customElements.define("mira-nav", MiraNav);

// homeIcon is the line icon of a group card, or of the card "Ich".
const homeIcon = kind => svg`<svg class="mira-icon" viewBox="0 0 24 24" aria-hidden="true">${
  kind === "daily" ? svg`<path d="m3 10 9-7 9 7v10H3Z"/><path d="M9 20v-7h6v7"/>` :
  kind === "setup" ? svg`<path d="M3 6h18M3 12h18M3 18h18"/><circle cx="8" cy="6" r="2"/><circle cx="16" cy="12" r="2"/><circle cx="9" cy="18" r="2"/>` :
  kind === "abilities" ? svg`<path d="m12 3 2.5 6.5L21 12l-6.5 2.5L12 21l-2.5-6.5L3 12l6.5-2.5Z"/>` :
  kind === "person" ? svg`<circle cx="12" cy="8" r="4"/><path d="M4 21v-2a8 8 0 0 1 16 0v2"/>` :
  svg`<path d="M12 5c-3-2-6-2-9-1v15c3-1 6-1 9 1 3-2 6-2 9-1V4c-3-1-6-1-9 1ZM12 5v15"/>`
}</svg>`;

// avatar is the picture of whoever is logged in, as Home Assistant's sidebar
// shows it: their person's entity_picture (Home Assistant serves it itself),
// else their initials.
// With an entity it is that person's (the persons' pages).
function avatar(name, entity = "") {
  const h = hass(), id = h && h.user && h.user.id;
  const person = entity ? null : id ? Object.values(h.states || {}).find(s => s.entity_id.startsWith("person.") && s.attributes.user_id === id) : null;
  const picture = entity ? personPicture(entity) : person && person.attributes.entity_picture;
  if (picture) return html`<img src=${picture} alt="">`;
  return html`<span class="initials">${initialsOf(name)}</span>`;
}

// ---- Start page -----------------------------------------------------------
// A card per group with a short state; a click opens the group's first tab.
class MiraHome extends Light {
  static properties = { facts: { state: true } };
  constructor() { super(); this.facts = {}; }
  connectedCallback() { super.connectedCallback(); this.load(); }
  async load() {
    const facts = {};
    const tries = [
      ["plans", async () => (await api("GET", "/v1/ui/plans")).plans || []],
      // Who looks: their own card, with their voice, their settings and how
      // much Mira keeps for them.
      ["me", async () => {
        const m = await api("GET", "/v1/ui/me");
        if (!m.person) return m;
        const tries = [];
        if (m.voice) tries.push(api("GET", `/v1/ui/voice/${encodeURIComponent(m.person)}`).then(v => { m.samples = v.samples || 0; }));
        if (embedded) tries.push(haApi("GET", `${HA_BASE}/settings/me`).then(d => { m.settings = d.settings || {}; }));
        tries.push(api("GET", "/v1/ui/memory").then(d => {
          const mine = (d.memories || []).find(x => x.owner === m.person);
          m.memories = mine ? (mine.facts || []).length : 0;
        }));
        tries.push(api("GET", "/v1/ui/messages?open=1&mine=1").then(d => { m.messages = (d.items || []).length; }));
        await Promise.allSettled(tries);
        return m;
      }],
    ];
    // Getting to know: whether it is on, and whether whoever looks may switch it
    // (docs/spec/getting-to-know.md, decision 1).
    tries.push(["gtk", async () => {
      const d = await api("GET", "/v1/ui/memory");
      return { on: !!d.getting_to_know, can: !!d.can_switch_getting_to_know };
    }]);
    // The house's messages for everyone, all of them for admins.
    tries.push(["messages", async () => {
      const r = await api("GET", "/v1/ui/messages?open=1");
      facts.phone = r.phone; // what waits on the answering machine, if anything
      return r.items || [];
    }]);
    if (isAdmin) {
      // The usage reports: asked once, of admins (docs/spec/usage-reports.md,
      // decision 7).
      tries.push(["usage", async () => await api("GET", "/v1/ui/usage")]);
      // The bulletins that apply to the house (docs/spec/bulletins.md, step 8).
      tries.push(["bulletins", async () => await api("GET", `/v1/ui/bulletins?lang=${encodeURIComponent(lang)}`)]);
      tries.push(
        ["tasks", async () => { const r = await api("GET", "/v1/ui/tasks"); return r.items || r.tasks || []; }],
        ["catalog", async () => await api("GET", "/v1/ui/catalog")]);
    }
    // The guide's keys, for a few of its chapters as a teaser; the guide is for everyone.
    tries.push(["guideKeys", async () => guideKeys(await (await fetch(url("/ui/guide/" + lang))).text())]);
    await Promise.all(tries.map(async ([k, f]) => { try { facts[k] = await f(); } catch (e) { /* the card stays without */ } }));
    this.facts = facts;
  }
  lines(group) {
    const f = this.facts, out = [];
    switch (group) {
      case "daily":
        if (f.messages) out.push(f.messages.length ? T.home_messages(f.messages.length) : T.home_no_messages);
        if (f.phone) out.push(f.phone.url
          ? html`<a href=${f.phone.url} target="_blank" rel="noopener">${T.phone_line(f.phone.messages, f.phone.missed)}</a>`
          : T.phone_line(f.phone.messages, f.phone.missed));
        if (f.plans) out.push(f.plans.length ? T.home_plans(f.plans.length) : T.home_no_plans);
        if (f.tasks) out.push(T.home_tasks(f.tasks.length));
        break;
      case "setup": {
        const v = name => (config[name] || {}).value;
        const count = x => (x && typeof x === "object" ? Object.keys(x).length : 0);
        if (v("satellites")) out.push(T.home_satellites(count(v("satellites"))));
        if (v("persons")) out.push(T.home_persons(count(v("persons"))));
        const q = (v("notifier") || {}).quiet_hours;
        if (q && q.from && q.to) out.push(T.home_quiet(q.from, q.to));
        break;
      }
      case "abilities":
        if (f.catalog) {
          const by = s => f.catalog.skills.filter(x => x.state === s).length;
          out.push(T.home_skills(by("active"), f.catalog.agents.length));
          const failed = (f.catalog.models || []).filter(m => m.last_failed && (!m.last_ok || m.last_failed > m.last_ok)).length;
          out.push(failed ? html`<span class="warn">${T.home_models(f.catalog.models.length, failed)}</span>` : T.home_models((f.catalog.models || []).length, 0));
          if (by("problem")) out.push(html`<span class="warn">${T.home_problems(by("problem"))}</span>`);
          if (by("available")) out.push(T.home_available(by("available")));
          const broken = (f.catalog.hooks || []).filter(h => h.problem).length;
          if (broken) out.push(html`<span class="warn">${T.home_hook_problems(broken)}</span>`);
        }
        break;
    }
    return out;
  }
  // me is the card of whoever looks, when Home Assistant links a person to
  // their login, as a bar above the groups: a click opens it.
  me() {
    const m = this.facts.me;
    if (!m || !m.person) return nothing;
    const parts = mePartsOf();
    return html`<section class="card home-person" role="button" tabindex="0"
      @click=${() => go("me")} @keydown=${e => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); go("me"); } }}>
      <span class="personal-icon">${avatar(m.name || m.person)}</span>
      <div><h2>${m.name || m.person}</h2><p class="home-pages">${parts.map(([id, label]) => this.link(label, () => goMe(id)))}</p></div>
      <div class="home-facts">
        ${m.memories !== undefined ? html`<p class="home-line">${T.home_memories(m.memories)}</p>` : nothing}
        ${m.messages !== undefined ? html`<p class="home-line">${T.home_mine_messages(m.messages)}</p>` : nothing}
        ${m.voice && m.samples !== undefined ? html`<p class="home-line">${m.samples ? T.home_voice_on(m.samples) : T.home_voice_off}</p>` : nothing}
        ${this.gtk() === nothing && this.facts.gtk ? html`<p class="home-line">${this.facts.gtk.on ? T.gtk_state_on : T.gtk_state_off}</p>` : nothing}
      </div>
      ${this.gtk()}
    </section>`;
  }
  // gtk is the switch of getting to know for whoever may switch it, in the
  // card "Ich" (docs/spec/getting-to-know.md, decision 1): a click on it does
  // not open the card.
  gtk() {
    const g = this.facts.gtk;
    if (!g || !g.can) return nothing;
    const stop = e => e.stopPropagation();
    return html`<div class="home-gtk" @click=${stop} @keydown=${stop}>
      <label class="checkline"><input type="checkbox" .checked=${g.on} @change=${e => this.saveGtk(e.target)}> <b>${T.gtk_on}</b></label>
      <p class="hint">${T.gtk_home_hint}</p></div>`;
  }
  async saveGtk(box) {
    await gettingToKnowSave(box);
    this.facts = { ...this.facts, gtk: { ...this.facts.gtk, on: box.checked } };
  }
  // gtkAlone is the switch in a green box of its own for an admin who has no
  // card "Ich" (no person linked to their login).
  gtkAlone() {
    const m = this.facts.me;
    if ((m && m.person) || this.gtk() === nothing) return nothing;
    return html`<section class="card home-person home-gtk-alone"><div><h2>${T.gtk_title}</h2>${this.gtk()}</div></section>`;
  }
  // bulletins are the news that apply to the house, for admins, below the
  // card "Ich" (docs/spec/bulletins.md, step 8): above them the versions
  // that run here, so the admin sees what they have; a security bulletin is
  // marked and stays, any other has a cross that dismisses it.
  bulletins() {
    const r = this.facts.bulletins || {};
    const list = r.bulletins || [];
    if (!list.length) return nothing;
    const dismiss = async id => {
      try {
        this.facts = { ...this.facts, bulletins: await api("POST", "/v1/ui/bulletins/dismiss", { id }) };
      } catch (e) { message(e.message, false); }
    };
    const v = r.versions || {};
    const names = [["service", r.runs_as_app ? T.bulletin_service_app : T.bulletin_service], ["integration", T.bulletin_integration],
      ["fritz", "Mira FRITZ!Box"], ["speaker_id", "speaker-id"]];
    const parts = names.filter(([k]) => v[k]).map(([k, name]) => html`<span class="bulletin-version">${name} <b>${v[k]}</b></span>`);
    return html`${parts.length ? html`<p class="bulletin-versions">${T.bulletin_versions} ${parts}</p>` : nothing}
      ${list.map(b => html`<section class="card bulletin tone-${b.tone}" data-bulletin=${b.id}><div>
      <h3>${b.kind === "security" ? html`<span class="bulletin-mark">${T.bulletin_security}</span>` : nothing}${b.title}</h3>
      <p>${b.text}</p>
      ${b.link ? html`<a href=${b.link} target="_blank" rel="noopener noreferrer">${T.bulletin_more}</a>` : nothing}</div>
      ${b.dismissable ? html`<button class="bulletin-close" title=${T.bulletin_dismiss} aria-label=${T.bulletin_dismiss} @click=${() => dismiss(b.id)}>×</button>` : nothing}
    </section>`)}`;
  }
  // usageAsk is the question of the usage reports, once, for admins, until
  // it is answered (docs/spec/usage-reports.md, decision 7).
  usageAsk() {
    const u = this.facts.usage;
    if (!u || u.asked) return nothing;
    const answer = async send => {
      try { this.facts = { ...this.facts, usage: await usageSave(send) }; } catch (e) { /* usageSave said why */ }
    };
    return html`<section class="card home-person home-gtk-alone home-usage"><div><h2>${T.usage_title}</h2>
      <p>${T.usage_ask}</p>
      <details><summary>${T.usage_what}</summary><pre class="usage-report">${JSON.stringify(u.report || {}, null, 2)}</pre></details>
      <div class="actions left"><button class="primary" @click=${() => answer(true)}>${T.usage_yes}</button>
        <button class="secondary" @click=${() => answer(false)}>${T.usage_no}</button></div></div></section>`;
  }
  // render is the page's head (logo, greeting), the card "Ich" as a bar, the
  // group cards with an icon each and a foot.
  render() {
    const m = this.facts.me;
    const name = m && m.person ? (m.name || m.person) : "";
    const open = g => go(tabsOf(g)[0]);
    return html`
      <div class="mira-brand">
        <div class="mira-brand-name"><img src=${url("/ui/icon.png")} alt="Mira">
          <div><div class="mira-eyebrow">${T.home_eyebrow}</div><h1>Mira Assist<span>.</span></h1></div></div>
      </div>
      <div class="mira-welcome"><h2>${this.greeting(name)}</h2><p>${this.today()}</p></div>
      ${this.me()}
      ${this.gtkAlone()}
      ${this.bulletins()}
      ${this.usageAsk()}
      <div class="mira-label"><span>${T.home_label}</span><span>${T.home_label_side}</span></div>
      <div class="home-grid">${GROUPS.filter(g => tabsOf(g).length).map(g => html`
        <section class="card home-card" data-group=${g.id} role="button" tabindex="0"
          @click=${() => open(g)} @keydown=${e => { if (e.target === e.currentTarget && (e.key === "Enter" || e.key === " ")) { e.preventDefault(); open(g); } }}>
          <div class="home-card-top"><span class="category-icon">${homeIcon(g.id)}</span>
            <a href=${"#" + tabsOf(g)[0]} class="home-arrow" aria-label=${T["group_" + g.id]}
              @click=${e => { e.preventDefault(); e.stopPropagation(); open(g); }} @keydown=${e => e.stopPropagation()}>↗</a></div>
          <h2>${T["group_" + g.id]}</h2><p class="home-subtitle">${T["subtitle_" + g.id]}</p>
          ${g.id === "help" ? this.chapters() : html`<p class="home-pages">${tabsOf(g).map(id => this.link(T["tab_" + id], () => go(id)))}</p>`}
          <div class="home-facts">${g.id === "help" ? html`<p class="home-line">${T.home_help_line}</p>` : this.lines(g.id).map(l => html`<p class="home-line">${l}</p>`)}</div>
        </section>`)}</div>
      <footer class="mira-footer"><span>${T.home_footer}</span><span>${this.versions()}<a href="https://mira-assist.com" target="_blank" rel="noopener">Mira Assist</a></span></footer>`;
  }
  // versions are the service's and, inside Home Assistant, the integration's.
  versions() {
    const v = document.querySelector('meta[name="mira-versions"]').dataset;
    const parts = [`${T.footer_service} ${v.service}`];
    if (v.integration) parts.push(`${T.footer_integration} ${v.integration}`);
    return parts.join(" · ") + " · ";
  }
  // greeting greets by the time of day.
  greeting(name) {
    const h = new Date().getHours();
    const part = h >= 5 && h < 11 ? "morning" : h >= 11 && h < 17 ? "day" : h >= 17 && h < 22 ? "evening" : "night";
    return T["greet_" + part](name);
  }
  // today says in a line what is there for whoever looks: messages to them,
  // running plans, or that all is quiet; nothing until the facts are read.
  today() {
    const f = this.facts;
    if (!Object.keys(f).length) return "";
    const out = [], plans = (f.plans || []).filter(p => !p.finished);
    if (f.me && f.me.messages) out.push(T.greet_messages(f.me.messages));
    if (plans.length === 1) {
      const r = (plans[0].request || "").trim();
      out.push(T.greet_plan(r.length > 50 ? r.slice(0, 49) + "…" : r));
    } else if (plans.length) out.push(T.greet_plans(plans.length));
    return out.length ? out.join(" ") : T.greet_quiet;
  }
  // link opens a page of the card, not the card's first one.
  link(text, open) {
    return html`<a href="#" @click=${e => { e.preventDefault(); e.stopPropagation(); open(); }}
      @keydown=${e => e.stopPropagation()}>${text}</a>`;
  }
  // chapters are three of the guide's chapters by a short name, each a link
  // into the guide, where the other cards name their pages.
  // The tab Diagnose follows them, for admins: inside the guide its tab is
  // out of sight once the page is scrolled (docs/spec/diagnostics.md).
  chapters() {
    const keys = this.facts.guideKeys || [];
    return html`<p class="home-pages">${HOME_CHAPTERS.map(key =>
      keys.includes(key) ? this.link(T.home_chapter_names[key], () => openGuideAbout(key)) : nothing)}${TABS.includes("diagnose") ? this.link(T.tab_diagnose, () => go("diagnose")) : nothing}</p>`;
  }
}
customElements.define("mira-home", MiraHome);

// ---- Catalog --------------------------------------------------------------
// The skills and agents as Mira loaded them, read once per view.
let catalogLoad = null;
const catalog = (fresh = false) => {
  if (fresh || !catalogLoad) catalogLoad = api("GET", "/v1/ui/catalog");
  return catalogLoad;
};
// chapterOf is a link into the guide at the skill's chapter (its key,
// metadata.mira.chapter, with the heading's title the service found in the
// guide shown in the page's language), or nothing.
const chapterOf = s => {
  if (!s.chapter) return nothing;
  return html`<a href="#guide" @click=${e => { e.preventDefault(); e.stopPropagation(); openGuideAbout(s.chapter); }}>${s.chapter_title}</a>`;
};
// ---- Card lists -------------------------------------------------------------
// The pages under a group show their entries as cards (the draft for the
// agents' page, 2026-10-30): a head with the count, groups with a label, and
// each entry a card that opens.
// listHead is a list's title with its count, a line under it, and a button.
const listHead = (title, count, hint, button = nothing) => html`<div class="list-head"><div>
  <h2>${title}${count === undefined ? nothing : html`<span class="count">${count}</span>`}</h2>
  ${hint ? html`<p>${hint}</p>` : nothing}</div>${button}</div>`;
// groupLabel names a group of cards, with how many there are.
const groupLabel = (text, count, hint = "") => html`<div class="group-label"><span>${text}</span><span>${count}</span></div>
  ${hint ? html`<p class="hint group-hint">${hint}</p>` : nothing}`;
// itemIcon is the line icon of a card by its kind.
const itemIcon = kind => svg`<svg class="mira-icon" viewBox="0 0 24 24" aria-hidden="true">${
  kind === "voice" ? svg`<path d="M4 9v6m4-10v14m4-17v20m4-17v14m4-10v6"/>` :
  kind === "agent" ? svg`<rect x="4" y="7" width="16" height="13" rx="3"/><path d="M12 7V3M8 12v2m8-2v2M9 17h6"/>` :
  kind === "model" ? svg`<path d="M9 18h6m-5 3h4M12 3a6 6 0 0 0-3.8 10.6c.6.5.8 1.2.8 1.9V16h6v-.5c0-.7.2-1.4.8-1.9A6 6 0 0 0 12 3Z"/>` :
  kind === "hook" ? svg`<path d="M12 3 4 6v6c0 5 3.5 8 8 9 4.5-1 8-4 8-9V6Z"/><path d="m9 12 2 2 4-4"/>` :
  svg`<path d="m12 3 2.5 6.5L21 12l-6.5 2.5L12 21l-2.5-6.5L3 12l6.5-2.5Z"/>`
}</svg>`;
// buttonIcon is the small line icon on a button.
const buttonIcon = kind => svg`<svg class="button-icon" viewBox="0 0 24 24" aria-hidden="true">${
  kind === "save" ? svg`<path d="M5 3h11l3 3v15H5Z"/><path d="M8 3v5h8V3M8 21v-7h8v7"/>` :
  svg`<path d="M7 4v16l13-8Z"/>`
}</svg>`;
// cardItem is an entry as a card: icon, name, a short line and tags in its
// head; body when opened.
// onToggle hears it opened or closed (a card renders its body only when open).
// skillTitle is a skill's display name with its name small beside it
// (docs/spec/i18n.md, decision 3); the name alone when it has none.
const skillTitle = s => s.label ? html`${s.label} <code class="hint">${s.name}</code>` : s.name;
const cardItem = ({ icon, name, short = "", tags = nothing, cls = "", onToggle = null, key = nothing }, body) => html`
  <details class=${"item card-item " + cls} data-key=${key} @toggle=${onToggle ? e => onToggle(e.target.open) : null}>
    <summary><span class="item-icon">${icon}</span><span class="lead"><h3>${name}</h3></span>
      <span class="short clip">${short}</span><span class="item-tags">${tags}</span>
      <span class="chevron" aria-hidden="true">⌄</span></summary>
    <div class="item-body">${body}</div>
  </details>`;
// toggleSwitch is a switch in a card's head: it does not open the card.
const toggleSwitch = (on, label, change, busy = false) => html`<button type="button" role="switch" class="switch"
  aria-checked=${on ? "true" : "false"} aria-label=${label} ?disabled=${busy}
  @click=${e => { e.preventDefault(); e.stopPropagation(); change(!on); }}><span></span></button>`;
// plainCard is an entry as a card that does not open (a skill to switch on,
// one saved but not loaded yet).
const plainCard = ({ icon, name, short = "", tags = nothing }, actions = nothing) => html`
  <div class="item card-item plain"><span class="item-icon">${icon}</span><span class="lead"><h3>${name}</h3></span>
    <span class="short">${short}</span><span class="item-tags">${tags}${actions}</span></div>`;
const badge = (text, ui = false) => html`<span class=${ui ? "badge ui" : "badge"}>${text}</span>`;
const row = (label, value) => value === undefined || value === null || value === "" || (Array.isArray(value) && !value.length)
  ? nothing : html`<tr><th>${label}</th><td>${value}</td></tr>`;
const code = list => list.map((x, i) => html`${i ? ", " : ""}<code>${x}</code>`);

// How Home Assistant starts a job (docs/spec/run-job.md, step 3): the
// action mira.run_job with the skill's and the job's key, to copy.
const runFromHA = (skill, job) => html`<div class="hint">${T.job_from_ha}</div>
  <pre class="run-job">action: mira.run_job
data:
  skill: ${skill}
  job: ${job}</pre>`;

// cronWords says a daily cron expression in words ("täglich 07:00, 12:00");
// anything else stays as it is.
function cronWords(cron) {
  const m = /^(\d+) ([\d,]+) \* \* \*$/.exec(cron.trim());
  if (!m) return html`<code>${cron}</code>`;
  const times = m[2].split(",").map(h => `${h.padStart(2, "0")}:${m[1].padStart(2, "0")}`);
  return `${T.cat_daily} ${times.join(", ")}`;
}

// ---- Editing --------------------------------------------------------------
// Models, agents and skills can be changed (docs/spec/editing.md): the
// page writes mira.yaml and the user's own SKILL.md files; what it saves
// holds after a restart. One dialog serves all three.
let editLoad = null;
const edits = (fresh = false) => {
  if (fresh || !editLoad) editLoad = api("GET", "/v1/ui/edit").then(s => { restartToast(s); return s; }).catch(() => null);
  return editLoad;
};

// restartToast shows, at the bottom and until it is over, that Mira restarts
// by herself 15 s after the last save that needs it, counting down, with
// "Jetzt neu starten"; then that she restarts, until she answers with a later
// start (docs/spec/editing.md, decision 13). The service counts the time; the
// page only shows it.
let restartTick = null, restartWaiting = false;
function restartToast(s) {
  if (!s || !s.restart_at || restartWaiting) return;
  const el = document.getElementById("restart-toast"), at = Date.now() + (s.restart_in || 0) * 1000;
  el.hidden = false;
  clearInterval(restartTick);
  const now = () => { api("POST", "/v1/ui/restart").catch(() => {}); restartBack(s.started); };
  const tick = () => {
    const left = Math.ceil((at - Date.now()) / 1000);
    if (left <= 0) { restartBack(s.started); return; }
    el.innerHTML = `<span>${T.rs_saved(left)}</span><button class="primary" type="button">${T.rs_now}</button>`;
    el.querySelector("button").onclick = now;
  };
  tick();
  restartTick = setInterval(tick, 1000);
}
// restartBack waits until Mira answers again with a later start: while she
// restarts she can tell nothing, so the page asks every 1.5 s, a minute at
// most (the only polling of the page, named in the spec).
async function restartBack(started) {
  clearInterval(restartTick);
  if (restartWaiting) return;
  restartWaiting = true;
  const el = document.getElementById("restart-toast");
  el.hidden = false;
  el.innerHTML = `<span class="spinner"></span><span>${T.ed_restarting}</span>`;
  for (let i = 0; i < 40; i++) {
    await new Promise(r => setTimeout(r, 1500));
    try {
      const s = await api("GET", "/v1/ui/edit");
      if (s.started && s.started !== started) { location.reload(); return; }
    } catch (e) { /* not back yet */ }
  }
  el.innerHTML = `<span>${T.rs_gone}</span>`;
  restartWaiting = false;
}
// The page's older script calls this after a save that needs a restart.
window.miraEdited = () => edited();
// edited tells the pages to read again after a change.
const edited = () => { catalog(true); edits(true); window.dispatchEvent(new Event("mira-edited")); };

// EditPage is a page that offers editing: it knows the edit state and shows
// the restart bar.
class EditPage extends Light {
  static properties = { data: { state: true }, error: { state: true }, ed: { state: true } };
  connectedCallback() {
    super.connectedCallback();
    this.reload = () => this.load(true);
    window.addEventListener("mira-edited", this.reload);
    this.load(true);
  }
  disconnectedCallback() { super.disconnectedCallback(); window.removeEventListener("mira-edited", this.reload); }
  load(fresh) {
    catalog(fresh).then(d => { this.data = d; }, e => { this.error = e.message; });
    edits(fresh).then(s => { this.ed = s; });
  }
  // canEdit: editing is there and the file can be written.
  get canEdit() { return !!(this.ed && !this.ed.read_only); }
  // opener keeps which cards are open: a card renders its editor only then.
  opener(key) {
    this.opened = this.opened || new Set();
    return open => { if (open) this.opened.add(key); else this.opened.delete(key); this.requestUpdate(); };
  }
  isOpen(key) { return !!(this.opened && this.opened.has(key)); }
  // editor is the inline editor of an opened card.
  editor(kind, name, extra = nothing) {
    return html`<mira-editor inline .kind=${kind} .name=${name} .extra=${extra}></mira-editor>`;
  }
  bar() {
    const s = this.ed;
    if (!s) return nothing;
    return html`
      ${s.read_only ? html`<p class="msg warn-box">${T.ed_read_only(s.read_only)}</p>` : nothing}`;
  }
  editButton(kind, name, label = T.ed_edit) {
    return this.canEdit ? html`<button class="secondary" @click=${() => openEditor(kind, name)}>${label}</button>` : nothing;
  }
  // pending are the entries saved since the start, which Mira loads only
  // at the restart: shown so they can be opened again.
  pending(kind, loaded) {
    if (!this.ed) return nothing;
    const names = Object.keys(this.ed[kind] || {}).filter(n => !loaded.includes(n) && !(this.ed[kind][n] || {}).own);
    return names.map(n => plainCard({ icon: itemIcon(kind === "models" ? "model" : "agent"), name: n, tags: badge(T.ed_pending, true) },
      this.editButton(kind === "models" ? "model" : "agent", n)));
  }
}


// openSkill opens the page "Skills" at one skill (from a schedule).
let skillFocus = null;
function openSkill(name) { skillFocus = name; go("skills"); }

class MiraSkills extends EditPage {
  static properties = { ...EditPage.properties, busy: { state: true }, switchError: { state: true },
    setupVals: { state: true }, setupRes: { state: true }, setupBusy: { state: true },
    tryRes: { state: true }, jobForm: { state: true }, jobError: { state: true } };
  constructor() { super(); this.setupVals = {}; this.setupRes = {}; this.setupBusy = null; this.tryRes = {}; this.jobForm = {}; this.jobError = {}; }
  // "Geplante Aufträge" (docs/spec/scheduled-jobs.md): the skill's scheduled
  // jobs with their time, switch, parameters and problem; a form to make one
  // from a template or to change one. A change holds after a restart.
  jobs(s) {
    const form = this.jobForm[s.name], err = this.jobError[s.name];
    const tpl = k => (s.templates || []).find(t => t.key === k);
    // A schedule without a name is shown with the hint, not changed here.
    const unnamed = j => html`<div class="job-line">
        <strong>${j.description || T.sch_unnamed}</strong> · ${cronWords(j.cron)}${j.enabled ? (j.next ? html` · ${T.cat_next} ${j.next}` : nothing) : html` · ${badge(T.sch_off, true)}`}
        ${j.problem ? html`<div class="msg err">${j.problem}</div>` : nothing}
        <div class="hint">${T.sch_no_name}</div></div>`;
    const line = j => {
      if (!j.name) return unnamed(j);
      const t = tpl(j.template);
      const labelOf = k => ((t && t.parameters) || []).find(p => p.name === k)?.label;
      const params = Object.entries(j.params || {}).map(([k, v]) => html` · ${labelOf(k) ? html`${labelOf(k)}:` : html`<code>${k}</code>`} ${v}`);
      return html`<div class="job-line">
        <strong>${j.title || j.name}</strong>${j.title && j.title !== j.name ? html` <code class="hint">${j.name}</code>` : nothing} · ${cronWords(j.cron)}${j.enabled ? (j.next ? html` · ${T.cat_next} ${j.next}` : nothing) : html` · ${badge(T.sch_off, true)}`}
        ${t && t.description ? html`<span class="hint"> · ${t.description}</span>` : nothing}${t && (t.uses || []).length ? html`<span class="hint"> · ${T.job_uses} ${t.uses.join(", ")}</span>` : nothing}${j.model ? html` · ${T.job_model} <code>${j.model}</code>` : nothing}${j.owner ? html`<span class="hint"> · ${j.owner === "alle" ? T.job_for_all : T.job_for + " " + j.owner}</span>` : nothing}${params}
        ${j.problem ? html`<div class="msg err">${j.problem}</div>` : nothing}
        <div class="actions left">
          <button class="secondary" @click=${e => { e.preventDefault(); this.openJob(s, j); }}>${T.sch_change}</button>
          <button class="secondary" ?disabled=${!!j.problem} @click=${e => { e.preventDefault(); this.runJob(s, j); }}>${buttonIcon("run")}${T.sch_run_now}</button>
          <button class="secondary" @click=${e => { e.preventDefault(); this.deleteJob(s, j); }}>${T.job_delete}</button></div></div>`;
    };
    return html`<div class="setup"><h4>${T.job_head}</h4><p class="hint">${T.job_hint}</p>
      ${(s.jobs || []).length ? s.jobs.map(line) : html`<p class="hint">${T.job_none}</p>`}
      ${err ? html`<p class="msg err">${err}</p>` : nothing}
      ${form ? this.jobFormView(s, form) : (s.templates || []).length ? html`<div class="actions left">
        <button class="secondary" @click=${e => { e.preventDefault(); this.openJob(s, null); }}>${T.job_new}</button></div>` : nothing}</div>`;
  }
  openJob(s, j) {
    const t0 = (s.templates || [])[0] || {};
    const f = j ? { old: j.name, name: j.name, template: j.template, time: j.time || "07:00", days: j.days || [0, 1, 2, 3, 4, 5, 6],
        enabled: j.enabled, params: { ...(j.params || {}) }, cron: j.time ? "" : j.cron, model: j.model || "" }
      : { old: "", name: "", template: t0.key || "", time: "07:00", days: [0, 1, 2, 3, 4, 5, 6], enabled: true, params: {}, model: "" };
    this.jobForm = { ...this.jobForm, [s.name]: f };
    this.jobError = { ...this.jobError, [s.name]: null };
  }
  jobFormView(s, f) {
    const set = patch => { this.jobForm = { ...this.jobForm, [s.name]: { ...f, ...patch } }; };
    const t = (s.templates || []).find(x => x.key === f.template);
    const params = t ? t.parameters || [] : Object.keys(f.params).map(k => ({ name: k }));
    const dayBox = d => html`<label class="day"><input type="checkbox" .checked=${f.days.includes(d)}
      @change=${e => set({ days: e.target.checked ? [...f.days, d] : f.days.filter(x => x !== d) })}>${T.sch_days[d]}</label>`;
    const missing = params.some(p => p.required && !(f.params[p.name] || "").trim());
    return html`<div class="setup-entry">
      ${!f.old && (s.templates || []).length > 1 ? html`<label class="setup-field"><span>${T.job_template}</span>
        <select @change=${e => set({ template: e.target.value, params: {} })}>${s.templates.map(x =>
          html`<option value=${x.key} .selected=${x.key === f.template}>${x.label || x.description || x.key}</option>`)}</select></label>` : nothing}
      <label class="setup-field"><span>${T.job_name}</span><input type="text" .value=${f.name} ?disabled=${!!f.old}
        placeholder=${T.job_name_hint} @input=${e => set({ name: e.target.value.trim().toLowerCase() })}></label>
      <label class="setup-field"><span>${T.job_model}</span><select @change=${e => set({ model: e.target.value })}>${opts(
        [["", T.job_model_default], ...((this.data || {}).models || []).map(m => [m.name, m.name])], f.model)}</select></label>
      ${params.map(p => html`<label class="setup-field"><span>${p.label || p.name}${p.required ? " *" : ""}</span>
        <input type="text" .value=${f.params[p.name] || ""} placeholder=${p.description || ""}
          @input=${e => set({ params: { ...f.params, [p.name]: e.target.value } })}></label>`)}
      ${f.cron ? html`<p class="hint">${T.job_cron_only(f.cron)}</p>` : html`<div class="schedule-time">
        <input type="time" .value=${f.time} @input=${e => set({ time: e.target.value })}>${[1, 2, 3, 4, 5, 6, 0].map(dayBox)}</div>`}
      <label class="setup-field"><input type="checkbox" .checked=${f.enabled} @change=${e => set({ enabled: e.target.checked })}>${T.ed_enabled}</label>
      <p class="hint">${T.job_off_runs}</p>
      ${f.old ? runFromHA(s.name, f.old) : nothing}
      <div class="actions left">
        <button class="primary" ?disabled=${!f.name || !f.template || missing || !!f.cron || !f.time || !f.days.length}
          @click=${e => { e.preventDefault(); this.saveJob(s, f); }}>${buttonIcon("save")}${T.ed_save}</button>
        <button class="secondary" @click=${e => { e.preventDefault(); this.jobForm = { ...this.jobForm, [s.name]: null }; }}>${T.ed_cancel}</button></div></div>`;
  }
  async saveJob(s, f) {
    try {
      await api("PUT", "/v1/ui/skills/" + encodeURIComponent(s.name) + "/jobs/" + encodeURIComponent(f.name),
        { template: f.template, time: f.time, days: f.days, enabled: f.enabled, params: f.params, model: f.model || "" });
      this.jobForm = { ...this.jobForm, [s.name]: null };
      edited();
    } catch (err) { this.jobError = { ...this.jobError, [s.name]: err.message }; }
  }
  async deleteJob(s, j) {
    if (!await ask({ text: T.job_delete_confirm(j.name), ok: T.job_delete, danger: true })) return;
    try {
      await api("DELETE", "/v1/ui/skills/" + encodeURIComponent(s.name) + "/jobs/" + encodeURIComponent(j.name));
      edited();
    } catch (err) { this.jobError = { ...this.jobError, [s.name]: err.message }; }
  }
  async runJob(s, j) {
    try {
      await api("POST", "/v1/ui/schedules/" + encodeURIComponent(s.name) + "/" + encodeURIComponent(j.name) + "/run");
      this.jobError = { ...this.jobError, [s.name]: null };
      catalog(true);
    } catch (err) { this.jobError = { ...this.jobError, [s.name]: err.message }; }
  }
  // "Ausprobieren" (docs/spec/api-tools.md, decision 11): a form per
  // Starlark tool from its schema; it shows the answer or the error with its
  // backtrace, and every request and print in order. Admins only.
  tryTools(s) {
    return html`<div class="setup"><h4>${T.try_head}</h4><p class="hint">${T.try_hint}</p>
      ${s.tools.map(t => this.tryEntry(s, t))}</div>`;
  }
  tryEntry(s, t) {
    const key = "try:" + s.name + "/" + t.name, vals = this.setupVals[key] || {}, res = this.tryRes[key];
    const schema = t.schema ? (typeof t.schema === "string" ? JSON.parse(t.schema) : t.schema) : { properties: {} };
    const props = schema.properties || {}, required = schema.required || [];
    const set = (name, v) => { this.setupVals = { ...this.setupVals, [key]: { ...vals, [name]: v } }; };
    const field = (name, p) => {
      const label = html`<span>${name}${required.includes(name) ? " *" : ""}</span>`;
      const hint = (p.description || "") + (p.default !== undefined ? ` (${T.try_default}: ${JSON.stringify(p.default)})` : "");
      if (p.type === "boolean") return html`<label class="setup-field">${label}<input type="checkbox" .checked=${!!vals[name]} @change=${e => set(name, e.target.checked)}><span class="hint">${hint}</span></label>`;
      const num = p.type === "integer" || p.type === "number", list = p.type === "array";
      return html`<label class="setup-field">${label}<input type=${num ? "number" : "text"} .value=${vals[name] ?? ""}
        placeholder=${hint} @input=${e => set(name, e.target.value === "" ? "" : num ? Number(e.target.value)
          : list ? e.target.value.split(",").map(x => x.trim()).filter(Boolean) : e.target.value)}></label>`;
    };
    const missing = required.some(n => vals[n] === undefined || vals[n] === "");
    return html`<div class="setup-entry">
      <div><code>${s.name}__${t.name}</code>${t.writes ? html` <span class="badge warn">${T.try_writes}</span>` : nothing}</div>
      ${t.description ? html`<div class="hint">${t.description}</div>` : nothing}
      ${Object.entries(props).map(([n, p]) => field(n, p))}
      <div class="actions left"><button class="secondary" ?disabled=${missing || this.setupBusy === key}
        @click=${e => { e.preventDefault(); this.callTry(s, t, vals); }}>${T.try_run}</button></div>
      ${res ? tryAnswer(res) : nothing}</div>`;
  }
  async callTry(s, t, vals) {
    const key = "try:" + s.name + "/" + t.name;
    if (t.writes && !await ask({ text: T.try_writes_confirm(s.name + "__" + t.name), ok: T.try_run, danger: true })) return;
    this.setupBusy = key;
    try {
      const r = await api("POST", "/v1/ui/skills/" + encodeURIComponent(s.name) + "/tools/" + encodeURIComponent(t.name) + "/try", { args: vals });
      this.tryRes = { ...this.tryRes, [key]: r };
    } catch (err) { this.tryRes = { ...this.tryRes, [key]: { error: err.message, events: [] } }; }
    this.setupBusy = null;
  }
  // The setup of a skill's program (docs/spec/skill-programs.md): a button
  // per setup tool, its fields from the tool's input schema, its answer
  // below. Only for admins (the catalog is); never a model.
  setup(s) {
    return html`<div class="setup"><h4>${T.setup_head}</h4><p class="hint">${T.setup_hint}</p>
      ${s.setup.map(x => this.setupEntry(s, x))}</div>`;
  }
  setupEntry(s, x) {
    const key = s.name + "/" + x.tool, vals = this.setupVals[key] || {}, res = this.setupRes[key];
    const schema = x.schema ? (typeof x.schema === "string" ? JSON.parse(x.schema) : x.schema) : null;
    const props = (schema && schema.properties) || {}, required = (schema && schema.required) || [];
    const set = (name, v) => { this.setupVals = { ...this.setupVals, [key]: { ...vals, [name]: v } }; };
    const field = (name, p) => {
      const label = html`<span>${name}${required.includes(name) ? " *" : ""}</span>`;
      if (p.type === "boolean") return html`<label class="setup-field">${label}<input type="checkbox" .checked=${!!vals[name]} @change=${e => set(name, e.target.checked)}></label>`;
      if (Array.isArray(p.enum)) return html`<label class="setup-field">${label}<select @change=${e => set(name, e.target.value)}>
        <option value=""></option>${p.enum.map(o => html`<option .selected=${vals[name] === o}>${o}</option>`)}</select></label>`;
      const num = p.type === "integer" || p.type === "number";
      return html`<label class="setup-field">${label}<input type=${num ? "number" : "text"} .value=${vals[name] ?? ""}
        placeholder=${p.description || ""} @input=${e => set(name, num && e.target.value !== "" ? Number(e.target.value) : e.target.value)}></label>`;
    };
    const missing = required.some(n => vals[n] === undefined || vals[n] === "");
    return html`<div class="setup-entry">
      ${x.description ? html`<div class="hint">${x.description}</div>` : nothing}
      ${!schema ? html`<div class="warn">${T.setup_offline}</div>` : nothing}
      ${Object.entries(props).map(([n, p]) => field(n, p))}
      <div class="actions left"><button class="secondary" ?disabled=${!schema || missing || this.setupBusy === key}
        @click=${e => { e.preventDefault(); this.callSetup(s, x, vals); }}>${x.label}</button></div>
      ${res ? setupAnswer(res) : nothing}</div>`;
  }
  async callSetup(s, x, vals) {
    const key = s.name + "/" + x.tool;
    this.setupBusy = key;
    try {
      const r = await api("POST", "/v1/ui/skills/" + encodeURIComponent(s.name) + "/setup/" + encodeURIComponent(x.tool), { args: vals });
      this.setupRes = { ...this.setupRes, [key]: r };
    } catch (err) { this.setupRes = { ...this.setupRes, [key]: { text: err.message, is_error: true } }; }
    this.setupBusy = null;
  }
  // A skill opened from a schedule: unfolded and shown once the list is
  // there; only the page shown takes it (it may be built twice on the way).
  updated() {
    if (!skillFocus || !this.data || !this.isConnected) return;
    const d = this.querySelector(`details[data-key="${CSS.escape(skillFocus)}"]`);
    skillFocus = null;
    if (d) { d.open = true; d.scrollIntoView({ block: "center" }); }
  }
  // hasForm: the skill has something its form changes. A bundled skill
  // without settings and without a server to check has none: its switch is
  // above, its jobs below.
  hasForm(s) {
    const e = ((this.ed || {}).skills || {})[s.name];
    if (!e || e.own || (e.setting_defs || []).length) return true;
    return !!(s.mcp || s.phonebook || s.name === "telefon");
  }
  // on says whether the skill is switched on, as mira.yaml has it.
  on(s) {
    const e = ((this.ed || {}).skills || {})[s.name];
    return e ? !!e.enabled : s.state !== "available";
  }
  // setOn switches a skill on or off in mira.yaml; it counts after a restart.
  // A skill that may not be on together with another that is on asks
  // first, and switches the other off in the same write
  // (docs/spec/mealie-cooking.md, decision 15).
  async setOn(s, on) {
    const e = ((this.ed || {}).skills || {})[s.name] || {};
    const label = n => { const x = this.data.skills.find(k => k.name === n); return (x && x.label) || n; };
    const off = on ? (s.excludes || []).filter(n => { const x = this.data.skills.find(k => k.name === n); return x && this.on(x); }) : [];
    if (off.length && !await ask({ text: T.ed_excludes_confirm(off.map(label).join(", "), label(s.name)), ok: T.ed_excludes_ok })) return;
    this.busy = s.name;
    this.switchError = null;
    try {
      await api("PUT", "/v1/ui/edit/skills/" + encodeURIComponent(s.name), { enabled: on, settings: e.settings || {}, parts: [],
        description: "", guide: "", agents: "", target: "", mcp: "", switch_off: off });
      edited();
    } catch (err) { this.switchError = T.ed_switch_failed(s.name, err.message); }
    this.busy = null;
  }
  render() {
    if (this.error) return html`<p class="msg err">${this.error}</p>`;
    if (!this.data) return html`<section class="card"><p class="hint">${T.loading}</p></section>`;
    const of = s => this.data.skills.filter(x => x.state === s);
    // Skills that did not start come first, each with its red badge: the
    // start page's red line leads here.
    return html`${this.bar()}<section class="list-section">
      ${listHead(T.cat_active, of("active").length, T.cat_skills_hint)}
      ${this.switchError ? html`<p class="msg err">${this.switchError}</p>` : nothing}
      ${of("problem").length ? html`${this.byCategory(of("problem"))}` : nothing}
      ${this.byCategory(of("active"))}
      ${of("available").length ? html`${groupLabel(T.cat_available, of("available").length, T.cat_available_hint)}
        ${this.byCategory(of("available"))}` : nothing}
      </section>`;
  }
  // byCategory lists skills under a heading per category, as written, by
  // name; those without one last under "Weitere" / "More"
  // (docs/spec/companions.md, decision 30). While no skill names a category
  // the list has no headings.
  byCategory(list) {
    if (!this.data.skills.some(x => x.category)) return html`<div class="card-list">${list.map(s => this.skill(s))}</div>`;
    const cats = [...new Set(list.map(s => s.category || ""))].sort((a, b) => (a === "") - (b === "") || a.localeCompare(b));
    const named = c => (list.find(s => (s.category || "") === c) || {}).category_name || c;
    return cats.map(c => html`<h3 class="skill-category">${c ? named(c) : T.cat_more}</h3>
      <div class="card-list">${list.filter(s => (s.category || "") === c).map(s => this.skill(s))}</div>`);
  }
  skill(s) {
    const t = s.target, m = s.mcp;
    const edit = this.canEdit, open = this.isOpen(s.name);
    return cardItem({ key: s.name, icon: itemIcon("skill"), name: skillTitle(s), short: s.description, onToggle: this.opener(s.name),
      tags: html`${(s.kinds || []).map(k => badge(T["kind_" + k] || k))}${m && !m.connected && !s.connection ? badge(T.cat_mcp_down, true) : nothing}
        ${s.connection && s.connection !== "connected" ? badge(T["conn_state_" + s.connection], true) : nothing}
        ${s.state === "problem" ? html`<span class="badge warn">${T.cat_not_started}</span>` : nothing}
        ${s.only_for ? badge(T.cat_only_for(s.only_for), true) : nothing}
        ${edit ? toggleSwitch(this.on(s), T.ed_enabled, on => this.setOn(s, on), this.busy === s.name) : nothing}` }, !open ? nothing : html`
      ${s.problem ? html`<p class="msg err">${s.problem}</p>` : nothing}
      ${edit && this.hasForm(s) ? this.editor("skill", s.name) : nothing}
      <table class="facts">
        ${row(T.cat_description, s.description)}
        ${(s.languages || []).length > 1 ? row(T.cat_languages, s.languages.map(c =>
          (T["lang_" + c] || c) + ((s.partial || []).includes(c) ? ` (${T.cat_partial})` : "")).join(", ")) : nothing}
        ${s.connection ? row(T.conn_row, html`${T["conn_state_" + s.connection]} ·
          <a href="#connections" @click=${e => { e.preventDefault(); go("connections"); }}>${T.conn_open}</a>`) : nothing}
        ${s.chapter ? row(T.guide_link.replace(/:$/, ""), chapterOf(s)) : nothing}
        ${!edit && (s.settings || []).length ? row(T.cat_settings, html`${s.settings.map(x => html`<div>
          ${x.label || html`<code>${x.name}</code>`}: ${x.secret ? (x.set ? T.cat_secret_set : T.cat_secret_unset) : (x.set ? x.value : html`<span class="hint">${T.cat_unset}</span>`)}
          ${x.description ? html`<div class="hint">${x.description}</div>` : nothing}</div>`)}`) : nothing}
        ${t ? row(T.cat_target, html`
          ${t.plan ? html`<div>${T.cat_plan}${t.agent ? html` · ${T.cat_written_by} <code>${t.agent}</code>` : nothing}</div>` : nothing}
          ${(t.fields || []).map(f => html`<div><code>${f.name}</code>${f.optional ? html` <span class="hint">(${T.cat_optional})</span>` : nothing}:
            ${f.description}${f.check ? html` · ${T.cat_check} <code>${f.check}</code>` : nothing}${f.agent ? html` · ${T.cat_filled_by} <code>${f.agent}</code>` : nothing}</div>`)}
          ${t.finish ? html`<div>${T.cat_finish}: <code>${t.finish}</code>${t.confirm ? html` · ${T.cat_confirm}` : nothing}</div>` : nothing}
          <div class="hint">${T.cat_timeout} ${t.timeout}</div>`) : nothing}
        ${s.program ? row(T.cat_program, html`<code>${s.program.name}</code> ${s.program.version}${s.program.loading ? html` · <span class="warn">${T.cat_program_loading}</span>` : nothing}`) : nothing}
        ${s.data_dir ? row(T.cat_data_dir, html`<code>${s.data_dir}</code>`) : nothing}
        ${m ? row(T.cat_mcp, html`
          <div>${m.connected ? badge(T.cat_connected) : badge(T.cat_mcp_down, true)} ${m.transport || "http"} <code>${m.address}</code></div>
          ${m.error ? html`<div class="msg err">${m.error}</div>` : nothing}
          ${(m.tools || []).length ? html`<div>${T.cat_tools}: ${code(m.tools)}</div>` : html`<div>${T.cat_all_tools}</div>`}
          ${(m.missing || []).length ? html`<div class="warn">${T.cat_missing}: ${code(m.missing)}</div>` : nothing}
          <div class="hint">${m.conversation ? T.cat_mcp_conversation : T.cat_mcp_agents_only}${m.web_content ? html` · ${T.cat_web_content}` : nothing}</div>`) : nothing}
        ${s.phonebook ? row(T.cat_phonebook, html`
          <div>${(s.phonebook.books || []).length ? s.phonebook.books.join(", ") : T.cat_phonebook_unread}${s.phonebook.read_at ? html` · ${T.cat_phonebook_read} ${s.phonebook.read_at}` : nothing}</div>
          ${s.phonebook.error ? html`<div class="warn">${s.phonebook.error}</div>` : nothing}
          ${s.phonebook.link ? html`<div><a href=${s.phonebook.link} target="_blank" rel="noopener">${T.cat_phonebook_open}</a> <span class="hint">${T.cat_phonebook_hint}</span></div>` : nothing}`) : nothing}
        ${(s.agents || []).length ? row(T.cat_agents, html`${s.agents.map((a, i) => html`${i ? ", " : ""}<a href="#agents" @click=${e => { e.preventDefault(); go("agents"); }}><code>${a}</code></a>`)}`) : nothing}
      </table>
      ${(s.setup || []).length && s.state === "active" ? this.setup(s) : nothing}
      ${((s.jobs || []).length || (s.templates || []).length) && s.state === "active" ? this.jobs(s) : nothing}
      ${(s.tools || []).length && s.state === "active" ? this.tryTools(s) : nothing}
      ${s.guide ? html`<details class="profile"><summary>${T.cat_guide}</summary><pre>${s.guide}</pre></details>` : nothing}`);
  }
}
customElements.define("mira-skills", MiraSkills);

// tryAnswer shows what a try of a Starlark tool did: every request (method,
// address, status, time, size, the start of the answer), every read of a
// Home Assistant entity (ha.state, docs/spec/api-tools.md, decision 24) and
// print in order, then the answer, or the error with its backtrace.
function tryAnswer(r) {
  const ev = e => e.kind === "print"
    ? html`<div class="try-ev"><span class="hint">print</span> ${e.message}</div>`
    : html`<div class="try-ev"><code>${e.kind === "ha" ? "ha.state" : e.method}</code> <span class="try-url">${e.kind === "ha" ? e.entity : e.url}</span>
        ${e.error ? html`<div class="msg err">${e.error}</div>` : html`<div class="hint">${e.kind === "ha" ? "" : `HTTP ${e.status} · `}${e.ms} ms · ${e.size} B</div>
        ${e.start ? html`<pre class="setup-answer">${e.start}</pre>` : nothing}`}</div>`;
  return html`<div class="try-result">
    ${(r.events || []).length ? html`<div class="hint">${T.try_requests}</div>${r.events.map(ev)}` : nothing}
    ${r.error ? html`<div class="msg err">${r.error}</div>${r.backtrace ? html`<pre class="setup-answer">${r.backtrace}</pre>` : nothing}`
      : html`<div class="hint">${T.try_answer}</div><pre class="setup-answer">${pretty(r.text)}</pre>`}</div>`;
}
function pretty(t) {
  if (!t) return T.setup_empty;
  try { return JSON.stringify(JSON.parse(t), null, 2); } catch { return t; }
}

// setupAnswer shows a setup tool's answer: JSON as a short list, addresses
// as links, an error in red.
function setupAnswer(r) {
  if (r.is_error) return html`<div class="msg err">${r.text}</div>`;
  let v;
  try { v = JSON.parse(r.text); } catch { return html`<pre class="setup-answer">${r.text}</pre>`; }
  const value = x => typeof x === "string" && /^https?:\/\//.test(x)
    ? html`<a href=${x} target="_blank" rel="noopener">${x.length > 60 ? x.slice(0, 60) + "…" : x}</a>`
    : typeof x === "object" && x !== null ? JSON.stringify(x) : String(x);
  const obj = o => html`<div>${Object.entries(o).map(([k, x], i) => html`${i ? " · " : ""}<code>${k}</code> ${value(x)}`)}</div>`;
  if (Array.isArray(v)) return html`<div class="setup-answer">${v.length ? v.map(x => typeof x === "object" && x ? obj(x) : html`<div>${value(x)}</div>`) : T.setup_empty}</div>`;
  if (typeof v === "object" && v) return html`<div class="setup-answer">${Object.entries(v).map(([k, x]) =>
    html`<div><code>${k}</code>: ${Array.isArray(x) ? (x.length ? x.map(y => html`<div>– ${value(y)}</div>`) : "–") : value(x)}</div>`)}</div>`;
  return html`<div class="setup-answer">${value(v)}</div>`;
}

// ---- Schedules ------------------------------------------------------------
// What Mira does at fixed times (docs/spec/schedules.md): one folding entry
// per schedule, grouped by skill, Mira's own last. A change holds at once.
// scheduleWords says when a schedule runs: "Mo–Fr 06:45", "stündlich".
function scheduleWords(it) {
  if (it.time) {
    const d = (it.days || []).join(",");
    const days = d === "0,1,2,3,4,5,6" ? T.sch_daily : d === "1,2,3,4,5" ? T.sch_weekdays : d === "0,6" ? T.sch_weekend
      : [1, 2, 3, 4, 5, 6, 0].filter(x => it.days.includes(x)).map(x => T.sch_days[x]).join(", ");
    return `${days} ${it.time}`;
  }
  const c = it.cron.trim();
  if (/^0 \* \* \* \*$/.test(c)) return T.sch_hourly;
  const m = /^\*\/(\d+) \* \* \* \*$/.exec(c);
  if (m) return T.sch_every_minutes(m[1]);
  return html`<code>${c}</code>`;
}
const clockIcon = svg`<svg class="mira-icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>`;

class MiraSchedules extends Light {
  static properties = { items: { state: true }, error: { state: true }, busy: { state: true }, failed: { state: true },
    forms: { state: true } };
  connectedCallback() { super.connectedCallback(); this.forms = {}; this.load(); }
  disconnectedCallback() { super.disconnectedCallback(); clearTimeout(this.poll); }
  key(it) { return it.skill + "/" + it.name; }
  async load() {
    try { this.items = (await api("GET", "/v1/ui/schedules")).items || []; this.error = null; }
    catch (e) { this.error = e.message; }
    // While one waits or runs, ask again.
    clearTimeout(this.poll);
    if ((this.items || []).some(it => it.state)) this.poll = setTimeout(() => this.load(), 2000);
  }
  async change(it, body) {
    this.busy = this.key(it);
    this.failed = null;
    try {
      await api("PUT", `/v1/ui/schedules/${encodeURIComponent(it.skill)}/${encodeURIComponent(it.name)}`, body);
      delete this.forms[this.key(it)];
      await this.load();
    } catch (e) { this.failed = { key: this.key(it), text: T.sch_failed_save(e.message) }; }
    this.busy = null;
  }
  async runNow(it) {
    this.failed = null;
    try { await api("POST", `/v1/ui/schedules/${encodeURIComponent(it.skill)}/${encodeURIComponent(it.name)}/run`); }
    catch (e) { this.failed = { key: this.key(it), text: e.message }; }
    await this.load();
  }
  // form is the entry's time as being edited.
  form(it) {
    const k = this.key(it);
    return this.forms[k] || { time: it.time, days: [...(it.days || [])] };
  }
  setForm(it, f) { this.forms = { ...this.forms, [this.key(it)]: f }; }
  render() {
    if (this.error) return html`<p class="msg err">${this.error}</p>`;
    if (!this.items) return html`<section class="card"><p class="hint">${T.loading}</p></section>`;
    const groups = [];
    for (const it of this.items) {
      const g = it.own ? T.sch_mira : it.skill;
      let last = groups[groups.length - 1];
      if (!last || last.name !== g) groups.push(last = { name: g, items: [] });
      last.items.push(it);
    }
    return html`<section class="list-section">
      ${listHead(T.tab_schedules, this.items.length, T.sch_hint)}
      ${groups.map(g => html`${groupLabel(g.name, g.items.length)}<div class="card-list">${g.items.map(it => this.entry(it))}</div>`)}
    </section>`;
  }
  status(r) {
    const word = { done: T.sch_done, nothing: T.sch_nothing, failed: T.sch_failed }[r.status] || r.status;
    return r.status === "failed" ? html`<span class="warn">${word}</span>` : word;
  }
  entry(it) {
    const k = this.key(it), busy = this.busy === k;
    const last = it.last || [];
    const failed = last.some(r => r.status === "failed");
    const lastTag = it.state ? badge(it.state === "running" ? T.sch_running : T.sch_waiting, true)
      : last.length ? badge(`${failed ? "✗" : "✓"} ${last[0].started.slice(5)}`, failed) : nothing;
    const switchable = !it.own && it.name && !it.skill_off;
    const tags = html`${it.per_person ? badge(T.cat_per_person) : nothing}${it.skill_off ? badge(T.sch_skill_off, true) : nothing}
      ${!it.enabled && !it.skill_off ? badge(T.sch_off, true) : nothing}${lastTag}
      ${switchable ? toggleSwitch(it.enabled, T.ed_enabled, on => this.change(it, { enabled: on }), busy) : nothing}`;
    const f = this.form(it);
    const dayBox = d => html`<label class="day"><input type="checkbox" .checked=${f.days.includes(d)}
      @change=${e => this.setForm(it, { ...f, days: e.target.checked ? [...f.days, d] : f.days.filter(x => x !== d) })}>${T.sch_days[d]}</label>`;
    const time = it.editable && !it.skill_off ? html`
      <div class="schedule-time"><input type="time" .value=${f.time} @input=${e => this.setForm(it, { ...f, time: e.target.value })}>
        ${[1, 2, 3, 4, 5, 6, 0].map(dayBox)}
        <button class="primary" ?disabled=${busy || !f.time || !f.days.length || (f.time === it.time && f.days.join() === (it.days || []).join())}
          @click=${() => this.change(it, { time: f.time, days: f.days })}>${buttonIcon("save")}${T.ed_save}</button></div>`
      : html`<div>${scheduleWords(it)}</div>${it.skill_off ? nothing : html`<div class="hint">${it.name ? T.sch_yaml_only : T.sch_no_name}</div>`}`;
    return cardItem({ key: k, icon: clockIcon, name: it.title || it.description || it.name || T.sch_unnamed,
      short: html`${scheduleWords(it)}${(it.title || it.description) && it.name && it.title !== it.name ? html` · <code>${it.name}</code>` : nothing}`, tags }, html`
      ${this.failed && this.failed.key === k ? html`<p class="msg err">${this.failed.text}</p>` : nothing}
      ${it.own ? html`<p class="hint">${T.sch_own}</p>` : nothing}
      <table class="facts">
        ${it.own ? nothing : row(T.sch_skill, html`<a href="#skills" @click=${e => { e.preventDefault(); openSkill(it.skill); }}><code>${it.skill}</code></a>`)}
        ${row(T.sch_last, it.state ? (it.state === "running" ? T.sch_running : T.sch_waiting) : last.length ? last.map(r => html`<div>
          ${r.person ? html`<b>${r.person}</b>: ` : nothing}${this.status(r)} · ${r.started} · ${T.sch_seconds(r.seconds)}
          ${r.text ? html`<div class="hint">${r.text}</div>` : nothing}${r.error ? html`<div class="msg err">${r.error}</div>` : nothing}</div>`)
          : html`<span class="hint">${T.sch_never}</span>`)}
        ${row(T.sch_next, it.next || (it.skill_off || !it.enabled ? html`<span class="hint">${T.sch_off}</span>` : ""))}
        ${row(T.sch_time, time)}
      </table>
      ${it.name && !it.skill_off ? html`<div class="actions"><button class="secondary" ?disabled=${!!it.state}
        @click=${() => this.runNow(it)}>${buttonIcon("run")}${T.sch_run_now}</button>
        <span class="hint">${T.sch_run_now_hint}</span></div>
        ${switchable ? html`<p class="hint">${T.job_off_runs}</p>` : nothing}${runFromHA(it.skill, it.name)}` : nothing}`);
  }
}
customElements.define("mira-schedules", MiraSchedules);

// ---- Agents ---------------------------------------------------------------
// The agents' descriptions, above the runs in the tab "Agenten".
class MiraAgentDefs extends EditPage {
  render() {
    if (this.error) return html`<p class="msg err">${this.error}</p>`;
    if (!this.data) return html`<section class="card"><p class="hint">${T.loading}</p></section>`;
    const of = o => this.data.agents.filter(a => a.origin === o);
    return html`${this.bar()}<section class="list-section">
      ${listHead(T.cat_agents_title, this.data.agents.length, T.cat_agents_hint,
        this.canEdit ? html`<button class="secondary" @click=${() => openEditor("agent", "")}><span aria-hidden="true">＋</span> ${T.ed_new_agent}</button>` : nothing)}
      ${["own", "config", "skill"].filter(o => of(o).length).map(o => html`
        ${groupLabel(T["origin_" + o], of(o).length)}<div class="card-list">${of(o).map(a => this.agent(a))}</div>`)}
      <div class="card-list">${this.pending("agents", this.data.agents.map(a => a.name))}</div></section>`;
  }
  agent(a) {
    const own = a.origin === "own";
    const desc = own ? (T.own_agents[a.name] || "") : a.description;
    const called = [
      ...(own ? [T.own_called[a.name] || ""] : []),
      a.conversation ? (a.skill ? T.cat_called_conversation_skill(a.skill) : T.cat_called_conversation) : "",
      ...(a.threads || []).map(t => T.cat_called_thread(t)),
      ...(a.called_by || []).map(n => T.cat_called_agent(n)),
      own ? "" : T.cat_called_ha,
    ].filter(Boolean);
    const edit = this.canEdit && a.origin !== "skill", open = this.isOpen(a.name);
    return cardItem({ icon: itemIcon(a.name === "conversation.voice" ? "voice" : "agent"), name: a.name, short: desc, cls: "agent",
      onToggle: this.opener(a.name),
      tags: html`${a.model ? badge(a.model, true) : nothing}${a.model_privacy ? badge(T["privacy_" + a.model_privacy] || a.model_privacy) : nothing}${a.problem ? badge(T.cat_not_started, true) : nothing}` }, html`
      ${!open ? nothing : html`
      ${a.problem ? html`<p class="msg err">${a.problem}</p>` : nothing}
      ${edit ? this.editor("agent", a.name) : nothing}
      <table class="facts">
        ${edit && !own ? nothing : row(T.cat_description, desc)}
        ${row(T.cat_skill, a.skill)}
        ${edit ? nothing : row(T.cat_model, a.model ? html`<a href="#models" @click=${e => { e.preventDefault(); go("models"); }}><code>${a.model}</code></a>${a.model_privacy ? ` (${T["privacy_" + a.model_privacy] || a.model_privacy})` : ""}${a.fallback ? html` · ${T.cat_fallback} <code>${a.fallback}</code>` : nothing}${a.privacy === "local" ? html` · ${T.cat_must_be_local}` : nothing}` : "")}
        ${edit && !own ? nothing : html`
        ${row(T.cat_context, a.context ? (T["context_" + a.context] || a.context) : "")}
        ${row(T.cat_tools, a.tools ? (a.tools === "list" ? code(a.tool_names) : (T["tools_" + a.tools] || a.tools)) : "")}
        ${row(T.cat_rights, (a.rights || []).filter(r => r !== "none").map(r => T["right_" + r] || r).join(", "))}
        ${row(T.cat_rounds, a.max_rounds ? String(a.max_rounds) : "")}`}
        ${row(T.cat_called, called.length ? html`${called.map(c => html`<div>${c}</div>`)}` : "")}
      </table>
      ${a.origin === "skill" ? html`<p class="hint">${T.ed_skill_agent}</p>` : nothing}`}`);
  }
}
customElements.define("mira-agent-defs", MiraAgentDefs);

// ---- Models ---------------------------------------------------------------
// The language models: how they are set, who takes them, how their calls
// went; "check now" asks one.
// checkWait is how long the page waits for a check; the agent gives up
// after 30 seconds and says so.
const checkWait = 35;

class MiraModels extends EditPage {
  static properties = { ...EditPage.properties, checking: { state: true }, usage: { state: true }, usageError: { state: true } };
  // The model usage is read each time the tab opens (docs/spec/model-usage.md).
  connectedCallback() {
    super.connectedCallback();
    api("GET", "/v1/ui/model-usage").then(u => { this.usage = u; }, e => { this.usageError = e.message; });
  }
  disconnectedCallback() { super.disconnectedCallback(); clearInterval(this.ticker); }
  usageCard() {
    if (this.usageError) return html`<section class="card"><h2>${T.mu_title}</h2><p class="msg err">${T.mu_failed(this.usageError)}</p></section>`;
    if (!this.usage) return nothing;
    const entries = this.usage.entries || [];
    const line = (label, s) => html`<tr><td>${label}${s.no_usage ? html`<div class="hint">${T.mu_no_usage(s.no_usage)}</div>` : nothing}</td>
      ${[s.calls, s.prompt, s.cached, s.completion].map(n => html`<td class="num">${T.mu_number(n)}</td>`)}</tr>`;
    return html`<section class="card" id="model-usage"><h2>${T.mu_title}</h2>
      ${entries.length ? entries.map(e => html`<h3>${e.name} · <code>${e.model}</code>${e.gone ? html` <span class="hint">(${T.mu_gone})</span>` : nothing}</h3>
        <div class="diag-wrap"><table class="diag usage"><tr><th></th>${[T.mu_calls, T.mu_input, T.mu_cached, T.mu_output].map(h => html`<th class="num">${h}</th>`)}</tr>
        ${line(T.mu_today, e.today)}${line(T.mu_yesterday, e.yesterday)}${line(T.mu_last_7, e.last_7_days)}${line(T.mu_last_30, e.last_30_days)}</table></div>`)
        : html`<p class="hint">${T.mu_none}</p>`}
      <p class="hint">${T.mu_hint}</p></section>`;
  }
  // check opens the dialog, sends the model a short request and shows how
  // it went; a check that takes too long ends with a timeout.
  async check(name) {
    clearInterval(this.ticker);
    const began = Date.now();
    this.checking = { name, state: "wait", seconds: 0 };
    await this.updateComplete;
    const dlg = this.querySelector("dialog.mira-dialog");
    if (!dlg.open) dlg.showModal();
    this.ticker = setInterval(() => {
      if (this.checking && this.checking.state === "wait") this.checking = { ...this.checking, seconds: Math.round((Date.now() - began) / 1000) };
    }, 1000);
    const timeout = new Promise(resolve => setTimeout(() => resolve({ timeout: true }), checkWait * 1000));
    let r;
    try {
      r = await Promise.race([api("POST", "/v1/ui/models/" + encodeURIComponent(name) + "/check"), timeout]);
    } catch (e) { r = { ok: false, error: e.message }; }
    clearInterval(this.ticker);
    if (!this.checking || this.checking.name !== name) return;
    if (r.timeout) r = { ok: false, error: T.mod_check_timeout(checkWait) };
    this.checking = { name, state: r.ok ? "ok" : "error", result: r };
    // The model's last answer or error changed with the check.
    catalog(true).then(d => { this.data = d; }, () => {});
  }
  closeCheck() {
    clearInterval(this.ticker);
    this.checking = null;
    const dlg = this.querySelector("dialog.mira-dialog");
    if (dlg && dlg.open) dlg.close();
  }
  dialog() {
    const c = this.checking;
    const r = c && c.result;
    const short = s => (s.length > 300 ? s.slice(0, 300) + " …" : s);
    return html`<dialog class="mira-dialog" @close=${() => { this.checking = null; clearInterval(this.ticker); }}>
      <form method="dialog">
        ${c ? html`
          <h3>${T.mod_check_title(c.name)}</h3>
          ${c.state === "wait" ? html`<div class="check-wait"><span class="spinner"></span><span>${T.mod_check_wait(c.seconds)}</span></div>` : nothing}
          ${c.state === "ok" ? html`<div class="check-result">
            <div class="big ok">${T.mod_check_success}</div>
            <p class="hint">${T.mod_check_after(r.ms)}</p>
            ${r.answer ? (lang === "it" ? html`<p>${T.mod_check_said}: «${short(r.answer)}»</p>` : html`<p>${T.mod_check_said}: „${short(r.answer)}“</p>`) : nothing}</div>` : nothing}
          ${c.state === "error" ? html`<div class="check-result">
            <div class="big err">${T.mod_check_error}</div>
            <pre class="runpre">${short(r.error || "")}</pre>
            ${(r.error || "").length > 300 ? html`<details class="profile"><summary>${T.mod_check_full}</summary><pre class="runpre">${r.error}</pre></details>` : nothing}</div>` : nothing}
          <div class="actions"><button class="primary" value="close" @click=${e => { e.preventDefault(); this.closeCheck(); }}>${T.mod_check_close}</button></div>` : nothing}
      </form>
    </dialog>`;
  }
  render() {
    if (this.error) return html`<p class="msg err">${this.error}</p>`;
    if (!this.data) return html`<section class="card"><p class="hint">${T.loading}</p></section>`;
    const models = this.data.models || [];
    return html`${this.bar()}<section class="list-section">
      ${listHead(T.models_title, models.length, T.models_hint,
        this.canEdit ? html`<button class="secondary" @click=${() => openEditor("model", "")}><span aria-hidden="true">＋</span> ${T.ed_new_model}</button>` : nothing)}
      <div class="card-list">${models.map(m => this.model(m))}
      ${this.pending("models", models.map(m => m.name))}</div></section>${this.usageCard()}${this.dialog()}`;
  }
  state(m) {
    if (m.last_failed && (!m.last_ok || m.last_failed > m.last_ok)) return badge(T.mod_failed, true);
    return m.last_ok ? badge(T.mod_ok) : badge(T.mod_unknown);
  }
  model(m) {
    const settings = [
      m.context_tokens ? `${T.mod_context} ${m.context_tokens} ${T.mod_tokens}` : "",
      m.reasoning_effort ? `${T.mod_reasoning} ${m.reasoning_effort}` : "",
      m.temperature != null ? `${T.mod_temperature} ${m.temperature}` : "",
      m.max_tool_rounds ? `${m.max_tool_rounds} ${T.mod_rounds}` : "",
      m.timeout ? `${T.mod_timeout} ${m.timeout}` : "",
      m.cache_prompt ? T.mod_cache : "",
      m.warmup ? T.mod_warmup : "",
      m.warm_slots ? T.mod_warm_slots : "",
    ].filter(Boolean).join(" · ");
    const agentLink = n => html`<a href="#agents" @click=${e => { e.preventDefault(); go("agents"); }}><code>${n}</code></a>`;
    const edit = this.canEdit, open = this.isOpen(m.name);
    const check = html`<button class="secondary" type="button" @click=${() => this.check(m.name)}>${buttonIcon("play")} ${T.mod_check}</button>`;
    return cardItem({ icon: itemIcon("model"), name: m.name, short: m.model, onToggle: this.opener(m.name),
      tags: html`${badge(T["kind_" + (m.kind || "generation")])}${badge(T["privacy_" + m.privacy] || m.privacy)}${this.state(m)}` }, !open ? nothing : html`
      ${edit ? this.editor("model", m.name, check) : nothing}
      <table class="facts">${edit ? nothing : html`
        ${row(T.mod_endpoint, html`<code>${m.endpoint}</code>${m.from_ha ? html` <span class="hint">(${T.mod_from_ha})</span>` : nothing}`)}
        ${row(T.mod_model, html`<code>${m.model}</code>`)}
        ${row(T.mod_kind, T["kind_" + (m.kind || "generation")])}
        ${row(T.mod_token, m.token_set ? T.mod_token_set : T.mod_token_unset)}
        ${row(T.mod_privacy, T["privacy_" + m.privacy] || m.privacy)}
        ${row(T.mod_parallel, String(m.parallel || ""))}
        ${row(T.mod_fallback, m.fallback ? html`<code>${m.fallback}</code>` : "")}
        ${row(T.mod_settings, settings)}`}
        ${row(T.mod_used_by, (m.used_by || []).length ? html`${m.used_by.map((n, i) => html`${i ? ", " : ""}${agentLink(n)}`)}` : html`<span class="hint">${T.mod_nobody}</span>`)}
        ${row(T.mod_fallback_for, (m.fallback_for || []).length ? code(m.fallback_for) : "")}
        ${row(T.mod_state, html`
          ${m.last_ok ? html`<div>${T.mod_last_ok} ${m.last_ok}</div>` : nothing}
          ${m.last_failed ? html`<div class="warn">${T.mod_last_failed} ${m.last_failed}: ${m.problem}</div>` : nothing}
          ${!m.last_ok && !m.last_failed ? html`<div class="hint">${T.mod_unknown}</div>` : nothing}
          ${m.runs ? html`<div class="hint">${T.mod_runs(m.runs, m.tokens)}</div>` : nothing}`)}
      </table>
      ${edit ? nothing : html`<div class="actions">${check}</div>`}`);
  }
}
customElements.define("mira-models", MiraModels);

// ---- Hooks ----------------------------------------------------------------
// The hooks that decide on every tool call (docs/spec/hooks.md): the
// household's own, the default ones, the system's; read only.
class MiraHooks extends EditPage {
  render() {
    if (this.error) return html`<p class="msg err">${this.error}</p>`;
    if (!this.data) return html`<section class="card"><p class="hint">${T.loading}</p></section>`;
    const of = level => (this.data.hooks || []).filter(h => h.level === level);
    const own = of("household");
    return html`${this.bar()}<section class="list-section">
      ${listHead(T.tab_hooks, (this.data.hooks || []).length, T.hooks_intro)}
      ${groupLabel(T.hooks_household, own.length, T.hooks_household_hint)}
      <div class="card-list">${own.length ? own.map(h => this.hook(h)) : html`<p class="hint">${T.hooks_none}</p>`}</div>
      ${groupLabel(T.hooks_default, of("default").length, T.hooks_default_hint)}
      <div class="card-list">${of("default").map(h => this.hook(h))}</div>
      ${groupLabel(T.hooks_system, of("system").length, T.hooks_system_hint)}
      <div class="card-list">${of("system").map(h => this.hook(h))}</div></section>`;
  }
  hook(h) {
    return cardItem({ icon: itemIcon("hook"), name: h.name, short: h.problem ? "" : h.description, cls: "hook",
      tags: html`${h.problem ? badge(T.hooks_not_loaded, true) : nothing}${h.off ? badge(T.hooks_off, true) : nothing}${h.replaced ? badge(T.hooks_replaced, true) : nothing}` }, html`
      ${h.problem ? html`<p class="msg err">${h.problem}</p>` : nothing}
      <pre class="code">${h.source}</pre>`);
  }
}
customElements.define("mira-hooks", MiraHooks);

// providerOf names the provider whose address an endpoint is; "" for a
// server of one's own.
const providerOf = (providers, endpoint) =>
  ((providers || []).find(p => p.base_url === String(endpoint || "").replace(/\/+$/, "")) || {}).key || "";
// CODEX is where a model signed in with a ChatGPT subscription is asked
// (docs/spec/subscription-sign-in.md); its token is "subscription".
const CODEX = "https://chatgpt.com/backend-api/codex";
const SUBSCRIPTION = "subscription";
const opts = (list, current) => list.map(([v, label]) => html`<option value=${v} ?selected=${v === (current ?? "")}>${label}</option>`);
const RIGHTS = ["read_house", "act_on_house", "remember", "messages", "web"];

// MiraEditor edits a model, an agent or a skill: as a dialog for a new one,
// inline in its opened card for one there is (<mira-editor inline>), so
// opening a card offers it for editing at once.
class MiraEditor extends Light {
  static properties = { e: { state: true }, kind: {}, name: {}, inline: { type: Boolean }, extra: { attribute: false } };
  connectedCallback() {
    super.connectedCallback();
    if (this.inline) this.open(this.kind, this.name);
  }
  open(kind, name) {
    edits().then(s => {
      if (!s) return;
      const isNew = !name;
      let form;
      if (kind === "model") {
        const first = (s.providers || [])[0];
        form = { name: name || "", ...(name ? s.models[name] : first ? { endpoint: first.base_url, privacy: "cloud" } : { privacy: "local" }) };
        form.provider = providerOf(s.providers, form.endpoint);
        form.access = "key";
        if (form.subscription) Object.assign(form, { provider: "openai", access: SUBSCRIPTION });
      }
      if (kind === "agent") {
        const a = name ? s.agents[name] : {};
        form = { name: name || "", ...a, tools_text: (a.tools || []).join(", "),
          tools_kind: (a.tools || []).length ? "list" : (a.tools_word || "none"), rights: a.rights || [] };
      }
      if (kind === "skill") {
        const sk = s.skills[name] || {};
        form = { ...sk, settings: { ...(sk.settings || {}) }, enabled: name && !sk.enabled ? true : sk.enabled };
        this.original = { description: sk.description || "", guide: sk.guide || "", agents: sk.agents || "", target: sk.target || "", mcp: sk.mcp || "" };
      }
      this.e = { kind, name, isNew, form, state: s, error: "", saving: false, mcp: null };
      if (!this.inline) this.updateComplete.then(() => { const d = this.querySelector("dialog"); if (d && !d.open) d.showModal(); });
      if (kind === "model" && name && !form.from_ha) this.loadModels();
      if (kind === "model" && form.access === SUBSCRIPTION) this.signInState();
    });
  }
  close() { const d = this.querySelector("dialog"); if (d && d.open) d.close(); this.e = null; clearTimeout(this.signInTimer); }
  disconnectedCallback() { super.disconnectedCallback(); clearTimeout(this.signInTimer); }
  set(key, value) { this.e = { ...this.e, saved: false, form: { ...this.e.form, [key]: value } }; }
  setSetting(key, value) { this.set("settings", { ...this.e.form.settings, [key]: value }); }
  async save() {
    const { kind, name, form } = this.e;
    let path, body;
    if (kind === "model") {
      const target = name || form.name.trim();
      path = "/v1/ui/edit/models/" + encodeURIComponent(target);
      body = { name: form.name.trim(), kind: form.kind || "", endpoint: form.endpoint || "", model: form.model || "", privacy: form.privacy || "",
        parallel: +form.parallel || 0, fallback: form.fallback || "", context_tokens: +form.context_tokens || 0,
        reasoning_effort: form.reasoning_effort || "", max_tool_rounds: +form.max_tool_rounds || 0, timeout: form.timeout || "",
        token: this.chatgpt() ? SUBSCRIPTION : form.token || "", token_clear: !!form.token_clear, warm_slots: !!form.warm_slots, warmup: !!form.warmup };
      if (String(form.temperature ?? "").trim() !== "") body.temperature = parseFloat(String(form.temperature).replace(",", "."));
    }
    if (kind === "agent") {
      path = "/v1/ui/edit/agents/" + encodeURIComponent(name || form.name.trim());
      body = { model: form.model || "", privacy: form.privacy || "" };
      if (!form.own) Object.assign(body, { description: form.description || "", context: form.context || "",
        tools: form.tools_kind === "list" ? form.tools_text.split(",").map(x => x.trim()).filter(Boolean) : [],
        tools_word: form.tools_kind === "read_only" ? "read_only" : "", rights: form.rights || [],
        conversation: !!form.conversation, max_rounds: +form.max_rounds || 0, instructions: form.instructions || "",
        input: form.input || "", output: form.output || "" });
    }
    if (kind === "skill" && this.inline) {
      const st = await edits();
      form.enabled = !!(((st && st.skills) || {})[name] || {}).enabled;
    }
    if (kind === "skill") {
      path = "/v1/ui/edit/skills/" + encodeURIComponent(name);
      const parts = form.own ? Object.keys(this.original).filter(k => (form[k] || "") !== this.original[k]) : [];
      body = { enabled: !!form.enabled, settings: form.settings || {}, parts,
        description: form.description || "", guide: form.guide || "", agents: form.agents || "", target: form.target || "", mcp: form.mcp || "" };
    }
    this.e = { ...this.e, saving: true, error: "" };
    try {
      await api("PUT", path, body);
      if (this.inline) this.e = { ...this.e, saving: false, saved: true };
      else this.close();
      edited();
    } catch (err) { this.e = { ...this.e, saving: false, error: err.message }; }
  }
  // deleteItem is not called remove: that would replace Element.remove,
  // which Lit calls when a closed card takes the editor out.
  async deleteItem() {
    const { kind, name } = this.e;
    if (!await ask({ text: T.ed_delete_confirm(name), ok: T.ed_delete, danger: true })) return;
    try {
      await api("DELETE", `/v1/ui/edit/${kind}s/` + encodeURIComponent(name));
      if (!this.inline) this.close();
      edited();
    } catch (err) { this.e = { ...this.e, error: err.message }; }
  }
  // setProvider takes a provider's address and privacy; a server of one's
  // own gets the address field and counts as local.
  setProvider(key) {
    const p = (this.e.state.providers || []).find(p => p.key === key);
    const f = this.e.form;
    const endpoint = p ? p.base_url : providerOf(this.e.state.providers, f.endpoint) || f.endpoint === CODEX ? "" : f.endpoint;
    this.e = { ...this.e, models: null, check: null, signin: null, form: { ...f, provider: key, endpoint, access: "key", privacy: p ? "cloud" : "local" } };
    this.loadModels();
  }
  // chatgpt tells whether the form's model signs in with a ChatGPT
  // subscription instead of a key.
  chatgpt() { const f = this.e.form; return f.provider === "openai" && f.access === SUBSCRIPTION; }
  // setAccess chooses between a key and the subscription: for OpenAI the
  // subscription is a sign-in and another address; for Anthropic only the
  // token field's words change (docs/spec/subscription-sign-in.md, decision 7).
  setAccess(access) {
    const f = this.e.form;
    const p = (this.e.state.providers || []).find(p => p.key === f.provider);
    const endpoint = f.provider === "openai" ? (access === SUBSCRIPTION ? CODEX : p.base_url) : f.endpoint;
    this.e = { ...this.e, models: null, check: null, signin: null, form: { ...f, access, endpoint, model: f.provider === "openai" ? "" : f.model } };
    if (this.chatgpt()) this.signInState(); else this.loadModels();
  }
  // signInName is the model's name the sign-in is kept under.
  signInName() { return this.e.name || this.e.form.name.trim(); }
  async signInState() {
    const name = this.signInName();
    if (!name) { this.e = { ...this.e, signin: { state: "none" } }; return; }
    try {
      const st = await api("GET", `/v1/ui/edit/models/${encodeURIComponent(name)}/sign-in`);
      this.gotSignIn(st);
    } catch (err) { this.e = { ...this.e, signin: { state: "failed", error: err.message } }; }
  }
  async signIn() {
    const name = this.signInName();
    if (!name) { this.e = { ...this.e, signin: { state: "none", error: T.signin_name_first } }; return; }
    this.e = { ...this.e, signin: { state: "starting" } };
    try {
      this.gotSignIn(await api("POST", `/v1/ui/edit/models/${encodeURIComponent(name)}/sign-in`));
    } catch (err) { this.e = { ...this.e, signin: { state: "failed", error: err.message } }; }
  }
  async signOut() {
    try {
      this.gotSignIn(await api("DELETE", `/v1/ui/edit/models/${encodeURIComponent(this.signInName())}/sign-in`));
    } catch (err) { this.e = { ...this.e, signin: { state: "failed", error: err.message } }; }
  }
  // gotSignIn shows the sign-in's state; while Mira waits for the user, the
  // page asks again every three seconds, and once signed in it lists the
  // subscription's models.
  gotSignIn(st) {
    if (!this.e) return;
    const was = (this.e.signin || {}).state;
    this.e = { ...this.e, signin: st };
    clearTimeout(this.signInTimer);
    if (st.state === "waiting") this.signInTimer = setTimeout(() => this.e && this.chatgpt() && this.signInState(), 3000);
    if (st.state === "signed_in" && was !== "signed_in") this.loadModels();
  }
  // setKind chooses between a model that writes texts and a decision
  // model (docs/spec/decision-models.md, decision 12): the list of models
  // is asked anew for that kind.
  setKind(kind) {
    this.e = { ...this.e, models: null, check: null, form: { ...this.e.form, kind, model: "" } };
    this.loadModels();
  }
  // loadModels asks the model's server which models it offers; without an
  // answer the model stays a text field.
  async loadModels() {
    const f = this.e.form;
    if (!f.endpoint) { this.e = { ...this.e, models: null }; return; }
    this.e = { ...this.e, models: { wait: true } };
    try {
      const r = await api("POST", "/v1/ui/edit/model-list", { name: this.signInName(), kind: f.kind || "", endpoint: f.endpoint, token: this.chatgpt() ? SUBSCRIPTION : f.token || "" });
      this.e = { ...this.e, models: r };
    } catch (err) { this.e = { ...this.e, models: { error: err.message } }; }
  }
  pickModel(value) {
    this.set("model", value);
    this.checkModel();
  }
  // checkModel tries the model as the form has it; when it answers, the
  // context field gets what its server says (or the size that holds).
  async checkModel() {
    const f = this.e.form;
    if (!f.endpoint || !f.model) { this.e = { ...this.e, check: null }; return; }
    this.e = { ...this.e, check: { wait: true } };
    try {
      const r = await api("POST", "/v1/ui/edit/model-check", { name: this.signInName(), kind: f.kind || "", endpoint: f.endpoint, model: f.model, token: this.chatgpt() ? SUBSCRIPTION : f.token || "", privacy: f.privacy || "" });
      this.e = { ...this.e, check: r, form: r.ok && r.context_tokens ? { ...this.e.form, context_tokens: r.context_tokens } : this.e.form };
    } catch (err) { this.e = { ...this.e, check: { ok: false, error: err.message } }; }
  }
  async checkMCP() {
    this.e = { ...this.e, mcp: { wait: true } };
    try {
      const r = await api("POST", `/v1/ui/edit/skills/${encodeURIComponent(this.e.name)}/mcp-check`, { settings: this.e.form.settings });
      this.e = { ...this.e, mcp: r };
    } catch (err) { this.e = { ...this.e, mcp: { ok: false, error: err.message } }; }
  }
  field(label, key, attrs = {}) {
    const f = this.e.form;
    return html`<label>${label}</label>
      <input type=${attrs.type || "text"} .value=${f[key] ?? ""} placeholder=${attrs.placeholder || ""}
        ?disabled=${!!attrs.disabled} @input=${ev => this.set(key, ev.target.value)}>`;
  }
  area(label, key, rows = 4, hint = "") {
    return html`<label class="wide-label">${label}${hint ? html` <span class="hint">${hint}</span>` : nothing}</label>
      <textarea class="wide code" rows=${rows} .value=${this.e.form[key] || ""} @input=${ev => this.set(key, ev.target.value)}></textarea>`;
  }
  modelForm() {
    const { form: f, state: s, name } = this.e;
    const locked = f.from_ha;
    const decision = f.kind === "decision";
    // A model that writes texts falls back only to one that does too.
    const others = Object.keys(s.models).filter(n => n !== (name || f.name) && (decision || s.models[n].kind !== "decision"));
    const price = this.e.check && this.e.check.ok && this.e.check.price_per_million != null ? this.e.check.price_per_million : null;
    return html`
      ${locked ? html`<p class="msg err">${T.ed_main_ha}${f.move_error ? html`<br><code>${f.move_error}</code>` : nothing}</p>` : nothing}
      <div class="grid">
        ${name === "main" ? nothing : this.field(T.ed_name, "name", { placeholder: "smart" })}
        <label>${T.mod_provider}</label><select ?disabled=${locked} @change=${ev => this.setProvider(ev.target.value)}>
          ${opts([...(s.providers || []).map(p => [p.key, p.name]), ["", T.ed_provider_custom]], f.provider)}</select>
        ${f.provider ? nothing : html`<label>${T.mod_endpoint}</label>
          <input .value=${f.endpoint ?? ""} placeholder="http://…/v1" ?disabled=${locked}
            @input=${ev => this.set("endpoint", ev.target.value)} @change=${() => { this.loadModels(); this.checkModel(); }}>`}
        ${f.provider === "openai" || f.provider === "anthropic" ? html`<label>${T.mod_access}</label>
          <select ?disabled=${locked} @change=${ev => this.setAccess(ev.target.value)}>
            ${opts([["key", T.access_key], [SUBSCRIPTION, f.provider === "openai" ? T.access_chatgpt : T.access_claude]], f.access)}</select>` : nothing}
        ${this.chatgpt() ? this.signInRow() : html`
        <label>${f.provider === "anthropic" && f.access === SUBSCRIPTION ? T.mod_setup_token : T.mod_token}</label><input type="password" autocomplete="new-password" ?disabled=${locked} .value=${f.token || ""}
          placeholder=${f.token_set ? T.ed_token_keep : ""} @input=${ev => this.set("token", ev.target.value)}
          @change=${() => { this.loadModels(); this.checkModel(); }}>
        ${f.provider === "anthropic" && f.access === SUBSCRIPTION ? html`<span></span><span class="hint">${T.hint_setup_token}</span>` : nothing}
        ${f.token_set && !locked ? html`<span></span><label class="checkline"><input type="checkbox" .checked=${!!f.token_clear}
          @change=${ev => this.set("token_clear", ev.target.checked)}> ${T.ed_token_clear}</label>` : nothing}`}
        ${name === "main" ? nothing : html`<label>${T.mod_kind}</label><select ?disabled=${locked} @change=${ev => this.setKind(ev.target.value)}>
          ${opts([["", T.kind_generation], ["decision", T.kind_decision]], f.kind || "")}</select>`}
        <label>${T.mod_model}</label>${this.modelPicker(locked)}
        <label>${T.mod_privacy}</label><select ?disabled=${locked} @change=${ev => this.set("privacy", ev.target.value)}>
          ${opts([["local", T.privacy_local], ["cloud", T.privacy_cloud]], f.privacy)}</select>
        ${this.field(T.mod_parallel, "parallel", { type: "number", disabled: locked })}
        <label>${T.mod_fallback}</label><select ?disabled=${locked} @change=${ev => this.set("fallback", ev.target.value)}>
          ${opts([["", "–"], ...others.map(n => [n, n])], f.fallback)}</select>
        ${this.field(T.ed_context_tokens, "context_tokens", { type: "number", disabled: locked })}
        ${price == null ? nothing : html`<span></span><span class="hint">${price === 0 ? T.mod_price_free : T.mod_price(price)}</span>`}
        ${decision ? this.field(T.mod_timeout, "timeout", { disabled: locked, placeholder: "60s" }) : html`
        <label>${T.mod_reasoning}</label><select ?disabled=${locked} @change=${ev => this.set("reasoning_effort", ev.target.value)}>
          ${opts([["", "–"], ["none", "none"], ["low", "low"], ["medium", "medium"], ["high", "high"]], f.reasoning_effort)}</select>
        ${this.field(T.mod_temperature, "temperature", { disabled: locked, placeholder: "0.7" })}
        ${this.field(T.ed_tool_rounds, "max_tool_rounds", { type: "number", disabled: locked })}
        ${this.field(T.mod_timeout, "timeout", { disabled: locked, placeholder: "60s" })}
        ${f.privacy === "local" ? html`<span></span><label class="checkline"><input type="checkbox" ?disabled=${locked}
          .checked=${!!f.warm_slots} @change=${ev => this.set("warm_slots", ev.target.checked)}> ${T.ed_warm_slots}</label>` : nothing}
        ${f.privacy === "local" && !f.warm_slots ? html`<span></span><label class="checkline"><input type="checkbox" ?disabled=${locked}
          .checked=${!!f.warmup} @change=${ev => this.set("warmup", ev.target.checked)}> ${T.ed_warmup}</label>` : nothing}`}
      </div>
      <p class="hint">${s.encrypted ? T.ed_secrets_encrypted : T.ed_secrets_plain}</p>`;
  }
  // signInRow is the sign-in with a ChatGPT subscription: its state, the
  // code to enter while Mira waits, and what can be done next.
  signInRow() {
    const st = this.e.signin || { state: "none" };
    const button = (label, fn, cls = "secondary") => html`<button class=${cls} type="button" @click=${fn}>${label}</button>`;
    let body;
    switch (st.state) {
      case "waiting":
        body = html`<div>${T.signin_waiting} <strong class="code">${st.code}</strong> –
          <a href=${st.url} target="_blank" rel="noopener">${st.url}</a><div class="hint">${T.loading}</div></div>`;
        break;
      case "starting":
        body = html`<div class="hint">${T.loading}</div>`;
        break;
      case "signed_in":
        body = html`<div>${T.signin_done} ${button(T.signin_again, () => this.signIn())} ${button(T.signin_out, () => this.signOut(), "danger")}</div>`;
        break;
      default:
        body = html`<div>${st.state === "failed" && st.error ? html`<div class="hint warn">${T.signin_failed(st.error)}</div>` : nothing}
          ${st.state === "expired" ? html`<div class="hint warn">${T.signin_expired(st.error || "")}</div>` : nothing}
          ${st.state === "none" && st.error ? html`<div class="hint warn">${st.error}</div>` : nothing}
          ${button(T.signin_start, () => this.signIn(), "primary")}</div>`;
    }
    return html`<label>${T.signin_label}</label>${body}`;
  }
  // modelPicker is a list of what the server offers; while there is no
  // list, a text field.
  modelPicker(locked) {
    const f = this.e.form, m = this.e.models;
    const list = m && m.models && m.models.length ? m.models : null;
    if (!list || locked) {
      return html`<div><input .value=${f.model ?? ""} ?disabled=${locked} @input=${ev => this.set("model", ev.target.value)}
          @change=${() => this.checkModel()}>
        ${m && m.wait ? html`<div class="hint">${T.loading}</div>` : m && !list && !locked ? html`<div class="hint warn">${T.ed_models_none}</div>` : nothing}
        ${this.checkHint()}</div>`;
    }
    const all = f.model && !list.includes(f.model) ? [f.model, ...list] : list;
    return html`<div><select @change=${ev => this.pickModel(ev.target.value)}>
      ${opts([["", "–"], ...all.map(n => [n, n])], f.model)}</select>${this.checkHint()}</div>`;
  }
  // checkHint says under the model why it did not answer; nothing when it did.
  checkHint() {
    const c = this.e.check;
    if (!c || c.ok) return nothing;
    if (c.wait) return html`<div class="hint">${T.ed_checking}</div>`;
    return html`<div class="hint warn">${T["ed_check_" + c.reason] || c.error}</div>`;
  }
  agentForm() {
    const { form: f, state: s, isNew } = this.e;
    const models = [["", T.ed_model_default], ...Object.keys(s.models).filter(n => s.models[n].kind !== "decision").map(n => [n, n])];
    const common = html`
      <label>${T.cat_model}</label><select @change=${ev => this.set("model", ev.target.value)}>${opts(models, f.model)}</select>
      <label>${T.ed_privacy}</label><select @change=${ev => this.set("privacy", ev.target.value)}>
        ${opts([["", T.ed_privacy_any], ["local", T.ed_privacy_local]], f.privacy)}</select>`;
    if (f.own) return html`<p class="hint">${T.ed_own_agent}</p><div class="grid">${common}</div>`;
    return html`<div class="grid">
        ${isNew ? this.field(T.ed_name, "name", { placeholder: "recherche" }) : nothing}
        ${this.field(T.cat_description, "description")}
        ${common}
        <label>${T.cat_context}</label><select @change=${ev => this.set("context", ev.target.value)}>
          ${opts([["", T.context_isolated || "isolated"], ["background", T.context_background || "background"]], f.context)}</select>
        <label>${T.cat_tools}</label><select @change=${ev => this.set("tools_kind", ev.target.value)}>
          ${opts([["none", T.tools_none || "none"], ["read_only", T.tools_read_only || "read_only"], ["list", T.ed_tools_list]], f.tools_kind)}</select>
        ${f.tools_kind === "list" ? html`<span></span><input .value=${f.tools_text || ""} placeholder="web_page, web_search"
          @input=${ev => this.set("tools_text", ev.target.value)}>` : nothing}
        <label>${T.cat_rights}</label><div>${RIGHTS.map(r => html`<label class="checkline"><input type="checkbox"
          .checked=${(f.rights || []).includes(r)} @change=${ev => this.set("rights", ev.target.checked ? [...(f.rights || []), r] : (f.rights || []).filter(x => x !== r))}>
          ${T["right_" + r] || r}</label> `)}</div>
        <label>${T.ed_conversation}</label><input type="checkbox" .checked=${!!f.conversation} @change=${ev => this.set("conversation", ev.target.checked)}>
        ${this.field(T.cat_rounds, "max_rounds", { type: "number", placeholder: "8" })}
      </div>
      ${this.area(T.ed_instructions, "instructions", 6)}
      ${this.area(T.ed_input, "input", 3, T.ed_yaml)}
      ${this.area(T.ed_output, "output", 3, T.ed_yaml)}
      ${(f.used_by || []).length ? html`<p class="hint">${T.ed_used_by}: ${f.used_by.join(", ")}</p>` : nothing}`;
  }
  skillForm() {
    const { form: f, name } = this.e;
    const cat = ((catalogData || {}).skills || []).find(x => x.name === name) || {};
    return html`
      ${this.inline ? nothing : html`
        <label class="checkline"><input type="checkbox" .checked=${!!f.enabled} @change=${ev => this.set("enabled", ev.target.checked)}> ${T.ed_enabled}</label>
        ${!f.enabled ? html`<p class="hint">${T.ed_disable_hint}</p>` : nothing}`}
      ${(f.setting_defs || []).length ? html`<h4>${T.cat_settings}</h4><div class="grid">${f.setting_defs.map(d => html`
        <label title=${d.description || ""}>${d.label || d.name}${d.required ? " *" : ""}</label>
        <div>${d.secret ? html`<input type="password" autocomplete="new-password" .value=${f.settings[d.name] || ""}
            placeholder=${d.secret_set ? T.ed_token_keep : ""} @input=${ev => this.setSetting(d.name, ev.target.value)}>`
          : html`<input .value=${f.settings[d.name] || ""} @input=${ev => this.setSetting(d.name, ev.target.value)}>`}
          ${d.description ? html`<div class="hint">${d.description}</div>` : nothing}</div>`)}</div>` : nothing}
      ${cat.mcp || f.mcp || cat.phonebook || name === "telefon" ? html`<div class="actions left"><button class="secondary" @click=${e => { e.preventDefault(); this.checkMCP(); }}>${T.ed_mcp_check}</button>
        ${this.mcpResult()}</div>` : nothing}
      ${f.own ? html`
        <h4>${T.ed_skill_file}</h4>
        ${f.read_only ? html`<p class="msg warn-box">${f.read_only}</p>` : html`
          <div class="grid">${this.field(T.cat_description, "description")}</div>
          ${this.area(T.cat_guide, "guide", 10)}
          ${this.area(T.cat_agents, "agents", 5, T.ed_yaml)}
          ${this.area(T.cat_target, "target", 5, T.ed_yaml)}
          ${this.area(T.cat_mcp, "mcp", 4, T.ed_yaml)}`}`
        : html`<p class="hint">${T.ed_bundled}</p>`}
      <p class="hint">${this.e.state.encrypted ? T.ed_secrets_encrypted : T.ed_secrets_plain}</p>`;
  }
  mcpResult() {
    const m = this.e.mcp;
    if (!m) return nothing;
    if (m.wait) return html`<span class="check-wait"><span class="spinner"></span></span>`;
    if (m.ok && m.books) return html`<span class="ok">${T.ed_book_ok(m.contacts, m.books, m.ms)}</span>`;
    return m.ok ? html`<span class="ok">${T.ed_mcp_ok(m.tools, m.ms)}${(m.missing || []).length ? html` <span class="warn">${T.cat_missing}: ${m.missing.join(", ")}</span>` : nothing}</span>`
      : html`<span class="warn">${m.error}</span>`;
  }
  render() {
    const e = this.e;
    const title = !e ? "" : e.isNew ? T["ed_new_" + e.kind] : T.ed_title(e.name);
    const canDelete = e && !e.isNew && ((e.kind === "model" && e.name !== "main" && e.form.in_file) || (e.kind === "agent" && !e.form.own));
    if (this.inline) return !e ? html`<p class="hint">${T.loading}</p>` : html`
      <form class="inline-editor" @submit=${ev => { ev.preventDefault(); this.save(); }}>
        ${e.kind === "model" ? this.modelForm() : e.kind === "agent" ? this.agentForm() : this.skillForm()}
        ${e.error ? html`<p class="msg err">${e.error}</p>` : nothing}
        <div class="actions left">
          <button class="primary" type="submit" ?disabled=${e.saving || (e.kind === "model" && e.form.from_ha)}>${buttonIcon("save")} ${T.ed_apply}</button>
          ${this.extra || nothing}
          ${e.saved ? html`<span class="ok">${T.ed_applied}</span>` : nothing}
          <span class="spacer"></span>
          ${canDelete ? html`<button class="danger" @click=${ev => { ev.preventDefault(); this.deleteItem(); }}>${T.ed_delete}</button>` : nothing}
        </div>
      </form>`;
    return html`<dialog class="mira-dialog wide" @close=${() => { this.e = null; }}>
      <form method="dialog" @submit=${ev => { ev.preventDefault(); this.save(); }}>
        ${e ? html`<h3>${title}</h3>
          ${e.kind === "model" ? this.modelForm() : e.kind === "agent" ? this.agentForm() : this.skillForm()}
          ${e.error ? html`<p class="msg err">${e.error}</p>` : nothing}
          <div class="actions">
            ${canDelete ? html`<button class="danger" @click=${ev => { ev.preventDefault(); this.deleteItem(); }}>${T.ed_delete}</button>` : nothing}
            <span class="spacer"></span>
            <button class="secondary" @click=${ev => { ev.preventDefault(); this.close(); }}>${T.ed_cancel}</button>
            <button class="primary" type="submit" ?disabled=${e.saving || (e.kind === "model" && e.form.from_ha)}>${T.ed_save}</button>
          </div>` : nothing}
      </form>
    </dialog>`;
  }
}
customElements.define("mira-editor", MiraEditor);
// One editor for the page, opened by the pages' buttons.
let catalogData = null;
const editorEl = document.createElement("mira-editor");
document.body.appendChild(editorEl);
function openEditor(kind, name) {
  catalog().then(d => { catalogData = d; editorEl.open(kind, name); });
}
// An admin sees a restart named before this page opened (another window's
// save, or one before a reload).
if (isAdmin) edits();
