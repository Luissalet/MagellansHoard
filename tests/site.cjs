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
  const profile = (value) => act({ op: "profile", value });
  await assert.rejects(profile("stop"));
  assert.equal((await profile("start")).profiling.state, "sampling");
  await assert.rejects(profile("start"));
  v = await act({ op: "trace", value: "start" });
  v = await act({ op: "reload" });
  const tab = ctx.pages()[0];
  await tab.evaluate(() => {
    window.metrics = { LCP: { value: 123456 } };
  });
  await tab.evaluate(
    "(function testLoad(){const end=performance.now()+140;while(performance.now()<end){Math.sqrt(performance.now())}})()\n//# sourceURL=https://example.org/private.js?hidden",
  );
  v = await act({ op: "diagnose" });
  console.log(v.diagnostics.vitals, v.diagnostics.trace);
  assert(v.diagnostics.vitals.FCP.value >= 0);
  assert(v.diagnostics.vitals.LCP.value !== 123456);
  assert(v.diagnostics.trace.some((x) => x.elapsed_ms >= 0));
  const result = await profile("stop");
  const file = Buffer.from(result.file.base64, "base64").toString();
  assert(!file.includes("private.js"));
  assert.equal(JSON.parse(file).samples.length, result.cpu.samples);
  assert(result.cpu.hot.some((x) => x.name === "testLoad"));
  assert.equal(result.profiling, null);
  await profile("start");
  await act({ op: "handoff" });
  await act({ op: "release", ui: true });
  await assert.rejects(profile("stop"));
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

  await tab.evaluate(() => {
    document.body.insertAdjacentHTML(
      "beforeend",
      "<button onclick=\"this.textContent='No confirmado'\">Comprobar</button><button onclick=\"this.textContent='Ejecutada'\">Continuar</button>",
    );
  });
  const check = async (args = {}) => {
    v = await act({ op: "guide", ...args });
    if (args.query) assert(!JSON.stringify(v).includes("Oferta "));
    return {
      op: "guide_check",
      revision: v.revision,
      ref: item("Activar modo").ref,
      value: "click",
    };
  };
  // Alternatives belong to the same observation. Choosing one consumes all.
  const multi = await check();
  const second = item("Continuar").ref;
  const multiCheck = await act({ ...multi, steps: [
    {ref:multi.ref,op:"click"}, {ref:second,op:"reveal"}
  ]});
  assert.equal(multiCheck.destinations.length, 2);
  assert(multiCheck.destinations.every(x=>typeof x==="string"));
  await act({...multi,op:"apply",ref:second,value:"reveal"});
  await assert.rejects(act({...multi,op:"apply"}),/vigente/);
  const old = await check();
  await act(old);
  await act({op:"observe"});
  await assert.rejects(act({...old,op:"apply"}),/vigente/);
  let proposal = await check();
  await tab.locator("h1").evaluate((n) => (n.textContent = "Oferta A"));
  await assert.rejects(act(proposal), /cambiado/);
  proposal = await check();
  await act(proposal);
  await tab.locator("h1").evaluate((n) => (n.textContent = "Oferta B"));
  await assert.rejects(act({ ...proposal, op: "apply" }), /cambiado/);
  assert.equal(
    await tab.getByText("Modo activo 1", { exact: true }).count(),
    0,
  );
  for (const image of [false, true]) {
    proposal = await check({ query: "Activar", image });
    await tab.locator("h1").evaluate((n) => (n.textContent = "Oferta C"));
    await assert.rejects(act(proposal), /cambiado|changed/);
    proposal = await check({ query: "Activar", image });
    await act(proposal);
    await tab.locator("h1").evaluate((n) => (n.textContent = "Oferta B"));
    await assert.rejects(act({ ...proposal, op: "apply" }), /cambiado|changed/);
    assert.equal(
      await tab.getByText("Modo activo 1", { exact: true }).count(),
      0,
    );
  }
  await tab.locator("h1").evaluate((n) => (n.textContent = "Catálogo público"));
  const plan = (expect) => ({
    op: "recipe_run",
    id: "demo",
    steps: [
      { op: "click", name: "Comprobar", expect },
      { op: "click", name: "Continuar" },
    ],
  });
  v = await act(plan("Catálogo público"));
  assert.equal(v.stopped_at, 0);
  assert(!v.recovery.attempted && item("Comprobar"));
  v = await act(plan("Confirmado"));
  assert.equal(v.stopped_at, 0);
  assert(v.recovery.attempted && item("No confirmado") && item("Continuar"));
  await assert.rejects(
    act({
      ...plan("Confirmado"),
      op: "recipe_resume",
      revision: v.revision,
      value: "verify",
    }),
    /missing/,
  );
  assert.equal(await tab.getByText("Ejecutada", { exact: true }).count(), 0);

  await tab.evaluate(() => {
    document.cookie = "theme=forest; path=/; Secure";
    localStorage.setItem("palette", "forest");
    sessionStorage.setItem("cursor", "leaf");
    for (let i = 0; i < 2; i++) {
      const b = document.createElement("button");
      b.innerText = "Dup";
      document.body.appendChild(b);
    }
  });
  v = await act({ op: "observe" });
  v = await act({ op: "locator", ref: item("Dup").ref });
  assert(!v.locator.unique);
  const prefs = (value) => act({ op: "storage", value });
  v = await prefs("save");
  assert.equal(v.storage.local, 1);
  assert.equal(v.storage.cookies, 1);
  assert(!JSON.stringify(v.storage).includes("forest"));
  await tab.route("https://another.example.org/**", (r) =>
    r.fulfill({ contentType: "text/html", body: "Another origin" }),
  );
  await tab.goto("https://another.example.org/");
  await assert.rejects(prefs("restore"), /saved state/);
  await tab.goto("https://catalog.example.org/");
  v = await prefs("clear");
  const read = () =>
    tab.evaluate(() => [
      document.cookie,
      localStorage.getItem("palette"),
      sessionStorage.getItem("cursor"),
    ]);
  assert.deepEqual(await read(), ["", null, null]);
  assert(v.network.testing);
  v = await prefs("restore");
  assert.deepEqual(await read(), ["theme=forest", "forest", "leaf"]);
  await prefs("forget");
  await assert.rejects(
    act({ op: "screenshot", value: "page" }),
    /Test session/,
  );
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
