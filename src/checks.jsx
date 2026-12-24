import { inLang } from "./lang.js";
import React, { useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowsClockwise,
  ArrowUpRight,
  Copy,
  Pause,
  Play,
  Plus,
  Trash,
} from "@phosphor-icons/react";
import "./cases.css";
import "./checks.css";

const states = {
  reading: "Leyendo el texto",
  checking: "Buscando",
  stopped: "Detenido",
  done: "Terminado",
  failed: "No se ha podido terminar",
};
const verdicts = {
  differs: "No coincide",
  review: "Por revisar",
  unclear: "Sin decidir",
  missing: "Sin fuente",
  supported: "Coincide",
  checking: "Buscando",
  waiting: "En espera",
};
const count = (n, one, many) => n + " " + inLang(n === 1 ? one : many);
const summary = (r) =>
  [
    inLang(states[r.status]),
    count(r.counts.claims, "afirmación", "afirmaciones"),
    r.counts.differs ? count(r.counts.differs, "no coincide", "no coinciden") : "",
    r.counts.supported ? count(r.counts.supported, "coincide", "coinciden") : "",
  ]
    .filter(Boolean)
    .join(" · ");
const tag = (status) =>
  status === "supported" ? "tag readable" : "tag";

// The text as it was pasted, each claim marked where it stands. Offsets are counted in characters, not UTF-16 units.
function Marked({ check, chosen, pick }) {
  const parts = useMemo(() => {
    const chars = Array.from(check.text),
      out = [];
    let at = 0;
    for (const c of check.claims) {
      if (c.start < at) continue;
      if (c.start > at) out.push([null, chars.slice(at, c.start).join("")]);
      out.push([c, chars.slice(c.start, c.end).join("")]);
      at = c.end;
    }
    out.push([null, chars.slice(at).join("")]);
    return out;
  }, [check]);
  return (
    <div className="story checkText">
      {parts.map(([c, text], i) =>
        c ? (
          <mark
            key={i}
            role="button"
            tabIndex={0}
            className={"v-" + c.status}
            aria-current={chosen === c.id || undefined}
            title={verdicts[c.status]}
            onClick={() => pick(c.id)}
            onKeyDown={(e) => {
              if (e.key === "Enter") pick(c.id);
            }}
          >
            {text}
          </mark>
        ) : (
          <React.Fragment key={i}>{text}</React.Fragment>
        ),
      )}
    </div>
  );
}

function Claim({ claim: c, open, toggle, busy, act }) {
  const [fix, setFix] = useState(c.fix || ""),
    [query, setQuery] = useState(c.query);
  useEffect(() => {
    setFix(c.fix || "");
    setQuery(c.query);
  }, [c.id, c.fix, c.query, c.status]);
  const best = c.chosen >= 0 ? c.sources[c.chosen] : null;
  const others = c.sources.filter((_, i) => i !== c.chosen);
  const settled = !["waiting", "checking"].includes(c.status);
  const save = (role) =>
    act({ op: "set", indices: [c.id], role, value: fix });
  return (
    <details className="planner claim" id={"claim-" + c.id} open={open}>
      <summary
        onClick={(e) => {
          e.preventDefault();
          toggle();
        }}
      >
        <span className={tag(c.status)}>{verdicts[c.status]}</span> {c.text}
      </summary>
      {open && (
        <>
          {c.note && <p>{c.note}</p>}
          {best && (
            <div className="passage">
              <blockquote>{c.quote}</blockquote>
              <footer>
                <a href={best.url} target="_blank" rel="noopener noreferrer">
                  {best.title || best.url} <ArrowUpRight />
                </a>
              </footer>
            </div>
          )}
          {settled && (
            <>
              <div className="runbar" role="group" aria-label="Resultado">
                {["supported", "differs", "unclear"].map((v) => (
                  <button
                    key={v}
                    aria-pressed={c.status === v}
                    disabled={busy}
                    onClick={() => save(v)}
                  >
                    {verdicts[v]}
                  </button>
                ))}
              </div>
              <label>
                Corrección
                <textarea
                  rows={2}
                  value={fix}
                  placeholder="Cómo debería quedar"
                  onChange={(e) => setFix(e.target.value)}
                />
              </label>
              <div className="runbar">
                {fix !== (c.fix || "") && (
                  <button
                    className="primary"
                    disabled={busy}
                    onClick={() =>
                      save(
                        c.status !== "review"
                          ? c.status
                          : fix.trim()
                            ? "differs"
                            : "unclear",
                      )
                    }
                  >
                    Guardar corrección
                  </button>
                )}
                {c.fix && !c.sent && fix === c.fix && act.canPropose && (
                  <button
                    disabled={busy}
                    onClick={() => act({ op: "propose", indices: [c.id] })}
                  >
                    Proponer
                  </button>
                )}
                {c.sent && <small>Propuesta en su app</small>}
              </div>
            </>
          )}
          {others.length > 0 && (
            <details>
              <summary>
                {best ? "Otros pasajes" : "Lo que dicen las páginas"} ·{" "}
                {others.length}
              </summary>
              {others.map((s, i) => (
                <div className="passage" key={i}>
                  <blockquote>{s.quote}</blockquote>
                  <footer>
                    <a href={s.url} target="_blank" rel="noopener noreferrer">
                      {s.title || s.url} <ArrowUpRight />
                    </a>
                  </footer>
                </div>
              ))}
            </details>
          )}
          {settled && (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                act({ op: "resume", indices: [c.id], query });
              }}
            >
              <label>
                Qué buscar
                <input value={query} onChange={(e) => setQuery(e.target.value)} />
              </label>
              <button disabled={busy || !query.trim()}>
                <ArrowsClockwise />
                Buscar otra vez
              </button>
            </form>
          )}
        </>
      )}
    </details>
  );
}

