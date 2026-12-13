// Public-session tests. Once the network is altered, keep the test label
// until Chrome closes, even if the original network settings are restored.
const rules = new Map();
let testing = false,
  offline = false;
function state() {
  return {
    testing,
    offline,
    rules: [...rules].map(([url, { status, hits }]) => ({ url, status, hits })),
  };
}
async function configure(ctx, page, r) {
  if (r.value === "mock") {
    const u = new URL(r.url);
    if (
      u.origin !== new URL(page.url()).origin ||
      u.protocol !== "https:" ||
      u.username ||
      u.password ||
      u.hash ||
      u.href.length > 2048
    )
      throw Error("Choose an exact same-origin HTTPS endpoint");
    if (!rules.has(u.href) && rules.size >= 8)
      throw Error("Clear existing fixtures first");
    if (![200, 400, 404, 429, 500, 503].includes(r.index))
      throw Error("Choose an HTTP test status");
    const body = JSON.stringify(r.input || {});
    if (body.length > 16000) throw Error("Response too large");
    rules.set(u.href, { status: r.index, hits: 0, body });
  } else if (r.value === "clear") {
    rules.clear();
  } else if (r.value === "offline" || r.value === "online") {
    await ctx.setOffline(r.value === "offline");
    offline = r.value === "offline";
  } else if (r.value !== "list")
    throw Error("Use offline, online, mock, list or clear");
  if (r.value === "offline" || r.value === "mock") testing = true;
  return state();
}
async function intercept(route) {
  const req = route.request();
  if (!testing) return route.continue();
  if (offline) return route.abort("internetdisconnected");
  const rule = rules.get(req.url());
  if (
    rule &&
    req.method() === "GET" &&
    ["fetch", "xhr"].includes(req.resourceType()) &&
    new URL(req.frame().url()).origin === new URL(req.url()).origin
  ) {
    rule.hits++;
    return route.fulfill({
      status: rule.status,
      contentType: "application/json",
      headers: { "Cache-Control": "no-store", "X-Magellan-Test": "true" },
      body: rule.body,
    });
  }
  return route.continue();
}
async function verify(handle, rule, expected) {
  const check = async () =>
    handle.evaluate(
      async (el, { rule, expected }) => {
        const bounds = el.getBoundingClientRect();
        const visible =
          el.checkVisibility({
            opacityProperty: true,
            visibilityProperty: true,
          }) &&
          bounds.width > 0 &&
          bounds.height > 0;
        if (rule === "visible")
          return (
            visible &&
            (await new Promise((resolve) => {
              const obs = new IntersectionObserver(([entry]) =>
                finish(entry.isIntersecting && entry.intersectionRatio > 0),
              );
              const timer = setTimeout(() => finish(false), 250);
              function finish(value) {
                clearTimeout(timer);
                obs.disconnect();
                resolve(value);
              }
              obs.observe(el);
            }))
          );
        if (!visible) return false;
        switch (rule) {
          case "checked":
            return (
              ["true", "false"].includes(expected) &&
              (el instanceof HTMLInputElement &&
              ["radio", "checkbox"].includes(el.type)
                ? !el.indeterminate && String(el.checked) === expected
                : el.getAttribute("aria-checked") === expected)
            );
          case "value":
            if (el.isContentEditable && !("value" in el))
              return el.innerText === expected;
            return (
              [
                "text",
                "url",
                "search",
                "textarea",
                "select-one",
                "number",
                "date",
              ].includes(el.type) && el.value === expected
            );
          case "text":
            return (el.innerText || "").trim() === expected;
          case "list":
            return (
              JSON.stringify(
                Array.from(el.querySelectorAll("li,[role=option],option"))
                  .filter((i) =>
                    i.localName === "option"
                      ? !i.hidden &&
                        !i.closest("optgroup[hidden]") &&
                        getComputedStyle(i).display !== "none"
                      : i.checkVisibility({
                          opacityProperty: true,
                          visibilityProperty: true,
                        }),
                  )
                  .map((i) => i.innerText.trim()),
              ) === JSON.stringify(expected.split("\n"))
            );
          default:
            throw Error("Unknown check");
        }
      },
      { rule, expected },
    );
  for (let i = 0; i < 10; i++) {
    if (await check()) return true;
    if (i < 9) await new Promise((resolve) => setTimeout(resolve, 130));
  }
  return false;
}
function validateTyping(value) {
  if (typeof value !== "string" || value.length > 256 || /[\u0000-\u001f\u007f]/.test(value))
    throw Error("Type up to 256 characters on one line");
}

