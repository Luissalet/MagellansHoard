import { inLang, LOCALE } from "./lang.js";
import { NextRound } from "./next-round";
import { Follow } from "./follow";
import { SearchOptions, searchOptions, Planner, FieldEditor } from "./options";
import React, { useEffect, useRef, useState } from "react";
import {
  ArrowRight,
  Plus,
  ClockCounterClockwise,
  ArrowSquareOut,
  Pause,
  Play,
  ArrowsClockwise,
  FileText,
  FolderOpen,
} from "@phosphor-icons/react";
import "./cases.css";
import { Personal } from "./personal.jsx";
import { Analysis } from "./analysis.jsx";

const names = {
  running: "Investigando",
  paused: "En pausa",
  complete: "Recorrido completo",
  partial: "Resultado parcial",
};
const statuses = {
  matched: "Coincidencia",
  partial: "Solo indicios",
  missing: "Pendiente",
  review: "Textos distintos · revisar",
};
const targets = {
  pack: "Descargar citas",
  writer: "Writers · importar cita",
  hermes: "Hermes · crear vigilancia",
  coase: "Coase · añadir fuente",
  mopple: "Mopple · indexar",
  darwin: "Darwin · crear idea",
  nightingale: "Nightingale · crear conjunto",
  hypatia: "Hypatia · importar pasaje",
  jobhunter: "JobHunter · registrar oferta",
  atlas: "Atlas · archivar citas",
};
const split = (s, separator = "\n") =>
  String(s || "")
    .split(separator)
    .map((x) => x.trim())
    .filter(Boolean);
const saveJSON = (name, data) =>
  saveText(name + ".json", JSON.stringify(data, null, 2), "application/json");
