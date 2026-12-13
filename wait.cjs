// Public sessions only. Conditions inspect the selected frame, never evaluate
// caller-provided code or change the page to meet a condition.
const { performance } = require("node:perf_hooks");
const roles = new Set([
  "button", "link", "textbox", "checkbox", "combobox", "radio", "tab",
  "menuitem", "heading", "searchbox", "switch", "option", "dialog",
  "listbox", "slider", "spinbutton", "row", "cell", "table", "region",
]);

async function waitForCondition(frame, r, current, observe) {
  const { condition, value = "", role, timeout_ms = 8500 } = r;
  const control = ["visible", "enabled", "hidden"].includes(condition);
  if (!control && !["text", "gone", "url"].includes(condition))
    throw Error("Use text, gone, url, visible, enabled or hidden");
  if (!value.trim() || value.length > (condition === "url" ? 4096 : 512))
    throw Error("Provide a bounded non-empty value");
  if (control ? !roles.has(role) : role)
    throw Error("Specify a supported role only for control conditions");
  if (r.expect) throw Error("Use a separate wait for another expectation");
  if (!Number.isInteger(timeout_ms) || timeout_ms < 250 || timeout_ms > 15000)
    throw Error("Use timeout_ms from 250 to 15000");
  let location;
  if (condition === "url") {
    const target = new URL(value);
    if (target.protocol !== "https:" || target.username || target.password)
      throw Error("Expected an exact HTTPS URL without credentials");
    location = target.href;
  }
  const locator = control
    ? frame.getByRole(role, { name: value, exact: true }).filter({ visible: true })
    : location ? null : frame.getByText(value, { exact: !!r.exact }).filter({ visible: true });
  const start = performance.now(), deadline = start + timeout_ms;
  const absent = condition === "gone" || condition === "hidden";
  let since, generation, matches, met = false;
  async function check() {
    if (frame.isDetached()) throw Error("Frame detached. Observe again.");
    const before = current();
    if (generation !== before) {
      since = undefined;
      generation = before;
    }
    matches = undefined;
    if (await frame.locator("body").count() !== 1) return false;
    if (absent && !await frame.evaluate(() => document.readyState !== "loading" && !!document.body?.innerText.trim())) return false;
    if (location) return frame.url() === location && current() === before;
    matches = await locator.count();
    if (current() !== before) return false;
    if (absent) return matches === 0;
    if (!control) return matches > 0;
    if (matches !== 1) return false;
    if (condition === "enabled" && !await locator.isEnabled({ timeout: 200 })) return false;
    return current() === before;
  }
  const sample = async () => {
    try { return await check(); }
    catch (e) {
      if (frame.isDetached()) throw Error("Frame detached. Observe again.");
      if (e.name === "TimeoutError" || /context was destroyed|strict mode violation|not attached/.test(e.message)) return false;
      throw e;
    }
  };
  while (performance.now() < deadline) {
    if (await sample()) {
      since ??= performance.now();
      if (!absent || performance.now() - since >= 150) {
        met = performance.now() <= deadline;
        break;
      }
    } else since = undefined;
    await new Promise(resolve => setTimeout(resolve, Math.min(60, Math.max(0, deadline - performance.now()))));
  }
  const elapsed_ms = Math.round(performance.now() - start);
  const stamp = generation;
  const view = await observe();
  if (frame.isDetached()) throw Error("Frame detached. Observe again.");
  const verified = met && await sample() && stamp === current();
  const outcome = verified ? "met" : met ? "changed" : "timeout";
  return { ...view, verified, wait_result: { condition, role, outcome, elapsed_ms, matches } };
}
module.exports = { waitForCondition };
