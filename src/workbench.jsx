import React, { useState } from "react";

export function Workbench({ api, state, scope, busy, run, warn }) {
  const [draft, set] = useState(null),
    [waiting, wait] = useState(false);
  const controls = state.items.filter(
    (i) =>
      i.editable || i.options || i.role === "checkbox" || i.role === "radio",
  );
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
          op: c.editable ? "fill" : c.options ? "select" : "check",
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