const saveText = (name, data, type) => {
  const link = document.createElement("a");
  link.href = URL.createObjectURL(new Blob([data], { type }));
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 1000);
};
function markdown(report) {
  const plain = (s) =>
    String(s)
      .replace(/\s+/gu, " ")
      .replace(/[\\`*_{}[\]()#+.!|<>~&$-]/gu, "\\$&");
  const lines = [
    "# " + plain(report.title),
    inLang("Edición ") +
      report.version +
      " · " +
      (names[report.status] || report.status),
    report.notice,
  ];
  if (report.context)
    lines.push(
      inLang("Caracteres de citas incluidos · ") +
        report.context.used_chars +
        inLang(" de ") +
        report.context.limit_chars +
        inLang(" · Citas omitidas por espacio · ") +
        report.context.omitted,
    );
  for (const [index, row] of report.rows.entries()) {
    lines.push(
      "## " + plain(row.question),
      (statuses[row.status] || row.status) +
        (row.group_count != null
          ? inLang(" · Grupos de fuentes ") + row.group_count
          : ""),
    );
    const q = report.context?.questions[index];
    if (q && q.available > q.selected)
      lines.push(inLang("Citas incluidas · ") + q.selected + inLang(" de ") + q.available);
    for (const item of row.citations) {
      const ids = [item.source, ...(item.also || [])]
        .map((i) => i + 1)
        .join(", ");
      lines.push(
        "> " + plain(item.quote),
        inLang("[Ver cita](") +
          item.ref +
          inLang(") · Grupo ") +
          item.group +
          inLang(" · Fuentes ") +
          ids,
      );
    }
    if (row.leads?.length)
      lines.push(inLang("Solo indicios en ") + row.leads.map((i) => i + 1).join(", "));
  }
  if (report.deltas?.length) lines.push("## Cambios");
  for (const d of report.deltas || []) {
    lines.push("### " + plain(d.field) + " · " + plain(d.url));
    for (const [label, text, ref] of [
      ["Antes", d.before, d.old_ref],
      ["Ahora", d.after, d.new_ref],
    ])
      lines.push(
        (ref ? "[" + label + "](" + ref + ")" : label) +
          " · " +
          plain(text || "Sin dato"),
      );
    for (const target of d.deliveries || [])
      lines.push(inLang("Revisar entrega a ") + plain(target));
  }
  lines.push(
    "## Fuentes",
    ...report.urls.map((url, i) => i + 1 + ". " + plain(url)),
  );
  if (report.issues?.length)
    lines.push("## Avisos", ...report.issues.map(plain));
  return lines.join("\n\n") + "\n";
}
export function Cases({ api, scope, openLive, initial, clearInitial }) {
  const [rows, list] = useState([]),
    [current, set] = useState(null),
    [error, warn] = useState(""),
    [busy, wait] = useState(false);
  const [selected, select] = useState(null),
    [preview, show] = useState(null),
    [target, destination] = useState("pack");
  const [archive, view] = useState(null),
    [historic, edition] = useState(null),
    [recipes, procedures] = useState([]);
  const [quoteLimit, setQuoteLimit] = useState(0);
  const [schema, editSchema] = useState([]);
  const [spaces, setSpaces] = useState([]);
  const seq = useRef(0);
  const call = (op, args = {}) => api("case", { op, scope, ...args });
  function clear() {
    editSchema([]);
    select(null);
    show(null);
    view(null);
    edition(null);
    warn("");
  }
  async function refresh(id) {
    const n = ++seq.current;
    const [all, c, rec, work] = await Promise.all([
      call("list"),
      id ? call("get", { id }) : null,
      api("recipe", { op: "list", scope }),
      api("workspace", { op: "list", scope }),
    ]);
    if (n !== seq.current) return;
    list(all.items);
    set(c);
    procedures(rec.items);
    setSpaces(work.items);
  }
  async function run(task) {
    if (busy) return;
    wait(true);
    warn("");
    try {
      await task();
    } catch (e) {
      warn(e.message);
    } finally {
      wait(false);
    }
  }
  useEffect(() => {
    const route = new URL(location.href);
    const evidence = route.searchParams.get("evidence");
    if (evidence) {
      run(async () => {
        const record = await api("evidence", { ref: evidence });
        if (scope !== record.scope) {
          route.searchParams.set("scope", record.scope);
          location.replace(route);
          return;
        }
        await refresh(record.id);
        const current = await call("get", { id: record.id });
        if (record.version < current.version)
          edition(
            await call("history", { id: record.id, index: record.version }),
          );
        view({
          ...record.source,
          edition: record.version,
          highlight: [record.start, record.end],
        });
        route.searchParams.delete("evidence");
        history.replaceState(null, "", route);
      });
    } else if (route.searchParams.get("case")) {
      // A case named in the address (`/?case=…`) opens in its own collection.
      run(async () => {
        const id = route.searchParams.get("case");
        const answer = await fetch(
          "/api/family/things?uri=" +
            encodeURIComponent("hoard://magellan/case/" + id),
        );
        if (!answer.ok) throw Error("Esa investigación ya no está");
        const [found] = (await answer.json()).things;
        if (scope !== found.scope) {
          route.searchParams.set("scope", found.scope);
          location.replace(route);
          return;
        }
        await refresh(id);
        route.searchParams.delete("case");
        history.replaceState(null, "", route);
      });
    } else refresh().catch((e) => warn(e.message));
    return () => {
      seq.current++;
    };
  }, []);
  useEffect(() => {
    if (!current || current.status !== "running") return;
    const h = setTimeout(
      () => refresh(current.id).catch((e) => warn(e.message)),
      1250,
    );
    return () => clearTimeout(h);
  }, [current]);
  const c = historic || current;
  const change = (id) =>
    run(async () => {
      clear();
      clearInitial();
      await refresh(id);
      window.scrollTo(0, 0);
    });
  const update = (op, extra = {}) =>
    run(async () => {
      clear();
      await call(op, { id: c.id, ...extra });
      await refresh(c.id);
    });
  function start(e) {
    e.preventDefault();
    const f = new FormData(e.target);
    const urls = split(f.get("urls"));
    run(async () => {
      const job = await call("start", {
        title: f.get("title"),
        queries: split(f.get("queries")),
        urls,
        revision:
          initial && urls.length === 1 && urls[0] === initial.url
            ? initial.snapshot
            : "",
        revisions: initial?.captures?.map((p) => p.snapshot),
        fields: split(f.get("fields"), ","),
        schema,
        ...searchOptions(f, f.get("source")),
        budget: Number(f.get("budget")),
        time_budget_s: Number(f.get("time_budget_s")),
        depth: Number(f.get("depth")),
        source: f.get("source"),
        ocr: f.has("ocr"),
        exact: f.has("exact"),
      });
      clear();
      clearInitial();
      await refresh(job.id);
      window.scrollTo(0, 0);
    });
  }
  function report(format) {
    run(async () => {
      const result = await call("report", {
        ...(format==="pdf"?{value:"pdf"}:{}),
        id: c.id,
        version: c.version,
        context_chars: quoteLimit,
      });
      const filename = "magellan-" + c.id + "-v" + c.version;
      if(format==="pdf"){
        const bytes=Uint8Array.from(atob(result.pdf),c=>c.charCodeAt(0));
        const digest=await crypto.subtle.digest("SHA-256",bytes);
        const sha=Array.from(new Uint8Array(digest),n=>n.toString(16).padStart(2,"0")).join("");
        if(sha!==result.pdf_sha256||result.version!==c.version||result.id!==c.id) throw Error("No se pudo verificar el PDF de la edición.");
        const a=document.createElement("a");
        a.href=URL.createObjectURL(new Blob([bytes],{type:"application/pdf"}));
        a.download=filename+".pdf";
        a.click();
        setTimeout(()=>URL.revokeObjectURL(a.href),30000);
      }else if (format === "md")
        saveText(
          filename + ".md",
          markdown(result),
          "text/markdown;charset=utf-8",
        );
      else saveJSON(filename, result);
    });
  }
  function showChange(ref, snapshot, index) {
    if (!ref) return showSource({ snapshot }, 0, index);
    run(async () => {
      const record = await api("evidence", { ref, scope });
      view({
        ...record.source,
        edition: record.version,
        highlight: [record.start, record.end],
      });
    });
  }
  function showSource(s, start = 0, index = c.version, highlight = null) {
    run(async () => {
      view({
        ...(await call("source", {
          id: c.id,
          revision: s.snapshot,
          index,
          text_offset: start,
        })),
        edition: index,
        highlight,
      });
    });
  }
  function prepare(e) {
    e.preventDefault();
    const f = new FormData(e.target);
    const args = {
      id: c.id,
      ...selected,
      target,
      project: f.get("project") || "",
      value: f.get("value") || "",
      note: f.get("note"),
    };
    run(async () => {
      const v = await call("preview", args);
      show({ ...v, args });
    });
  }
  return (
    <div className="invest">
      <aside>
        <button className="primary" onClick={() => change()}>
          <Plus />
          Nuevo expediente
        </button>
        <h2>Expedientes</h2>
        {!rows.length && (
          <p>
            Al iniciar una investigación, podrás volver aquí para revisar sus
            fuentes y ediciones.
          </p>
        )}
        {rows.map((x) => (
          <button
            key={x.id}
            data-hoard-thing={"hoard://magellan/case/" + x.id}
            data-hoard-type="text"
            data-hoard-title={x.title}
            aria-pressed={x.id === current?.id}
            onClick={() => change(x.id)}
          >
            <strong>{x.title}</strong>
            <small>
              {names[x.status]} · {x.count}{" "}
              {x.count === 1 ? "fuente" : "fuentes"}{" "}
              {x.changes > 0 ? " · " + x.changes + inLang(" cambios") : ""}
            </small>
          </button>
        ))}
        <details
          onToggle={(e) => {
            if (e.target === e.currentTarget && e.target.open)
              api("workspace", { op: "list", scope })
                .then((v) => setSpaces(v.items))
                .catch((e) => warn(e.message));
          }}
        >
          <summary>Grupos de pestañas ({spaces.length})</summary>
          {!spaces.length && (
            <p>
              Abre Navegar y elige Guardar grupo para conservar las direcciones
              y posiciones de lectura.
            </p>
          )}
          {spaces.map((w) => (
            <details key={w.id}>
              <summary>{w.title}</summary>
              {w.tabs.map((t, i) => (
                <p key={i}>
                  {t.active ? "● " : ""}
                  {t.url}
                </p>
              ))}
              <button
                disabled={busy}
                onClick={() => openLive({ workspace: w.id })}
              >
                Reabrir pestañas
              </button>
              <button
                disabled={busy}
                onClick={() =>
                  run(async () => {
                    await api("workspace", { op: "delete", scope, id: w.id });
                    await refresh(current?.id);
                  })
                }
              >
                Eliminar grupo
              </button>
            </details>
          ))}
        </details>
        <details>
          <summary>Recorridos guardados ({recipes.length})</summary>
          {!recipes.length && (
            <p>Abre una fuente y usa Navegar para grabar una secuencia.</p>
          )}
          {recipes.map((rec) => (
            <details key={rec.id}>
              <summary>{rec.title}</summary>
              <p>{rec.url}</p>
              <ol>
                {rec.steps.map((s, i) => (
                  <li key={i}>
                    {[s.op, s.name, s.value, s.expect]
                      .filter(Boolean)
                      .join(" · ")}
                  </li>
                ))}
              </ol>
              <button
                disabled={busy}
                onClick={() => openLive({ recipe: rec.id })}
              >
                <Play />
                Reproducir
              </button>
              <button
                onClick={() =>
                  run(async () => {
                    await api("recipe", { scope, op: "delete", id: rec.id });
                    await refresh(current?.id);
                  })
                }
              >
                Eliminar recorrido
              </button>
            </details>
          ))}
        </details>
        <details>
          <summary>Tomar el control</summary>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              openLive({
                session: new FormData(e.target).get("session").trim(),
              });
            }}
          >
            <label>
              Sesión cedida por el agente
              <input
                name="session"
                type="password"
                autoComplete="off"
                required
              />
            </label>
            <button className="primary">Abrir sesión</button>
          </form>
        </details>
        <Follow api={api} />
        <Personal api={api} />
      </aside>
      <section>
        {error && <div role="alert">{error}</div>}
        {!c ? (
          <form onSubmit={start} key={initial?.snapshot || "new"}>
            <small>INVESTIGACIÓN · {scope}</small>
            <h1>{initial ? "Conservar esta lectura" : "Nuevo expediente"}</h1>
            <p>
              Indica qué quieres contrastar. Si añades direcciones, la
              investigación empezará en esas páginas y omitirá la búsqueda
              general.
            </p>
            {!initial && (
              <Planner api={api} busy={busy} run={run} apply={editSchema} />
            )}
            {initial && (
              <p>
                El expediente conservará el texto capturado y, si está
                disponible, la imagen de la página. Las ediciones posteriores
                volverán a leer las direcciones públicas.
              </p>
            )}
            <label>
              Título
              <input
                name="title"
                defaultValue={initial?.title}
                placeholder="Por ejemplo, fichas de producto"
              />
            </label>
            <label>
              Consultas · hasta cinco, una por línea
              <textarea
                name="queries"
                rows={3}
                defaultValue={initial?.query}
                placeholder="¿Qué dato quieres encontrar?"
              />
            </label>
            <label>
              Direcciones · una por línea
              <textarea
                name="urls"
                rows={2}
                readOnly={!!initial?.captures}
                defaultValue={
                  initial?.captures?.map((p) => p.url).join("\n") ||
                  initial?.urls?.join("\n") ||
                  initial?.url
                }
                placeholder="https://…"
              />
            </label>
            <label>
              Campos para comparar · separados por comas
              <input
                name="fields"
                defaultValue={initial?.fields}
                placeholder="Modelo, capacidad, garantía"
              />
            </label>
            <p>
              Para cada campo se conserva la primera línea que contiene su
              nombre. Revisa las coincidencias antes de usarlas.
            </p>
            <div className="parameters">
              <label>
                Buscador
                <select name="source">
                  <option value="web">Web</option>
                  <option value="news">Noticias</option>
                  <option value="papers">Estudios</option>
                  <option value="images">Imágenes</option>
                  <option value="videos">Vídeos</option>
                  <option value="code">Código</option>
                </select>
              </label>
              <label>
                Máximo de páginas
                <input
                  type="number"
                  name="budget"
                  min="1"
                  max="30"
                  defaultValue={Math.max(8, initial?.urls?.length || 0)}
                />
              </label>
              <label>
                Segundos por ejecución
                <input
                  type="number"
                  min="1"
                  max="480"
                  name="time_budget_s"
                  required
                  defaultValue="480"
                />
              </label>
              <label>
                Seguir enlaces
                <select name="depth">
                  <option value="0">Solo resultados</option>
                  <option value="1">Un nivel</option>
                  <option value="2">Dos niveles</option>
                  <option value="3">Tres niveles</option>
                </select>
              </label>
            </div>
            <details className="planner">
              <summary>Idiomas, dominios y fuentes</summary>
              <div className="parameters">
                <SearchOptions />
              </div>
            </details>
            <details className="planner" open={schema.length > 0}>
              <summary>Campos con tipo para la extracción</summary>
              <p>
                Guarda la estructura que podrás aplicar a las fuentes leídas.
              </p>
              <FieldEditor schema={schema} change={editSchema} />
            </details>
            <label className="check">
              <input type="checkbox" name="exact" />
              Buscar frases exactas
            </label>
            <label className="check">
              <input type="checkbox" name="ocr" />
              Solicitar OCR de documentos a Kafka si hace falta
            </label>
            <button className="primary" disabled={busy}>
              Iniciar investigación
              <ArrowRight />
            </button>
          </form>
        ) : (
          <>
            <small>
              EDICIÓN {c.version} · {names[c.status]} · {c.sources.length} de{" "}
              {c.plan.budget} páginas posibles
            </small>
            <h1>{c.title}</h1>
            {c.timing?.runs > 0 && (
              <p className="caseClock">
                Tiempo activo{" "}
                {(c.timing.elapsed_ms / 1000).toLocaleString(LOCALE, {
                  maximumFractionDigits: 1,
                })}{" "}
                s · {c.timing.runs}{" "}
                {c.timing.runs === 1 ? "ejecución" : "ejecuciones"} · Límite de{" "}
                {c.plan.time_budget_s} s por ejecución · {c.queue?.length || 0}{" "}
                en cola
              </p>
            )}
            {c.stop_reason === "time_budget" && (
              <p>
                Se agotó el tiempo de lectura. Las fuentes terminadas se
                conservan.
              </p>
            )}
            {c.stop_reason === "interrupted" && (
              <p>
                La ejecución se interrumpió. Puedes continuar desde el último
                guardado.
              </p>
            )}
            {c.stop_reason === "budget" && (
              <>
                <p>
                  Se alcanzó el límite de páginas.{" "}
                  {c.queue.length === 1
                    ? "Queda una dirección sin leer."
                    : inLang("Quedan ") + c.queue.length + inLang(" direcciones sin leer.")}
                </p>
                {!historic && c.plan.budget < 30 && (
                  <form
                    className="runbar"
                    onSubmit={(e) => {
                      e.preventDefault();
                      update("extend", {
                        version: c.version,
                        budget: Number(new FormData(e.target).get("total")),
                      });
                    }}
                  >
                    <label>
                      Nuevo máximo de páginas
                      <input
                        name="total"
                        type="number"
                        required
                        min={c.plan.budget + 1}
                        max="30"
                        key={c.plan.budget}
                        defaultValue={Math.min(
                          30,
                          c.plan.budget + Math.min(5, c.queue.length),
                        )}
                      />
                    </label>
                    <button disabled={busy}>Ampliar y continuar</button>
                  </form>
                )}
              </>
            )}
            <div className="runbar">
              {current.version > 1 && (
                <select
                  aria-label="Edición"
                  value={c.version}
                  onChange={(e) => {
                    const index = Number(e.target.value);
                    run(async () => {
                      clear();
                      if (index !== current.version)
                        edition(await call("history", { id: c.id, index }));
                    });
                  }}
                >
                  {Array.from({ length: current.version }, (_, i) => (
                    <option key={i} value={current.version - i}>
                      Edición {current.version - i}
                    </option>
                  ))}
                </select>
              )}
              {!historic && (
                <>
                  {c.status === "running" ? (
                    <button disabled={busy} onClick={() => update("pause")}>
                      <Pause />
                      Pausar
                    </button>
                  ) : (
                    <>
                      {c.status === "paused" && (
                        <form
                          className="runbar"
                          onSubmit={(e) => {
                            e.preventDefault();
                            update("resume", {
                              version: c.version,
                              time_budget_s: Number(
                                new FormData(e.target).get("seconds"),
                              ),
                            });
                          }}
                        >
                          <label>
                            Segundos por ejecución
                            <input
                              name="seconds"
                              type="number"
                              min="1"
                              max="480"
                              required
                              defaultValue={c.plan.time_budget_s || 480}
                            />
                          </label>
                          <button className="primary" disabled={busy}>
                            <Play />
                            Continuar
                          </button>
                        </form>
                      )}
                      <button disabled={busy} onClick={() => update("refresh")}>
                        <ArrowsClockwise />
                        Nueva edición
                      </button>
                      <label className="runbar">
                        <ClockCounterClockwise />
                        Vigilar
                        <select
                          value={c.minutes}
                          disabled={busy}
                          onChange={(e) =>
                            update("watch", { minutes: Number(e.target.value) })
                          }
                        >
                          {[0, 15, 60, 1440, 10080].map((n, i) => (
                            <option key={n} value={n}>
                              {
                                [
                                  "Manualmente",
                                  "Cada 15 min",
                                  "Cada hora",
                                  "Cada día",
                                  "Cada semana",
                                ][i]
                              }
                            </option>
                          ))}
                        </select>
                      </label>
                    </>
                  )}
                </>
              )}
              {c.status !== "running" && (
                <>
                  <label>
                    Citas del informe
                    <select
                      value={quoteLimit}
                      onChange={(e) => setQuoteLimit(Number(e.target.value))}
                    >
                      <option value={0}>Todas</option>
                      <option value={2400}>Hasta 2.400 caracteres</option>
                      <option value={6000}>Hasta 6.000 caracteres</option>
                      <option value={12000}>Hasta 12.000 caracteres</option>
                    </select>
                  </label>
                  <button disabled={busy} onClick={() => report("pdf")}>Informe PDF</button>
                  <button disabled={busy} onClick={() => report("md")}>
                    Informe Markdown
                  </button>
                  <button disabled={busy} onClick={() => report("json")}>
                    Informe JSON
                  </button>
                </>
              )}
              <button onClick={() => saveJSON("magellan-" + c.id, c)}>
                <FileText />
                Exportar
              </button>
            </div>
            {c.status !== "running" && c.sources.some((s) => s.snapshot) && (
              <Analysis
                key={c.id + "-" + c.version + "-" + c.sources.length}
                api={api}
                scope={scope}
                c={c}
                showSource={showSource}
                download={saveJSON}
              />
            )}
            {c.status !== "running" && c.sources.some(s=>s.state==="readable") && (
              <ArchiveSearch key={scope+"-"+c.id+"-"+c.version+"-"+c.sources.length}
                c={c} call={call} busy={busy} run={run} open={showChange}/>
            )}
            {c.status !== "running" && c.sources.some(s=>s.state==="readable") && (
              <NextRound key={c.id+"-"+c.version+"-"+c.sources.length}
                c={c} api={api} scope={scope} busy={busy} run={run} showSource={showSource}
                start={plan=>run(async()=>{
                  const job=await call("start",plan);
                  clear();
                  clearInitial();
                  await refresh(job.id);
                  window.scrollTo(0,0);
                })}/>
            )}
            {c.deltas?.length > 0 && (
              <div className="notice">
                <strong>Cambios desde la edición anterior</strong>
                {c.deltas.map((d, i) => (
                  <details key={i}>
                    <summary>
                      {d.field} · {d.url}
                    </summary>
                    <div>
                      {d.before || "Sin dato"}{" "}
                      {d.old_snapshot && (
                        <button
                          onClick={() =>
                            showChange(d.old_ref, d.old_snapshot, c.version - 1)
                          }
                        >
                          Abrir anterior
                        </button>
                      )}
                    </div>
                    <div>
                      {d.after || "Sin dato"}{" "}
                      {d.new_snapshot && (
                        <button
                          onClick={() =>
                            showChange(d.new_ref, d.new_snapshot, c.version)
                          }
                        >
                          Abrir actual
                        </button>
                      )}
                    </div>
                    {d.deliveries?.map((t, j) => (
                      <p key={j}>Revisar entrega a {t}</p>
                    ))}
                  </details>
                ))}
              </div>
            )}
            {c.findings?.length > 0 && (
              <div className="findings">
                <h2>Cobertura</h2>
                {c.findings.map((f, i) => (
                  <div key={i}>
                    <strong>{f.question}</strong>
                    <span>
                      {statuses[f.status]} ·{" "}
                      {f.source_groups && (
                        <>
                          {f.source_groups.length}{" "}
                          {f.source_groups.length === 1 ? "grupo" : "grupos"}{" "}
                          ·{" "}
                        </>
                      )}
                      {f.distinct_domains}{" "}
                      {f.distinct_domains === 1 ? "dominio" : "dominios"} ·{" "}
                      {f.distinct_excerpts}{" "}
                      {f.distinct_excerpts === 1 ? "texto" : "textos"}
                    </span>
                    <span>
                      {[
                        ...(f.source_groups || [f.sources]),
                        ...(f.leads || []).map((j) => [j]),
                      ].map((group, n) => (
                        <span className="sourceGroup" key={n}>
                          {group.map((j) => (
                            <button
                              key={j}
                              onClick={() =>
                                document
                                  .getElementById("source" + j)
                                  ?.scrollIntoView()
                              }
                            >
                              {j + 1}
                            </button>
                          ))}
                        </span>
                      ))}
                    </span>
                  </div>
                ))}
                <p>
                  Un grupo reúne coincidencias por dominio, texto similar o cita
                  extensa compartida. Los indicios se muestran aparte. Comprueba
                  en contexto si dos fuentes son independientes y si respaldan
                  la afirmación.
                </p>
              </div>
            )}
            {(c.issues?.length || c.searches?.length || c.queue?.length) >
              0 && (
              <details>
                <summary>Consultas, avisos y enlaces pendientes</summary>
                {[
                  ...(c.searches || []),
                  ...(c.issues || []),
                  ...(c.queue || []).map((h) => h.url),
                ].map((s, i) => (
                  <p key={i}>{s}</p>
                ))}
              </details>
            )}
            {c.plan.fields?.length > 0 && (
              <div className="matrix">
                <table>
                  <thead>
                    <tr>
                      <th>Origen</th>
                      {c.plan.fields.map((x, i) => (
                        <th key={i}>{x}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {c.sources.map((s, i) => (
                      <tr key={i}>
                        <th>
                          {i + 1} · {s.publisher}
                        </th>
                        {c.plan.fields.map((x, j) => (
                          <td key={j}>
                            {s.facts?.find((f) => f.field === x) ? (
                              <button
                                onClick={() =>
                                  showSource(
                                    s,
                                    Math.max(
                                      0,
                                      s.facts.find((f) => f.field === x).start -
                                        120,
                                    ),
                                  )
                                }
                              >
                                {s.facts.find((f) => f.field === x).quote}
                              </button>
                            ) : (
                              "Sin confirmar"
                            )}
                          </td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
            {c.sources.map((s, i) => (
              <div className="record" id={"source" + i} key={s.url}>
                <small>
                  {i + 1} · {s.engine} · {s.state}{" "}
                  {s.source_truncated ? " · Lectura parcial" : ""}
                </small>
                <h2>
                  <a
                    href={s.final_url || s.url}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    {s.title || s.url}
                    <ArrowSquareOut />
                  </a>
                </h2>
                {s.similar_to?.map((rel) => (
                  <p key={rel.source}>
                    Posible republicación · {rel.percent}% de coincidencia en
                    secuencias de palabras con la fuente {rel.source + 1}
                  </p>
                ))}
                {s.duplicate_of && (
                  <p>Contenido repetido de {s.duplicate_of}</p>
                )}
                {s.warning && <p>{s.warning}</p>}
                {s.error && <p>{s.error}</p>}
                {s.table && (
                  <section>
                    <p>
                      Tabla guardada · {s.table.count} filas · {s.table.columns}{" "}
                      columnas
                      {s.table.windows>0&&<> · {s.table.windows} vistas consecutivas</>}
                    </p>
                    <div className="runbar">
                      <button
                        disabled={busy}
                        onClick={() =>
                          run(async () => {
                            const page = await call("source", {
                              id: c.id,
                              revision: s.snapshot,
                              index: c.version,
                            });
                            saveJSON("tabla-" + s.snapshot.slice(0, 12), {
                              url: s.final_url || s.url,
                              ...page.table,
                            });
                          })
                        }
                      >
                        Descargar tabla
                      </button>
                      {!historic && c.status !== "running" && (
                        <button
                          disabled={busy}
                          onClick={() =>
                            run(async () => {
                              const args = {
                                id: c.id,
                                index: i,
                                target: "nightingale_table",
                              };
                              const v = await call("preview", args);
                              select({ index: i, offset: -1 });
                              show({ ...v, args });
                            })
                          }
                        >
                          Preparar tabla para Nightingale
                        </button>
                      )}
                    </div>
                    {selected?.index === i &&
                      selected.offset === -1 &&
                      preview && (
                        <>
                          <pre>
                            {preview.receipt
                              ? JSON.stringify(preview.receipt, null, 2)
                              : JSON.stringify(
                                  JSON.parse(
                                    preview.preview.arguments.text,
                                  ).slice(0, 3),
                                  null,
                                  2,
                                )}
                          </pre>
                          {!preview.receipt && (
                            <>
                              <p>
                                Vista previa de hasta tres filas. Se enviarán
                                todas las filas guardadas, incluidas las
                                cabeceras y los pies, en orden de celdas del
                                documento.
                              </p>
                              <button
                                className="primary"
                                disabled={busy}
                                onClick={() =>
                                  run(async () => {
                                    const receipt = await call("send", {
                                      ...preview.args,
                                      revision: preview.revision,
                                    });
                                    show({ ...preview, receipt });
                                  })
                                }
                              >
                                Enviar {s.table.count} filas a Nightingale
                              </button>
                            </>
                          )}
                        </>
                      )}
                  </section>
                )}
                {s.snapshot && (
                  <button onClick={() => showSource(s)}>
                    <FolderOpen />
                    Abrir texto conservado
                  </button>
                )}
                {s.snapshot && !s.facts?.length && !s.passages?.length && (
                  <p>{s.text}</p>
                )}
                {s.coverage
                  ?.filter((x) => x.match === "none")
                  .map((x) => (
                    <p key={x.query_index}>
                      Sin coincidencia · {c.plan.queries[x.query_index - 1]}
                    </p>
                  ))}
                {[...(s.passages || []), ...(s.facts || [])].map((p, j) => (
                  <section className="passage" key={j}>
                    <strong>
                      {p.field || c.plan.queries[p.query_index - 1]}
                    </strong>
                    <blockquote>{p.text || p.quote}</blockquote>
                    <small>
                      {p.match === "partial" ? "Coincidencia parcial · " : ""}
                      {p.page ? inLang("Pág. ") + p.page + " · " : ""}Caracteres{" "}
                      {p.start + 1}–{p.end}
                    </small>
                    <div className="runbar">
                      <button
                        onClick={() =>
                          showSource(s, Math.max(0, p.start - 150), c.version, [
                            p.start,
                            p.end,
                          ])
                        }
                      >
                        Ver contexto
                      </button>
                      <button
                        onClick={async (e) => {
                          const button = e.currentTarget;
                          const ref =
                            "hoard://magellan/evidence/" +
                            [c.id, c.version, s.snapshot, p.start, p.end].join(
                              ".",
                            );
                          const link = new URL(location.origin);
                          link.searchParams.set("evidence", ref);
                          try {
                            await navigator.clipboard.writeText(link.href);
                            button.textContent = "Enlace copiado";
                            setTimeout(() => {
                              button.textContent = "Copiar enlace";
                            }, 1800);
                          } catch {
                            warn("No se pudo copiar el enlace.");
                          }
                        }}
                      >
                        Copiar enlace
                      </button>
                      {!historic && c.status !== "running" && (
                        <button
                          onClick={() => {
                            show(null);
                            select({ index: i, offset: j });
                          }}
                        >
                          Preparar entrega
                          <ArrowRight />
                        </button>
                      )}
                    </div>
                    {selected?.index === i && selected.offset === j && (
                      <form onSubmit={prepare} onChange={() => show(null)}>
                        <label>
                          Destino
                          <select
                            value={target}
                            onChange={(e) => destination(e.target.value)}
                          >
                            {Object.entries(targets).map(([v, name]) => (
                              <option key={v} value={v}>
                                {name}
                              </option>
                            ))}
                          </select>
                        </label>
                        {[
                          "writer",
                          "coase",
                          "atlas",
                          "mopple",
                          "hypatia",
                          "darwin",
                        ].includes(target) && (
                          <label>
                            Proyecto o expediente de destino
                            <input
                              required
                              name="project"
                              placeholder={
                                ["darwin", "hypatia"].includes(target)
                                  ? "hoard://…"
                                  : "Identificador"
                              }
                            />
                          </label>
                        )}
                        {["hypatia", "darwin"].includes(target) && (
                          <label>
                            Revisión de destino
                            <input required name="value" />
                          </label>
                        )}
                        <label>
                          Afirmación que respalda la cita
                          <input
                            name="note"
                            placeholder="Por defecto se conserva el pasaje"
                          />
                        </label>
                        <button disabled={busy}>Ver entrega</button>
                        {preview && (
                          <>
                            <pre>
                              {JSON.stringify(
                                preview.receipt || preview.preview,
                                null,
                                2,
                              )}
                            </pre>
                            {!preview.receipt &&
                              (target === "pack" ? (
                                <button
                                  type="button"
                                  className="primary"
                                  onClick={() =>
                                    saveJSON("cita", preview.preview.arguments)
                                  }
                                >
                                  Descargar JSON
                                </button>
                              ) : (
                                <button
                                  type="button"
                                  className="primary"
                                  disabled={busy}
                                  onClick={() =>
                                    run(async () => {
                                      const receipt = await call("send", {
                                        ...preview.args,
                                        revision: preview.revision,
                                      });
                                      show({ ...preview, receipt });
                                    })
                                  }
                                >
                                  Confirmar envío a {target}
                                </button>
                              ))}
                          </>
                        )}
                      </form>
                    )}
                  </section>
                ))}
              </div>
            ))}
            {archive && (
              <Reading
                page={archive}
                close={() => view(null)}
                more={() =>
                  showSource(archive, archive.next_text, archive.edition)
                }
              />
            )}
          </>
        )}
      </section>
    </div>
  );
}
function Reading({ page, close, more }) {
  const ref = useRef();
  useEffect(() => {
    ref.current.showModal();
  }, []);
  useEffect(() => {
    ref.current.scrollTop = 0;
  }, [page]);
  return (
    <dialog className="edition" ref={ref} onCancel={close}>
      <button onClick={close}>Cerrar lectura</button>
      <h2>{page.title}</h2>
      <small>SHA-256 · {page.text_sha256}</small>
      {page.image && (
        <details>
          <summary>Captura original · {page.image_sha256}</summary>
          <img
            width="100%"
            alt="Página al guardar la cita"
            src={"data:image/jpeg;base64," + page.image}
          />
        </details>
      )}
      <div className="story">
        {page.highlight
          ? (() => {
              const chars = Array.from(page.text),
                [a, b] = page.highlight.map((n) => n - (page.text_offset || 0));
              return (
                <>
                  {chars.slice(0, a).join("")}
                  <mark>{chars.slice(a, b).join("")}</mark>
                  {chars.slice(b).join("")}
                </>
              );
            })()
          : page.text}
      </div>
      {page.next_text > 0 && <button onClick={more}>Seguir leyendo</button>}
    </dialog>
  );
}

function ArchiveSearch({c,call,busy,run,open}) {
  const [literal,setLiteral]=useState(false);
  const [results,setResults]=useState(null);
  function search(event) {
    event.preventDefault();
    const form=new FormData(event.currentTarget);
    const queries=form.get("phrases").split(/\r?\n/).map(x=>x.trim()).filter(Boolean);
    const exact=form.has("literal");
    setResults(null);
    run(async()=>{
      if (!queries.length || queries.length>5) throw Error("Escribe entre una y cinco búsquedas.");
      setResults(await call("recall",{id:c.id,version:c.version,queries,exact,near:exact?form.get("near").trim():"",limit:exact?3:1,context_chars:12000}));
    });
  }
  return <details>
    <summary>Buscar en la edición guardada</summary>
    <form onSubmit={search} onChange={()=>setResults(null)}>
      <label>Hasta cinco búsquedas, una por línea
        <textarea required disabled={busy} name="phrases" rows="2" maxLength={3000} />
      </label>
      <label><input disabled={busy} name="literal" type="checkbox" checked={literal} onChange={e=>setLiteral(e.target.checked)} /> Frase exacta · hasta tres pasajes por fuente</label>
      <label>Junto a esta frase (solo con frase exacta)
        <input name="near" maxLength={240} disabled={busy||!literal} placeholder="En los mismos 480 caracteres"/>
      </label>
      <div className="runbar"><button disabled={busy}>Buscar sin conexión</button></div>
    </form>
    {results && <>
      <p>Edición {results.version} · {results.context.selected} pasajes · {results.context.omitted} omitidos por espacio · {results.pages.length-(results.states.readable||0)} fuentes sin texto disponible</p>
      {results.pages.map((source,i)=>(source.passages||[]).map((p,j)=>
        <section className="passage" key={i+"-"+j}>
          <strong>{results.queries[p.query_index-1]} · {source.title||source.url}</strong>
          <blockquote>{p.text}</blockquote>
          <small>{p.nearby&&inLang("Separación ")+p.nearby.gap+" · "}{p.match==="partial"?"Coincidencia parcial · ":""}{p.page?inLang("Pág. ")+p.page+" · ":""}Caracteres {p.start+1}–{p.end}</small>
          <div className="runbar"><button disabled={busy} onClick={()=>open(p.ref,source.snapshot,results.version)}>Abrir cita guardada</button></div>
        </section>))}
    </>}
  </details>;
}
