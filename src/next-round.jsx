import { inLang } from "./lang.js";
import React, { useState } from "react";

export function NextRound({ c, scope, api, busy, run, start, showSource }) {
  const [draft, setDraft] = useState(null);
  const [terms, edit] = useState("");
  const queries = terms.split("\n").map(x=>x.trim()).filter(Boolean);
  function propose(event) {
    event.preventDefault();
    const query = new FormData(event.currentTarget).get("goal");
    run(async () => {
      setDraft(null);
      const result = await api("plan", {scope, id:c.id, version:c.version, query});
      edit(result.leads.map(x=>x.query).join("\n"));
      setDraft(result);
    });
  }
  const plan = draft?.plan;
  return <details className="planner">
    <summary>Investigar a partir de esta edición</summary>
    <p>El modelo del Hub propone nuevas consultas con pasajes archivados. Revisa las citas y las consultas antes de buscar.</p>
    <form onSubmit={propose}>
      <label>Pregunta de seguimiento
        <input required disabled={busy} name="goal" maxLength={600} defaultValue={c.title} onChange={()=>setDraft(null)} />
      </label>
      <button disabled={busy}>Proponer consultas</button>
    </form>
    {draft && <section aria-live="polite">
      <p>{draft.considered} fragmentos revisados · {draft.discarded} propuestas descartadas
        {draft.partial && " · lectura parcial"}</p>
      {!plan && <p>Sin nuevas consultas con cita comprobable. Prueba otra pregunta.</p>}
      {draft.leads.map(({query,reason,evidence:q})=>
        <details key={query} className="planner">
          <summary>{query}</summary>
          <p>{reason}</p>
          <blockquote>{q.text}</blockquote>
          <p>{q.url}{q.page ? inLang(" · página ")+q.page : ""} · [{q.start}, {q.end})</p>
          <button disabled={busy} onClick={()=>showSource(q,Math.max(0,q.start-110),draft.version,[q.start,q.end])}>Ver cita en la edición {draft.version}</button>
        </details>)}
      {plan && <form onSubmit={event=>{
        event.preventDefault();
        const budget=Number(new FormData(event.currentTarget).get("budget"));
        start({...plan,queries,budget});
      }}>
        <label>Consultas públicas · una por línea
          <textarea rows={5} value={terms} required onChange={event=>edit(event.target.value)} />
        </label>
        <label>Máximo de páginas
          <input type="number" min={1} max={30} name="budget" defaultValue={plan.budget} required/>
        </label>
        <p>Se abrirá otro expediente y se enviarán las consultas al buscador. Se conservan los filtros de la edición.</p>
        {draft.from_direct && <p>La búsqueda puede incluir otras páginas además de los enlaces originales.</p>}
        <p>Dominios · {plan.include_domains?.join(", ") || plan.domain || "todos"}
          {plan.exclude_domains?.length ? inLang(" · excepto ")+plan.exclude_domains.join(", ") : ""}</p>
        <button disabled={busy || !queries.length || queries.length>5}>Buscar en otro expediente</button>
      </form>}
    </section>}
  </details>;
}