export function Checks({ api, scope, initial, clearInitial }) {
  const [rows, list] = useState([]),
    [check, set] = useState(null),
    [chosen, pick] = useState(0),
    [busy, wait] = useState(false),
    [error, warn] = useState(""),
    [note, say] = useState("");
  const current = useRef("");
  const call = (args) => api("check", { scope, ...args });
  const refresh = () =>
    call({ op: "list" }).then((v) => list(v.items));
  function show(c) {
    current.current = c?.id || "";
    set(c);
    pick(0);
    warn("");
    say("");
  }
  async function run(task) {
    wait(true);
    warn("");
    say("");
    try {
      await task();
      await refresh();
    } catch (e) {
      warn(e.message);
    } finally {
      wait(false);
    }
  }
  const open = (id) =>
    run(async () => {
      const v = await call({ op: "get", id });
      show(v.check);
      window.scrollTo(0, 0);
    });
  useEffect(() => {
    refresh().catch((e) => warn(e.message));
  }, []);
  // A check named in the address (`/?check=…`) opens in its own collection.
  useEffect(() => {
    if (!initial) return;
    run(async () => {
      const answer = await fetch(
        "/api/family/things?uri=" +
          encodeURIComponent("hoard://magellan/check/" + initial),
      );
      if (!answer.ok) throw Error("Ese contraste ya no está");
      const [found] = (await answer.json()).things;
      const route = new URL(location.href);
      if (scope !== found.scope) {
        route.searchParams.set("scope", found.scope);
        location.replace(route);
        return;
      }
      show((await call({ op: "get", id: initial })).check);
      clearInitial();
    });
  }, []);
  const running = check && ["reading", "checking"].includes(check.status);
  useEffect(() => {
    if (!running) return;
    const t = setInterval(async () => {
      try {
        const v = await call({ op: "get", id: check.id });
        if (current.current !== v.check.id) return;
        set(v.check);
        if (!["reading", "checking"].includes(v.check.status)) await refresh();
      } catch (e) {
        warn(e.message);
      }
    }, 1400);
    return () => clearInterval(t);
  }, [running, check?.id]);
  const act = (args) =>
    run(async () => {
      const v = await call({ id: check.id, ...args });
      if (current.current !== check.id) return;
      if (v.check) set(v.check);
      if (v.sent)
        say(
          v.left?.length
            ? v.sent.length +
                " propuestas; " +
                v.left.length +
                inLang(" no se han encontrado en su app")
            : "Propuestas en su app",
        );
    });
  act.canPropose = !!check?.ref;
  function start(e) {
    e.preventDefault();
    const form = e.target,
      f = new FormData(form);
    run(async () => {
      const v = await call({
        op: "start",
        title: f.get("title"),
        value: f.get("text"),
      });
      show(v.check);
      form.reset();
    });
  }
  function corrected() {
    const chars = Array.from(check.text);
    for (const c of [...check.claims].reverse())
      if (c.fix)
        chars.splice(c.start, c.end - c.start, ...Array.from(c.fix));
    navigator.clipboard.writeText(chars.join("")).then(
      () => say("Texto corregido copiado"),
      () => warn("No se pudo copiar"),
    );
  }
  async function original() {
    warn("");
    try {
      const res = await fetch("/api/family/hub/api/open", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ uri: check.ref, start: true }),
      });
      const v = await res.json();
      if (v.url) window.open(v.url, "_blank", "noopener");
      else if (!res.ok) throw Error();
    } catch {
      warn("No se puede abrir el original ahora");
    }
  }
  const choose = (id) => {
    pick(id);
    requestAnimationFrame(() =>
      document.getElementById("claim-" + id)?.scrollIntoView({
        block: "nearest",
        behavior: "smooth",
      }),
    );
  };
  const fixes = check?.claims.filter((c) => c.fix && !c.sent) || [];
  const done =
    check?.claims.filter((c) => !["waiting", "checking"].includes(c.status))
      .length || 0;
  return (
    <div className="invest checks">
      <aside>
        <button
          className="primary"
          onClick={() => {
            show(null);
            window.scrollTo(0, 0);
          }}
        >
          <Plus />
          Nuevo contraste
        </button>
        <h2>Contrastes</h2>
        {!rows.length && <p>Todavía no hay ninguno.</p>}
        {rows.map((r) => (
          <button
            key={r.id}
            data-hoard-thing={"hoard://magellan/check/" + r.id}
            data-hoard-type="text"
            data-hoard-title={r.title}
            aria-pressed={r.id === check?.id}
            onClick={() => open(r.id)}
          >
            <strong>{r.title}</strong>
            <small>{summary(r)}</small>
          </button>
        ))}
      </aside>
      <section>
        {error && <div role="alert">{error}</div>}
        {!check ? (
          <form onSubmit={start}>
            <small>CONTRASTE · {scope}</small>
            <h1>Contrastar un texto</h1>
            <p>
              Cada afirmación se busca en páginas públicas, con su cita y su
              dirección.
            </p>
            <label>
              Título
              <input name="title" maxLength={200} />
            </label>
            <label>
              Texto
              <textarea
                name="text"
                rows={9}
                required
                minLength={20}
                placeholder="Pega aquí el borrador"
              />
            </label>
            <button className="primary" disabled={busy}>
              Contrastar
            </button>
          </form>
        ) : (
          <>
            <small>
              CONTRASTE · {states[check.status]}
              {running && check.claims.length > 0
                ? " · " + done + inLang(" de ") + check.claims.length
                : ""}
            </small>
            <h1>{check.title}</h1>
            {check.error && <div role="alert">{check.error}</div>}
            <div className="runbar">
              {running && (
                <button disabled={busy} onClick={() => act({ op: "stop" })}>
                  <Pause />
                  Parar
                </button>
              )}
              {["stopped", "failed"].includes(check.status) && (
                <button disabled={busy} onClick={() => act({ op: "resume" })}>
                  <Play />
                  Continuar
                </button>
              )}
              {check.claims.some((c) => c.fix) && (
                <button onClick={corrected}>
                  <Copy />
                  Copiar corregido
                </button>
              )}
              {check.ref && (
                <button onClick={original}>
                  <ArrowUpRight />
                  Abrir el original
                </button>
              )}
              {check.ref && fixes.length > 0 && (
                <button
                  className="primary"
                  disabled={busy}
                  onClick={() => act({ op: "propose" })}
                >
                  Proponer{" "}
                  {count(fixes.length, "corrección", "correcciones")}
                </button>
              )}
              <button
                disabled={busy}
                onClick={() => {
                  if (!window.confirm(inLang("¿Borrar este contraste?"))) return;
                  run(async () => {
                    await call({ op: "delete", id: check.id });
                    show(null);
                  });
                }}
              >
                <Trash />
                Borrar
              </button>
              <small role="status">{note}</small>
            </div>
            <Marked check={check} chosen={chosen} pick={choose} />
            {!check.claims.length && !running && (
              <p>No hay nada que se pueda buscar en este texto.</p>
            )}
            {check.claims.map((c) => (
              <Claim
                key={c.id}
                claim={c}
                open={chosen === c.id}
                toggle={() => pick(chosen === c.id ? 0 : c.id)}
                busy={busy}
                act={act}
              />
            ))}
          </>
        )}
      </section>
    </div>
  );
}