async function typeField(handle, value) {
  validateTyping(value);
  await handle.fill("");
  await handle.focus();
  for (const char of value) {
    const ready = await handle.evaluate(n => n.isConnected &&
      n.getRootNode().activeElement === n && !n.readOnly &&
      !n.matches(":disabled,[aria-readonly=true]") && !n.closest("[inert],[aria-disabled=true]") &&
      (n.isContentEditable || n.localName === "textarea" ||
        (n.localName === "input" && ["text", "search", "url"].includes(n.type))));
    if (!ready) throw Error("Typing interrupted. Observe the field before continuing.");
    await handle.type(char, { delay: 16 });
  }
}

async function fillMany(steps, resolve) {
  if (!steps?.length || steps.length > 12)
    throw Error("Supply 1–12 form fields");
  const seen = new Set();
  for (const step of steps) {
    const c = await resolve(step.ref);
    if (seen.has(step.ref) || !["fill", "type", "select", "check"].includes(step.op))
      throw Error("Use one action per field");
    if (step.op === "type") validateTyping(step.value);
    if (["fill","type"].includes(step.op) && (!c.item.editable || step.value.length > 3000))
      throw Error("Not a public text field");
    if (
      step.op === "select" &&
      !c.item.options?.some((o) => o.value === step.value)
    )
      throw Error("Unknown option");
    if (
      step.op === "check" &&
      (!["checkbox", "radio"].includes(c.item.role) ||
        !["true", "false"].includes(step.value))
    )
      throw Error("Choose a checkbox state");
    seen.add(step.ref);
  }
  const results = [];
  for (const step of steps) {
    try {
      const { handle } = await resolve(step.ref);
      if (step.op === "fill") await handle.fill(step.value);
      else if (step.op === "type") await typeField(handle, step.value);
      else if (step.op === "select")
        await handle.selectOption({ value: step.value });
      else await handle.setChecked(step.value === "true");
      const ok = await verify(
        handle,
        step.op === "check" ? "checked" : "value",
        step.value,
      );
      results.push({ ref: step.ref, verified: ok });
      if (!ok) break;
    } catch {
      results.push({ ref: step.ref, verified: false });
      break;
    }
  }
  if (results.length === steps.length) {
    for (const [index, step] of steps.entries()) {
      if (!results[index].verified) continue;
      try {
        const { handle } = await resolve(step.ref);
        results[index].verified = await verify(
          handle,
          step.op === "check" ? "checked" : "value",
          step.value,
        );
      } catch {
        results[index].verified = false;
      }
    }
  }
  return {
    steps: results,
    verified:
      results.length === steps.length && results.every((v) => v.verified),
  };
}
module.exports = { state, configure, intercept, verify, fillMany, typeField };

// The public worker owns exactly one checkpoint. Never return storage
// values or allow a caller to supply cookie data or a filesystem path.
let checkpoint;
async function storage(ctx, page, action) {
  if (action === "forget") {
    checkpoint = undefined;
    return { saved: false };
  }
  if (ctx.pages().length !== 1 || !page.url().startsWith("https://"))
    throw Error("Keep one public tab open");
  const origin = new URL(page.url()).origin;
  const base = await page.evaluate(() => location.origin);
  if (base !== origin) throw Error("Page changed");
  if (action === "save" || action === "status") {
    const all = await ctx.cookies();
    const host = new URL(origin).hostname;
    const cookies = all.filter(
      (c) => c.domain === host || c.domain === "." + host,
    );
    const localStorage = await page.evaluate(
      (o) =>
        location.origin === o
          ? Object.entries(window.localStorage).map(([name, value]) => ({
              name,
              value,
            }))
          : null,
      origin,
    );
    const session = await page.evaluate(
      (o) => (location.origin === o ? Object.entries(sessionStorage) : null),
      origin,
    );
    if (!localStorage || !session || new URL(page.url()).origin !== origin)
      throw Error("Page changed");
    const data = { origin, cookies, localStorage, session };
    if (action === "save") {
      if (Buffer.byteLength(JSON.stringify(data)) > 2 * 1024 * 1024)
        throw Error("Storage exceeds 2 MiB");
      checkpoint = data;
    }
    return {
      saved: checkpoint?.origin === origin,
      origin,
      cookies: cookies.length,
      local: localStorage.length,
      session: session.length,
    };
  }
  if (!["restore", "clear"].includes(action))
    throw Error("Choose status, save, restore, clear or forget");
  if (action === "restore" && checkpoint?.origin !== origin)
    throw Error("No saved state for this site");
  const state =
    action === "restore"
      ? checkpoint
      : { cookies: [], localStorage: [], session: [] };
  testing = true;
  const domain = new URL(origin).hostname;
  await ctx.clearCookies({ domain });
  await ctx.clearCookies({ domain: "." + domain });
  if (state.cookies.length) await ctx.addCookies(state.cookies);
  const applied = await page.evaluate(
    ({ origin, local, session }) => {
      if (location.origin !== origin) return false;
      localStorage.clear();
      sessionStorage.clear();
      for (const { name, value } of local) localStorage.setItem(name, value);
      for (const [name, value] of session) sessionStorage.setItem(name, value);
      return true;
    },
    { origin, local: state.localStorage, session: state.session },
  );
  if (!applied) throw Error("Page changed");
  return {
    saved: checkpoint?.origin === origin,
    origin,
    action,
    reload_recommended: true,
  };
}
module.exports.storage = storage;

