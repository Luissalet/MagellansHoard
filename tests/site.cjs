require("./site-fixture.cjs");
const { start, act, stop } = require("../browser.cjs");
const assert = require("node:assert/strict");
async function run() {
  const ctx = await start({ proxy: "http://127.0.0.1:9", key: "test" });
  let v = await act({ op: "open", url: "https://catalog.example.org/" });
  const tool = (name) => v.site_tools.items.find((t) => t.name === name);
  const item = (name) => v.items.find((i) => i.name === name);
  const invoke = (name, body = {}) =>
    act({
      op: "invoke",
      ref: tool(name).ref,
      revision: v.revision,
      input: { topic: "Ocean" },
      ...body,
    });
  v = await act({ op: "viewport", x: 390, y: 844, image: true });
  assert.equal(v.viewport.width, 390);
  v = await act({ op: "trace", value: "start" });
  v = await act({ op: "reload" });
  v = await act({ op: "diagnose" });
  assert(v.diagnostics.trace.some((x) => x.text === "Aviso de prueba"));
  assert(v.diagnostics.trace.some((x) => x.path === "/"));
  v = await act({ op: "trace", value: "clear" });
  assert.equal(v.tracing, false);
  v = await act({ op: "dialog", expect: "Another" });
  v = await act({ op: "click", ref: item("Prompt").ref });
  assert(item("Dismissed"));
  v = await act({ op: "dialog", expect: "Confirm test" });
  v = await act({ op: "click", ref: item("Dismissed").ref });
  assert(item("Confirmed"));
  v = await act({ op: "tools" });
  assert.equal(
    v.site_tools.items.length,
    3,
    JSON.stringify(v.site_tools).slice(0, 600),
  );
  assert.equal(tool("manual").mode, "human");
  await assert.rejects(invoke("manual"), /Human/);
  await assert.rejects(invoke("lookup", { revision: "old" }), /changed/);
  await assert.rejects(invoke("lookup", { input: {} }), /Missing/);
  v = await invoke("lookup");
  assert.equal(v.invocation.output.content[0].text, "Ocean");
  v = await act({ op: "tools" });
  v = await invoke("manual", { ui: true, expect: "manual" });
  assert.equal(v.invocation.status, "Completed");
  v = await act({ op: "tools" });
  v = await invoke("buscar");
  assert.equal(v.invocation.status, "prepared");
  assert.equal(v.url, "https://catalog.example.org/");
  assert.equal(
    await ctx.pages()[0].locator("input[type=search]").inputValue(),
    "Ocean",
  );
  v = await act({
    op: "download",
    ref: item("Datos").ref,
    revision: v.revision,
  });
  assert.equal(Buffer.from(v.file.base64, "base64").toString(), "x,y\n1,2\n");
  await assert.rejects(
    act({
      op: "attach",
      ref: item("Adjunto").ref,
      title: "../file.txt",
      value: "test",
      revision: v.revision,
    }),
    /supported/,
  );
  v = await act({
    op: "attach",
    ref: item("Adjunto").ref,
    title: "test.txt",
    value: "test",
    revision: v.revision,
  });
  assert.equal(v.attachment.status, "selected");
  v = await act({ op: "tools" });
  await ctx.pages()[0].evaluate(() =>
    document.modelContext.registerTool({
      name: "extra",
      description: "Another",
      execute: async () => ({}),
    }),
  );
  await assert.rejects(invoke("lookup"), /changed/);
  console.log(
    "Native read, confirmation, form, download, attach and stale handles passed",
  );
}
run()
  .catch((e) => {
    console.error(e);
    process.exitCode = 1;
  })
  .finally(stop);
