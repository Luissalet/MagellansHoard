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
async function fillMany(steps, resolve) {
  if (!steps?.length || steps.length > 12)
    throw Error("Supply 1–12 form fields");
  const seen = new Set();
  for (const step of steps) {
    const c = await resolve(step.ref);
    if (seen.has(step.ref) || !["fill", "select", "check"].includes(step.op))
      throw Error("Use one action per field");
    if (step.op === "fill" && (!c.item.editable || step.value.length > 3000))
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
module.exports = { state, configure, intercept, verify, fillMany };
