import { inLang } from "./lang.js";
import { FileControl } from "./site";
import React, { useState } from "react";

export function Workbench({ api, state, scope, busy, run, warn }) {
  const [draft, set] = useState(null),
    [waiting, wait] = useState(false);
  const controls = state.items.filter(
    (i) =>
      i.editable || i.options || i.role === "checkbox" || i.role === "radio",
  );
  const [drop, zone] = useState(""),
    [pattern, query] = useState(""),
    [regex, toggle] = useState(false),
    [search, remember] = useState(null);
  const test = state.network?.testing;
  async function save(e) {
    e.preventDefault();
    const form = new FormData(e.target);
    wait(true);
    try {
      const w = await api("workspace", {
        op: draft ? "save" : "preview",
        title: form.get("title"),
        session: state.session,
        revision: draft?.revision,
        scope,
      });
      set(w);
    } catch (e) {
      set(null);
      warn(e.message);
    } finally {
      wait(false);
    }
  }
  function fill(e) {
    e.preventDefault();
    const f = new FormData(e.target),
      steps = [];
    for (const c of controls) {
      const value = f.get(c.ref);
      if (value !== null && value !== "")
        steps.push({
          op: c.editable ? (f.has("byKey")?"type":"fill") : c.options ? "select" : "check",
          ref: c.ref,
          value,
        });
    }
    if (!steps.length) {
      warn("Elige al menos un campo.");
      return;
    }
    run("fill_form", { steps });
  }
  function network(e) {
    e.preventDefault();
    const f = new FormData(e.target);
    try {
      const input = JSON.parse(f.get("body"));
      if (!input || typeof input !== "object" || Array.isArray(input))
        throw Error();
      run("network", {
        value: "mock",
        url: f.get("url"),
        input,
        index: Number(f.get("status")),
      });
    } catch {
      warn("Usa un objeto JSON válido.");
    }
  }
  return (
    <>
      <details className="advanced">
        <summary>Navegar por objetivo</summary>
        <p>
          El modelo del Hub recibe un fragmento de la página pública y hasta 45
          controles. Revisa la propuesta y el destino antes de actuar.
        </p>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.target);
            run("guide", {
              limit: Number(f.get("alternatives")),
              query: f.get("goal"),
              value: f.get("filter"),
              rank_controls: f.has("rank_controls"),
              target: f.has("vision") ? "vision" : "",
            });
          }}
        >
          <input
            required
            name="goal"
            maxLength="600"
            aria-label="Objetivo de navegación"
            placeholder="Abrir el índice de documentación"
          />
          <input
            name="filter"
            maxLength="120"
            aria-label="Filtrar controles del objetivo"
            placeholder="Filtrar controles (opcional)"
          />
          <label>
            <input name="rank_controls" type="checkbox" /> Ordenar por el filtro o, si está vacío, por el objetivo
          </label>
          <label>
            <input name="vision" type="checkbox" /> Incluir captura
          </label>
          <label>
            Alternativas
            <select name="alternatives" defaultValue="1">
              {[1,2,3,4,5].map(n=><option key={n} value={n}>{n}</option>)}
            </select>
          </label>
          <button disabled={busy}>Proponer acción</button>
        </form>
        {state.suggestion&&state.control_terms&&<small>Palabras utilizadas · {state.control_terms}</small>}
        {(state.suggestions?.length ? state.suggestions : state.suggestion ? [state.suggestion] : []).map((suggestion,index)=>(
          <React.Fragment key={suggestion.ref || "none"}>
          {state.suggestions?.length>1 && <strong>Opción {index+1}</strong>}
          <section style={{ overflowWrap: "anywhere" }}>
            <p>{suggestion.reason}</p>
            {suggestion.action !== "none" && (
              <form
                style={{
                  display: "grid",
                  gridTemplateColumns: "minmax(0,1fr)",
                  gap: "10px",
                }}
                key={state.revision}
                onSubmit={(e) => {
                  e.preventDefault();
                  run("apply", {
                    ref: suggestion.ref,
                    revision: suggestion.revision,
                    value: suggestion.action,
                    expect: new FormData(e.target).get("expect"),
                  });
                }}
              >
                <strong>
                  {
                    {
                      click: "Pulsar",
                      hover: "Pasar el cursor",
                      reveal: "Mostrar",
                    }[suggestion.action]
                  }{" "}
                  · {suggestion.name}
                </strong>
                {suggestion.destination && (
                  <small>Destino · {suggestion.destination}</small>
                )}
                <input
                  name="expect"
                  aria-label="Resultado de la propuesta"
                  placeholder="Texto nuevo esperado (opcional)"
                />
                <button disabled={busy}>Aplicar propuesta</button>
              </form>
            )}
          </section>
          </React.Fragment>
        ))}
        {state.applied && (
          <p role="status">
            {state.applied.status === "verified"
              ? "Resultado comprobado"
              : state.applied.status === "executed"
                ? "Acción ejecutada. Comprueba el resultado en la página."
                : "Resultado sin confirmar. Revisa la página antes de repetir."}
          </p>
        )}
      </details>
      <details className="advanced">
        <summary>Buscar en el árbol de accesibilidad</summary>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const args = { query: pattern, value: regex ? "regex" : "literal" };
            remember(args);
            run("find", args);
          }}
        >
          <input
            aria-label="Texto accesible"
            value={pattern}
            onChange={(e) => query(e.target.value)}
            placeholder="Texto o patrón"
            required
          />
          <label>
            <input
              type="checkbox"
              checked={regex}
              onChange={(e) => toggle(e.target.checked)}
            />{" "}
            Expresión regular
          </label>
          <button disabled={busy}>Buscar líneas</button>
        </form>
        {state.found && (
          <section>
            <p role="status">
              {state.found.total === 1
                ? "1 línea encontrada"
                : state.found.total + inLang(" líneas encontradas")}
            </p>
            {state.found.matches.map((m) => {
              const t = Array.from(m.text),
                a = m.start - m.text_offset,
                b = m.end - m.text_offset;
              return (
                <p key={m.line} style={{ overflowWrap: "anywhere" }}>
                  <strong>{m.line}</strong> · {m.text_offset > 0 ? "…" : ""}
                  {t.slice(0, a).join("")}
                  <mark>{t.slice(a, b).join("")}</mark>
                  {t.slice(b).join("")}
                  {m.trailing ? "…" : ""}
                </p>
              );
            })}
            {state.found.more && search && (
              <button
                disabled={busy}
                onClick={() =>
                  run("find", {
                    ...search,
                    offset: state.found.offset + state.found.matches.length,
                    revision: state.tree_sha256,
                  })
                }
              >
                Más líneas
              </button>
            )}
          </section>
        )}
      </details>
      <details className="advanced">
        <summary>Soltar archivo sobre un control</summary>
        <select
          aria-label="Control receptor"
          value={drop}
          onChange={(e) => zone(e.target.value)}
        >
          <option value="">Elegir zona de entrega</option>
          {state.items.map((i) => (
            <option key={i.ref} value={i.ref}>
              {i.name || i.role}
            </option>
          ))}
        </select>
        {state.items
          .filter((i) => i.ref === drop)
          .map((i) => (
            <FileControl
              key={i.ref}
              item={i}
              run={run}
              busy={busy}
              warn={warn}
              state={state}
              drop
            />
          ))}
      </details>
      <details className="advanced">
        <summary>Preferencias de prueba</summary>
        <p>
          Con una sola pestaña, guarda en memoria las cookies del host y las
          preferencias locales y de sesión del sitio. Restaurarlas o vaciarlas
          desactiva la recogida de evidencia hasta cerrar la sesión.
        </p>
        <div className="helm">
          {[
            ["status", "Consultar cantidades"],
            ["save", "Guardar estado"],
            ["restore", "Restaurar estado"],
            ["clear", "Vaciar preferencias"],
            ["forget", "Olvidar copia"],
          ].map(([value, label]) => (
            <button
              key={value}
              disabled={busy}
              onClick={() => run("storage", { value })}
            >
              {label}
            </button>
          ))}
        </div>
        {state.storage && (
          <p role="status">
            {state.storage.unconfirmed
              ? "No se pudo confirmar el cambio."
              : state.storage.saved
                ? "Copia en memoria."
                : "Sin copia para este sitio."}{" "}
            {state.storage.cookies != null && (
              <>
                Cookies {state.storage.cookies} · Locales {state.storage.local}{" "}
                · De sesión {state.storage.session}
              </>
            )}{" "}
            {state.storage.reload_recommended &&
              "Recarga para comprobar los cambios."}
          </p>
        )}
      </details>
      {!test && (
        <details className="advanced">
          <summary>Guardar grupo de pestañas</summary>
          <p>
            Revisa las direcciones completas antes de guardarlas, incluidos sus
            parámetros. Se conservarán el tamaño de pantalla y la posición. Al
            reabrir el grupo desde Expedientes, se cargarán de nuevo las páginas
            en un perfil temporal.
          </p>
          <form onSubmit={save} onChange={() => set(null)}>
            <input
              name="title"
              aria-label="Nombre del grupo"
              required
              maxLength={140}
              placeholder="Nombre del grupo"
            />
            {!draft?.id && (
              <button disabled={busy || waiting}>
                {draft ? "Confirmar grupo" : "Revisar pestañas"}
              </button>
            )}
          </form>
          {draft?.tabs.map((t, i) => (
            <p key={i}>
              {t.active ? "● " : ""}
              {t.url} · {t.width} × {t.height} · {t.y} px
            </p>
          ))}
          {draft?.id && <p role="status">Grupo guardado en Expedientes</p>}
        </details>
      )}
      {state.restored && (
        <section>
          <h3>Pestañas recuperadas</h3>
          {state.restored.map((r, i) => (
            <p key={i}>
              {
                {
                  matched: "Texto coincidente",
                  changed: "Texto modificado",
                  redirected: "Redirección",
                  unavailable: "No disponible",
                }[r.state]
              }{" "}
              · {r.url}
              {!r.position_restored && r.state !== "unavailable"
                ? " · Posición diferente"
                : ""}
            </p>
          ))}
        </section>
      )}
      <details className="advanced">
        <summary>Comprobar controles y formularios</summary>
        <form
          key={"a" + state.revision}
          onSubmit={(e) => {
            e.preventDefault();
            run("assert", Object.fromEntries(new FormData(e.target)));
          }}
        >
          <select name="ref" aria-label="Control que se comprobará" required>
            <option value="">Control…</option>
            {state.items.map((i) => (
              <option key={i.ref} value={i.ref}>
                {i.name || i.role}
              </option>
            ))}
          </select>
          <select name="value" aria-label="Comprobación">
            <option value="visible">Visible</option>
            <option value="text">Texto exacto</option>
            <option value="value">Valor</option>
            <option value="checked">Marcado (true/false)</option>
            <option value="list">Elementos de la lista</option>
          </select>
          <textarea
            name="expect"
            aria-label="Resultado esperado"
            placeholder="Resultado esperado. Para listas, un elemento por línea."
          />
          <button disabled={busy}>Comprobar</button>
        </form>
        {state.verification && (
          <p>
            {state.verification.name} ·{" "}
            {state.verified ? "Comprobado" : "No coincide"}
          </p>
        )}
        {!!controls.length && (
          <form
            key={"f" + state.revision}
            onSubmit={fill}
            className="publicFields"
          >
            <p>
              Rellena hasta 12 campos públicos. Deja en blanco los que quieras
              conservar.
            </p>
            {controls.map((i) => (
              <label key={i.ref}>
                {i.name || i.role}
                {i.editable ? (
                  <input name={i.ref} autoComplete="off" />
                ) : (
                  <select name={i.ref}>
                    <option value="">Sin cambios</option>
                    {(
                      i.options || [
                        { value: "true", name: "Marcar" },
                        { value: "false", name: "Desmarcar" },
                      ]
                    ).map((o, j) => (
                      <option key={j} value={o.value}>
                        {o.name}
                      </option>
                    ))}
                  </select>
                )}
              </label>
            ))}
            <label><input type="checkbox" name="byKey"/> Texto tecla a tecla</label>
            <button disabled={busy}>Rellenar y verificar</button>
          </form>
        )}
        {state.form_result && (
          <p>
            {state.verified
              ? "Campos verificados"
              : "Comprueba el estado antes de continuar"}{" "}
            · {state.form_result.steps.filter((s) => s.verified).length}{" "}
            {state.form_result.steps.filter((s) => s.verified).length === 1
              ? "correcto"
              : "correctos"}
          </p>
        )}
      </details>
      <details className="advanced">
        <summary>Pruebas de red</summary>
        <p>
          Al desconectar la red o simular una respuesta, toda la sesión quedará
          marcada como prueba hasta cerrarla. Para conservar evidencia abre una
          sesión nueva.
        </p>
        <div className="helm">
          <button
            disabled={busy}
            onClick={() =>
              run("network", {
                value: state.network?.offline ? "online" : "offline",
              })
            }
          >
            {state.network?.offline ? "Reconectar" : "Simular desconexión"}
          </button>
          <button
            disabled={busy}
            onClick={() => run("network", { value: "list" })}
          >
            Ver reglas
          </button>
          <button
            disabled={busy}
            onClick={() => run("network", { value: "clear" })}
          >
            Quitar reglas
          </button>
        </div>
        <form onSubmit={network}>
          <input
            required
            type="url"
            name="url"
            aria-label="Dirección de prueba"
            placeholder="Dirección GET del mismo origen"
          />
          <select name="status" aria-label="Estado HTTP">
            {[200, 400, 404, 429, 500, 503].map((n) => (
              <option key={n}>{n}</option>
            ))}
          </select>
          <textarea
            required
            name="body"
            aria-label="Respuesta JSON"
            defaultValue="{}"
          />
          <button disabled={busy}>Simular respuesta</button>
        </form>
        {state.network?.rules?.map((r) => (
          <p key={r.url}>
            {r.url} · HTTP {r.status} · {r.hits}{" "}
            {r.hits === 1 ? "solicitud" : "solicitudes"}
          </p>
        ))}
      </details>
    </>
  );
}
