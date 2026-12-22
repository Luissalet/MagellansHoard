import React, { useEffect, useMemo, useRef, useState } from "react";
import { ArrowLeft, ArrowUpRight, X } from "@phosphor-icons/react";

// A text beside what public pages say about it. The marks are on the text itself; the quote and the correction, beside.
const english = !(navigator.language || "es").startsWith("es") || new URLSearchParams(location.search).get("lang") === "en";
const T = (es, en) => (english ? en : es);
const VERDICT = {
  differs: T("No coincide", "Differs"), review: T("Por revisar", "To review"), unclear: T("Sin decidir", "Undecided"),
  missing: T("Sin fuente", "No source"), supported: T("Coincide", "Agrees"), checking: T("Buscando", "Looking"), waiting: T("En espera", "Waiting"),
};
const ORDER = ["differs", "review", "unclear", "missing", "supported", "checking", "waiting"];
const day = (t) => new Date(t * 1000).toLocaleString(english ? "en-GB" : "es-ES", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
const many = (n, one, more) => `${n} ${n === 1 ? one : more}`;

function Marked({ check, chosen, pick }) {
  const parts = useMemo(() => {
    const chars = Array.from(check.text), out = [];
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
    <article className="h-hoja checkPaper" data-look="content">
      {parts.map(([c, text], i) => c ? (
        <mark key={i} id={"claim-" + c.id} role="button" tabIndex={0} className={"v-" + c.status} aria-current={chosen === c.id || undefined}
          title={VERDICT[c.status]} onClick={() => pick(c.id)} onKeyDown={(e) => { if (e.key === "Enter") pick(c.id); }}>{text}</mark>
      ) : <React.Fragment key={i}>{text}</React.Fragment>)}
    </article>
  );
}

function Claim({ c, busy, act, back }) {
  const [fix, setFix] = useState(c.fix || ""), [query, setQuery] = useState(c.query);
  useEffect(() => { setFix(c.fix || ""); setQuery(c.query); }, [c.id, c.fix, c.query, c.status]);
  const best = c.chosen >= 0 ? c.sources[c.chosen] : null;
  const others = c.sources.filter((_, i) => i !== c.chosen);
  const settled = !["waiting", "checking"].includes(c.status);
  const save = (role) => act({ op: "set", indices: [c.id], role, value: fix });
  return (
    <section className="claimDetail">
      <div className="h-panel-cab">
        <button className="flat" onClick={back} aria-label={T("Todas", "All")} title={T("Todas", "All")}><ArrowLeft /></button>
        <b>{VERDICT[c.status]}</b>
      </div>
      <blockquote>{c.text}</blockquote>
      {c.note && <p>{c.note}</p>}
      {best && (
        <div className="evidence">
          <q>{c.quote}</q>
          <a href={best.url} target="_blank" rel="noopener noreferrer">{best.title} <ArrowUpRight /></a>
        </div>
      )}
      {settled && (
        <>
          <div className="h-seg" role="group" aria-label={T("Resultado", "Verdict")}>
            {["supported", "differs", "unclear"].map((v) => <button key={v} aria-pressed={c.status === v} disabled={busy} onClick={() => save(v)}>{VERDICT[v]}</button>)}
          </div>
          <label>{T("Corrección", "Correction")}
            <textarea rows={3} value={fix} placeholder={T("Cómo debería quedar", "How it should read")} onChange={(e) => setFix(e.target.value)} />
          </label>
          <div className="acts">
            {fix !== (c.fix || "") && <button disabled={busy} onClick={() => save(c.status === "review" && fix ? "differs" : c.status === "review" ? "unclear" : c.status)}>{T("Guardar", "Save")}</button>}
            {c.fix && !c.sent && fix === c.fix && <button className="primary" disabled={busy} onClick={() => act({ op: "propose", indices: [c.id] })}>{T("Proponer", "Propose")}</button>}
            {c.sent && <span className="h-sub">{T("Propuesta en su app", "Proposed in its app")}</span>}
          </div>
        </>
      )}
      {others.length > 0 && (
        <div className="others">
          <h3>{best ? T("Otros pasajes", "Other passages") : T("Lo que dicen las páginas", "What the pages say")}</h3>
          {others.map((s, i) => (
            <div key={i}>
              <a href={s.url} target="_blank" rel="noopener noreferrer">{s.title}</a>
              <p>{s.quote}</p>
            </div>
          ))}
        </div>
      )}
      {settled && (
        <form className="again" onSubmit={(e) => { e.preventDefault(); act({ op: "resume", indices: [c.id], query }); }}>
          <input value={query} onChange={(e) => setQuery(e.target.value)} aria-label={T("Qué buscar", "What to search")} />
          <button disabled={busy || !query.trim()}>{T("Buscar otra vez", "Look again")}</button>
        </form>
      )}
    </section>
  );
}

export function Checks({ api, scope, initial, clearInitial }) {
  const [rows, setRows] = useState([]), [check, setCheck] = useState(null), [chosen, pick] = useState(0);
  const [text, setText] = useState(""), [title, setTitle] = useState(""), [busy, wait] = useState(false), [err, warn] = useState(""), [note, say] = useState("");
  const alive = useRef(true);
  const call = async (args) => {
    wait(true); warn(""); say("");
    try { return await api("check", { scope, ...args }); } catch (e) { warn(e.message); return null; } finally { wait(false); }
  };
  const list = () => api("check", { op: "list", scope }).then((v) => setRows(v.items)).catch((e) => warn(e.message));
  const open = async (id) => { const v = await call({ op: "get", id }); if (v) { setCheck(v.check); pick(0); } };
  useEffect(() => { alive.current = true; list(); return () => { alive.current = false; }; }, []);
  useEffect(() => { if (initial) { open(initial); clearInitial?.(); } }, [initial]);
  const running = check && ["reading", "checking"].includes(check.status);
  useEffect(() => {
    if (!running) return;
    const t = setInterval(() => api("check", { op: "get", id: check.id }).then((v) => { if (alive.current) setCheck((now) => (now?.id === v.check.id ? v.check : now)); }).catch(() => {}), 1400);
    return () => clearInterval(t);
  }, [running, check?.id]);
  async function act(args) {
    const v = await call({ id: check.id, ...args });
    if (!v) return;
    if (v.check) setCheck(v.check);
    if (v.sent) say(v.left.length ? T(`${v.sent.length} propuestas, ${v.left.length} no se han encontrado en su app`, `${v.sent.length} proposed, ${v.left.length} not found in their app`) : T("Propuestas en su app", "Proposed in their app"));
  }
  async function start() {
    const v = await call({ op: "start", value: text, title });
    if (v) { setCheck(v.check); setText(""); setTitle(""); pick(0); }
  }
  function corrected() {
    const chars = Array.from(check.text);
    for (const c of [...check.claims].reverse()) if (c.fix) chars.splice(c.start, c.end - c.start, ...Array.from(c.fix));
    navigator.clipboard.writeText(chars.join("")).then(() => say(T("Texto corregido copiado", "Corrected text copied")), () => warn(T("No se pudo copiar", "Could not copy")));
  }
  const show = (id) => { pick(id); requestAnimationFrame(() => document.getElementById("claim-" + id)?.scrollIntoView({ block: "center", behavior: "smooth" })); };

  if (!check) return (
    <div className="checksHome">
      <form className="composer" onSubmit={(e) => { e.preventDefault(); start(); }}>
        <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder={T("Título", "Title")} aria-label={T("Título", "Title")} maxLength={200} />
        <textarea rows={7} value={text} onChange={(e) => setText(e.target.value)} placeholder={T("Pega un texto o suelta aquí un capítulo, un acta o una presentación", "Paste a text, or drop a chapter, minutes or a deck here")} aria-label={T("Texto", "Text")} />
        <div className="acts">
          {err && <span role="alert" className="bad">{err}</span>}
          <button className="primary" disabled={busy || text.trim().length < 20}>{T("Contrastar", "Check")}</button>
        </div>
      </form>
      {rows.length > 0 && (
        <table className="h-tabla">
          <thead><tr><th>{T("Texto", "Text")}</th><th className="h-num">{T("No coinciden", "Differ")}</th><th className="h-num">{T("Coinciden", "Agree")}</th><th className="h-num">{T("Afirmaciones", "Claims")}</th><th>{T("Fecha", "Date")}</th></tr></thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.id} tabIndex={0} data-hoard-thing={"hoard://magellan/check/" + r.id} data-hoard-type="text" data-hoard-title={r.title}
                onClick={() => open(r.id)} onKeyDown={(e) => { if (e.key === "Enter") open(r.id); }}>
                <td>{r.title}</td><td className="h-num">{r.counts.differs || ""}</td><td className="h-num">{r.counts.supported || ""}</td><td className="h-num">{r.counts.claims}</td><td>{day(r.updated)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );

  const current = check.claims.find((c) => c.id === chosen);
  const fixes = check.claims.filter((c) => c.fix && !c.sent), done = check.claims.filter((c) => !["waiting", "checking"].includes(c.status)).length;
  const groups = ORDER.map((v) => [v, check.claims.filter((c) => c.status === v)]).filter(([, r]) => r.length);
  return (
    <div className="checkBench">
      <div className="h-herr">
        <button className="flat" onClick={() => { setCheck(null); list(); }} aria-label={T("Todos los contrastes", "All checks")} title={T("Todos los contrastes", "All checks")}><ArrowLeft /></button>
        <b>{check.title}</b>
        {check.ref && <a href={check.ref} data-hoard-uri={check.ref} onClick={(e) => { e.preventDefault(); fetch("/api/family/hub/api/open?uri=" + encodeURIComponent(check.ref)).then((r) => r.json()).then((v) => v.url && window.open(v.url, "_blank", "noopener")).catch(() => {}); }}>{T("Abrir el original", "Open the original")}</a>}
        <span className="push" role="status">{err ? <span className="bad">{err}</span> : note || (check.status === "reading" ? T("Leyendo el texto", "Reading the text") : running ? T(`${done} de ${check.claims.length}`, `${done} of ${check.claims.length}`) : "")}</span>
        {running && <button onClick={() => act({ op: "stop" })}>{T("Parar", "Stop")}</button>}
        {check.status === "stopped" && <button onClick={() => act({ op: "resume" })}>{T("Seguir", "Go on")}</button>}
        {check.claims.some((c) => c.fix) && <button onClick={corrected}>{T("Copiar corregido", "Copy corrected")}</button>}
        {check.ref && fixes.length > 0 && <button className="primary" disabled={busy} onClick={() => act({ op: "propose" })}>{T(`Proponer ${many(fixes.length, "corrección", "correcciones")}`, `Propose ${many(fixes.length, "correction", "corrections")}`)}</button>}
        <button className="flat" title={T("Borrar", "Delete")} aria-label={T("Borrar", "Delete")} onClick={async () => { if (window.confirm(T("¿Borrar este contraste?", "Delete this check?")) && await call({ op: "delete", id: check.id })) { setCheck(null); list(); } }}><X /></button>
      </div>
      <div className="checkDesk">
        <div className="checkText"><Marked check={check} chosen={chosen} pick={pick} /></div>
        <aside className="h-panel checkSide">
          {current ? <Claim c={current} busy={busy} act={act} back={() => pick(0)} /> : (
            <div className="claimList">
              {!check.claims.length && !running && <p>{T("No hay nada que se pueda buscar en este texto", "There is nothing to look up in this text")}</p>}
              {groups.map(([v, list]) => (
                <section key={v}>
                  <h3><i className={"v-" + v} />{VERDICT[v]}<small>{list.length}</small></h3>
                  {list.map((c) => <button key={c.id} className="claimRow" onClick={() => show(c.id)}><span>{c.text}</span>{(c.fix || c.note) && <small>{c.fix || c.note}</small>}</button>)}
                </section>
              ))}
            </div>
          )}
        </aside>
      </div>
    </div>
  );
}
