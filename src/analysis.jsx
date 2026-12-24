import { inLang } from "./lang.js";
import { FieldEditor } from "./options";
import React, { useEffect, useRef, useState } from "react";
import {
  ArrowsClockwise,
  ArrowRight,
  ImageSquare,
  Quotes,
} from "@phosphor-icons/react";

const labels = {
  extract: "Campos extraídos",
  matrix: "Comparación con citas",
  conflict: "Posible contradicción",
  agreement: "Coincidencia entre fuentes",
  different_context: "Condiciones diferentes",
  single: "Una fuente",
  insufficient: "Prueba insuficiente",
  chart: "Interpretación del gráfico",
};
function Crop({ url, box, change }) {
  const start = useRef(null);
  function point(e) {
    const b = e.currentTarget.getBoundingClientRect();
    const pct = (v) => Math.min(100, Math.max(0, Math.round(v * 100)));
    return [
      pct((e.clientX - b.left) / b.width),
      pct((e.clientY - b.top) / b.height),
    ];
  }
  return (
    <>
      <p>
        Arrastra sobre la captura para incluir los ejes, las etiquetas y la
        leyenda. Sin selección se analiza la imagen completa.
      </p>
      <div
        className="crop"
        onPointerDown={(e) => {
          e.currentTarget.setPointerCapture(e.pointerId);
          start.current = point(e);
        }}
        onPointerMove={(e) => {
          if (!start.current) return;
          const [x, y] = start.current,
            [a, b] = point(e);
          change([
            Math.min(x, a),
            Math.min(y, b),
            Math.max(x, a),
            Math.max(y, b),
          ]);
        }}
        onPointerUp={() => {
          start.current = null;
        }}
        onPointerCancel={() => {
          start.current = null;
          change(null);
        }}
      >
        <img
          src={"data:image/jpeg;base64," + url}
          draggable={false}
          alt="Captura de la edición"
        />
        {box && (
          <div
            style={{
              left: box[0] + "%",
              top: box[1] + "%",
              width: box[2] - box[0] + "%",
              height: box[3] - box[1] + "%",
            }}
          />
        )}
      </div>
      {box && (
        <button type="button" onClick={() => change(null)}>
          Usar imagen completa
        </button>
      )}
    </>
  );
}

