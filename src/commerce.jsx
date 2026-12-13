import React, { useState } from "react";

export function Commerce({ api }) {
  const [result,setResult]=useState(null), [busy,setBusy]=useState(false);
  async function submit(event) {
    event.preventDefault();
    const form=new FormData(event.currentTarget);
    const args=Object.fromEntries(form);
    const search=args.queries !== undefined;
    if(search) args.queries=args.queries.split("\n").map(x=>x.trim()).filter(Boolean);
    setBusy(true);setResult(null);
    try { setResult(await api(search?"discover":"quote",args)); }
    catch(e){setResult({reason:e.message});}
    finally{setBusy(false);}
  }
  return <details className="commerce">
    <summary>Contrastar búsquedas y calcular envío</summary>
    <form onSubmit={submit}>
      <label>Hasta cinco consultas, una por línea<textarea name="queries" required rows={2}/></label>
      <button disabled={busy}>Combinar resultados</button>
    </form>
    <form onSubmit={submit}>
      <label>Enlace del producto<input type="url" required name="url" placeholder="https://…"/></label>
      <label>CP de España<input name="postcode" required pattern="[0-9]{5}" inputMode="numeric"/></label>
      <label>Provincia<input name="province" required/></label>
      <label>Municipio<input name="city"/></label>
      <label>Variante opcional<input name="variant"/></label>
      <button disabled={busy}>Consultar envío</button>
    </form>
    <small>Una unidad en una cesta temporal sin compra. La tienda recibe los datos de destino.</small>
    <div aria-live="polite">
      {busy && "Consultando…"}
      {result?.hits && <><p>{result.hits.length} enlaces distintos</p>
        {result.searches.map((s,i)=><div key={i}>{s.query} · {s.count} {s.error || Object.keys(s.errors||{}).join(", ")}</div>)}
        <ol>{result.hits.map(h=><li key={h.url}><a href={h.url} target="_blank" rel="noreferrer">{h.title||h.url}</a></li>)}</ol></>}
      {result?.title && <strong>{result.title} · {result.postcode}</strong>}
      {result?.state==="quoted" && <p>{result.method} · Artículo {result.price} € + envío {result.shipping} € + cargos {result.fees} € · <b>{result.total.toFixed(2)} €</b></p>}
      {result?.reason && <p>{result.state==="unavailable"?"No disponible":"Sin total confirmado"} · {result.reason}</p>}
      {result?.variants?.length>1 && result.variants.map(v=><div key={v.id}>{v.name} · {v.id} {!v.available && "· Agotado"}</div>)}
    </div>
  </details>;
}
