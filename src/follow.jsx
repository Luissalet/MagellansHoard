import React, { useEffect, useState } from "react";
export function Follow({ api }) {
  const [code, connect] = useState(""),
    [frame, show] = useState(null),
    [error, warn] = useState("");
  useEffect(() => {
    if (!code) return;
    let active = true,
      timer,
      index = 0;
    async function update() {
      try {
        const result = await api("browser", {
          op: "live",
          session: code,
          index,
        });
        if (!active) return;
        if (!result.unchanged) {
          index = result.sample.index;
          show(result);
        } else if (result.testing)
          show((old) => old && { ...old, testing: true });
        timer = setTimeout(update, 1200);
      } catch (e) {
        if (active) {
          warn(e.message);
          show(null);
          connect("");
        }
      }
    }
    update();
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [code]);
  function stop() {
    show(null);
    connect("");
    warn("");
  }
  return (
    <details
      onToggle={(e) => {
        if (!e.currentTarget.open) stop();
      }}
    >
      <summary>Seguir una sesión</summary>
      <p>
        Solo lectura. Se muestra la última captura del historial compartido, al
        terminar cada paso con imagen.
      </p>
      {error && <p role="alert">{error}</p>}
      {code ? (
        <>
          <button onClick={stop}>Dejar de seguir</button>
          {frame && (
            <figure className="viewFeed">
              <figcaption>
                {frame.testing ? "Prueba · " : ""}Paso {frame.sample.index} ·
                Pestaña {frame.sample.tab} ·{" "}
                {new Date(frame.sample.at_ms).toLocaleTimeString()} ·{" "}
                {frame.sample.title}
              </figcaption>
              <img
                src={"data:image/jpeg;base64," + frame.image}
                alt="Última observación compartida"
              />
              <button
                onClick={(e) =>
                  e.currentTarget
                    .closest("figure")
                    .requestFullscreen()
                    .catch(() => warn("No se pudo ampliar la vista."))
                }
              >
                Ampliar captura
              </button>
            </figure>
          )}
        </>
      ) : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            warn("");
            connect(new FormData(e.target).get("code").trim());
            e.target.reset();
          }}
        >
          <label>
            Código de observación
            <input name="code" type="password" autoComplete="off" required />
          </label>
          <button>Seguir pasos</button>
        </form>
      )}
    </details>
  );
}
export function Broadcast({ api, state, busy }) {
  const [code, set] = useState(""),
    [loading, wait] = useState(false),
    [error, warn] = useState("");
  useEffect(() => {
    if (!state.recording) {
      set("");
      warn("");
    }
  }, [state.recording]);
  if (!state.recording) return null;
  async function change(op) {
    wait(true);
    warn("");
    try {
      const answer = await api("browser", { op, session: state.session });
      set(answer.code || "");
    } catch (e) {
      warn(e.message);
    } finally {
      wait(false);
    }
  }
  return (
    <div>
      <p>
        El código permite ver la captura actual y las siguientes, incluidas
        todas las pestañas que actives. Al pausar o ceder el control caduca.
      </p>
      {code && (
        <label>
          Código de observación
          <input value={code} readOnly onFocus={(e) => e.target.select()} />
        </label>
      )}
      {error && <p role="alert">{error}</p>}
      <button
        disabled={busy || loading}
        onClick={() => change(code ? "unshare_view" : "share_view")}
      >
        {code ? "Revocar vista" : "Compartir vista"}
      </button>
    </div>
  );
}
