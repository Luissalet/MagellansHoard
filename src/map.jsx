import { inLang } from "./lang.js";
import React, { useState } from "react";
import "./map.css";
export function SiteMap({ url, api, run, busy, select, investigate }) {
  const [map, show] = useState(null),
    [chosen, choose] = useState([]);
  function fetchMap(args = {}, reset = false) {
    run(
      "Trazando mapa",
      () => api("map", { url, limit: 20, ...args }),
      (v) => {
        show(v);
        if (reset) choose([]);
      },
    );
  }
  function build(e) {
    e.preventDefault();
    const f = new FormData(e.target);
    fetchMap(
      {
        query: f.get("query"),
        value: f.get("prefix"),
        depth: Number(f.get("depth")),
        budget: Number(f.get("budget")),
      },
      true,
    );
  }
  const changes = map?.changes;
  return (
    <details
      className="mapPanel"
      onToggle={(e) => {
        if (e.currentTarget.open && !map && !busy) fetchMap();
      }}
    >
      <summary>
        Mapa del sitio {map ? "· " + map.total + inLang(" enlaces") : ""}
      </summary>
      <form onSubmit={build}>
        <label>
          Priorizar enlaces
          <input name="query" placeholder="Palabras del enlace" />
        </label>
        <label>
          Ruta del sitio
          <input name="prefix" placeholder="/docs/" pattern="/.*" />
        </label>
        <label>
          Niveles adicionales
          <select name="depth" defaultValue="1">
            {[0, 1, 2, 3].map((x) => (
              <option key={x}>{x}</option>
            ))}
          </select>
        </label>
        <label>
          Máximo de páginas del mapa
          <input
            type="number"
            min="1"
            max="12"
            defaultValue="4"
            name="budget"
            required
          />
        </label>
        <button className="primary" disabled={busy}>
          Trazar mapa
        </button>
        {map && (
          <button
            type="button"
            disabled={busy}
            onClick={() =>
              fetchMap({ op: "refresh", revision: map.revision }, true)
            }
          >
            Comparar con la web
          </button>
        )}
      </form>
      {map && (
        <>
          <p role="status">
            {map.pages.length === 1
              ? "1 página consultada"
              : map.pages.length + inLang(" páginas consultadas")}{" "}
            · {map.total} enlaces del sitio
            {map.truncated ? " · Muestra parcial" : ""}
          </p>
          <details>
            <summary>Páginas consultadas</summary>
            {map.pages.map((p, i) => (
              <p key={i}>
                {i + 1} · {p.url} ·{" "}
                {p.state === "readable"
                  ? p.links + inLang(" enlaces")
                  : "Lectura no disponible"}
                {p.partial ? " · Parcial" : ""}
              </p>
            ))}
          </details>
          {changes && (
            <section>
              <p>
                {changes.added.count} enlaces nuevos · {changes.not_seen.count}{" "}
                fuera de la muestra actual · {changes.changed_pages.length}{" "}
                páginas con cambios
              </p>
              <small>
                Un enlace puede quedar fuera por el límite de páginas o por un
                fallo de lectura. Se muestran hasta doce ejemplos de cada grupo.
              </small>
              {[
                ["Nuevos", changes.added.examples],
                ["Fuera de la muestra", changes.not_seen.examples],
                ["Páginas modificadas", changes.changed_pages],
              ].map(
                ([label, rows]) =>
                  rows?.length > 0 && (
                    <details key={label}>
                      <summary>{label}</summary>
                      {rows.map((u) => (
                        <p key={u}>{u}</p>
                      ))}
                    </details>
                  ),
              )}
            </section>
          )}
          <div className="runbar">
            <button
              disabled={busy || !chosen.length}
              onClick={() =>
                investigate({ urls: chosen, query: map.config.query })
              }
            >
              Preparar expediente ({chosen.length}/30)
            </button>
            {chosen.length > 0 && (
              <button disabled={busy} onClick={() => choose([])}>
                Limpiar selección
              </button>
            )}
          </div>
          {map.links.map((h) => (
            <div key={h.url} className="mapLink">
              <input
                type="checkbox"
                aria-label={inLang("Seleccionar ") + h.url}
                checked={chosen.includes(h.url)}
                disabled={
                  busy || (chosen.length >= 30 && !chosen.includes(h.url))
                }
                onChange={(e) =>
                  choose(
                    e.target.checked
                      ? [...chosen, h.url]
                      : chosen.filter((u) => u !== h.url),
                  )
                }
              />
              <button className="out" onClick={() => select(h)} disabled={busy}>
                {h.title || h.url}
                <small>
                  {h.url} · Desde la página {h.via + 1}
                </small>
              </button>
            </div>
          ))}
          <div className="runbar">
            {map.offset > 0 && (
              <button
                disabled={busy}
                onClick={() =>
                  fetchMap({
                    revision: map.revision,
                    offset: Math.max(0, map.offset - 20),
                  })
                }
              >
                Anteriores
              </button>
            )}
            {map.total > 0 && (
              <small>
                {map.offset + 1}–{map.offset + map.links.length} de {map.total}
              </small>
            )}
            {map.more && (
              <button
                disabled={busy}
                onClick={() =>
                  fetchMap({
                    revision: map.revision,
                    offset: map.offset + map.links.length,
                  })
                }
              >
                Más enlaces
              </button>
            )}
          </div>
        </>
      )}
    </details>
  );
}
