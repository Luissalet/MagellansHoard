import React, { useState } from "react";

export function Commerce({ api }) {
  const [result,setResult]=useState(null), [busy,setBusy]=useState(false);
  async function submit(event) {
    event.preventDefault();
    const form=new FormData(event.currentTarget);
    const args=Object.fromEntries(form);
    const search=args.queries !== undefined;
    if(search) {
      args.queries=args.queries.split("\n").map(x=>x.trim()).filter(Boolean);
      if(form.has("product_paths")) {
        if(args.queries.length!==1) {
          setResult({reason:"Para buscar fichas de tienda, escribe un solo producto en una línea."});
          return;
        }
        args.product_paths=true;
        args.country="es";
      }
    }
    setBusy(true);setResult(null);
    const market=args.query !== undefined;
    if(market){ args.url=args.product; delete args.product; args.province=args.area; delete args.area; }
    try { setResult(await api(market?"market":search?"discover":"quote",args)); }
    catch(e){setResult({reason:e.message});}
    finally{setBusy(false);}
  }
  return <details className="commerce">
    <summary>Contrastar búsquedas y calcular envío</summary>
    <form onSubmit={submit}>
      <label>Hasta cinco consultas, una por línea<textarea name="queries" required rows={2}/></label>
      <label className="check"><input type="checkbox" name="product_paths"/> Buscar fichas de tienda para un producto · incluye consultas en .es</label>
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
    <form onSubmit={submit}>
      <label>Google Shopping y precios por idioma<input name="query" placeholder="Producto o expansión + ETB"/></label>
      <label>O enlace de GAME, TCGGO o Cardmarket<input type="url" name="product" placeholder="https://…"/></label>
      <label>Provincia de recogida<input name="area"/></label>
      <button disabled={busy}>Consultar mercado</button>
    </form>
    <div aria-live="polite">
      {result?.guide && <section>
        <a href={result.guide.url} target="_blank" rel="noreferrer">Slabr ↗</a> · {result.guide.title}
        {result.guide.state==="reference" ? <>
          <p>Cardmarket · precios del {result.guide.price_date} · {result.guide.stale?"Referencia antigua":"Referencia sin envío ni stock confirmado"}</p>
          {result.guide.references.map(s=><div key={s.language}><a href={s.market_url} target="_blank" rel="noreferrer">{s.language.toUpperCase()} ↗</a> · {s.price.toFixed(2)} €</div>)}
        </>:<p>Sin referencia exacta verificada</p>}
      </section>}
      {result?.provider && <>
        <a href={result.url} target="_blank" rel="noreferrer">{result.provider} ↗</a> · Precios orientativos sin envío
        {result.state==="blocked" && <p>Acceso restringido</p>}
        {result.area && <p>{result.variant} · {result.sku} · Recogida inmediata en {result.area.available} de {result.area.checked} tiendas de la zona · {result.area.unknown} sin confirmar · {result.national.checked} consultadas en España</p>}
        {result.stores?.map((s,i)=><div key={i}>{s.name} · {s.state==="available"?"Disponible":s.state==="sold_out"?"Agotado":"Sin confirmar"} {s.price && s.price+" €"}</div>)}
        {result.truncated && <small>Primeras 60 tiendas. Filtra por provincia para acotar la lista.</small>}
        {result.references?.map(s=><div key={s.language}>{s.language.toUpperCase()} · {s.price} €</div>)}
        {result.items?.map((s,i)=><div key={i}>{s.url?<a href={s.url} target="_blank" rel="noreferrer">{s.title}</a>:s.title} · {s.price} €</div>)}
        {result.fallback && <><p>Alternativas de búsqueda web</p>{result.fallback.hits.map(h=><div key={h.url}><a href={h.url} target="_blank" rel="noreferrer">{h.title}</a></div>)}</>}
      </>}
      {busy && "Consultando…"}
      {result?.hits && <><p>{result.hits.length} enlaces distintos</p>
        {result.searches.map((s,i)=><div key={i}>{s.query} · {s.count} {s.error || Object.keys(s.errors||{}).join(", ")}</div>)}
        {result.product_paths&&<p>{Object.keys(result.product_paths).length} enlaces con ruta de producto. Verifica artículo, variante y entrega en cada tienda.</p>}
        <ol>{result.hits.map(h=><li key={h.url}>
          {result.product_paths?.[h.url]&&<small>{new URL(h.url).hostname} · {result.product_paths[h.url]} </small>}<a href={h.url} target="_blank" rel="noreferrer">{h.title||h.url}</a></li>)}</ol></>}
      {result?.title && <strong>{result.title} · {result.postcode}</strong>}
        {result?.advertised && <section>
          {result.advertised.purchase_mode==="one_time"&&<p>Compra única seleccionada</p>}
          <strong>{result.advertised.seller} · {result.advertised.price.toFixed(2)} € · {result.advertised.availability}</strong>
          <p>{result.advertised.delivery}</p>
          {result.advertised.subtotal!=null && <p>Precio con envío anunciado a {result.advertised.postcode} · {result.advertised.subtotal.toFixed(2)} €</p>}
          <small>Importes de ficha pendientes de confirmar en la cesta.</small>
        </section>}
      {result?.state==="quoted" && <p>{result.method} · Artículo {result.price} € + envío {result.shipping} € + cargos {result.fees} € · <b>{result.total.toFixed(2)} €</b></p>}
      {result?.reason && !result.advertised && <p>{result.state==="unavailable"?"No disponible":"Sin total confirmado"} · {result.reason}</p>}
      {result?.missing?.length>0 && result.reason==="check_seller_shipping" && <p>Falta confirmar {result.missing.map(k=>({price:"precio",one_unit:"una unidad",seller:"vendedor",stock:"disponibilidad"}[k]||k)).join(", ")}.</p>}
      {result?.reason==="purchase_mode_unconfirmed"&&<p>No se pudo identificar una compra única seleccionada.</p>}
      {result?.variants?.length>1 && result.variants.map(v=><div key={v.id}>{v.name} · {v.id} {!v.available && "· Agotado"}</div>)}
    </div>
  </details>;
}
