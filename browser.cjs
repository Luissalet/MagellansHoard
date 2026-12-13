// Playwright worker. One disposable browser per session, no profile sharing.
const { chromium } = require("playwright-core");
const { createInterface } = require("node:readline");
const { createHash } = require("node:crypto");
const hash = (s) => createHash("sha256").update(s).digest("hex");
const events = [],
  history = [];
let previousView,
  manual = false;
function log(list, event) {
  list.push({ ...event, at: Date.now() });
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
    return route.continue();
  });
  context.on("page", (p) => {
    if (tabs.size >= 6) return void p.close().catch(() => {});
    const id = String(++serial);
    tabs.set(id, p);
    const origin = (url) => {
      try {
        return new URL(url).origin;
      } catch {
        return "";
      }
    };
    p.on("response", (response) => {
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
      if (["warning", "error"].includes(msg.type()))
        log(events, {
          tab: id,
          console: msg.type(),
          line: msg.location().lineNumber,
        });
    });
    p.on("close", () => tabs.delete(id));
    p.on("dialog", (d) => d.dismiss().catch(() => {}));
    p.on("download", (d) => d.cancel().catch(() => {}));
  });
}

// Keep exact node identities outside of markup. No selector or code from a caller.
function scan({ query, offset, textOffset }) {
  const clean = (s) =>
    String(s || "")
      .replace(/\s+/g, " ")
      .trim()
      .slice(0, 160);
  const items = [],
    nodes = [];
  const selector =
    "a[href],button,input:not([type=hidden]),textarea,select,summary,[role=button],[role=link],[role=tab],[role=checkbox],[role=menuitem],[role=combobox],[role=option],[contenteditable=true]";
  let total = 0;
  function collect(root) {
    for (const n of root.querySelectorAll("*")) {
      if (n.shadowRoot) collect(n.shadowRoot);
      if (
        !n.matches(selector) ||
        n.disabled ||
        n.getAttribute("aria-disabled") === "true" ||
        !n.checkVisibility({ visibilityProperty: true, opacityProperty: true })
      )
        continue;
      const rect = n.getBoundingClientRect();
      if (!rect.width || !rect.height) continue;
      const role =
        n.getAttribute("role") ||
        (n.tagName === "A"
          ? "link"
          : n.tagName === "INPUT"
            ? n.type
            : n.localName);
      const name = clean(
        n.getAttribute("aria-label") ||
          n.labels?.[0]?.innerText ||
          n.placeholder ||
          n.title ||
          n.innerText ||
          n.querySelector("img")?.alt ||
          (n.type === "submit" ? n.value : "") ||
          n.name,
      );
      const href =
        n.localName === "a" &&
        typeof n.href === "string" &&
        n.href.startsWith("https://")
          ? n.href.slice(0, 450)
          : undefined;
      if (
        query &&
        !(name + " " + role + " " + (href || "")).toLowerCase().includes(query)
      )
        continue;
      if (total++ < offset || nodes.length >= 45) continue;
      const options =
        n.localName === "select"
          ? Array.from(n.options)
              .slice(0, 32)
              .map((o) => ({ name: clean(o.text), value: clean(o.value) }))
          : undefined;
      const editable =
        n.localName === "textarea" ||
        n.isContentEditable ||
        (n.localName === "input" && ["text", "search", "url"].includes(n.type));
      const box = [rect.x, rect.y, rect.width, rect.height].map(Math.round);
      items.push({
        role,
        name,
        href,
        options,
        box,
        checked: n.checked || undefined,
        expanded: n.getAttribute("aria-expanded") ?? undefined,
        selected:
          n.localName === "select"
            ? clean(n.selectedOptions[0]?.text)
            : (n.getAttribute("aria-selected") ?? undefined),
        editable: editable || undefined,
        visible: rect.bottom > 0 && rect.top < innerHeight,
      });
      nodes.push(n);
    }
  }
  collect(document);
  const raw = document.body?.innerText || "";
  const lines = raw
    .slice(0, 1000000)
    .split("\n")
    .map((x) => x.trim())
    .filter(Boolean);
  const full = (
    query ? lines.filter((s) => s.toLowerCase().includes(query)) : lines
  ).join("\n");
  let end = textOffset + 4600;
  if (/[\uD800-\uDBFF]/.test(full[end - 1] || "")) end++;
  return {
    nodes,
    summary: {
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

async function observe(r) {
  if (!page || page.isClosed()) page = tabs.values().next().value;
  if (!page) throw Error("No open tab");
  await page
    .waitForLoadState("domcontentloaded", { timeout: 3500 })
    .catch(() => {});
  if (!page.url().startsWith("https://")) throw Error("No public HTTPS page");
  const offset = Math.max(0, r.offset || 0),
    query = (r.query || "").trim().toLowerCase();
  const group = await page.evaluateHandle(scan, {
    query,
    offset,
    textOffset: Math.max(0, r.text_offset || 0),
  });
  const summary = await group.evaluate((g) => g.summary);
  const nodes = await group.getProperty("nodes");
  const handles = await nodes.getProperties();
  await group.dispose();
  await nodes.dispose();
  const fingerprint = hash(
    JSON.stringify([page.url(), summary, query, offset, denied]),
  );
  if (
    r.delta &&
    r.op === "observe" &&
    !r.image &&
    previousView?.page === page &&
    previousView.fingerprint === fingerprint &&
    (!r.revision || r.revision === previousView.key)
  ) {
    // Identical markup is insufficient. Verify the actual handles before reusing refs.
    const same = await Promise.all(
      [...refs.values()].map(({ handle }, i) =>
        handle
          .evaluate((node, current) => node === current, handles.get(String(i)))
          .catch(() => false),
      ),
    );
    if (same.every(Boolean)) {
      await Promise.all([...handles.values()].map((h) => h.dispose()));
      return {
        url: page.url(),
        revision: previousView.key,
        unchanged: true,
        total: summary.total,
        denied,
      };
    }
  }
  await Promise.all(
    [...refs.values()].map(({ handle }) => handle.dispose().catch(() => {})),
  );
  refs.clear();
  revision++;
  summary.items.forEach((item, i) => {
    item.ref = "r" + revision + "." + i;
    refs.set(item.ref, { handle: handles.get(String(i)), item, page });
  });
  previousView = {
    fingerprint,
    page,
    key: revision + "-" + fingerprint.slice(0, 16),
  };
  const result = {
    revision: previousView.key,
    url: page.url(),
    title: await page.title(),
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
    const previous = last.get(page);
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
    last.set(page, summary.text);
  }
  if (r.op === "extract" || r.op === "table") {
    const data = await page.evaluate(
      async ({ table, row, column, single }) => {
        const all = [...document.querySelectorAll("table")];
        if (single && !all[table]) throw Error("Table not found");
        const descriptions = [],
          tables = [];
        const headers = [...document.querySelectorAll("h1,h2,h3")];
        const headings = headers
          .slice(0, 80)
          .map((n) => n.innerText.slice(0, 240));
        const revisions = [];
        for (const [index, t] of all.entries()) {
          if (single ? index !== table : index >= 3) continue;
          const rows = Array.from(t.rows);
          const cols = rows.reduce((n, r) => Math.max(n, r.cells.length), 0);
          const start = single ? row : 0,
            col = single ? column : 0;
          const end = Math.min(rows.length, start + (single ? 50 : 40)),
            right = Math.min(cols, col + 12);
          const shortened = [];
          const values = rows.slice(start, end).map((tr, i) =>
            Array.from(tr.cells)
              .slice(col, right)
              .map((cell, j) => {
                const text = cell.innerText.trim();
                if (text.length > 500) shortened.push([i + start, j + col]);
                return text.slice(0, 500);
              }),
          );
          descriptions.push({
            index,
            caption: t.caption?.innerText.slice(0, 200) || "",
            rows: rows.length,
            columns: cols,
            declared_rows: t.getAttribute("aria-rowcount"),
            row: start,
            column: col,
            next_row: end < rows.length ? end : null,
            next_column: right < cols ? right : null,
            truncated_cells: shortened,
            spans: !!t.querySelector("[rowspan],[colspan]"),
            headers: Array.from(t.rows[0]?.cells || [])
              .slice(col, right)
              .map((c) => c.innerText.slice(0, 200)),
          });
          tables.push(values);
          const bytes = new TextEncoder().encode(
            JSON.stringify([
              location.href,
              rows.map((r) => Array.from(r.cells, (c) => c.innerText)),
            ]),
          );
          revisions.push(crypto.subtle.digest("SHA-256", bytes));
        }
        for (const [i, raw] of (await Promise.all(revisions)).entries()) {
          descriptions[i].revision = Array.from(new Uint8Array(raw), (v) =>
            v.toString(16).padStart(2, "0"),
          ).join("");
        }
        const products = [];
        function visit(o, level = 0) {
          if (!o || typeof o !== "object" || level > 5 || products.length >= 20)
            return;
          if (Array.isArray(o)) {
            o.slice(0, 80).forEach((i) => visit(i, level + 1));
            return;
          }
          if ([o["@type"]].flat().includes("Product")) {
            const val = (x) => String(x ?? "").slice(0, 180);
            const offers = [o.offers]
              .flat()
              .filter(Boolean)
              .slice(0, 5)
              .map((a) => ({
                price: val(a.price ?? a.lowPrice),
                currency: val(a.priceCurrency),
                availability: val(a.availability),
              }));
            products.push({ name: val(o.name), sku: val(o.sku), offers });
          }
          for (const field of [
            "@graph",
            "mainEntity",
            "itemListElement",
            "item",
          ])
            visit(o[field], level + 1);
        }
        for (const node of Array.from(
          document.querySelectorAll('script[type="application/ld+json"]'),
        ).slice(0, 30)) {
          if (node.textContent.length < 800000)
            try {
              visit(JSON.parse(node.textContent));
            } catch {}
        }
        return {
          headings,
          heading_count: headers.length,
          tables,
          table_info: descriptions,
          table_count: all.length,
          products,
        };
      },
      {
        table: Math.max(0, r.table || 0),
        row: Math.max(0, r.row || 0),
        column: Math.max(0, r.column || 0),
        single: r.op === "table",
      },
    );
    if (r.op === "table" && !data.table_info.length)
      throw Error("Table no longer available. Extract again.");
    for (const entry of data.table_info) {
      if (r.op === "table" && r.revision && r.revision !== entry.revision)
        throw Error("Table changed. Extract it again.");
    }
    result.data = data;
  }
  if (r.op === "diagnose")
    result.diagnostics = {
      events,
      history,
      frames: page.frames().length,
      denied,
      ...(await page.evaluate(() => ({
        ready: document.readyState,
        web_mcp: !!navigator.modelContext,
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
    const text = await page.locator("body").innerText();
    result.capture = {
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
    const shot = await page.screenshot({
      type: "jpeg",
      quality: 76,
      timeout: 6000,
    });
    result.image = shot.toString("base64");
    result.image_sha256 = hash(shot);
  }
  return result;
}

// A private window starts with the human. Only the single document they
// select can be shared. Navigation invalidates that document's grant.
let sharedGeneration = 0;
function privateState() {
  const docs = [];
  for (const [id, p] of tabs) {
    try {
      const u = new URL(p.url());
      if (u.protocol === "https:" && !p.isClosed())
        docs.push({ id, origin: u.origin });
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
      new URL(target.url()).origin !== r.expect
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
      [...refs.values()].map(({ handle }) => handle.dispose().catch(() => {})),
    );
    refs.clear();
    last.delete(target);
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
async function act(r) {
  if (personal) return privateAction(r);
  if (r.op === "handoff") manual = true;
  if (r.op === "release" && r.ui) manual = false;
  if (manual && !r.ui && !["handoff", "observe", "diagnose"].includes(r.op))
    throw Error("Waiting for the person to release this session");
  const value = r.value || "";
  denied = 0;
  switch (r.op) {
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
    case "bundle":
    case "capture":
    case "compare":
    case "diagnose":
      break;
    case "perform":
      return perform(r);
    case "wait":
      if (!value.trim()) throw Error("Provide text to wait for");
      await page
        .getByText(value)
        .filter({ visible: true })
        .first()
        .waitFor({ state: "visible", timeout: 8500 });
      break;
    case "scroll":
      await page.mouse.wheel(
        0,
        Math.min(3000, Math.max(-3000, Number(value) || 700)),
      );
      break;
    case "back":
      await page.goBack({ waitUntil: "domcontentloaded" });
      break;
    case "forward":
      await page.goForward({ waitUntil: "domcontentloaded" });
      break;
    case "fill":
    case "select":
    case "enter":
    case "click": {
      const ref = refs.get(r.ref);
      if (!ref || ref.page !== page)
        throw Error("Stale reference. Observe the page first.");
      const { handle, item } = ref;
      if (
        !(await handle.evaluate((n, i) => {
          const clean = (x) =>
            String(x || "")
              .replace(/\s+/g, " ")
              .trim()
              .slice(0, 160);
          const name = clean(
            n.getAttribute("aria-label") ||
              n.labels?.[0]?.innerText ||
              n.placeholder ||
              n.title ||
              n.innerText ||
              n.querySelector("img")?.alt ||
              (n.type === "submit" ? n.value : "") ||
              n.name,
          );
          return (
            n.isConnected &&
            name === i.name &&
            (!i.href || n.href.slice(0, 450) === i.href)
          );
        }, item))
      )
        throw Error("Control changed. Observe again.");
      if (!(await handle.isVisible()))
        throw Error("Control no longer visible. Observe again.");
      if (r.op === "fill" || r.op === "enter") {
        if (!item.editable) throw Error("Choose a text or search field");
        if (r.op === "fill") await handle.fill(value.slice(0, 3000));
        else await handle.press("Enter");
      } else if (r.op === "select") await handle.selectOption({ value });
      else await handle.click();
      break;
    }
    default:
      throw Error("Unsupported operation");
  }
  if (["scroll", "fill", "enter", "click", "select"].includes(r.op))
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
    await page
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
async function perform(r) {
  if (!r.steps?.length || r.steps.length > 12)
    throw Error("Supply 1 to 12 steps");
  const steps = [];
  for (const [index, s] of r.steps.entries()) {
    try {
      if (
        !["click", "fill", "enter", "select", "wait", "scroll"].includes(s.op)
      )
        throw Error("Unsupported step");
      let ref;
      if (!["wait", "scroll"].includes(s.op)) {
        if (!s.name?.trim())
          throw Error("An exact accessible name is required");
        const view = await observe({ query: s.name });
        const found = view.items.filter(
          (i) => i.name === s.name && (!s.role || s.role === i.role),
        );
        if (found.length !== 1 || view.total > view.items.length)
          throw Error("No unique control. Observe first.");
        ref = found[0].ref;
      }
      const result = await act({ ...s, ui: r.ui, ref });
      if (result.verified === false)
        throw Error("Expected text was not visible. Inspect before retrying.");
      steps.push({
        index,
        op: s.op,
        state: s.expect || s.op === "wait" ? "verified" : "executed",
        url: result.url,
      });
    } catch (error) {
      return {
        ...(await observe(r)),
        steps,
        stopped_at: index,
        reason: error.message.slice(0, 240),
      };
    }
  }
  return { ...(await observe(r)), steps };
}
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
