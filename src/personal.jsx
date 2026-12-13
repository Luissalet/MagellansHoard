import React, { useEffect, useRef, useState } from "react";
import { Copy, ArrowsClockwise } from "@phosphor-icons/react";

export function Personal({ api }) {
  const [active, set] = useState(null),
    [error, warn] = useState(""),
    [busy, wait] = useState(false),
    [copied, mark] = useState(false);
  const session = useRef(""),
    ended = useRef(false);
  const call = (op, rest = {}) =>
    api("browser", { op, session: session.current, ...rest });
  const finish = () => {
    if (session.current) call("close").catch(() => {});
    session.current = "";
  };
  useEffect(() => {
    const leave = () => {
      ended.current = true;
      finish();
    };
    window.addEventListener("pagehide", leave);
    return () => {
      window.removeEventListener("pagehide", leave);
      leave();
    };
  }, []);
  async function run(op, args) {
    if (busy) return;
    wait(true);
    warn("");
    mark(false);
    try {
      if (op === "close") {
        finish();
        set(null);
        return;
      }
      const r = await call(op, args);
      session.current = r.session;
      if (ended.current) {
        finish();
        return;
      }
      set(r);
    } catch (e) {
      warn(e.message);
    } finally {
      wait(false);
    }
  }
  return (
    <details>
      <summary>Ventana con cuenta</summary>
      {error && <p role="alert">{error}</p>}
      {!active ? (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            run("personal", { url: new FormData(e.target).get("url").trim() });
          }}
        >
          <p>
            Abre una ventana temporal de Chrome. Inicia sesión tú y elige qué
            página podrá leer el agente.
          </p>
          <label>
            Dirección HTTPS
            <input
              required
              name="url"
              type="url"
              pattern="https://.+"
              placeholder="https://…"
            />
          </label>
          <button className="primary" disabled={busy}>
            Abrir ventana temporal
          </button>
        </form>
      ) : (
        <>
          <p>
            La ventana se cierra al salir de Expedientes o tras ocho minutos de
            inactividad en Magellan.
          </p>
          <button onClick={() => run("check")} disabled={busy}>
            <ArrowsClockwise />
            Actualizar pestañas
          </button>
          {active.sharing && active.code ? (
            <div className="sharing">
              <strong>Lectura compartida</strong>
              <p>
                Usa este código como sesión del agente. Podrá leer el texto y
                las tablas, y desplazar esta página. Si navegas a otra página la
                lectura terminará.
              </p>
              <input
                aria-label="Código de lectura"
                value={active.code}
                readOnly
                onFocus={(e) => e.target.select()}
              />
              <button
                onClick={async () => {
                  try {
                    await navigator.clipboard.writeText(active.code);
                    mark(true);
                  } catch {
                    warn("Selecciona el código para copiarlo.");
                  }
                }}
              >
                <Copy />
                {copied ? "Copiado" : "Copiar código"}
              </button>
              <button
                className="primary"
                onClick={() => run("revoke")}
                disabled={busy}
              >
                Dejar de compartir
              </button>
            </div>
          ) : (
            <>
              <p>
                Comprueba en Chrome que la página deseada esté abierta antes de
                compartir su contenido.
              </p>
              {active.documents.map((d) => (
                <div key={d.id}>
                  <p>
                    {d.id} · {d.title} · {d.origin}
                  </p>
                  <button
                    disabled={busy}
                    onClick={() =>
                      run("share", {
                        value: d.id,
                        revision: d.version,
                        expect: d.origin,
                      })
                    }
                  >
                    Compartir lectura
                  </button>
                </div>
              ))}
            </>
          )}
          <button onClick={() => run("close")} disabled={busy}>
            Cerrar ventana temporal
          </button>
        </>
      )}
    </details>
  );
}
