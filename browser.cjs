const {extractTables,collectTable}=require("./tables.cjs");
const {inventory,captureFigure}=require("./graphics.cjs");
let figures;
const {structuredPage}=require("./structured.cjs");
const metrics = require("./metrics.cjs");
const bench = require("./workbench.cjs");
// Playwright worker. One disposable browser per session, no profile sharing.
const site = require("./site.cjs");
const { chromium } = require("playwright-core");
const { createInterface } = require("node:readline");
const { createHash } = require("node:crypto");
const hash = (s) => createHash("sha256").update(s).digest("hex");
const prompts = new WeakMap(),
  traces = new WeakMap();
const events = [],
  history = [];
let previousView,
  manual = false;
function log(list, event) {
  event.at = Date.now();
  list.push(event);
  if (list.length > 60) list.shift();
}
let browser,
  context,
  page,
  revision = 0,
  serial = 0,
  denied = 0;
const tabs = new Map(),
  refs = new Map(),
  last = new WeakMap();
const reply = (data) => process.stdout.write(JSON.stringify(data) + "\n");

let personal = false,
  sharedPage,
  sharedUrl;
async function start({ proxy, key, personal: privateWindow }) {
  personal = privateWindow === true;
  browser = await chromium.launch({
    headless: !personal || process.env.MAGELLAN_TEST_HEADLESS === "1",
    channel: process.env.MAGELLAN_CHANNEL || "chrome",
    proxy: {
      server: proxy,
      username: "magellan",
      password: key,
      bypass: "<-loopback>",
    },
    args: [
      ...(!personal ? ["--enable-blink-features=WebMCP"] : []),
      "--disable-quic",
      "--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
    ],
    timeout: 15000,
  });
  context = await browser.newContext({
    acceptDownloads: false,
    serviceWorkers: "block",
    locale: "es-ES",
    viewport: { width: 1280, height: 840 },
    reducedMotion: "reduce",
  });
  context.setDefaultTimeout(4500);
  context.setDefaultNavigationTimeout(17500);
  await context.routeWebSocket("**/*", (socket) => socket.close());
  await context.route("**/*", (route) => {
    const req = route.request();
    if (
      !req.url().startsWith("https://") ||
      (!personal && !["GET", "HEAD"].includes(req.method())) ||
      req.resourceType() === "media"
    ) {
      denied++;
      return route.abort();
    }
    return personal ? route.continue() : bench.intercept(route);
  });
  context.on("page", (p) => {
    if (tabs.size >= 6) return void p.close().catch(() => {});
    const id = String(++serial);
    tabs.set(id, p);
    if (!personal) site.watch(p);
    const invalidate = () => epochs.set(p, (epochs.get(p) || 0) + 1);
    p.on("frameattached", invalidate);
    p.on("framedetached", invalidate);
    p.on("framenavigated", (f) => {
      invalidate();
      if (f === p.mainFrame()) {
        prompts.delete(p);
        generation.set(p, (generation.get(p) || 0) + 1);
      }
    });
    const origin = (url) => {
      try {
        return new URL(url).origin;
      } catch {
        return "";
      }
    };
    const detail = (data) => {
      if (traces.has(p)) log(traces.get(p), data);
    };
    const resource = (req) => {
      try {
        const url = new URL(req.url());
        return {
          origin: url.origin,
          path: url.pathname.slice(0, 200),
          type: req.resourceType(),
          method: req.method(),
        };
      } catch {
        return {};
      }
    };
    p.on("pageerror", (err) =>
      detail({ error: String(err.message).slice(0, 320) }),
    );
    const timing = new WeakMap();
    p.on("requestfinished", async (req) => {
      const row = timing.get(req);
      if (!row) return;
      const t = req.timing();
      if (t.responseEnd >= 0) row.elapsed_ms = Math.round(t.responseEnd);
      if (t.responseStart >= 0) row.first_byte_ms = Math.round(t.responseStart);
      const sizes = await req.sizes().catch(() => null);
      if (sizes) row.encoded_body_bytes = sizes.responseBodySize;
    });
    p.on("response", (response) => {
      if (traces.has(p)) {
        const row = {
          ...resource(response.request()),
          status: response.status(),
          mime: response.headers()["content-type"]?.split(";")[0],
        };
        timing.set(response.request(), row);
        detail(row);
      }

      if (
        response.status() >= 400 ||
        ["xhr", "fetch", "document"].includes(response.request().resourceType())
      )
        log(events, {
          tab: id,
          origin: origin(response.url()),
          status: response.status(),
          type: response.request().resourceType(),
        });
    });
    p.on("requestfailed", (req) =>
      log(events, {
        tab: id,
        origin: origin(req.url()),
        type: req.resourceType(),
        failed: true,
      }),
    );
    p.on("console", (msg) => {
      if (traces.has(p))
        detail({ console: msg.type(), text: msg.text().slice(0, 320) });
      if (["warning", "error"].includes(msg.type()))
        log(events, {
          tab: id,
          console: msg.type(),
          line: msg.location().lineNumber,
        });
    });
    p.on("close", () => tabs.delete(id));
    p.on("dialog", (d) => {
      const expected = prompts.get(p);
      prompts.delete(p);
      const ok =
        !personal &&
        expected &&
        expected.expires > Date.now() &&
        expected.url === p.url() &&
        expected.text === d.message() &&
        d.type() !== "beforeunload";
      log(events, {
        tab: id,
        dialog: d.type(),
        message: personal ? undefined : d.message().slice(0, 240),
        decision: ok ? "accept" : "dismiss",
      });
      if (ok) d.accept(expected.value).catch(() => {});
      else d.dismiss().catch(() => {});
    });
    p.on("download", (d) => d.cancel().catch(() => {}));
  });
  return context;
}

const focusByPage = new WeakMap(),
  frameIDs = new WeakMap(),
  epochs = new WeakMap(),
  generation = new WeakMap();
