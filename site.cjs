// Public sessions only. Site descriptions, schemas and tool outputs are untrusted.
// Never resolve a tool on a different document or automatically repeat an invocation.
const { createHash } = require("node:crypto");
const digest = (v) => createHash("sha256").update(v).digest("hex");
const clients = new WeakMap();
const catalogs = new WeakMap();
const compact = (v, n = 240) =>
  String(v || "")
    .replace(/\s+/g, " ")
    .trim()
    .slice(0, n);

async function connect(page) {
  const client = await page.context().newCDPSession(page);
  const state = { client, tools: new Map(), epoch: 0 };
  const key = (v) => JSON.stringify([v.frameId, v.name]);
  client.on("WebMCP.toolsAdded", ({ tools }) => {
    for (const t of tools) {
      if (state.tools.size < 128 || state.tools.has(key(t)))
        state.tools.set(key(t), t);
    }
    state.epoch++;
  });
  client.on("WebMCP.toolsRemoved", ({ tools }) => {
    for (const t of tools) state.tools.delete(key(t));
    state.epoch++;
  });
  page.on("framenavigated", (f) => {
    if (f === page.mainFrame()) {
      state.epoch++;
      catalogs.delete(page);
    }
  });
  await client.send("WebMCP.enable");
  return state;
}
function watch(page) {
  clients.set(
    page,
    connect(page).catch(() => null),
  );
}
function describe(form) {
  if (
    !form.isConnected ||
    form.method.toLowerCase() !== "get" ||
    new URL(form.action).origin !== location.origin
  )
    return null;
  const name = form.getAttribute("toolname"),
    description = form.getAttribute("tooldescription");
  if (!name || !description) return null;
  const properties = Object.create(null),
    required = [];
  for (const n of form.elements) {
    if (n.disabled || ["button", "submit", "reset", "hidden"].includes(n.type))
      continue;
    if (
      !n.name ||
      n.name.length > 100 ||
      Object.hasOwn(properties, n.name) ||
      ![
        "text",
        "search",
        "url",
        "number",
        "date",
        "textarea",
        "select-one",
        "checkbox",
      ].includes(n.type)
    )
      return null;
    const prop = {
      type: n.type === "checkbox" ? "boolean" : "string",
      description: (
        n.getAttribute("toolparamdescription") ||
        n.labels?.[0]?.innerText ||
        ""
      ).slice(0, 250),
    };
    if (n.type === "select-one")
      prop.enum = Array.from(n.options)
        .filter((o) => !o.disabled)
        .slice(0, 60)
        .map((o) => o.value);
    properties[n.name] = prop;
    if (n.required) required.push(n.name);
  }
  if (!Object.keys(properties).length || Object.keys(properties).length > 24)
    return null;
  return {
    name,
    description,
    action: form.action,
    inputSchema: {
      type: "object",
      properties,
      required,
      additionalProperties: false,
    },
  };
}
async function discover(page, revision) {
  const state = await clients.get(page);
  const entries = new Map();
  const epoch = state?.epoch;
  const url = page.url();
  const add = (tool, kind, form) => {
    const schema = tool.inputSchema || { type: "object", properties: {} };
    if (
      entries.size >= 32 ||
      JSON.stringify(schema).length > 12000 ||
      !tool.name ||
      tool.name.length > 160
    )
      return;
    const ref = "tool" + (entries.size + 1);
    const readOnly =
      tool.annotations?.readOnly === true && !tool.annotations?.consequential;
    const descriptor = {
      ref,
      kind,
      name: tool.name,
      description: compact(tool.description, 600),
      schema,
      mode: form ? "prepare" : readOnly ? "read" : "human",
      action: tool.action,
    };
    entries.set(ref, { descriptor, tool, form });
  };
  if (state) {
    const { frameTree } = await state.client.send("Page.getFrameTree");
    for (const tool of state.tools.values()) {
      if (
        tool.frameId === frameTree.frame.id &&
        !tool.backendNodeId &&
        !tool.annotations?.debugging
      )
        add(tool, "native");
    }
  }
  const forms = await page.locator("form[toolname][tooldescription]").all();
  for (const locator of forms.slice(0, 32)) {
    const form = await locator
      .elementHandle({ timeout: 400 })
      .catch(() => null);
    if (!form) continue;
    const metadata = await form.evaluate(describe).catch(() => null);
    const n = entries.size;
    if (metadata) add(metadata, "form", form);
    if (entries.size === n) await form.dispose().catch(() => {});
  }
  const prev = catalogs.get(page);
  if (prev)
    for (const e of prev.entries.values())
      await e.form?.dispose().catch(() => {});
  if (epoch !== state?.epoch || url !== page.url()) {
    for (const e of entries.values()) await e.form?.dispose().catch(() => {});
    throw Error("Tool changed. Discover tools again.");
  }
  catalogs.set(page, {
    revision,
    url,
    epoch,
    entries,
  });
  return {
    native: !!state,
    untrusted: true,
    items: [...entries.values()].map((v) => v.descriptor),
  };
}
function validate(schema, input) {
  if (
    !input ||
    typeof input !== "object" ||
    Array.isArray(input) ||
    JSON.stringify(input).length > 16000
  )
    throw Error("Provide a small JSON object");
  const props = schema.properties || {};
  if (Array.isArray(schema.required))
    for (const k of schema.required)
      if (!Object.hasOwn(input, k)) throw Error("Missing required property");
  for (const [k, v] of Object.entries(input)) {
    if (
      ["__proto__", "constructor", "prototype"].includes(k) ||
      !Object.hasOwn(props, k)
    )
      throw Error("Unknown parameter");
    const prop = props[k];
    const kind = Array.isArray(v) ? "array" : v === null ? "null" : typeof v;
    if (
      typeof prop.type === "string" &&
      prop.type !== kind &&
      !(prop.type === "integer" && Number.isInteger(v))
    )
      throw Error("Wrong parameter type");
    if (Array.isArray(prop.enum) && !prop.enum.includes(v))
      throw Error("Unsupported option");
  }
}
async function prepare(form, tool, input) {
  const current = await form.evaluate(describe);
  if (JSON.stringify(current) !== JSON.stringify(tool))
    throw Error("Form changed. Discover tools again.");
  const controls = [];
  try {
    for (const [k, v] of Object.entries(input)) {
      const node = await form.evaluateHandle(
        (f, name) =>
          Array.from(f.elements).find(
            (n) =>
              n.name === name &&
              !n.disabled &&
              !["hidden", "button", "submit", "reset"].includes(n.type),
          ),
        k,
      );
      const el = node.asElement();
      if (!el || !(await el.isVisible())) throw Error("Control unavailable");
      controls.push([el, v]);
    }
    for (const [el, v] of controls) {
      const type = await el.evaluate((n) => n.type);
      if (type === "checkbox") await el.setChecked(v);
      else if (type === "select-one") await el.selectOption({ value: v });
      else await el.fill(v);
    }
    if (JSON.stringify(await form.evaluate(describe)) !== JSON.stringify(tool))
      throw Error(
        "Form changed during preparation. Observe before continuing.",
      );
    const valid = await form.evaluate(
      (f, values) =>
        Object.entries(values).every(([name, v]) => {
          const n = Array.from(f.elements).find(
            (n) => n.name === name && !n.disabled && n.type !== "hidden",
          );
          return (
            n?.validity.valid &&
            (n.type === "checkbox" ? n.checked : n.value) === v
          );
        }),
      input,
    );
    return { status: valid ? "prepared" : "check_fields", submitted: false };
  } finally {
    for (const [el] of controls) await el.dispose().catch(() => {});
  }
}
async function invoke(page, r, revision) {
  const state = await clients.get(page);
  const catalog = catalogs.get(page);
  const entry = catalog?.entries.get(r.ref);
  if (
    !entry ||
    !r.revision ||
    r.revision !== revision ||
    r.revision !== catalog.revision ||
    page.url() !== catalog.url ||
    state?.epoch !== catalog.epoch
  )
    throw Error("Tool changed. Discover tools again.");
  const { tool, descriptor, form } = entry;
  if (descriptor.mode === "human" && (!r.ui || r.expect !== descriptor.name))
    throw Error("Human confirmation required in Magellan");
  const input = r.input || {};
  validate(descriptor.schema, input);
  catalogs.delete(page);
  if (form) {
    try {
      return await prepare(form, tool, input);
    } finally {
      for (const e of catalog.entries.values())
        await e.form?.dispose().catch(() => {});
    }
  }
  for (const e of catalog.entries.values())
    await e.form?.dispose().catch(() => {});
  if (state.epoch !== catalog.epoch || page.url() !== catalog.url)
    throw Error("Tool changed. Discover tools again.");
  const client = state.client;
  // Some browser versions send toolResponded before invokeTool resolves.
  let id, timer, finish;
  const early = new Map();
  const wait = new Promise((resolve) => {
    finish = resolve;
  });
  function responded(v) {
    if (id === v.invocationId) finish(v);
    else if (!id && early.size < 16) early.set(v.invocationId, v);
  }
  client.on("WebMCP.toolResponded", responded);
  try {
    const identity = tool.toolId
      ? { toolId: tool.toolId }
      : { toolName: tool.name };
    const reply = await client.send("WebMCP.invokeTool", {
      ...identity,
      frameId: tool.frameId,
      input,
    });
    id = reply.invocationId;
    if (early.has(id)) finish(early.get(id));
    timer = setTimeout(() => finish(null), 9000);
    const v = await wait;
    if (!v) {
      client
        .send("WebMCP.cancelInvocation", { invocationId: id })
        .catch(() => {});
      return { status: "unconfirmed", retry: false };
    }
    const raw = JSON.stringify(v.output ?? null);
    return {
      status: v.status,
      untrusted: true,
      output: raw.length > 20000 ? raw.slice(0, 20000) : v.output,
      truncated: raw.length > 20000,
      error: compact(v.errorText, 300) || undefined,
    };
  } catch {
    return { status: "unconfirmed", retry: false };
  } finally {
    clearTimeout(timer);
    client.off("WebMCP.toolResponded", responded);
  }
}
module.exports = { watch, discover, invoke };