async function gesture(page, r, checkDocument) {
  checkDocument();
  const { width, height } = page.viewportSize();
  const valid = (x, y) =>
    Number.isInteger(x) &&
    Number.isInteger(y) &&
    x >= 0 &&
    y >= 0 &&
    x < width &&
    y < height;
  if (!valid(r.x, r.y)) throw Error("Select a point within the viewport");
  const { x, y, value } = r;
  const [a, b] = r.region || [];
  switch (value || "click") {
    case "click":
      return page.mouse.click(x, y);
    case "double":
      return page.mouse.dblclick(x, y);
    case "move":
      return page.mouse.move(x, y);
    case "wheel":
      if (
        r.region?.length !== 2 ||
        ![a, b].every((v) => Number.isInteger(v) && Math.abs(v) <= 4000)
      )
        throw Error("Supply two wheel deltas up to 4000 px");
      await page.mouse.move(x, y);
      checkDocument();
      return page.mouse.wheel(a, b);
    case "drag":
      if (r.region?.length !== 2 || !valid(a, b))
        throw Error("Choose a destination inside the viewport");
      await page.mouse.move(x, y);
      checkDocument();
      await page.mouse.down();
      try {
        checkDocument();
        await page.mouse.move(a, b, { steps: 24 });
        checkDocument();
        await page.mouse.move(a, b);
      } finally {
        await page.mouse.up();
      }
      return;
    default:
      throw Error("Choose click, double, move, wheel or drag");
  }
}
module.exports.gesture = gesture;

async function locator({ frame, item, handle }) {
  const { role, name } = item;
  const candidates = [];
  if (name) {
    const semantic =
      {
        text: "textbox",
        textarea: "textbox",
        search: "searchbox",
        url: "textbox",
        select: "combobox",
        button: "button",
        submit: "button",
        ul: "list",
        ol: "list",
      }[role] || role;
    if (
      [
        "textbox",
        "searchbox",
        "combobox",
        "button",
        "link",
        "list",
        "checkbox",
        "radio",
        "option",
        "tab",
        "menuitem",
      ].includes(semantic)
    )
      candidates.push([
        frame.getByRole(semantic, { name, exact: true }),
        { by: "role", role: semantic, name },
      ]);
    candidates.push(
      [frame.getByLabel(name, { exact: true }), { by: "label", name }],
      [
        frame.getByPlaceholder(name, { exact: true }),
        { by: "placeholder", name },
      ],
      [frame.getByText(name, { exact: true }), { by: "text", name }],
    );
  }
  for (const [candidate, hint] of candidates) {
    const same = await candidate.evaluateAll(
      (nodes, node) =>
        nodes.length === 1 && nodes[0] === node && node.isConnected,
      handle,
    );
    if (same) return { ...hint, unique: true, exact: true };
  }
  return { unique: false };
}
module.exports.locator = locator;

async function picture(page, r, control) {
  let bytes;
  const opts = { type: "jpeg", quality: 86, timeout: 6500 };
  const limit = 16000000;
  if (r.ref) {
    const { handle } = await control(r.ref);
    const box = await handle.boundingBox();
    if (
      !box ||
      box.width * box.height > limit ||
      Math.max(box.width, box.height) > 16000
    )
      throw Error("Element outside size limit");
    bytes = await handle.screenshot(opts);
  } else if (r.value === "page") {
    const [w, h] = await page.evaluate(() => [
      document.documentElement.scrollWidth,
      document.documentElement.scrollHeight,
    ]);
    if (w * h > limit || Math.max(w, h) > 16000)
      throw Error("Page exceeds capture size. Choose a control or region.");
    bytes = await page.screenshot({ ...opts, fullPage: true });
  } else {
    const { width, height } = page.viewportSize();
    const [x, y, right, bottom] = r.region || [0, 0, width, height];
    if (
      (r.region && r.region.length !== 4) ||
      ![x, y, right, bottom].every(Number.isInteger) ||
      x < 0 ||
      y < 0 ||
      x >= right ||
      y >= bottom ||
      right > width ||
      bottom > height
    )
      throw Error("Select a rectangle inside the viewport");
    bytes = await page.screenshot({
      ...opts,
      clip: { x, y, width: right - x, height: bottom - y },
    });
  }
  if (bytes.length > 4194304) throw Error("Image exceeds 4 MiB");
  return bytes;
}
module.exports.picture = picture;