let frameSerial = 0;
function frameID(frame) {
  if (!frame.parentFrame()) return "top";
  if (!frameIDs.has(frame)) frameIDs.set(frame, "frame" + ++frameSerial);
  return frameIDs.get(frame);
}
function focused() {
  const f = focusByPage.get(page);
  return f && !f.isDetached() ? f : page.mainFrame();
}
function visibleFrames() {
  return page
    .frames()
    .filter(
      (f) =>
        !f.parentFrame() ||
        f.url().startsWith("https://") ||
        f.url() === "about:srcdoc",
    );
}
// A matching bitmap is insufficient after a navigation, even at the same URL.
function currentDocument(view) {
  return (
    view?.page === page &&
    !page.isClosed() &&
    view.epoch === epochs.get(page) &&
    view.url === page.url() &&
    view.frame === focused()
  );
}
function checkDocument() {
  if (!currentDocument(previousView))
    throw Error("Document changed. Observe first.");
}
async function checkImage(r) {
  checkDocument();
  if (
    !previousView.shot ||
    r.revision !== previousView.key ||
    hash(await screenshot()) !== previousView.shot
  )
    throw Error("Image changed. Observe with image=true first.");
  checkDocument();
}
async function screenshot() {
  return page.screenshot({ type: "jpeg", quality: 76, timeout: 6000 });
}
// Keep exact node identities outside of markup. No selector or code from a caller.
function scan({ query, offset, textOffset, protect, verifyControl, focusOnly, keyAction, rankControls, goalRank }) {
  const clean = (s) =>
    String(s || "")
      .replace(/\s+/g, " ")
      .trim()
      .slice(0, 160);
  function roleOf(n) {
    if(n.getAttribute("role")) return n.getAttribute("role");
    if(n.localName==="td"&&n.closest('[role=grid],[role=treegrid]')) return "gridcell";
    return n.tagName==="A"?"link":n.tagName==="INPUT"?n.type:n.localName;
  }
  function hasFocus(n) {
    return n.getRootNode().activeElement===n && !n.shadowRoot?.activeElement;
  }
  function activeNode(n) {
    const id=n.getAttribute("aria-activedescendant");
    return id&&id.length<=256?n.getRootNode().getElementById(id)||undefined:undefined;
  }
  function keyboardState(n) {
    const role=roleOf(n);
    const state={focused:hasFocus(n)||undefined};
    if(role==="slider"||role==="spinbutton"||n.matches('input[type="range"]')){
      for(const field of ["now","min","max"]) {
        const value=n.matches('input[type="range"]')?(field==="now"?n.value:n[field]):n.getAttribute("aria-value"+field);
        if(value&&value.length<=36&&Number.isFinite(Number(value))) state["value_"+field]=value;
      }
      const text=clean(n.getAttribute("aria-valuetext"));
      if(text) state.value_text=text;
    }
    const token=n.getAttribute("aria-activedescendant");
    if(token&&token.length<=256){
      const root=n.getRootNode();
      const entry=root.getElementById(token);
      const owners=[n,...["aria-controls","aria-owns"].flatMap(key=>
        (n.getAttribute(key)||"").split(/\s+/).slice(0,8).map(id=>id&&root.getElementById(id)))];
      if(entry&&owners.some(parent=>parent&&parent.contains(entry))&&
        entry.checkVisibility({visibilityProperty:true,opacityProperty:true})&&!entry.closest('[aria-hidden=true]')){
        const label=clean(entry.getAttribute("aria-label")||entry.innerText);
        if(label) state.active_descendant=label;
      }
    }
    return state;
  }
  function describe(n) {
    const label = n.labels?.[0];
    const legacy = clean(n.getAttribute("aria-label") || label?.innerText ||
      n.placeholder || n.title || n.innerText || n.querySelector("img")?.alt ||
      (n.type === "submit" ? n.value : "") || n.name);
    const labelled = (n.getAttribute("aria-labelledby") || "").split(/\s+/)
      .filter(Boolean).map(id => n.getRootNode().getElementById(id)?.textContent || "").join(" ").trim();
    let caption;
    if (label?.contains(n) && n.localName === "select") {
      const copy = label.cloneNode(true);
      for (const field of copy.querySelectorAll("input,textarea,select,button")) field.remove();
      caption = copy.textContent.trim();
    }
    if(roleOf(n)==="treeitem"&&!labelled&&!n.getAttribute("aria-label")){
      const parts=Array.from(n.childNodes).filter(el=>el.nodeType===3||
        (el.nodeType===1&&!el.matches('[role=group],ul,ol,[aria-hidden=true]')&&el.checkVisibility({visibilityProperty:true,opacityProperty:true})));
      caption=clean(parts.map(el=>el.nodeType===3?el.textContent:el.innerText).join(" "));
    }
    const name = clean(labelled || n.getAttribute("aria-label") || caption || legacy);
    const readOnly = !!n.readOnly || n.getAttribute("aria-readonly") === "true";
    const editable = !readOnly && (n.localName === "textarea" || n.isContentEditable ||
      (n.localName === "input" && ["text", "search", "url"].includes(n.type)));
    return { name, legacy_name: legacy !== name && legacy || undefined,
      read_only: readOnly || undefined, editable: editable || undefined,
      required: n.required || n.getAttribute("aria-required") === "true" || undefined,
      invalid: n.getAttribute("aria-invalid") === "true" || undefined };
  }
  const disabled = (n) => n.matches(":disabled") || !!n.closest('[aria-disabled="true"],[inert]');
  if (verifyControl) {
    const {node, item, active} = verifyControl;
    const current = describe(node);
    const state=keyboardState(node);
    return node.isConnected && roleOf(node)===item.role && !disabled(node) && current.name === item.name &&
      (!keyAction||activeNode(node)===active&&(!item.focused||state.focused===true)&&
       state.active_descendant===item.active_descendant&&state.value_now===item.value_now) &&
      !!current.editable === !!item.editable && !!current.read_only === !!item.read_only &&
      (!item.href || node.href.slice(0, 450) === item.href);
  }
  const items = [],
    nodes = [];
  const selector =
    "ul,ol,[role=list],a[href],button,input:not([type=hidden]),textarea,select,summary,[role=button],[role=link],[role=tab],[role=checkbox],[role=menuitem],[role=combobox],[role=option],[role=slider],[role=spinbutton],[role=treeitem],[role=radio],[role=switch],[role=menuitemcheckbox],[role=menuitemradio],[role=listbox],[role=gridcell][tabindex],td[tabindex],th[tabindex],[contenteditable=true]";
  let total = 0;
  // Match terms locally, before paging. Preserve DOM order on a tie.
  const fold = s => s.normalize("NFKD").replace(/\p{M}/gu,"").toLowerCase();
  const terms = rankControls ? [...new Set(fold(query).match(/[\p{L}\p{N}]+/gu)||[])] : [];
  if (rankControls && (!terms.length || terms.length>12))
    throw Error("Escribe de uno a doce términos para ordenar controles.");
  const ranked = [];
  function scoreFor(name, href) {
    const label=fold(name), path=fold((href||"").split(/[?#]/)[0].replace(/^https:\/\/[^/]+/,""));
    const words=new Set(label.match(/[\p{L}\p{N}]+/gu)||[]);
    let count=0, quality=0;
    for(const word of terms) {
      const match=words.has(word)?4:label.includes(word)?2:path.includes(word)?1:0;
      if(match){ count++; quality+=match; }
    }
    return count*100+quality;
  }
  const destinations = new Set();
  function sectionLabel(n) {
    if (!goalRank || n.localName!=="a" || typeof n.href!=="string" || !n.hash ||
        n.href.split("#")[0]!==location.href.split("#")[0]) return;
    let id;
    try {id=decodeURIComponent(n.hash.slice(1));} catch {return;}
    const target=document.getElementById(id)||[...document.getElementsByName(id)].find(e=>e.localName==="a");
    if (!target) return;
    const headings="h1,h2,h3,h4,h5,h6,[role=heading]";
    const marker=target.localName==="a" && !target.children.length && !clean(target.textContent);
    const heading=target.closest(headings) || target.querySelector(headings) ||
      (marker && target.nextElementSibling?.matches(headings) ? target.nextElementSibling : null);
    if(heading?.checkVisibility({opacityProperty:true,visibilityProperty:true}))
      return clean(heading.innerText)||undefined;
  }
  function collect(root) {
    for (const n of root.querySelectorAll("*")) {
      if (n.shadowRoot) collect(n.shadowRoot);
      if (
        !n.matches(selector) ||
        (focusOnly&&!hasFocus(n)) ||
        disabled(n) ||
        !n.checkVisibility({ visibilityProperty: true, opacityProperty: true })
      )
        continue;
      const rect = n.getBoundingClientRect();
      if (!rect.width || !rect.height) continue;
      const role = roleOf(n);
      const description = describe(n);
      const { name, legacy_name } = description;
      const href =
        n.localName === "a" &&
        typeof n.href === "string" &&
        n.href.startsWith("https://")
          ? n.href.slice(0, 450)
          : undefined;
      if (rankControls) {
        if(goalRank) {
          if(["ul","ol","list"].includes(role))continue;
          if(href) {
            const key=JSON.stringify([name,n.href]);
            if(n.href===location.href||destinations.has(key))continue;
            destinations.add(key);
          }
        }
        const label=sectionLabel(n);
        const score=scoreFor(label?name+" "+label:name,goalRank&&n.hash?undefined:href);
        if(score) ranked.push({n,score:score-(["ul","ol","list"].includes(role)?1:0)});
        continue;
      }
      if (
        query &&
        !(name + " " + (legacy_name || "") + " " + role + " " + (href || "")).toLowerCase().includes(query)
      )
        continue;
      if (total++ < offset || nodes.length >= 45) continue;
      push(n, description, role, rect, href);
    }
  }
  function push(n,description,role,rect,href,control_score) {
      const options =
        n.localName === "select"
          ? Array.from(n.options)
              .slice(0, 32)
              .map((o) => ({ name: clean(o.text), value: clean(o.value) }))
          : undefined;
      const box = [rect.x, rect.y, rect.width, rect.height].map(Math.round);
      items.push({
        role,
        ...description,
        ...keyboardState(n),
        control_score,
        section_label:sectionLabel(n),
        href,
        options,
        multiple:n.localName==="select"&&n.multiple||undefined,
        option_count:n.localName==="select"?n.options.length:undefined,
        box,
        checked: n.checked || undefined,
        expanded: n.getAttribute("aria-expanded") ?? undefined,
        selected:
          n.localName === "select"
            ? clean(n.selectedOptions[0]?.text)
            : (n.getAttribute("aria-selected") ?? undefined),
        visible:
          rect.bottom > 0 &&
          rect.top < innerHeight &&
          rect.right > 0 &&
          rect.left < innerWidth,
      });
      nodes.push(n);
  }
  collect(document);
  if (rankControls) {
    total=ranked.length;
    ranked.sort((a,b)=>b.score-a.score);
    for(const {n,score} of ranked.slice(offset,offset+45)){
      const href=n.localName==="a" && typeof n.href==="string" && n.href.startsWith("https://")
        ? n.href.slice(0,450) : undefined;
      push(n,describe(n),roleOf(n),n.getBoundingClientRect(),href,score);
    }
  }
  const raw = document.body?.innerText || "";
  const lines = raw
    .slice(0, 1000000)
    .split("\n")
    .map((x) => x.trim())
    .filter(Boolean);
  const full = (
    rankControls ? lines.filter(s=>{const line=fold(s);return terms.some(term=>line.includes(term))}) :
    query ? lines.filter((s) => s.toLowerCase().includes(query)) : lines
  ).join("\n");
  let end = textOffset + 4600;
  if (/[\uD800-\uDBFF]/.test(full[end - 1] || "")) end++;
  return {
    nodes,
    activeNodes:Object.fromEntries(nodes.map((n,i)=>[i,activeNode(n)]).filter(([,v])=>v)),
    summary: {
      control_terms: rankControls ? query : undefined,
      contextText: protect ? raw.slice(0, 1000000) : undefined,
      total,
      items,
      text: full.slice(textOffset, end),
      text_offset: textOffset,
      next_text: end < full.length ? end : null,
      truncated: raw.length > 1000000,
      y: Math.round(scrollY),
      height: document.documentElement.scrollHeight,
    },
  };
}

async function observe(r, expectedTable) {
  if (!page || page.isClosed()) page = tabs.values().next().value;
  if (!page) throw Error("No open tab");
  await page
    .waitForLoadState("domcontentloaded", { timeout: 3500 })
    .catch(() => {});
  if (!page.url().startsWith("https://")) throw Error("No public HTTPS page");
  const offset = Math.max(0, r.offset || 0),
    query = (r.query || "").trim().toLowerCase();
  const frame = focused();
  const documentIdentity = { frame, epoch: epochs.get(page), url: page.url() };
  const group = await frame.evaluateHandle(scan, {
    focusOnly: r.op==="observe"&&r.value==="focus",
    protect: r.op === "guide" || r.protect,
    rankControls:!!r.rank_controls,
    goalRank:r.op==="guide"&&r.value==="goal"||!!r.goalRank,
    query,
    offset,
    textOffset: Math.max(0, r.text_offset || 0),
  });
  const summary = await group.evaluate(async (g) => {
    if (!g.nodes.length) return g.summary;
    // The browser intersects each control with the viewport, scroll containers
    // and any enclosing frames. A bounding box alone ignores ancestor clips.
    const visible = await new Promise((resolve) => {
      const seen = new Set();
      const obs = new IntersectionObserver((entries) => {
        for (const entry of entries)
          if (entry.isIntersecting && entry.intersectionRatio > 0)
            seen.add(entry.target);
        finish();
      });
      const timeout = setTimeout(finish, 450);
      function finish() {
        clearTimeout(timeout);
        obs.disconnect();
        resolve(seen);
      }
      for (const node of g.nodes) obs.observe(node);
    });
    g.summary.items.forEach((v, i) => {
      v.visible = v.visible && visible.has(g.nodes[i]);
    });
    return g.summary;
  });
  const nodes = await group.getProperty("nodes");
  const handles = await nodes.getProperties();
  const activeNodes=await group.getProperty("activeNodes");
  const activeHandles=await activeNodes.getProperties();
  await activeNodes.dispose();
  await group.dispose();
  await nodes.dispose();
  if (frame !== page.mainFrame())
    await Promise.all(
      summary.items.map(async (item, i) => {
        const b = await handles
          .get(String(i))
          .boundingBox()
          .catch(() => null);
        if (b) {
          item.box = [b.x, b.y, b.width, b.height].map(Math.round);
          const { height, width } = page.viewportSize();
          item.visible =
            item.visible &&
            b.y + b.height > 0 &&
            b.y < height &&
            b.x + b.width > 0 &&
            b.x < width;
        } else item.visible = false;
      }),
    );
  const contextDigest =
    summary.contextText === undefined ? null : hash(summary.contextText);
  delete summary.contextText;
  const fingerprint = hash(
    JSON.stringify([
      page.url(),
      frameID(frame),
      frame.url(),
      generation.get(page),
      page.viewportSize(),
      summary,
      contextDigest,
      query,
      offset,
      denied,
    ]),
  );
  if (
    r.delta &&
    r.op === "observe" &&
    !r.image &&
    currentDocument(previousView) &&
    previousView.fingerprint === fingerprint &&
    (!r.revision || r.revision === previousView.key)
  ) {
    // Identical markup is insufficient. Verify the actual handles before reusing refs.
    const same = await Promise.all(
      [...refs.values()].map(({ handle, active }, i) =>
        handle
          .evaluate((node, [current,oldEntry,newEntry]) => node === current && oldEntry===newEntry,
            [handles.get(String(i)),active,activeHandles.get(String(i))])
          .catch(() => false),
      ),
    );
    if (same.every(Boolean)) {
      await Promise.all([...handles.values(),...activeHandles.values()].map((h) => h.dispose()));
      return {
        url: page.url(),
        revision: previousView.key,
        unchanged: true,
        ...(bench.state().testing ? { network: bench.state() } : {}),
        total: summary.total,
        denied,
      };
    }
  }
  await Promise.all(
    [...refs.values()].flatMap(({ handle,active }) => [handle,active].filter(Boolean).map(h=>h.dispose().catch(()=>{}))),
  );
  refs.clear();
  revision++;
  summary.items.forEach((item, i) => {
    item.ref = "r" + revision + "." + i;
    refs.set(item.ref, { handle: handles.get(String(i)), active:activeHandles.get(String(i)), item, page, frame });
  });
  previousView = {
    ...documentIdentity,
    fingerprint,
    page,
    key: revision + "-" + fingerprint.slice(0, 16),
  };
  const result = {
    revision: previousView.key,
    viewport: page.viewportSize(),
    ...(bench.state().testing ? { network: bench.state() } : {}),
    tracing: traces.has(page),
    profiling: metrics.status(page),
    url: page.url(),
    title: await page.title(),
    frame: frameID(frame),
    frames: visibleFrames().map((f) => ({
      id: frameID(f),
      name: f.name().slice(0, 100),
      url: f.url().slice(0, 400),
      active: f === frame,
    })),
    ...summary,
    offset,
    denied,
    tabs: [...tabs].map(([id, p]) => ({
      id,
      active: p === page,
      url: p.url().slice(0, 500),
    })),
  };
  if (!query && !offset && !r.text_offset) {
    const previous = last.get(frame);
    if (previous) {
      const known = new Set(previous.split("\n"));
      result.changed = previous !== summary.text;
      result.removed = previous
        .split("\n")
        .filter((x) => !summary.text.split("\n").includes(x))
        .join("\n")
        .slice(0, 950);
      result.added = summary.text
        .split("\n")
        .filter((x) => !known.has(x))
        .join("\n")
        .slice(0, 950);
    }
    last.set(frame, summary.text);
  }
  if (
    r.op === "dataset" &&
    (!r.revision || !frame.url().startsWith("https://"))
  )
    throw Error("Extract the public table and provide its revision first");
  if (r.op === "extract" || r.op === "table" || r.op === "dataset") {
    const data = await frame.evaluate(
      extractTables,
      {
        table: Math.max(0, r.table || 0),
        row: Math.max(0, r.row || 0),
        column: Math.max(0, r.column || 0),
        single: r.op === "table" || r.op === "dataset",
        archive: r.op === "dataset",
        expected: expectedTable,
      },
    );
    if (r.op === "table" && !data.table_info.length)
      throw Error("Table no longer available. Extract again.");
    for (const entry of data.table_info) {
      if (
        (r.op === "table" || r.op === "dataset") &&
        r.revision &&
        r.revision !== entry.revision
      )
        throw Error("Table changed. Extract it again.");
    }
    if (r.op === "dataset") {
      if (!data.dataset) throw Error("Table no longer available");
      result.capture = {
        url: frame.url(),
        table: { ...data.dataset, revision: data.table_info[0].revision },
      };
      delete data.dataset;
    }
    if (!personal) {
      const current = frame.url();
      const structured = await frame.evaluate(structuredPage);
      if (frame.url() !== current) throw Error("Page changed. Extract again.");
      if (r.op === "extract") {
        Object.assign(data, structured);
        if(figures) await figures.list.dispose().catch(()=>{});
        figures=await inventory(frame);
        figures.revision=result.revision;
        if(!currentDocument(previousView)||current!==frame.url()) throw Error("Page changed. Extract again.");
        Object.assign(data,figures.preview);
      }
      else data.products = structured.products;
    }
    result.data = data;
  }
  if (r.op === "diagnose")
    result.diagnostics = {
      events,
      history,
      trace: traces.get(page),
      vitals: manual ? null : await metrics.vitals(page),
      performance: await page.evaluate(() => {
        const nav = performance.getEntriesByType("navigation")[0];
        const all = performance.getEntriesByType("resource");
        return {
          navigation_ms: Math.round(nav?.duration || 0),
          first_contentful_paint_ms:
            performance.getEntriesByName("first-contentful-paint")[0]
              ?.startTime ?? null,
          resources: all.length,
          transferred_bytes: all.reduce(
            (total, x) => total + x.transferSize,
            0,
          ),
          slowest: all
            .sort((a, b) => b.duration - a.duration)
            .slice(0, 8)
            .map((x) => ({
              type: x.initiatorType,
              duration_ms: Math.round(x.duration),
              transfer_bytes: x.transferSize,
            })),
        };
      }),

      frames: page.frames().length,
      denied,
      ...(await page.evaluate(() => ({
        ready: document.readyState,
        web_mcp: !!(document.modelContext || navigator.modelContext),
        pending_images: [...document.images].filter((n) => !n.complete).length,
        broken_images: [...document.images].filter(
          (n) => n.complete && !n.naturalWidth,
        ).length,
      }))),
    };
  if (r.op === "bundle") {
    result.captures = [];
    for (const [tab, p] of tabs) {
      const snapshot = await p.evaluate(() => {
        const raw = document.body?.innerText || "";
        const text = Array.from(raw.slice(0, 200000)).slice(0, 100000).join("");
        return {
          url: location.href,
          title: document.title.slice(0, 250),
          text,
          truncated: text.length < raw.length,
        };
      });
      result.captures.push({ tab, ...snapshot });
    }
  }
  if (r.op === "capture") {
    if (frame !== page.mainFrame() && !frame.url().startsWith("https://"))
      throw Error("Read the parent document for embedded markup");
    const text = await frame.locator("body").innerText();
    result.capture = {
      url: frame.url(),
      text: Array.from(text).slice(0, 300000).join(""),
      truncated: Array.from(text).length > 300000,
    };
  }
  if (r.op === "compare") {
    result.comparison = [];
    for (const [id, p] of tabs) {
      const row = { tab: id, url: p.url(), title: await p.title(), fields: [] };
      for (const field of (r.fields || []).slice(0, 12)) {
        const line = await p.evaluate(
          (f) =>
            (document.body?.innerText || "")
              .split("\n")
              .find((x) => x.toLowerCase().includes(f.toLowerCase()))
              ?.slice(0, 480) || null,
          field,
        );
        row.fields.push({ field, line });
      }
      result.comparison.push(row);
    }
  }
  result.manual = manual;
  if (r.image) {
    const shot = await screenshot();
    previousView.shot = hash(shot);
    result.image = shot.toString("base64");
    result.image_sha256 = hash(shot);
  }
  return result;
}

// A private window starts with the human. Only the single document they
// select can be shared. Navigation invalidates that document's grant.
let sharedGeneration = 0;
async function privateState() {
  const docs = [];
  for (const [id, p] of tabs) {
    try {
      const u = new URL(p.url());
      if (u.protocol === "https:" && !p.isClosed())
        docs.push({
          id,
          origin: u.origin,
          title: (await p.title()).slice(0, 140),
          version: String(generation.get(p) || 0),
        });
    } catch {}
  }
  return { personal: true, documents: docs, sharing: !!sharedPage };
}
function endReading() {
  sharedGeneration++;
  sharedPage = undefined;
  sharedUrl = undefined;
}
async function privateAction(r) {
  if (r.op === "personal" && r.ui) {
    page = await context.newPage();
    await page.goto(r.url, { waitUntil: "domcontentloaded" });
    return privateState();
  }
  if (r.op === "check" && r.ui) return privateState();
  if (r.op === "handoff" || (r.op === "revoke" && r.ui)) {
    endReading();
    return r.ui && r.op === "revoke" ? privateState() : { released: true };
  }
  if (r.op === "share" && r.ui) {
    endReading();
    const target = tabs.get(r.value);
    if (
      !target ||
      target.isClosed() ||
      !target.url().startsWith("https://") ||
      new URL(target.url()).origin !== r.expect ||
      String(generation.get(target) || 0) !== r.revision
    )
      throw Error("La pestaña ha cambiado. Actualiza la lista.");
    if (
      await target
        .locator(
          "input[type=password]:visible,input[autocomplete=one-time-code]:visible",
        )
        .count()
    )
      throw Error("Completa el acceso en Chrome antes de compartir la página.");
    page = sharedPage = target;
    sharedUrl = target.url();
    const epoch = sharedGeneration;
    function revoke() {
      if (epoch === sharedGeneration) endReading();
      target.off("framenavigated", check);
      target.off("close", revoke);
    }
    function check(frame) {
      if (frame === target.mainFrame()) revoke();
    }
    target.on("framenavigated", check);
    target.once("close", revoke);
    await Promise.all(
      [...refs.values()].flatMap(({ handle,active }) => [handle,active].filter(Boolean).map(h=>h.dispose().catch(()=>{}))),
    );
    refs.clear();
    last.delete(target.mainFrame());
    previousView = undefined;
    return privateState();
  }
  if (
    !sharedPage ||
    sharedPage !== page ||
    sharedUrl !== page.url() ||
    !["observe", "extract", "table", "scroll"].includes(r.op)
  )
    throw Error("La página ya no está compartida.");
  const epoch = sharedGeneration;
  if (r.op === "scroll") {
    await page.evaluate(
      (d) => window.scrollBy(0, d),
      Math.min(3000, Math.max(-3000, Number(r.value) || 700)),
    );
    await page.waitForTimeout(150);
  }
  if (
    await page
      .locator(
        "input[type=password]:visible,input[autocomplete=one-time-code]:visible",
      )
      .count()
  ) {
    endReading();
    throw Error("La página requiere intervención personal.");
  }
  const result = await observe({ ...r, image: false });
  if (epoch !== sharedGeneration || !sharedPage || page.url() !== sharedUrl)
    throw Error("La página ha cambiado. Vuelve a compartirla.");
  // Share rendered text and table values only, never controls, browsing
  // history, other tabs, navigation parameters or login screenshots.
  const {
    title,
    text,
    text_offset,
    next_text,
    truncated,
    data,
    revision,
    unchanged,
    y,
    height,
  } = result;
  if (data) delete data.products;
  return {
    personal: true,
    origin: new URL(sharedUrl).origin,
    title,
    text,
    text_offset,
    next_text,
    truncated,
    data,
    revision,
    unchanged,
    y,
    height,
  };
}
async function control(id,keyAction=false) {
  const ref = refs.get(id);
  if (!ref || ref.page !== page || ref.frame !== focused())
    throw Error("Stale reference. Observe the page first.");
  const { handle, item } = ref;
  if (!(await ref.frame.evaluate(scan, { verifyControl: { node: handle, item, active:ref.active },keyAction })))
    throw Error("Control changed. Observe again.");
  if (!(await handle.isVisible()))
    throw Error("Control no longer visible. Observe again.");
  return ref;
}
async function readTab(p) {
  const meta = await p.evaluate(async () => {
    const bytes = new TextEncoder().encode(document.body?.innerText || "");
    const digest = await crypto.subtle.digest("SHA-256", bytes);
    return {
      x: Math.round(scrollX),
      y: Math.round(scrollY),
      title: document.title.slice(0, 200),
      url: location.href,
      text_sha256: Array.from(new Uint8Array(digest), (n) =>
        n.toString(16).padStart(2, "0"),
      ).join(""),
    };
  });
  return { ...meta, ...p.viewportSize(), active: page === p };
}
async function resumeTabs(r) {
  const results = await Promise.all(
    r.saved.map(async (item) => {
      const p = await context.newPage();
      try {
        await p.setViewportSize({ width: item.width, height: item.height });
        const response = await p.goto(item.url, {
          waitUntil: "domcontentloaded",
        });
        if (!response || !response.ok()) throw Error("Page unavailable");
        if (p.url() === item.url)
          await p.evaluate(
            ({ x, y }) =>
              window.scrollTo({ left: x, top: y, behavior: "instant" }),
            item,
          );
        const actual = await readTab(p);
        if (!actual.url.startsWith("https://")) throw Error();
        return {
          p,
          item,
          report: {
            url: item.url,
            final_url: actual.url,
            tab: [...tabs].find(([, v]) => v === p)?.[0],
            state:
              actual.url !== item.url
                ? "redirected"
                : actual.text_sha256 === item.text_sha256
                  ? "matched"
                  : "changed",
            position_restored: actual.x === item.x && actual.y === item.y,
          },
        };
      } catch {
        await p.close().catch(() => {});
        return { item, report: { url: item.url, state: "unavailable" } };
      }
    }),
  );
  page = (results.find((x) => x.p && x.item.active) || results.find((x) => x.p))
    ?.p;
  if (!page) throw Error("No saved tab could be restored");
  return { ...(await observe(r)), restored: results.map((x) => x.report) };
}
let proposal;
async function guideControl(r, review = false) {
  checkDocument();
  if (
    previousView.key !== r.revision ||
    !["click", "hover", "reveal"].includes(r.value)
  )
    throw Error("La propuesta ya no está vigente. Observa de nuevo.");
  if (!previousView.intent) throw Error("La propuesta ya no está vigente.");
  if (previousView.shot) await checkImage(r);
  const current = await observe({
    op: "observe",
    query: previousView.intent.query,
    rank_controls: previousView.intent.rank_controls,
    goalRank:previousView.intent.goalRank,
    offset: previousView.intent.offset,
    protect: true,
    delta: true,
    revision: r.revision,
  });
  if (!current.unchanged)
    throw Error("Ha cambiado la página. Solicita otra propuesta.");
  const { handle, item } = await control(r.ref);
  const data = await handle.evaluate((n) => ({
    blocked:
      n.matches(
        "input[type=password],input[type=file],button[type=submit],input[type=submit]",
      ) ||
      (!!n.form && n.type === "submit"),
    dest: n.closest("a[href]")?.href || "",
    role: n.getAttribute("role") || n.localName,
    type: n.type || "",
    label: n.getAttribute("aria-label") || n.innerText || "",
    disabled: n.matches(":disabled,[aria-disabled=true]"),
  }));
  if (
    data.disabled ||
    data.blocked ||
    (data.dest && !data.dest.startsWith("https://")) ||
    data.dest.length > 4096
  ) {
    if (review) return null;
    throw Error("Elige otro control de lectura.");
  }
  checkDocument();
  return {
    destination: data.dest,
    signature: hash(JSON.stringify([data, item.name, item.role])),
  };
}
async function act(r) {
  if (personal) return privateAction(r);
  if (r.op === "guest_market") return require("./market.cjs").market(context, r);
  if (r.op === "guest_quote") return require("./quote.cjs").quote(context, r);
  if (!["apply", "guide_check"].includes(r.op)) proposal = undefined;
  if (r.op === "handoff" || r.op === "release")
    for (const p of tabs.values()) {
      prompts.delete(p);
      traces.delete(p);
      await metrics.clear(p);
    }
  if (r.op === "handoff") manual = true;
  if (r.op === "release" && r.ui) manual = false;
  if (manual && !r.ui && !["handoff", "observe", "diagnose"].includes(r.op))
    throw Error("Waiting for the person to release this session");
  const value = r.value || "";
  if (
    bench.state().testing &&
    [
      "collect_tabs",
      "capture",
      "bundle",
      "dataset",
      "table_collect",
      "figure",
      "download",
      "pdf",
      "screenshot",
    ].includes(r.op)
  )
    throw Error("Test session. Open a new session to collect evidence.");
  denied = 0;
  switch (r.op) {
    case "locate_text": {
      const frame=focused();
      if(!r.revision)await frame.waitForLoadState("load",{timeout:1800}).catch(()=>{});
      const key=data=>hash(JSON.stringify([[...tabs].find(([,tab])=>tab===page)?.[0],
        page.url(),frameID(frame),epochs.get(page),generation.get(page),data]));
      return require("./locate.cjs").locateText(r,frame,key,observe);
    }
    case "guide": {
      const view = await observe({ ...r, delta: false });
      previousView.intent = {
        rank_controls:r.rank_controls,
        goalRank:r.value==="goal",
        query: r.query,
        offset: r.offset,
      };
      return view;
    }
    case "guide_check": {
      proposal = undefined;
      if (r.steps?.length > 5) throw Error("Demasiadas propuestas.");
      const steps = r.steps?.length ? r.steps : [{ ref: r.ref, op: value }];
      const choices = [], destinations = [];
      for (const step of steps) {
        const target = await guideControl({ ...r, ref: step.ref, value: step.op }, true);
        if (!target) {
          destinations.push(null);
          continue;
        }
        choices.push({ ref:step.ref, revision:r.revision, action:step.op, signature:target.signature });
        destinations.push(target.destination);
      }
      proposal = choices;
      return { destination: destinations[0], destinations };
    }
    case "apply": {
      const p = proposal?.find(x=>x.ref===r.ref && x.action===value && x.revision===r.revision);
      if (!p)
        throw Error("La propuesta ya no está vigente. Pide otra sugerencia.");
      proposal = undefined;
      if (r.expect && (!r.expect.trim() || (await visibleNow(r.expect))))
        throw Error(
          "El resultado ya estaba visible o no se indicó un texto válido.",
        );
      if ((await guideControl(r)).signature !== p.signature)
        throw Error("El control ha cambiado.");
      let result;
      try {
        result = await act({ op: value, ref: r.ref, image: r.image, ui: r.ui });
      } catch {
        return {
          applied: { action: value, status: "unconfirmed" },
          observe_again: true,
        };
      }
      if (r.expect) {
        try {
          await focused()
            .getByText(r.expect, { exact: true })
            .filter({ visible: true })
            .first()
            .waitFor({ state: "visible", timeout: 4000 });
          result = await observe({ image: r.image });
          result.verified = await visibleNow(r.expect);
        } catch {
          result.verified = false;
        }
      }
      result.applied = {
        action: value,
        status: r.expect
          ? result.verified
            ? "verified"
            : "unconfirmed"
          : "executed",
      };
      return result;
    }
    case "storage": {
      let storage;
      try {
        storage = await bench.storage(context, page, value);
      } catch (err) {
        if (!bench.state().testing || !["restore", "clear"].includes(value))
          throw err;
        storage = { action: value, unconfirmed: true };
      }
      try {
        return {
          ...(await observe({ ...r, delta: false })),
          storage,
          network: bench.state(),
        };
      } catch {
        return { observe_again: true, network: bench.state(), storage };
      }
    }
    case "locator": {
      const ref = await control(r.ref);
      const locator = await bench.locator(ref);
      return {
        ...(await observe(r)),
        locator: { ...locator, frame: frameID(ref.frame) },
      };
    }
    case "screenshot": {
      if (r.region) await checkImage(r);
      const bytes = await bench.picture(page, r, control);
      if (r.region) checkDocument();
      return {
        ...(await observe(r)),
        file: {
          name: "magellan.jpg",
          mime: "image/jpeg",
          size: bytes.length,
          sha256: hash(bytes),
          base64: bytes.toString("base64"),
        },
      };
    }
    case "network": {
      const network = await bench.configure(context, page, r);
      try {
        return { ...(await observe({ ...r, delta: false })), network };
      } catch {
        return { network, observe_again: true };
      }
    }
    case "assert": {
      const { handle, item } = await control(r.ref);
      const verified = await bench.verify(handle, value, r.expect || "");
      return {
        ...(await observe(r)),
        verification: { verified, rule: value, name: item.name },
        verified,
      };
    }
    case "fill_form": {
      const outcome = await bench.fillMany(r.steps, control);
      try {
        return {
          ...(await observe(r)),
          form_result: outcome,
          verified: outcome.verified,
        };
      } catch {
        return {
          form_result: outcome,
          verified: outcome.verified,
          observe_again: true,
        };
      }
    }
    case "collect_tabs":
      return { saved: await Promise.all([...tabs.values()].map(readTab)) };
    case "resume_tabs":
      return resumeTabs(r);
    case "viewport": {
      if (
        !Number.isInteger(r.x) ||
        !Number.isInteger(r.y) ||
        r.x < 320 ||
        r.x > 1920 ||
        r.y < 320 ||
        r.y > 1400
      )
        throw Error("Viewport requires width 320–1920 and height 320–1400");
      await page.setViewportSize({ width: r.x, height: r.y });
      break;
    }
    case "profile": {
      if (manual) throw Error("Profiling unavailable during handoff");
      const extra = await metrics.profile(page, value);
      return { ...(await observe(r)), ...extra };
    }
    case "trace": {
      if (value === "start") traces.set(page, []);
      else if (value === "clear") traces.delete(page);
      else throw Error("Use start or clear");
      break;
    }
    case "dialog": {
      if (!r.expect || r.expect.length > 240 || value.length > 240)
        throw Error("Specify the exact expected dialog message");
      prompts.set(page, {
        url: page.url(),
        text: r.expect,
        value,
        expires: Date.now() + 30000,
      });
      return { ...(await observe(r)), armed: true };
    }
    case "find":
    case "accessibility": {
      const frame = focused();
      const tree = await frame.locator("body").ariaSnapshot({ timeout: 4500 });
      const sha = hash(tree);
      if (r.op === "find") {
        if (Buffer.byteLength(JSON.stringify(tree)) > 1024 * 1024)
          throw Error("Large tree. Use accessibility windows instead.");
        if (r.offset && r.revision !== sha)
          throw Error("Accessibility tree changed. Restart the search.");
        return {
          ...(await observe({ ...r, offset: 0, query: "", delta: false })),
          tree_sha256: sha,
          search_tree: tree,
        };
      }
      if (r.text_offset && r.revision !== sha)
        throw Error("Accessibility tree changed. Restart reading.");
      const start = Math.max(0, r.text_offset || 0);
      let end = start + 16000;
      if (/[\uD800-\uDBFF]/.test(tree[end - 1] || "")) end++;
      return {
        ...(await observe({ ...r, text_offset: 0, delta: false })),
        accessibility: tree.slice(start, end),
        tree_sha256: sha,
        next_tree: end < tree.length ? end : null,
      };
    }
    case "tools": {
      const view = await observe({ ...r, delta: false });
      return { ...view, site_tools: await site.discover(page, view.revision) };
    }
    case "invoke":
    case "download":
    case "drop_file":
    case "attach": {
      if (
        !currentDocument(previousView) ||
        !r.revision ||
        r.revision !== previousView.key
      )
        throw Error("Page changed. Observe first.");
      const result = {};
      if (r.op === "invoke")
        result.invocation = await site.invoke(page, r, previousView.key);
      else {
        const { handle, item } = await control(r.ref);
        if (r.op === "attach" || r.op === "drop_file")
          result.attachment = await site.attach(handle, r);
        else result.file = await site.download(handle, item);
      }
      log(history, { op: r.op, origin: new URL(page.url()).origin });
      try {
        return { ...(await observe({ ...r, delta: false })), ...result };
      } catch {
        return { ...result, observe_again: true };
      }
    }
    case "frame": {
      const frame = visibleFrames().find((f) => frameID(f) === value);
      if (!frame) throw Error("Frame no longer available");
      focusByPage.set(page, frame);
      break;
    }
    case "pdf": {
      const bytes = await page.pdf({
        printBackground: true,
        preferCSSPageSize: true,
      });
      if (bytes.length > 5 * 1024 * 1024)
        throw Error("PDF exceeds 5 MiB. Use a smaller document.");
      return {
        ...(await observe(r)),
        pdf: bytes.toString("base64"),
        pdf_sha256: hash(bytes),
        pdf_bytes: bytes.length,
      };
    }
    case "point": {
      await checkImage(r);
      await bench.gesture(page, r, checkDocument);
      break;
    }
    case "reload":
      await page.reload({ waitUntil: "domcontentloaded" });
      break;
    case "navigate":
      await page.goto(r.url, { waitUntil: "domcontentloaded" });
      break;
    case "tab":
    case "open": {
      if (tabs.size >= 6)
        throw Error("Six open tabs. Drop one before opening another.");
      const next = await context.newPage();
      try {
        await next.goto(r.url, { waitUntil: "domcontentloaded" });
      } catch (e) {
        await next.close();
        throw e;
      }
      page = next;
      break;
    }
    case "switch":
    case "drop": {
      const target = tabs.get(value);
      if (!target) throw Error("Unknown tab");
      if (r.op === "drop") {
        if (tabs.size === 1) throw Error("Use close for the last tab");
        await target.close();
        if (target === page) page = tabs.values().next().value;
      } else page = target;
      break;
    }
    case "handoff":
    case "release":
    case "observe":
    case "extract":
    case "table":
    case "dataset":
    case "bundle":
    case "capture":
    case "compare":
    case "diagnose":
      break;
    case "figure": {
      if(!figures||r.revision!==figures.revision||r.revision!==previousView?.key)
        throw Error("Use the latest extraction revision and figure index.");
      const valid=()=>currentDocument(previousView)&&focused()===figures.frame;
      const result=await captureFigure(figures,r.index??0,valid);
      if(!valid()) throw Error("Page changed. Extract again.");
      // Pixels, notably on canvas, are measured at capture time. A second
      // image always requires a new inventory, even if labels did not move.
      await figures.list.dispose().catch(()=>{});
      figures=undefined;
      log(history,{op:r.op,origin:new URL(page.url()).origin});
      return result;
    }
    case "table_collect": {
      const frame=focused(), tab=page;
      log(history,{op:r.op,origin:new URL(page.url()).origin});
      const capture=await collectTable(frame,r.table??0,r.revision,()=>page===tab&&frame===focused());
      return {capture,url:capture.url,title:await frame.title()};
    }
    case "table_scroll": {
      if(!r.revision || !["first","previous","next","last"].includes(value) ||
         !Number.isInteger(r.table??0) || (r.table??0)<0)
        throw Error("Use a table index, its latest revision and first, previous, next or last");
      const frame=focused(), url=frame.url(), tab=page;
      const target=await frame.evaluateHandle(extractTables,{
        single:true,table:r.table??0,row:0,column:0,move:value,revision:r.revision
      });
      try {
        log(history,{op:r.op,origin:new URL(page.url()).origin});
        // Virtual grids may recycle and reorder rows after a delay.
        // Wait for repeated identical readings within a bounded window.
        const current=()=>{
          if(page!==tab||frame!==focused()||frame.url()!==url) throw Error("Page changed. Extract again.");
        };
        const reached=({top,maximum})=>value==="last"?Math.abs(maximum-top)<0.5:
          value!=="first"||Math.abs(top)<0.5;
        let latest="", same=0, corrections=0;
        for(let i=0;i<10;i++){
          await new Promise(resolve=>setTimeout(resolve,200));
          current();
          const sample=await frame.evaluate(extractTables,{single:true,table:r.table??0,row:0,column:0,expected:target});
          const {revision:version,scroll}=sample.table_info[0];
          // A virtual grid may revise its estimated extent as rows load.
          if(!reached(scroll)&&corrections<3){
            await target.evaluate(({port,element},last)=>{
              if(!port.isConnected||!element.isConnected) throw Error("Table changed. Extract again.");
              port.scrollTo({top:last?port.scrollHeight-port.clientHeight:0,behavior:"instant"});
            },value==="last");
            corrections++;
            latest="";
            same=0;
            continue;
          }
          same=version===latest?same+1:0;
          latest=version;
          if(i>=3&&same>=2) break;
        }
        current();
        const result=await observe({...r,op:"table",revision:"",row:0,column:0,delta:false},target);
        current();
        const info=result.data.table_info[0];
        info.settled=same>=2&&latest===info.revision&&reached(info.scroll);
        info.moved=info.scroll.top!==(await target.evaluate(t=>t.scroll.top));
        return result;
      } finally {await target.dispose().catch(()=>{});}
    }
    case "recipe_inspect":
      return inspectRun(r);
    case "recipe_resume":
      return resumeRun(r);
    case "recipe_run":
    case "perform":
      return perform(r);
    case "wait":
      if (r.condition || r.role || r.timeout_ms !== undefined) {
        const tab = page, frame = focused();
        const current = () => {
          if (page !== tab || tab.isClosed() || frame !== focused())
            throw Error("Browsing context changed. Observe again.");
          return epochs.get(tab);
        };
        log(history, { op: "wait", origin: new URL(tab.url()).origin });
        return require("./wait.cjs").waitForCondition(
          frame, { ...r, condition: r.condition || "text" }, current,
          () => observe({ ...r, delta: false }),
        );
      }
      if (!value.trim()) throw Error("Provide text to wait for");
      await focused()
        .getByText(value)
        .filter({ visible: true })
        .first()
        .waitFor({ state: "visible", timeout: 8500 });
      break;
    case "options":
    case "choose": {
      const {handle}=await control(r.ref);
      const data=await require("./choices.cjs").optionAction(r,handle);
      if(r.op==="options")return data;
      log(history,{op:r.op,origin:new URL(page.url()).origin});
      return {...await observe({...r,offset:0,revision:""}),choice_result:data};
    }
    case "scroll":
      await focused().evaluate(
        (y) => window.scrollBy(0, y),
        Math.min(3000, Math.max(-3000, Number(value) || 700)),
      );
      break;
    case "back":
      await page.goBack({ waitUntil: "domcontentloaded" });
      break;
    case "forward":
      await page.goForward({ waitUntil: "domcontentloaded" });
      break;
    case "hover":
    case "double":
    case "key":
    case "drag":
    case "reveal":
    case "fill":
    case "type":
    case "select":
    case "enter":
    case "click": {
      const { handle, item } = await control(r.ref,r.op==="key"||r.op==="enter");
      if (r.op === "hover") await handle.hover();
      else if (r.op === "double") await handle.dblclick();
      else if (r.op === "reveal") await handle.scrollIntoViewIfNeeded();
      else if (r.op === "key") {
        if (
          !/^(Enter|Space|Tab|Shift\+Tab|Escape|Arrow(Up|Down|Left|Right)|Home|End|PageUp|PageDown|Backspace|Delete)$/.test(
            value,
          )
        )
          throw Error("Unsupported key");
        await handle.press(value);
      } else if (r.op === "drag") {
        const dest = await control(r.target);
        await handle.scrollIntoViewIfNeeded();
        const [a, b] = await Promise.all([
          handle.boundingBox(),
          dest.handle.boundingBox(),
        ]);
        if (!a || !b) throw Error("Drag endpoints are unavailable");
        await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
        await page.mouse.down();
        try {
          await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2, {
            steps: 18,
          });
          await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2);
        } finally {
          await page.mouse.up();
        }
      } else if (r.op === "fill" || r.op === "type" || r.op === "enter") {
        if (!item.editable) throw Error("Choose a text or search field");
        if (r.op === "type") await bench.typeField(handle, value);
        else if (r.op === "fill") await handle.fill(value.slice(0, 3000));
        else await handle.press("Enter");
      } else if (r.op === "select") await handle.selectOption({ value });
      else await handle.click();
      break;
    }
    default:
      throw Error("Unsupported operation");
  }
  if (
    [
      "scroll",
      "point",
      "double",
      "drag",
      "key",
      "hover",
      "fill",
      "type",
      "enter",
      "click",
      "select",
    ].includes(r.op)
  )
    await new Promise((resolve) => setTimeout(resolve, 200));
  if (
    !["observe", "diagnose", "extract", "table", "compare", "capture"].includes(
      r.op,
    )
  )
    log(history, { op: r.op, origin: new URL(page.url()).origin });
  const verified = r.expect ? await verify(r.expect) : undefined;
  const result = await observe(r);
  if (r.expect) result.verified = verified;
  return result;
}
async function verify(text) {
  try {
    await focused()
      .getByText(text)
      .filter({ visible: true })
      .first()
      .waitFor({ state: "visible", timeout: 4000 });
    return true;
  } catch {
    return false;
  }
}

// Each action resolves against current control names. Stop at ambiguity or
// a missing postcondition, retaining the last confirmed step for resumption.
// An interrupted recipe belongs to its worker, tab and saved definition.
// After a possible side effect, only a new observation can complete the step.
let pendingRun;
async function visibleNow(text) {
  if (!text?.trim()) return false;
  return (
    (await focused()
      .getByText(text, { exact: true })
      .filter({ visible: true })
      .count()) > 0
  );
}
function compatible(i, s) {
  if (!i.name || (s.role && s.role !== i.role)) return false;
  if (s.op === "fill" || s.op === "type" || s.op === "enter") return i.editable;
  if (s.op === "select") return i.options?.some((o) => o.value === s.value);
  return true;
}
function suggest(view, s) {
  const terms = (x) =>
    new Set((x || "").toLocaleLowerCase().match(/[\p{L}\p{N}]+/gu) || []);
  const original = terms(s.name);
  return view.items
    .filter((i) => compatible(i, s))
    .map((i) => {
      const words = terms(i.name);
      let shared = 0;
      for (const w of words) if (original.has(w)) shared++;
      return { ref: i.ref, name: i.name, role: i.role, shared };
    })
    .sort((a, b) => b.shared - a.shared)
    .slice(0, 12);
}
async function inspectRun(r) {
  const job = pendingRun;
  if (
    !job ||
    job.page !== page ||
    job.id !== r.id ||
    job.definition !== hash(JSON.stringify(r.steps))
  )
    throw Error("No matching interrupted run in this tab");
  const s = job.plan[job.index];
  const view = await observe({ image: r.image });
  if (
    new URL(job.url).origin !== new URL(view.url).origin ||
    job.frame !== focused()
  )
    throw Error("Return to the original site and frame");
  const choices =
    job.mode === "replace" && job.url === view.url && job.frame === focused()
      ? suggest(view, s)
      : [];
  const recovery = {
    mode: job.mode,
    step: s,
    choices,
    attempted: job.attempted,
  };
  if (
    job.mode === "replace" &&
    (!choices.length || job.url !== view.url || !currentDocument(job.document))
  )
    recovery.mode = "inspect";
  job.offered = choices.map((c) => c.ref);
  job.revision = view.revision;
  return {
    ...view,
    stopped_at: job.index,
    steps: job.completed,
    reason: job.reason,
    recovery,
  };
}
async function resumeRun(r) {
  const job = pendingRun;
  if (
    !job ||
    job.page !== page ||
    job.id !== r.id ||
    job.definition !== hash(JSON.stringify(r.steps)) ||
    previousView?.key !== r.revision ||
    job.revision !== r.revision ||
    new URL(job.url).origin !== new URL(page.url()).origin ||
    job.frame !== focused() ||
    r.value !== job.mode
  )
    throw Error("Inspect this interrupted run before continuing");
  checkDocument();
  const s = job.plan[job.index];
  if (job.mode === "verify") {
    if (!job.expected || !(await visibleNow(job.expected)))
      throw Error("Expected text is still missing. Do not retry the action.");
    checkDocument();
    job.completed.push({
      index: job.index,
      op: s.op,
      state: "verified",
      url: page.url(),
      observed_later: true,
    });
    job.index++;
  } else if (job.mode === "replace") {
    if (
      !currentDocument(job.document) ||
      job.url !== page.url() ||
      !job.offered.includes(r.ref)
    )
      throw Error("Inspect the suggested controls first");
    const ref = await control(r.ref);
    if (
      !compatible(ref.item, s) ||
      !s.expect?.trim() ||
      (await visibleNow(s.expect))
    )
      throw Error("A replacement needs a new, observable result");
    // An exact unique name must resolve to the user's chosen node. The
    // following step uses this handle directly, without a second lookup.
    const g = await ref.frame.evaluateHandle(scan, {
      query: ref.item.name.toLowerCase(),
      offset: 0,
      textOffset: 0,
    });
    try {
      const unique = await g.evaluate(
        ({ summary, nodes }, { name, role, node }) => {
          const indices = summary.items.flatMap((i, n) =>
            i.role === role && i.name === name ? [n] : [],
          );
          return (
            summary.total === summary.items.length &&
            indices.length === 1 &&
            nodes[indices[0]] === node
          );
        },
        { name: ref.item.name, role: ref.item.role, node: ref.handle },
      );
      if (!unique) throw Error("The new control is ambiguous");
    } finally {
      await g.dispose();
    }
    checkDocument();
    if (await visibleNow(s.expect))
      throw Error("The expected text is already visible");
    job.plan[job.index] = { ...s, name: ref.item.name, role: ref.item.role };
    job.revised = true;
    job.replacement = r.ref;
  } else throw Error("This step needs inspection");
  pendingRun = undefined;
  return perform(r, job);
}
async function perform(r, job) {
  if (!r.steps?.length || r.steps.length > 12)
    throw Error("Supply 1 to 12 steps");
  const saved = r.op === "recipe_run" || r.op === "recipe_resume";
  job ||= {
    id: r.id,
    page,
    definition: hash(JSON.stringify(r.steps)),
    plan: r.steps.map((s) => ({ ...s })),
    completed: [],
    index: 0,
  };
  const steps = job.completed;
  for (; job.index < job.plan.length; job.index++) {
    const index = job.index,
      s = job.plan[index];
    let mode = "inspect",
      expected = s.expect || "",
      attempted = false;
    try {
      if (saved && s.op === "checkpoint") {
        if (!(await visibleNow(expected))) mode = "verify";
        throw Error("Intervención requerida. " + s.value);
      }
      if (
        ![
          "click",
          "hover",
          "double",
          "key",
          "reveal",
          "fill",
          "type",
          "enter",
          "select",
          "wait",
          "scroll",
        ].includes(s.op)
      )
        throw Error("Unsupported step");
      let ref = job.replacement;
      job.replacement = undefined;
      if (!ref && !["wait", "scroll"].includes(s.op)) {
        if (!s.name?.trim())
          throw Error("An exact accessible name is required");
        const view = await observe({ query: s.name });
        const found = view.items.filter(
          (i) => (i.name === s.name || i.legacy_name === s.name) && (!s.role || s.role === i.role),
        );
        if (found.length !== 1 || view.total > view.items.length) {
          if (
            saved &&
            s.expect?.trim() &&
            found.length === 0 &&
            view.total === view.items.length &&
            !(await visibleNow(s.expect))
          )
            mode = "replace";
          throw Error("No unique control. Observe first.");
        }
        ref = found[0].ref;
      }
      if (s.op === "wait" && !expected) expected = s.value;
      if (saved && expected) {
        if (!expected.trim()) throw Error("Empty expected text");
        if (s.op !== "wait" && (await visibleNow(expected)))
          throw Error("Outcome was already visible before the action");
        mode = "verify";
      }
      attempted = true;
      const result = await act({
        ...s,
        ui: r.ui,
        ref,
        expect: saved ? undefined : s.expect,
      });
      if (saved && s.expect) {
        await focused()
          .getByText(s.expect, { exact: true })
          .filter({ visible: true })
          .first()
          .waitFor({ state: "visible", timeout: 4000 });
      } else if (result.verified === false)
        throw Error("Expected text was not visible. Inspect before retrying.");
      steps.push({
        index,
        op: s.op,
        state: s.expect || s.op === "wait" ? "verified" : "executed",
        url: result.url,
      });
    } catch (error) {
      const reason = error.message.slice(0, 240);
      if (!saved)
        return { ...(await observe(r)), steps, stopped_at: index, reason };
      Object.assign(job, {
        mode,
        expected,
        attempted,
        reason,
        url: page.url(),
        frame: focused(),
        document: previousView,
      });
      pendingRun = job;
      return inspectRun({ ...r, id: job.id });
    }
  }
  return {
    ...(await observe(r)),
    steps,
    ...(job.revised ? { revised_steps: job.plan } : {}),
  };
}
module.exports = { start, act, stop: () => browser?.close() };
if (require.main === module)
  (async () => {
    let initialized = false;
    try {
      for await (const line of createInterface({ input: process.stdin })) {
        const r = JSON.parse(line);
        if (!initialized) {
          await start(r);
          initialized = true;
          continue;
        }
        try {
          reply(await act(r));
        } catch (e) {
          reply({ error: String(e.message).split("\n")[0].slice(0, 320) });
        }
      }
    } catch (e) {
      reply({ error: String(e.message).split("\n")[0].slice(0, 320) });
    } finally {
      await browser?.close();
    }
  })();
