import React, { useEffect, useRef, useState } from "react";
import {
  X,
  ArrowLeft,
  ArrowRight,
  ArrowDown,
  ArrowUp,
  Plus,
  ArrowsClockwise,
  Article,
  Table,
} from "@phosphor-icons/react";
import "./voyage.css";

export function Voyage({
  url,
  api,
  done,
  keep,
  session,
  recipe,
  scope,
  bundle,
}) {
  const dialog = useRef(),
    sid = useRef(session || ""),
    ended = useRef(false);
  const [state, set] = useState(null),
    [busy, wait] = useState(false),
    [error, warn] = useState(""),
    [controls, filter] = useState("");
  const [rec, record] = useState(null),
    [fields, edit] = useState("");
  const close = (id) =>
    id &&
    api("browser", { op: session ? "release" : "close", session: id }).catch(
      () => {},
    );
  async function save(e) {
    e.preventDefault();
    const f = new FormData(e.target);
    wait(true);
    try {
      await api("recipe", {
        op: "save",
        scope,
        title: f.get("title"),
        url: rec.url,
        steps: rec.steps.map((s, i) => ({
          ...s,
          expect: f.get("expect" + i) || "",
        })),
      });
      record(null);
    } catch (e) {
      warn(e.message);
    } finally {
      wait(false);
    }
  }
  useEffect(() => {
    dialog.current.showModal();
    if (recipe) run("recipe");
    else if (session) run("handoff");
    else run("open", { url });
    return () => {
      ended.current = true;
      close(sid.current);
    };
  }, []);
  async function run(op, args = {}) {
    if (busy) return;
    wait(true);
    warn("");
    try {
      const next =
        op === "recipe"
          ? await api("recipe", { op: "run", id: recipe, scope, image: true })
          : await api("browser", {
              session: sid.current,
              op,
              image: true,
              ...args,
            });
      if (ended.current) {
        close(next.session);
        return;
      }
      sid.current = next.session;
      if (next.captures?.length) {
        bundle({ captures: next.captures, fields });
        return;
      }
      if (next.capture) {
        keep({ ...next.capture, query: args.query });
        return;
      }
      if (next.reason)
        warn("Paso " + (next.stopped_at + 1) + " detenido · " + next.reason);
      if (rec && ["click", "fill", "enter", "select", "scroll"].includes(op)) {
        const i = state.items.find((i) => i.ref === args.ref);
        if ((args.ref && !i?.name) || rec.steps.length >= 12) {
          warn("Grabación interrumpida por falta de nombre o exceso de pasos.");
          record(null);
        } else
          record({
            ...rec,
            steps: [
              ...rec.steps,
              { op, name: i?.name, role: i?.role, value: args.value },
            ],
          });
      }
      set(next);
      if (op !== "observe") filter("");
    } catch (e) {
      warn(e.message);
    } finally {
      wait(false);
    }
  }
  return (
    <dialog
      ref={dialog}
      onCancel={done}
      aria-label="Navegación en vivo"
      className="voyage"
    >
      <div className="helm">
        <button
          aria-label="Atrás"
          disabled={busy || !state || !!rec}
          onClick={() => run("back")}
        >
          <ArrowLeft />
        </button>
        <button
          aria-label="Adelante"
          disabled={busy || !state || !!rec}
          onClick={() => run("forward")}
        >
          <ArrowRight />
        </button>
        <button
          aria-label="Observar"
          disabled={busy || !state}
          onClick={() => run("observe")}
        >
          <ArrowsClockwise />
        </button>
        <strong title={state?.url || url}>
          {state?.title || "Navegación en vivo"}
          <small>{state?.url || url}</small>
        </strong>
        {state && (
          <button
            className="primary"
            disabled={busy}
            onClick={() => run("capture", { query: controls })}
          >
            <Article /> Leer fuente
          </button>
        )}
        <button
          aria-label={session ? "Devolver al agente" : "Cerrar navegación"}
          disabled={busy}
          onClick={done}
        >
          {session ? "Devolver al agente" : <X />}
        </button>
      </div>
      {busy && <div role="status">Consultando la página…</div>}
      {error && <div role="alert">{error}</div>}
      {state && (
        <>
          <div className="voyageTabs">
            {state.tabs.map((t) => (
              <React.Fragment key={t.id}>
                <button
                  disabled={busy || !!rec}
                  aria-pressed={t.active}
                  title={t.url}
                  onClick={() => run("switch", { value: t.id })}
                >
                  {t.id} · {t.url.split("/")[2] || "Pestaña"}
                </button>
                {state.tabs.length > 1 && (
                  <button
                    disabled={busy || !!rec}
                    aria-label={"Cerrar pestaña " + t.id}
                    onClick={() => run("drop", { value: t.id })}
                  >
                    <X />
                  </button>
                )}
              </React.Fragment>
            ))}
          </div>
          <div className="voyageBody">
            <div className="deck">
              <img
                src={"data:image/jpeg;base64," + state.image}
                alt="Captura de la página actual"
              />
              <div className="helm">
                <button
                  disabled={busy}
                  onClick={() => run("scroll", { value: "-675" })}
                >
                  <ArrowUp /> Subir
                </button>
                <button disabled={busy} onClick={() => run("scroll")}>
                  <ArrowDown /> Bajar
                </button>
                <button disabled={busy} onClick={() => run("extract")}>
                  <Table /> Extraer datos
                </button>
                <button disabled={busy} onClick={() => run("diagnose")}>
                  Diagnóstico
                </button>
                <button
                  disabled={busy}
                  onClick={() =>
                    record(rec ? null : { url: state.url, steps: [] })
                  }
                >
                  {rec ? "Descartar" : "Grabar recorrido"}
                </button>
              </div>
              {rec && (
                <form className="recorder" onSubmit={save}>
                  <p>
                    Grabando · {rec.steps.length} de 12 pasos. Revisa los
                    valores antes de guardarlos en esta colección.
                  </p>
                  <input
                    required
                    name="title"
                    placeholder="Nombre del recorrido"
                  />
                  {rec.steps.map((s, i) => (
                    <label key={i}>
                      {[i + 1, s.op, s.name, s.value]
                        .filter(Boolean)
                        .join(" · ")}
                      <input
                        name={"expect" + i}
                        placeholder="Texto que debe aparecer después del paso"
                      />
                    </label>
                  ))}
                  <button
                    className="primary"
                    disabled={busy || !rec.steps.length}
                  >
                    Guardar recorrido
                  </button>
                </form>
              )}
              {state.tabs.length > 1 && (
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    run("compare", {
                      fields: fields
                        .split(",")
                        .map((x) => x.trim())
                        .filter(Boolean),
                    });
                  }}
                >
                  <input
                    required
                    value={fields}
                    onChange={(e) => edit(e.target.value)}
                    placeholder="Campos separados por comas"
                  />
                  <button disabled={busy}>Comparar pestañas</button>
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => run("bundle")}
                  >
                    Guardar pestañas
                  </button>
                </form>
              )}
              {state.comparison && (
                <div className="matrix">
                  <table>
                    <tbody>
                      {state.comparison.map((t) => (
                        <tr key={t.tab}>
                          <th>{t.title}</th>
                          {t.fields.map((f, i) => (
                            <td key={i}>
                              <strong>{f.field}</strong>
                              <br />
                              {f.line || "Sin confirmar"}
                            </td>
                          ))}
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
              {state.diagnostics && (
                <pre>{JSON.stringify(state.diagnostics, null, 2)}</pre>
              )}
              {state.data && (
                <>
                  <strong>{state.data.table_count} tablas en la página</strong>
                  {state.data.table_info.map((t, i) => {
                    const turn = (row, column) =>
                      run("table", {
                        table: t.index,
                        row,
                        column,
                        revision: t.revision,
                      });
                    return (
                      <section key={i}>
                        <h3>{t.caption || "Tabla " + (t.index + 1)}</h3>
                        <small>
                          {t.rows} filas en el documento · {t.columns} columnas
                          · Desde fila {t.row + 1}, columna {t.column + 1}
                          {t.spans ? " · Celdas combinadas" : ""}
                          {t.truncated_cells.length
                            ? " · Celdas abreviadas"
                            : ""}
                          {t.declared_rows
                            ? " · Filas declaradas " + t.declared_rows
                            : ""}
                        </small>
                        <div className="matrix">
                          <table>
                            <tbody>
                              {state.data.tables[i].map((row, j) => (
                                <tr key={j}>
                                  {row.map((v, k) => (
                                    <td key={k}>{v}</td>
                                  ))}
                                </tr>
                              ))}
                            </tbody>
                          </table>
                        </div>
                        {(t.row > 0 || t.column > 0) && (
                          <button disabled={busy} onClick={() => turn(0, 0)}>
                            Inicio
                          </button>
                        )}
                        {t.next_row != null && (
                          <button
                            disabled={busy}
                            onClick={() => turn(t.next_row, t.column)}
                          >
                            Más filas
                          </button>
                        )}
                        {t.next_column != null && (
                          <button
                            disabled={busy}
                            onClick={() => turn(t.row, t.next_column)}
                          >
                            Más columnas
                          </button>
                        )}
                      </section>
                    );
                  })}
                  {state.data.table_count > state.data.table_info.length && (
                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        run("table", {
                          table:
                            Number(new FormData(e.target).get("number")) - 1,
                        });
                      }}
                    >
                      <input
                        type="number"
                        name="number"
                        min="1"
                        max={state.data.table_count}
                        required
                        placeholder="Número de tabla"
                      />
                      <button>Ver tabla</button>
                    </form>
                  )}
                  <details>
                    <summary>Encabezados y datos estructurados</summary>
                    <pre>
                      {JSON.stringify(
                        {
                          headings: state.data.headings,
                          products: state.data.products,
                        },
                        null,
                        2,
                      )}
                    </pre>
                  </details>
                </>
              )}
              {state.added && (
                <p>
                  <b>Texto nuevo</b> {state.added.slice(0, 320)}
                </p>
              )}
              {state.removed && (
                <p>
                  <b>Texto anterior</b> {state.removed.slice(0, 320)}
                </p>
              )}
            </div>
            <div className="voyageTools">
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  run("observe", { query: controls });
                }}
              >
                <input
                  type="search"
                  aria-label="Buscar controles"
                  placeholder="Buscar enlaces o controles"
                  value={controls}
                  onChange={(e) => filter(e.target.value)}
                />
                <button disabled={busy}>Buscar</button>
              </form>
              <small>{state.total} controles · Sesión temporal</small>
              {state.items.map((i) => (
                <div key={i.ref} className="voyageRow">
                  {i.editable ? (
                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        run("fill", {
                          ref: i.ref,
                          value: new FormData(e.target).get("value"),
                        });
                      }}
                    >
                      <input
                        name="value"
                        placeholder={i.name || "Texto"}
                        aria-label={i.name || "Texto"}
                        autoComplete="off"
                      />
                      <button disabled={busy}>Escribir</button>
                      <button
                        type="button"
                        disabled={busy}
                        onClick={() => run("enter", { ref: i.ref })}
                      >
                        Intro
                      </button>
                    </form>
                  ) : i.options ? (
                    <select
                      aria-label={i.name || "Opciones"}
                      disabled={busy}
                      defaultValue=""
                      onChange={(e) =>
                        run("select", { ref: i.ref, value: e.target.value })
                      }
                    >
                      <option disabled value="">
                        {i.name || "Selecciona"}
                      </option>
                      {i.options.map((o, j) => (
                        <option key={j} value={o.value}>
                          {o.name}
                        </option>
                      ))}
                    </select>
                  ) : (
                    <>
                      <button
                        title={i.href}
                        disabled={busy}
                        onClick={() => run("click", { ref: i.ref })}
                      >
                        {i.name || i.href || i.role}
                      </button>
                      {i.href && (
                        <button
                          aria-label="Abrir en otra pestaña"
                          disabled={busy || !!rec}
                          onClick={() => run("tab", { url: i.href })}
                        >
                          <Plus />
                        </button>
                      )}
                    </>
                  )}
                </div>
              ))}
              {state.offset > 0 && (
                <button
                  disabled={busy}
                  onClick={() =>
                    run("observe", {
                      query: controls,
                      offset: state.offset - 45,
                    })
                  }
                >
                  Anteriores
                </button>
              )}
              {state.offset + 45 < state.total && (
                <button
                  disabled={busy}
                  onClick={() =>
                    run("observe", {
                      query: controls,
                      offset: state.offset + 45,
                    })
                  }
                >
                  Siguientes
                </button>
              )}
            </div>
          </div>
        </>
      )}
    </dialog>
  );
}