// The caller supplies file contents. A local path is never opened.
const files = {
  txt: "text/plain",
  csv: "text/csv",
  json: "application/json",
  pdf: "application/pdf",
  png: "image/png",
  jpg: "image/jpeg",
  jpeg: "image/jpeg",
  webp: "image/webp",
};
async function attach(handle, r) {
  const name = r.title || "",
    ext = name.split(".").pop().toLowerCase();
  if (
    !/^[a-zA-Z0-9_-][a-zA-Z0-9 _.()-]{0,88}\.[a-zA-Z0-9]{2,5}$/.test(name) ||
    !Object.hasOwn(files, ext)
  )
    throw Error("Choose a supported file name");
  if (!r.ui && !["txt", "csv", "json"].includes(ext))
    throw Error("Agents can attach inline text, CSV or JSON only");
  if (
    r.op !== "drop_file" &&
    !(await handle.evaluate(
      (n) => n.localName === "input" && n.type === "file" && !n.webkitdirectory,
    ))
  )
    throw Error("Choose a file control");
  const buffer = Buffer.from(r.value || "", r.ui ? "base64" : "utf8");
  if (
    !buffer.length ||
    buffer.length > 4194304 ||
    (!r.ui && buffer.length > 32768)
  )
    throw Error("File empty or too large");
  if (r.op === "drop_file") {
    const delivered = await handle
      .evaluate(
        (node, { name, type, base64 }) => {
          const transfer = new DataTransfer();
          transfer.items.add(
            new File(
              [Uint8Array.from(atob(base64), (c) => c.charCodeAt(0))],
              name,
              { type },
            ),
          );
          const dispatch = (kind) =>
            node.dispatchEvent(
              new DragEvent(kind, {
                bubbles: true,
                cancelable: true,
                dataTransfer: transfer,
              }),
            );
          dispatch("dragenter");
          if (dispatch("dragover") || !node.isConnected) {
            dispatch("dragleave");
            return false;
          }
          dispatch("drop");
          return true;
        },
        { name, type: files[ext], base64: buffer.toString("base64") },
      )
      .catch(() => false);
    return {
      name,
      size: buffer.length,
      sha256: digest(buffer),
      status: delivered ? "dispatched" : "unconfirmed",
    };
  }
  await handle.setInputFiles({ name, mimeType: files[ext], buffer });
  const selected = await handle
    .evaluate(
      (n, f) =>
        n.files?.length === 1 &&
        n.files[0].name === f.name &&
        n.files[0].size === f.size,
      { name, size: buffer.length },
    )
    .catch(() => false);
  return {
    name,
    size: buffer.length,
    sha256: digest(buffer),
    status: selected ? "selected" : "unconfirmed",
  };
}
async function download(handle, item) {
  if (!item.href || item.href.length >= 450)
    throw Error("Choose a direct HTTPS link");
  const v = await handle.evaluate(async (n, url) => {
    if (
      !n.isConnected ||
      n.href !== url ||
      new URL(url).origin !== location.origin
    )
      throw Error("Choose a same-origin download link");
    const resp = await fetch(url, {
      credentials: "omit",
      redirect: "error",
      signal: AbortSignal.timeout(14000),
    });
    const mime = resp.headers
      .get("content-type")
      ?.split(";")[0]
      .trim()
      .toLowerCase();
    if (
      !resp.ok ||
      !resp.body ||
      +(resp.headers.get("content-length") || 0) > 4194304 ||
      ![
        "text/plain",
        "text/csv",
        "application/json",
        "application/pdf",
        "image/png",
        "image/jpeg",
        "image/webp",
      ].includes(mime)
    )
      throw Error("Unsupported download or exceeds 4 MiB");
    const reader = resp.body.getReader();
    let total = 0,
      binary = "";
    try {
      for (;;) {
        const { done, value } = await reader.read();
        if (done) break;
        total += value.byteLength;
        if (total > 4194304) throw Error("Download exceeds 4 MiB");
        for (let i = 0; i < value.length; i += 8192)
          binary += String.fromCharCode(...value.subarray(i, i + 8192));
      }
    } finally {
      await reader.cancel().catch(() => {});
    }
    return { mime, base64: btoa(binary) };
  }, item.href);
  const ext = Object.keys(files).find((key) => files[key] === v.mime);
  const buf = Buffer.from(v.base64, "base64");
  if (!ext || !buf.length || buf.length > 4194304)
    throw Error("Invalid download");
  return {
    mime: v.mime,
    base64: buf.toString("base64"),
    sha256: digest(buf),
    size: buf.length,
    name: "magellan." + ext,
    url: item.href,
    untrusted: true,
  };
}
module.exports.attach = attach;
module.exports.download = download;
