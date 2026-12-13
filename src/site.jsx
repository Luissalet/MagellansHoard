import React, { useState } from "react";

export function SiteTools({ state, busy, run, warn }) {
  const [id, pick] = useState(0);
  const menu = state.site_tools?.items || [];
  const tool = menu[id];
  function invoke(e) {
    e.preventDefault();
    const form = new FormData(e.target);
    try {
      const input = JSON.parse(form.get("input"));
      if (!input || Array.isArray(input) || typeof input !== "object")
        throw Error();
      run("invoke", {
        input,
        ref: tool.ref,
        revision: state.revision,
        expect: tool.mode === "human" ? tool.name : "",
      });
    } catch {
      warn("Introduce un objeto JSON válido.");
    }
  }
  const outcome = state.invocation;
  return (
    <>
      {state.site_tools && (
        <section className="siteTools">
          <h3>Herramientas de la página principal</h3>
          {tool ? (
            <form onSubmit={invoke}>
              <p>
                La página proporciona estas descripciones. Comprueba la acción y
                usa solo datos públicos.
              </p>
              <select
                aria-label="Herramienta del sitio"
                value={id}
                onChange={(e) => pick(Number(e.target.value))}
              >
                {menu.map((t, i) => (
                  <option value={i} key={t.ref}>
                    {t.kind === "form" ? "Formulario" : "WebMCP"} · {t.name}
                  </option>
                ))}
              </select>
              <fieldset key={tool.ref} disabled={busy}>
                <p>{tool.description}</p>
                <details>
                  <summary>Parámetros declarados</summary>
                  <pre>{JSON.stringify(tool.schema, null, 2)}</pre>
                </details>
                <label>
                  Argumentos JSON
                  <textarea
                    name="input"
                    rows="3"
                    maxLength="16000"
                    defaultValue={JSON.stringify(
                      Object.fromEntries(
                        Object.entries(tool.schema.properties || {}).map(
                          ([k, p]) => [
                            k,
                            p?.type === "boolean"
                              ? false
                              : p?.type === "integer" || p?.type === "number"
                                ? 0
                                : "",
                          ],
                        ),
                      ),
                      null,
                      2,
                    )}
                  />
                </label>
                {tool.mode === "human" && (
                  <label className="check">
                    <input type="checkbox" required />
                    Confirmo la ejecución de {tool.name} en{" "}
                    {new URL(state.url).hostname}
                  </label>
                )}
                <button className="primary">
                  {tool.mode === "prepare"
                    ? "Rellenar sin enviar"
                    : tool.mode === "human"
                      ? "Ejecutar acción"
                      : "Consultar herramienta"}
                </button>
              </fieldset>
            </form>
          ) : (
            <p>
              Sin herramientas compatibles. Puedes usar los controles de la
              página.
            </p>
          )}
        </section>
      )}
      {outcome && (
        <section className="siteTools" aria-live="polite">
          <strong>
            {{
              Completed: "Respuesta de la web",
              prepared: "Campos preparados sin enviar",
              unconfirmed:
                "Resultado incierto. Comprueba la página antes de repetir.",
              check_fields: "Revisa los campos del formulario",
              Canceled: "Acción cancelada",
              Error: "Error del sitio",
            }[outcome.status] || outcome.status}
          </strong>
          {outcome.output != null && (
            <pre>{JSON.stringify(outcome.output, null, 2)}</pre>
          )}
          {outcome.truncated && <p>Respuesta abreviada</p>}
          {outcome.error && <p>{outcome.error}</p>}
        </section>
      )}
      {state.attachment && (
        <p>
          Archivo · {state.attachment.name} ·{" "}
          {state.attachment.status === "selected"
            ? "Seleccionado"
            : "Comprueba la página antes de repetir"}
        </p>
      )}
      {state.file && (
        <p>
          Descarga · {state.file.name} · {state.file.size} bytes
        </p>
      )}
      {state.accessibility && (
        <div className="siteTools">
          <h3>Árbol de accesibilidad</h3>
          <pre>{state.accessibility}</pre>
          {state.next_tree && (
            <button
              disabled={busy}
              onClick={() =>
                run("accessibility", {
                  text_offset: state.next_tree,
                  revision: state.tree_sha256,
                })
              }
            >
              Continuar árbol
            </button>
          )}
        </div>
      )}
    </>
  );
}
export function FileControl({ item, state, run, busy, warn, drop }) {
  const [file, set] = useState(null);
  async function send(e) {
    e.preventDefault();
    if (!file?.size || file.size > 4194304) {
      warn("Elige un archivo de hasta 4 MiB.");
      return;
    }
    try {
      const reader = new FileReader();
      reader.onload = () =>
        run(drop ? "drop_file" : "attach", {
          ref: item.ref,
          revision: state.revision,
          title: file.name,
          value: reader.result.split(",")[1],
        });
      reader.onerror = () => warn("No se pudo leer el archivo.");
      reader.readAsDataURL(file);
    } catch {
      warn("No se pudo leer el archivo.");
    }
  }
  return (
    <form className="fileControl" onSubmit={send}>
      <label>
        {drop ? "Archivo para soltar" : item.name || "Archivo"}
        <input
          type="file"
          required
          disabled={busy}
          accept=".txt,.json,.csv,.pdf,.png,.jpg,.jpeg,.webp"
          onChange={(e) => set(e.target.files[0])}
        />
      </label>
      <small>La página podrá leer el archivo seleccionado.</small>
      <button disabled={busy || !file}>
        {drop ? "Soltar archivo" : "Adjuntar a la página"}
      </button>
    </form>
  );
}
