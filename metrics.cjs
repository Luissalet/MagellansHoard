// Public tabs only. Keep the measurement library separate from site scripts.
const { readFileSync } = require("node:fs");
const path = require("node:path");
const { createHash } = require("node:crypto");
const profiles = new WeakMap(),
  instruments = new WeakMap();
const duration = 30000;
let probe;
function script() {
  if (!probe) {
    const library = readFileSync(
      path.join(
        path.dirname(require.resolve("web-vitals")),
        "web-vitals.iife.js",
      ),
      "utf8",
    );
    probe =
      "(async () => {\n" +
      library +
      `
    if(!globalThis.metrics){
      const metrics=globalThis.metrics={TTFB:null,FCP:null,LCP:null,CLS:null,INP:null};
      for (const name of Object.keys(metrics)){
        webVitals["on"+name](m=>{
          if(Number.isFinite(m.value)) metrics[name]={value:+m.value.toFixed(4),rating:m.rating};
        },{reportAllChanges:true});
      }
    }
    await new Promise(resolve=>setTimeout(resolve,150));
    return globalThis.metrics;
    })()`;
  }
  return probe;
}
async function vitals(page) {
  try {
    let cdp = instruments.get(page);
    if (!cdp) {
      cdp = await page.context().newCDPSession(page);
      instruments.set(page, cdp);
    }
    const { frameTree } = await cdp.send("Page.getFrameTree");
    const { executionContextId } = await cdp.send("Page.createIsolatedWorld", {
      frameId: frameTree.frame.id,
      worldName: "magellan.metrics",
    });
    const { result } = await cdp.send("Runtime.evaluate", {
      expression: script(),
      contextId: executionContextId,
      awaitPromise: true,
      returnByValue: true,
      timeout: 1500,
    });
    return result.value ?? null;
  } catch {
    return null;
  }
}
function status(page) {
  const job = profiles.get(page);
  if (!job) return null;
  return { state: job.done ? "ready" : "sampling", limit_ms: duration };
}
function finish(job) {
  clearTimeout(job.timer);
  job.done ??= job.cdp
    .send("Profiler.stop")
    .then(
      ({ profile }) => profile,
      () => null,
    )
    .finally(() => job.cdp.detach().catch(() => {}));
  return job.done;
}
async function clear(page) {
  const job = profiles.get(page);
  if (!job) return;
  profiles.delete(page);
  page.off("close", job.close);
  await finish(job);
}
function report(raw) {
  if (!raw?.nodes?.length) throw Error("Profile unavailable for this tab");
  const { startTime, endTime, samples = [], timeDeltas = [] } = raw;
  const nodes = raw.nodes.map(({ id, callFrame: f, hitCount, children }) => {
    let url = "";
    try {
      const u = new URL(f.url);
      if (u.protocol === "https:") url = u.origin;
    } catch {}
    const name = f.functionName;
    return {
      id,
      callFrame: {
        functionName:
          /^(?:[\w$. ]{1,100}|\((?:root|idle|program|garbage collector)\))$/.test(
            name,
          )
            ? name
            : "(anonymous)",
        url,
        scriptId: f.scriptId,
        lineNumber: f.lineNumber,
        columnNumber: f.columnNumber,
      },
      hitCount,
      children,
    };
  });
  const hot = nodes
    .filter(
      (n) =>
        n.hitCount && !["(idle)", "(root)"].includes(n.callFrame.functionName),
    )
    .sort((a, b) => b.hitCount - a.hitCount)
    .slice(0, 10)
    .map((n) => ({
      name: n.callFrame.functionName,
      origin: n.callFrame.url,
      line: n.callFrame.lineNumber + 1,
      samples: n.hitCount,
    }));
  const result = {
    cpu: {
      elapsed_ms: Math.round((endTime - startTime) / 1000),
      samples: samples.length,
      hot,
    },
  };
  const bytes = Buffer.from(
    JSON.stringify({ nodes, startTime, endTime, samples, timeDeltas }),
  );
  if (bytes.length <= 4 * 1024 * 1024)
    result.file = {
      name: "magellan.cpuprofile",
      mime: "application/json",
      bytes: bytes.length,
      sha256: createHash("sha256").update(bytes).digest("hex"),
      base64: bytes.toString("base64"),
    };
  else result.cpu.file_omitted = true;
  return result;
}
async function profile(page, value) {
  const job = profiles.get(page);
  if (value === "clear") {
    await clear(page);
    return {};
  }
  if (value === "stop") {
    if (!job) throw Error("Start a CPU profile on this tab first");
    const raw = await finish(job);
    await clear(page);
    return report(raw);
  }
  if (value !== "start") throw Error("Use start, stop or clear");
  if (job) throw Error("Collect or clear the previous profile first");
  const cdp = await page.context().newCDPSession(page);
  try {
    await cdp.send("Profiler.enable");
    await cdp.send("Profiler.setSamplingInterval", { interval: 2000 });
    await cdp.send("Profiler.start");
    const task = { cdp, close: () => void clear(page) };
    profiles.set(page, task);
    page.once("close", task.close);
    task.timer = setTimeout(() => void finish(task), duration);
  } catch (error) {
    await cdp.detach().catch(() => {});
    throw error;
  }
  return {};
}
module.exports = { profile, clear, status, vitals };
