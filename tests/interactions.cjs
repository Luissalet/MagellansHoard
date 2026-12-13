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