export function Analysis({ api, scope, c, showSource, download }) {
  const [rows, list] = useState([]),
    [error, warn] = useState(""),
    [busy, wait] = useState(false);
  const [index, select] = useState(() =>
      c.sources.some((s) => s.text_length > 0)
        ? -1
        : c.sources.findIndex((s) => s.image_sha256),
    ),
    [image, preview] = useState(""),
    [box, crop] = useState(null);
  const [schema, edit] = useState(
    c.plan.schema?.length
      ? c.plan.schema
      : (c.plan.fields || []).map((name) => ({ name, type: "text" })),
  );
  const [multi, compare] = useState(false),
    [comparing, setComparing] = useState(false);
  const pause = useRef(false);
  useEffect(
    () => () => {
      pause.current = true;
    },
    [],
  );
  const base = { scope, id: c.id, version: c.version };
  const images = c.sources
    .map((s, i) => ({ ...s, i }))
    .filter((s) => s.image_sha256);
  const haveText = c.sources.some((s) => s.snapshot && s.text_length > 0);
  const chart = index >= 0;
  useEffect(() => {
    let active = true;
    api("analyze", { ...base, op: "list" })
      .then((v) => {
        if (active) list(v.items);
      })
      .catch((e) => {
        if (active) warn(e.message);
      });
    return () => {
      active = false;
    };
  }, []);
  useEffect(() => {
    if (!chart) return;
    let active = true;
    api("case", {
      scope,
      op: "source",
      id: c.id,
      revision: c.sources[index].snapshot,
      index: c.version,
    })
      .then((v) => {
        if (active) preview(v.image);
      })
      .catch((e) => {
        if (active) warn(e.message);
      });
    return () => {
      active = false;
    };
  }, [index]);
  async function send(args) {
    if (busy) return;
    wait(true);
    warn("");
    try {
      pause.current = false;
      setComparing(args.op === "matrix");
      do {
        const result = await api("analyze", { ...base, ...args });
        list((old) => [
          result,
          ...old.filter((a) => a.revision !== result.revision),
        ]);
        if (!result.result.pending || args.op !== "matrix") break;
      } while (!pause.current);
    } catch (e) {
      warn(e.message);
    } finally {
      setComparing(false);
      wait(false);
    }
  }
  return (
    <div className="analysis">
      <h2>Analizar la edición</h2>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const query = new FormData(e.target).get("query");
          send({
            op: chart ? "chart" : "contrast",
            query,
            ...(chart ? { index, region: box || [] } : {}),
          });
        }}
      >
        <fieldset disabled={busy}>
          {images.length > 0 && (
            <label>
              Material
              <select
                value={index}
                onChange={(e) => {
                  select(Number(e.target.value));
                  preview("");
                  crop(null);
                  warn("");
                }}
              >
                <option value="-1">Comparar textos</option>
                {images.map((s) => (
                  <option key={s.i} value={s.i}>
                    Gráfico · {s.i + 1} · {s.title || s.url}
                  </option>
                ))}
              </select>
            </label>
          )}
          {chart && image && <Crop url={image} box={box} change={crop} />}
          <label>
            {chart
              ? "Pregunta sobre el gráfico"
              : "Afirmación o pregunta para contrastar"}
            <input
              name="query"
              key={index}
              required
              maxLength={600}
              defaultValue={
                chart
                  ? "Identifica los ejes, las unidades y los valores de cada serie."
                  : c.plan.queries?.[0] || ""
              }
              placeholder="¿Las fuentes hablan de la misma variante y del mismo periodo?"
            />
          </label>
          <div className="runbar">
            <button
              className="primary"
              disabled={
                chart
                  ? !image ||
                    (!!box && (box[0] === box[2] || box[1] === box[3]))
                  : !haveText
              }
            >
              {chart ? <ImageSquare /> : <Quotes />}
              {busy
                ? "Analizando…"
                : chart
                  ? "Interpretar gráfico"
                  : "Contrastar citas"}
            </button>
            <small>
              {chart
                ? "La lectura visual puede contener errores."
                : "El modelo del Hub recibe fragmentos de esta edición."}
            </small>
          </div>
        </fieldset>
      </form>
      {haveText && (
        <details className="extractor">
          <summary>Extraer datos con citas</summary>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              const f = new FormData(e.target);
              send({
                ...(multi
                  ? { op: "matrix", indices: f.getAll("sources").map(Number) }
                  : { op: "extract", index: Number(f.get("source")) }),
                query: f.get("question"),
                schema,
              });
            }}
          >
            <fieldset disabled={busy}>
              <p>
                Indica los campos que quieres comprobar. El modelo del Hub
                recibe fragmentos de la fuente. Los valores sin respaldo quedan
                vacíos. Para decimales con coma o medidas con unidades usa
                texto.
              </p>
              {c.sources.filter((s) => s.state === "readable" && s.snapshot)
                .length >= 2 && (
                <label className="multiChoice">
                  <input
                    type="checkbox"
                    checked={multi}
                    onChange={(e) => compare(e.target.checked)}
                  />{" "}
                  Comparar varias fuentes
                </label>
              )}
              {multi ? (
                <fieldset className="sourceChoices">
                  <legend>Elige de 2 a 12 fuentes</legend>
                  {c.sources.map((s, i) =>
                    s.snapshot && s.state === "readable" ? (
                      <label key={i}>
                        <input
                          type="checkbox"
                          name="sources"
                          value={i}
                          defaultChecked={
                            c.sources
                              .slice(0, i)
                              .filter(
                                (x) => x.snapshot && x.state === "readable",
                              ).length < 2
                          }
                        />
                        {i + 1} · {s.title || s.url} · {s.final_url || s.url}
                      </label>
                    ) : null,
                  )}
                </fieldset>
              ) : (
                <label>
                  Fuente de datos
                  <select name="source">
                    {c.sources.map((s, i) =>
                      s.snapshot && s.text_length > 0 ? (
                        <option key={i} value={i}>
                          {i + 1} · {s.title || s.url}
                        </option>
                      ) : null,
                    )}
                  </select>
                </label>
              )}
              <label>
                Objeto y condiciones
                <input
                  name="question"
                  maxLength={600}
                  required
                  defaultValue={c.title}
                />
              </label>
              <FieldEditor schema={schema} change={edit} />
              <button className="primary" disabled={!schema.length}>
                {busy
                  ? "Analizando…"
                  : multi
                    ? "Comparar campos"
                    : "Extraer campos"}
              </button>
            </fieldset>
          </form>
        </details>
      )}
      {comparing && (
        <button
          onClick={() => {
            pause.current = true;
            setComparing(false);
          }}
        >
          Pausar después de esta fuente
        </button>
      )}
      {error && <p role="alert">{error}</p>}
      {rows.map((a) => {
        const v = a.result;
        return (
          <details key={a.revision} open={a === rows[0]}>
            <summary>
              {labels[v.status]} · {a.question}
            </summary>
            <p>{v.explanation}</p>
            {v.source_groups?.some((g) => g.length > 1) && (
              <p>
                Posible dependencia entre fuentes. Revisa el origen común de{" "}
                {v.source_groups
                  .filter((g) => g.length > 1)
                  .map((g) => g.map((i) => i + 1).join(", "))
                  .join(" · ")}
                .
              </p>
            )}
            {v.rows && (
              <>
                <div className="matrix comparison">
                  <table>
                    <thead>
                      <tr>
                        <th>Fuente</th>
                        {a.schema.map((f) => (
                          <th key={f.name}>{f.name}</th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {v.rows.map((r) => (
                        <tr key={r.index}>
                          <th scope="row">
                            {r.index + 1} · {r.url}
                          </th>
                          {r.cells.map((f) => (
                            <td key={f.name} data-label={f.name}>
                              {f.citation ? (
                                <button
                                  title={f.citation.text}
                                  onClick={() =>
                                    showSource(
                                      f.citation,
                                      Math.max(0, f.citation.start - 110),
                                      a.version,
                                      [f.citation.start, f.citation.end],
                                    )
                                  }
                                >
                                  {f.literal}
                                </button>
                              ) : (
                                {
                                  ambiguous: "Ambiguo",
                                  unverified: "Sin verificar",
                                  missing: "Sin confirmar",
                                }[f.status]
                              )}
                            </td>
                          ))}
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                {v.pending > 0 && (
                  <button
                    disabled={busy}
                    onClick={() =>
                      send({
                        op: "matrix",
                        indices: a.indices,
                        query: a.question,
                        schema: a.schema,
                      })
                    }
                  >
                    Continuar comparación ({v.pending})
                  </button>
                )}
                <button onClick={() => exportRows(a)}>
                  Descargar CSV con citas
                </button>
              </>
            )}
            {v.cells && (
              <div className="matrix">
                <table>
                  <thead>
                    <tr>
                      <th>Campo</th>
                      <th>Valor</th>
                      <th>Cita literal</th>
                    </tr>
                  </thead>
                  <tbody>
                    {v.cells.map((f, i) => (
                      <tr key={i}>
                        <th>{f.name}</th>
                        <td>
                          {f.literal ||
                            {
                              ambiguous: "Ambiguo",
                              unverified: "Sin verificar",
                              missing: "Sin confirmar",
                            }[f.status]}
                        </td>
                        <td>
                          {f.citation ? (
                            <button
                              onClick={() =>
                                showSource(
                                  f.citation,
                                  Math.max(0, f.citation.start - 110),
                                  a.version,
                                  [f.citation.start, f.citation.end],
                                )
                              }
                            >
                              {f.citation.source + 1} · {f.citation.text}
                            </button>
                          ) : (
                            "—"
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
            {a.partial_input && (
              <small>
                Algunas fuentes o tramos quedaron fuera del análisis.
              </small>
            )}
            {v.citations?.map((q, i) => (
              <div className="passage" key={i}>
                <blockquote>{q.text}</blockquote>
                <button
                  onClick={() => showSource(q, Math.max(0, q.start - 110))}
                >
                  Fuente {q.source + 1} ·{" "}
                  {q.page ? inLang("Pág. ") + q.page + " · " : ""}Ver contexto{" "}
                  <ArrowRight />
                </button>
              </div>
            ))}
            {a.mode === "chart" && (
              <>
                <p>{v.axes?.join(" · ")}</p>
                {v.values?.length > 0 && (
                  <div className="matrix">
                    <table>
                      <thead>
                        <tr>
                          <th>Serie</th>
                          <th>Valor</th>
                          <th>Lectura</th>
                        </tr>
                      </thead>
                      <tbody>
                        {v.values.map((o, i) => (
                          <tr key={i}>
                            <th>{o.label}</th>
                            <td>
                              {o.value} {o.unit}
                            </td>
                            <td>
                              {o.basis === "estimated"
                                ? "Estimación"
                                : "Etiqueta detectada"}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
                <button onClick={() => showSource(a)}>
                  Abrir captura de esta edición
                </button>
              </>
            )}
            <div className="runbar">
              <small>
                {v.rows
                  ? Array.from(new Set(v.rows.map((r) => r.model))).join(", ")
                  : a.model}{" "}
                · Edición {a.version}
              </small>
              <button onClick={() => download("analisis", a)}>
                Descargar análisis
              </button>
              {!v.rows && (
                <button
                  disabled={busy}
                  onClick={() =>
                    send({
                      op: a.mode,
                      query: a.question,
                      schema: a.schema,
                      region: a.region,
                      index: Math.max(
                        0,
                        c.sources.findIndex((s) => s.snapshot === a.snapshot),
                      ),
                      fresh: true,
                    })
                  }
                >
                  <ArrowsClockwise />
                  Repetir
                </button>
              )}
            </div>
          </details>
        );
      })}
    </div>
  );
}

// Keep the literal and the reference together for every exported value.
// Prefix potential spreadsheet formulas, including after leading whitespace.
function exportRows(a) {
  const quote = (s) => {
    const v = String(s ?? "");
    return (
      '"' +
      (/^[\s\u0000-\u001f]*[=+@-]/.test(v) ? "'" : "") +
      v.replaceAll('"', '""') +
      '"'
    );
  };
  const lines = [
    [
      "Fuente",
      "URL",
      "Edición",
      "Campo",
      "Valor",
      "Estado",
      "Cita",
      "Referencia",
    ],
  ];
  for (const r of a.result.rows) {
    for (const f of r.cells)
      lines.push([
        r.index + 1,
        r.url,
        a.version,
        f.name,
        f.literal,
        f.status,
        f.citation?.text,
        f.ref,
      ]);
  }
  const file = new Blob(
    ["\ufeff" + lines.map((row) => row.map(quote).join(",")).join("\r\n")],
    { type: "text/csv;charset=utf-8" },
  );
  const link = document.createElement("a");
  link.href = URL.createObjectURL(file);
  link.download = "comparacion-" + a.version + ".csv";
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 30000);
}
