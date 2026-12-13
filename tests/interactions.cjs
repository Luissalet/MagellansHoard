// Real renderer, deterministic documents, no external accounts or data.
const { start, act, stop } = require("../browser.cjs");
const assert = require("node:assert/strict");
const html = `<!doctype html><title>Fixture</title>
<style>button,input{margin:8px}#zone{background:teal;color:white;padding:25px}iframe{display:block}</style>
<div id="zone" role="button" aria-label="Destino" ondragover="event.preventDefault()" ondrop="event.preventDefault();this.textContent='Moved'">Drop</div>
<button draggable="true" ondragstart="event.dataTransfer.setData('text/plain','a')">Move</button>
<button onmouseenter="document.querySelector('output').textContent='Over'">Hover</button>
<button ondblclick="this.textContent='Double OK'">Double</button>
<button onclick="this.textContent='Point OK'">Point</button>
<input type="text" aria-label="Field" onkeydown="document.querySelector('output').textContent=event.key"><output></output>
<iframe title="inner" src="https://child.example.org/"></iframe>`;
const child =
  '<!doctype html><title>Child</title><button onclick="this.textContent=123">Child action</button><table><tr><td>Oceans</td></tr></table>';
async function run() {
  const ctx = await start({ proxy: "http://127.0.0.1:9", key: "test" });
  await ctx.route("https://*.example.org/**", (r) =>
    r.fulfill({
      contentType: "text/html",
      body: r.request().url().includes("child") ? child : html,
    }),
  );
  let v = await act({ op: "open", url: "https://top.example.org/" });
  const one = (name) => v.items.find((i) => i.name === name);
  v = await act({ op: "observe", image: true });
  const same = ctx.pages()[0];
  for (const navigate of [
    () => same.goto("https://other.example.org/"),
    () => same.reload(),
    () => same.frames()[1].goto("https://child.example.org/other"),
    () => same.goto("https://top.example.org/"),
  ]) {
    v = await act({ op: "observe", image: true });
    await navigate();
    const [px, py] = one("Double").box;
    await assert.rejects(
      act({
        op: "point",
        x: px + 5,
        y: py + 5,
        value: "double",
        revision: v.revision,
      }),
      /Document changed/,
    );
    await assert.rejects(
      act({ op: "screenshot", region: [1, 1, 55, 55], revision: v.revision }),
      /Document changed/,
    );
    assert.equal(await same.getByText("Double OK").count(), 0);
  }
  v = await act({ op: "observe", image: true });
  const begin = one("Move").box,
    end = one("Destino").box;
  await assert.rejects(
    act({
      op: "point",
      x: 1,
      y: 1,
      revision: v.revision,
      value: "drag",
      region: [-1, 2],
    }),
    /destination/,
  );
  v = await act({
    op: "point",
    value: "drag",
    revision: v.revision,
    x: begin[0] + 5,
    y: begin[1] + 5,
    region: [end[0] + 5, end[1] + 5],
    expect: "Moved",
  });
  assert.equal(v.verified, true);
  v = await act({
    op: "drop_file",
    title: "notes.txt",
    value: "hello",
    ref: one("Destino").ref,
    revision: v.revision,
  });
  assert.equal(v.attachment.status, "dispatched");
  v = await act({ op: "screenshot", ref: one("Destino").ref });
  assert.equal(v.file.mime, "image/jpeg");
  v = await act({ op: "screenshot", value: "page", image: true });
  assert(v.file.size > 0);
  await ctx
    .pages()[0]
    .evaluate(() => (document.body.style.background = "orange"));
  await assert.rejects(
    act({ op: "screenshot", revision: v.revision, region: [1, 1, 100, 200] }),
    /changed/,
  );
  v = await act({ op: "hover", ref: one("Hover").ref, expect: "Over" });
  assert.equal(v.verified, true);
  v = await act({
    op: "key",
    ref: one("Field").ref,
    value: "ArrowDown",
    expect: "ArrowDown",
  });
  assert.equal(v.verified, true);
  v = await act({
    op: "drag",
    ref: one("Move").ref,
    target: one("Destino").ref,
    expect: "Moved",
  });
  assert.equal(v.verified, true);
  v = await act({
    op: "double",
    ref: one("Double").ref,
    expect: "Double OK",
    image: true,
  });
  assert.equal(v.verified, true);
  let [x, y] = one("Point").box;
  await assert.rejects(
    act({ op: "point", x: x + 4, y: y + 4, revision: "old" }),
    /changed/,
  );
  v = await act({
    op: "point",
    x: x + 4,
    y: y + 4,
    revision: v.revision,
    expect: "Point OK",
  });
  assert.equal(v.verified, true);
  assert.equal(v.frames.length, 2);
  const parent = one("Point OK").ref;
  v = await act({ op: "frame", value: v.frames[1].id });
  assert.match(v.text, /Oceans/);
  await assert.rejects(act({ op: "click", ref: parent }), /Stale/);
  v = await act({ op: "click", ref: one("Child action").ref, expect: "123" });
  assert.equal(v.verified, true);
  v = await act({ op: "extract" });
  assert.deepEqual(v.data.tables[0], [["Oceans"]]);
  const revision = v.data.table_info[0].revision;
  await assert.rejects(
    act({ op: "dataset", table: 0, revision: "old" }),
    /changed/,
  );
  v = await act({ op: "dataset", table: 0, revision });
  assert.equal(v.capture.table.rows[0][0], "Oceans");
  v = await act({ op: "capture" });
  assert.equal(v.capture.url, "https://child.example.org/");
  v = await act({ op: "frame", value: "top" });
  const tab = ctx.pages()[0];
  await tab
    .locator("iframe")
    .evaluate(
      (f) =>
        (f.style.cssText =
          "position:fixed;top:0;left:0;width:900px;height:1200px"),
    );
  await tab.frames()[1].evaluate(() => {
    for (const [name, x, y] of [
      ["Tall", 10, 950],
      ["Middle", 10, 510],
      ["Right", 610, 80],
    ]) {
      const b = document.createElement("button");
      b.style.cssText = "position:absolute;left:" + x + "px;top:" + y + "px";
      b.textContent = name;
      document.body.appendChild(b);
    }
  });
  v = await act({ op: "frame", value: v.frames[1].id });
  v = await act({ op: "viewport", x: 820, y: 1180 });
  assert(one("Tall").visible && one("Right").visible);
  v = await act({ op: "viewport", x: 390, y: 400 });
  assert(!one("Middle").visible && !one("Right").visible);
  await tab.locator("iframe").evaluate((f) => (f.style.height = "200px"));
  v = await act({ op: "viewport", x: 820, y: 1180 });
  assert(!one("Middle").visible);
  v = await act({ op: "frame", value: "top" });
  v = await act({ op: "pdf" });
  assert.equal(Buffer.from(v.pdf, "base64").subarray(0, 4).toString(), "%PDF");
  console.log(
    "Frame, hover, key, drag, double click, visual selection, PDF passed",
  );
}
run()
  .catch((e) => {
    console.error(e);
    process.exitCode = 1;
  })
  .finally(stop);
