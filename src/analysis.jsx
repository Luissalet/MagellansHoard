import React, { useEffect, useRef, useState } from "react";
import {
  ArrowsClockwise,
  ArrowRight,
  ImageSquare,
  Quotes,
} from "@phosphor-icons/react";

const labels = {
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
      const result = await api("analyze", { ...base, ...args });
      list((old) => [
        result,
        ...old.filter((a) => a.revision !== result.revision),
      ]);
    } catch (e) {
      warn(e.message);
    } finally {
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
      {error && <p role="alert">{error}</p>}
      {rows.map((a) => {
        const v = a.result;
        return (
          <details key={a.revision} open={a === rows[0]}>
            <summary>
              {labels[v.status]} · {a.question}
            </summary>
            <p>{v.explanation}</p>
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
                  {q.page ? "Pág. " + q.page + " · " : ""}Ver contexto{" "}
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
                {a.model} · Edición {a.version}
              </small>
              <button onClick={() => download("analisis", a)}>
                Descargar análisis
              </button>
              <button
                disabled={busy}
                onClick={() =>
                  send({
                    op: a.mode,
                    query: a.question,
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
            </div>
          </details>
        );
      })}
    </div>
  );
}
