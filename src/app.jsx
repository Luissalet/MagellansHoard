import { inLang, LOCALE } from "./lang.js";
import { Places } from "./places";
import { Commerce } from "./commerce";
import { SearchOptions, searchOptions, domainOptions } from "./options";
import React, { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  CompassRose,
  Microphone,
  MapPin,
  Copy,
  Check,
  MagnifyingGlass,
  GlobeHemisphereWest,
  Books,
  GithubLogo,
  ArrowUpRight,
  ArrowRight,
  ArrowLeft,
  BookmarkSimple,
  Binoculars,
  ClockCounterClockwise,
  ArrowsClockwise,
  X,
  SlidersHorizontal,
  FileArrowDown,
  Link,
  WarningCircle,
  Browser,
  CaretDown,
  CaretRight,
  Newspaper,
  Images,
  VideoCamera,
  Trash,
  FolderOpen,
  ListChecks,
} from "@phosphor-icons/react";
import "./style.css";

const params = new URLSearchParams(location.search);
const scope = /^[\w][\w.-]{0,80}$/.test(params.get("scope") || "")
  ? params.get("scope")
  : "personal";
const collection = scope.charAt(0).toUpperCase() + scope.slice(1);
const tags = {
  readable: "Página leída",
  outside_dates: "Fuera del periodo",
  outside_domains: "Dominio fuera de la selección",
  date_unconfirmed: "Publicación sin confirmar",
  missing: "Página retirada",
  suspect: "Posible retirada",
  redirect: "Redirección",
  blocked: "Acceso limitado",
  empty: "Sin texto",
  visual: "Captura sin texto",
  unavailable: "Sin respuesta",
  stale: "Copia anterior",
};
const kinds = [
  ["web", "Web", GlobeHemisphereWest],
  ["papers", "Estudios", Books],
  ["code", "Código", GithubLogo],
  ["news", "Noticias", Newspaper],
  ["images", "Imágenes", Images],
  ["videos", "Vídeos", VideoCamera],
];
const stamp = (t) =>
  t
    ? new Date(t * 1000).toLocaleString(LOCALE, {
        dateStyle: "medium",
        timeStyle: "short",
      })
    : "Sin consultar";
const hostname = (u) => {
  try {
    return new URL(u).hostname.replace(/^www\./, "");
  } catch {
    return "";
  }
};
async function api(tool, args = {}) {
  const res = await fetch("/api/ui/call", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name: "magellan_" + tool, arguments: args }),
  });
  const v = await res.json();
  if (!res.ok) throw Error(v.error || "No se pudo completar la consulta");
  return v;
}
function Contours() {
  const canvas = useRef();
  useEffect(() => {
    const el = canvas.current,
      ctx = el.getContext("2d");
    ctx.scale(2, 2);
    ctx.strokeStyle = "#317368";
    ctx.globalAlpha = 0.21;
    for (let i = 0; i < 57; i++) {
      ctx.beginPath();
      for (let j = 0; j <= 360; j++) {
        const a = (j * Math.PI) / 180,
          r =
            14 +
            i * 5 +
            Math.cos(3 * a + 0.02 * i) * (3 + i * 0.63) +
            Math.sin(a * 7 + i * 0.06) * i * 0.25;
        ctx.lineTo(312 + r * Math.cos(a) * 1.31, 97 + r * Math.sin(a));
      }
      ctx.stroke();
    }
  }, []);
  return <canvas aria-hidden ref={canvas} width="940" height="500" />;
}
function cueTime(ms) {
  const part=n=>String(Math.floor(n)).padStart(2,"0");
  return part(ms/3600000)+":"+part(ms/60000%60)+":"+part(ms/1000%60)+"."+String(ms%1000).padStart(3,"0");
}
function cueLabel(t) {
  return t?cueTime(t.start_ms)+" – "+cueTime(t.end_ms):"";
}
function TimedText({view}) {
  const chars=Array.from(view.text), offset=view.text_offset||0;
  return <div className="story timedText">{view.cues.map(c=>
    <p key={c.start}><small>{cueLabel(c)}</small>{" "}
      {chars.slice(Math.max(0,c.start-offset),c.end-offset).join("")}</p>
  )}</div>;
}

function Tracks({tracks, busy, open}) {
  const [ix,change]=useState(0);
  const names={captions:"Subtítulos accesibles",subtitles:"Subtítulos",chapters:"Capítulos",descriptions:"Descripción"};
  const selected=tracks[ix]||tracks[0];
  return <section className="trackList">
    <label>Pistas del medio
      <select value={selected===tracks[ix]?ix:0} onChange={e=>change(Number(e.target.value))}>
        {tracks.map((tr,i)=><option key={i} value={i}>
          {[tr.media_index,inLang(names[tr.kind]),tr.label||tr.language].filter(Boolean).join(" · ")}
        </option>)}
      </select>
    </label>
    <small>{hostname(selected.url)}</small>
    <button disabled={busy} onClick={()=>open(selected)}>Leer pista</button>
  </section>;
}

function VideoLabel({video}) {
  const d = video.duration_seconds;
  return <small>{[
    video.provider, video.author,
    d > 0 && Math.floor(d/60)+":"+String(d%60).padStart(2,"0")+" min",
    {indexed:"Solo índice",oembed:"Ficha del proveedor",sepia:"Índice Sepia"}[video.metadata_status],
  ].filter(Boolean).join(" · ")}</small>;
}
function Source({ h, active, onPick, children }) {
  return (
    <button className={"row " + (active ? "active" : "")} onClick={onPick}
      {...(h.id ? { "data-hoard-thing": "hoard://magellan/page/" + h.id, "data-hoard-type": "page", "data-hoard-title": h.title || h.url } : {})}>
      <small>
        {h.unread && <b className="badge">Cambios</b>}
        {h.host || hostname(h.url)}
        {h.engine && <span>{h.seed_index?inLang("Aportada ")+h.seed_index:h.engine}</span>}
        {h.minutes > 0 && <ClockCounterClockwise />}
      </small>
      {h.media?.thumbnail && (
        <img className="mediaThumb" src={h.media.thumbnail} referrerPolicy="no-referrer"
          alt="" loading="lazy" onError={e => {e.currentTarget.hidden = true}} />
      )}
      <strong>{h.title || h.url}</strong>
      {h.news && <small>
        {["unresolved","lookup_failed"].includes(h.news.match) ? "Solo índice" : "Titular localizado"} · {h.news.publisher_host}
        {h.news.feed_published && inLang(" · Índice del ")+h.news.feed_published.slice(0,10)}
      </small>}
      {h.video && <VideoLabel video={h.video} />}
      {h.media && <small>{[
        h.media.width && h.media.height && h.media.width+" × "+h.media.height,
        h.media.license || inLang("Sin licencia indicada"), h.media.creator,
      ].filter(Boolean).join(" · ")}</small>}
      {h.snippet && <span className="summary">{h.snippet}</span>}
      {h.routes?.length > 0 && (
        <small>
          {h.preferred ? "Preferido · " : ""}
          {h.routes.map((r) => r.route + " #" + r.rank).join(" · ")}
        </small>
      )}
      {(h.published || h.language || h.archived || h.stars>0) && <small>
        {[h.published?.slice(0,10), h.language, h.stars>0 && "★ "+h.stars.toLocaleString(LOCALE), h.archived && inLang("Archivado")].filter(Boolean).join(" · ")}
      </small>}
      {children}
    </button>
  );
}
import { Voyage } from "./voyage.jsx";
import { Cases } from "./cases.jsx";
import { Checks } from "./checks.jsx";
import { SiteMap } from "./map.jsx";
async function sourceFile(page,rules) {
  let offset=0, parts=[];
  do {
    const next=await api("read",{url:page.url,revision:page.snapshot,text_offset:offset,...rules});
    if (next.snapshot!==page.snapshot || next.text_sha256!==page.text_sha256 ||
        (next.text_offset||0)!==offset || (next.next_text && next.next_text<=offset)) {
      throw Error("La captura ha cambiado.");
    }
    parts.push(next.text);
    offset=next.next_text;
  } while(offset);
  const bytes=new TextEncoder().encode(parts.join(""));
  const sha=await crypto.subtle.digest("SHA-256",bytes);
  const hex=Array.from(new Uint8Array(sha),x=>x.toString(16).padStart(2,"0")).join("");
  if(hex!==page.text_sha256)throw Error("La copia no coincide con la captura.");
  return {bytes,name:"fuente-"+hex.slice(0,12)+(page.format==="markdown"?".md":".txt")};
}
function downloadSource(file) {
  const a=document.createElement("a");
  a.href=URL.createObjectURL(new Blob([file.bytes],{type:"text/plain;charset=utf-8"}));
  a.download=file.name;
  a.click();
  setTimeout(()=>URL.revokeObjectURL(a.href),30000);
}
function RecallReadings({data,apply}){
  const [limit,change]=useState(1);
  const [terms,edit]=useState(""), [exact,match]=useState(false), [near,setNear]=useState("");
  const [answer,set]=useState(null), [busy,wait]=useState(false), [error,warn]=useState("");
  const pages=data.pages.filter(x=>x.state==="readable"&&x.snapshot);
  if(!pages.length) return null;
  async function recall(){
    const queries=terms.split("\n").map(q=>q.trim()).filter(Boolean);
    warn("");set(null);
    if(!queries.length||queries.length>5){warn("Escribe de una a cinco frases.");return;}
    wait(true);
    try {
      const result=await api("recall",{
        urls:pages.map(p=>p.url),revisions:pages.map(p=>p.snapshot),queries,exact,near:exact?near.trim():"",limit:exact?limit:1,
        published_from:data.publication_window?.from||"",published_through:data.publication_window?.through||"",
        ...data.domainRules,
      });
      set({...result,domainRules:data.domainRules,search_queries:data.search_queries||data.queries});
    } catch(e){warn(e.message);} finally {wait(false);}
  }
  return <details onKeyDown={e=>e.stopPropagation()} style={{overflowWrap:"anywhere"}}>
    <summary>Buscar en estas capturas · {pages.length}</summary>
    <p>Busca en el texto ya leído. Las frases no se envían a buscadores ni se vuelven a abrir las páginas.</p>
    <label>Frases locales, una por línea
      <textarea rows={2} maxLength={3000} disabled={busy} value={terms}
        onChange={e=>{edit(e.target.value);set(null);warn("")}}/>
    </label>
    <label className="check"><input type="checkbox" checked={exact} disabled={busy}
      onChange={e=>{match(e.target.checked);set(null);warn("")}}/>Solo frases exactas</label>
    {exact&&<label>Junto a esta frase (opcional)
      <input maxLength={240} disabled={busy} value={near} onChange={e=>{setNear(e.target.value);set(null);warn("")}}/>
      <small>Busca las parejas más cercanas dentro de 480 caracteres de la misma página.</small>
    </label>}
    {exact&&<label>Pasajes por frase y documento
      <select value={limit} disabled={busy} onChange={e=>{change(Number(e.target.value));set(null);warn("")}}>
        {[1,2,3,4,5].map(x=><option key={x} value={x}>{x===1?(near.trim()?"Pareja más cercana":"Primera coincidencia"):inLang("Hasta ")+x+inLang(" pasajes separados")}</option>)}
      </select>
    </label>}
    <button type="button" disabled={busy||!terms.trim()} onClick={recall}>Buscar sin descargar</button>
    {error&&<p role="alert">{error}</p>}
    {answer&&<section aria-live="polite">
      {answer.pages.map((p,i)=><section key={i}>
        <strong>{i+1} · {p.title||new URL(p.url).hostname}</strong>
        {p.state!=="readable"?<p>Captura no disponible · {p.state}</p>:
          !p.passages?.length?<p>Sin coincidencias</p>:p.passages.map(q=>
            <div className="passage" key={q.query_index+"-"+q.start}>
              <small>{answer.queries[q.query_index-1]} · {q.occurrence_index?inLang("Aparición ")+q.occurrence_index+inLang(" de ")+q.occurrence_total+" · ":""}
                {q.nearby&&inLang("Separación ")+q.nearby.gap+" · "}{q.time_range&&cueLabel(q.time_range)+" · "}{q.match==="partial"?"Parcial · ":""}
                {q.page?inLang("Página ")+q.page+" · ":""}[{q.start}, {q.end})</small>
              <blockquote>{q.text}</blockquote>
            </div>)}
      </section>)}
      <FollowReading data={answer} apply={apply}/>
    </section>}
  </details>;
}

function FollowReading({data,apply}){
  const [picked,choose]=useState([]),[goal,edit]=useState("");
  const [draft,set]=useState(null),[busy,wait]=useState(false),[error,warn]=useState("");
  const choices=[];
  for(const p of data.pages){
    if(!p.snapshot||p.state!=="readable"||!p.text_sha256) continue;
    for(const q of p.passages||[]){
      if(choices.some(x=>x.snapshot===p.snapshot&&x.start===q.start&&x.end===q.end)) continue;
      choices.push({url:p.url,snapshot:p.snapshot,text_sha256:p.text_sha256,start:q.start,end:q.end,text:q.text});
    }
  }
  if(!choices.length) return null;
  const previous=data.search_queries||data.queries||[];
  async function propose(){
    wait(true);set(null);warn("");
    try {
      const pinned=picked.map(i=>{
        const {text,...entry}=choices[i];
        return entry;
      });
      const result=await api("plan",{query:goal.trim(),queries:previous,pinned,...data.domainRules});
      set(result);
    } catch(e){warn(e.message);} finally {wait(false);}
  }
  return <details style={{overflowWrap:"anywhere"}}>
    <summary>Investigar lo que falta</summary>
    <p>Selecciona hasta doce pasajes. El modelo del Hub recibirá la pregunta, las consultas anteriores y el texto elegido. Revisa las posibles búsquedas públicas antes de usarlas.</p>
    <fieldset disabled={busy} style={{minWidth:0}}>
      <label>Pregunta pendiente
        <textarea rows={2} maxLength={600} value={goal} onChange={e=>{edit(e.target.value);set(null);warn("");}}/>
      </label>
      {choices.map((x,i)=><label className="check" key={i}>
        <input type="checkbox" checked={picked.includes(i)} disabled={!picked.includes(i)&&picked.length>=12}
          onChange={e=>{choose(e.target.checked?[...picked,i]:picked.filter(n=>n!==i));set(null);warn("");}}/>
        <span>{i+1} · {new URL(x.url).hostname} · [{x.start}, {x.end})<br/>{x.text}</span>
      </label>)}
      <button type="button" disabled={!picked.length||!goal.trim()} onClick={propose}>
        {busy?"Preparando…":"Proponer otra ronda"}
      </button>
    </fieldset>
    {error&&<p role="alert">{error}</p>}
    {draft&&<div aria-live="polite">
      {draft.leads.map(x=><section key={x.query} className="passage">
        <strong>{x.query}</strong><p>{x.reason}</p>
        <small>Pasaje {picked[x.evidence.source]+1} · [{x.evidence.start}, {x.evidence.end})</small>
        <blockquote>{x.evidence.text}</blockquote>
      </section>)}
      {draft.plan?<><p>Frases locales · {draft.plan.passage_queries?.join(" · ")||"Se usarán las consultas"}</p>
        <p>Se sustituirán las consultas y las frases. Comprueba los filtros y referencias antes de buscar.</p>
        <button type="button" onClick={()=>{apply(draft.plan);set(null)}}>Editar nueva ronda</button>
      </>:<p>No se pudo vincular otra consulta a las citas seleccionadas.</p>}
    </div>}
  </details>;
}

function ResearchPlan({question,apply}) {
  const [parts,check]=useState(false);
  const [proposal,set]=useState(null), [busy,wait]=useState(false), [error,warn]=useState("");
  const q=question.trim();
  if(!q||q.includes("\n")||/^https?:/i.test(q)||Array.from(q).length>600) return null;
  async function propose(){
    wait(true);warn("");set(null);
    try {
      const result=await api("plan",{query:q,suggest_parts:parts});
      set(result.plan);
    } catch (e) {warn(e.message);}
    finally {wait(false);}
  }
  return <div style={{overflowWrap:"anywhere"}}>
    <label><input type="checkbox" checked={parts} disabled={busy} onChange={e=>{check(e.target.checked);set(null);}}/> Desglosar los datos que comprobar</label>
    <button type="button" disabled={busy} onClick={propose}>{busy?"Preparando propuesta…":"Proponer búsquedas"}</button>
    {error&&<p role="alert">{error}</p>}
    {proposal&&<div aria-live="polite">
      {parts && (proposal.answer_parts?.length?<><strong>Datos que comprobar</strong>
        <ol>{proposal.answer_parts.map(v=><li key={v}>{v}</li>)}</ol>
        <small>Revisa si las consultas cubren cada dato. Esta lista se queda fuera de las búsquedas.</small>
      </>:<p>Sin desglose de datos para esta pregunta.</p>)}
      <strong>Consultas públicas propuestas</strong>
      <ol>{proposal.queries.map(v=><li key={v}>{v}</li>)}</ol>
      {!!proposal.passage_queries?.length&&<>
        <strong>Frases para localizar en el texto</strong>
        <ul>{proposal.passage_queries.map(v=><li key={v}>{v}</li>)}</ul>
      </>}
      <p>Revisa las sugerencias del modelo. Al aceptarlas se sustituyen los dos campos. Puedes editarlos antes de investigar.</p>
      <button type="button" onClick={()=>{apply(proposal);set(null);}}>Usar propuesta</button>
    </div>}
  </div>;
}

function SectionReader({view,open}){
  let initial="";
  try{initial=decodeURIComponent(new URL(view.url).hash.slice(1));}catch{}
  const [id,edit]=useState(initial);
  return <details>
    <summary>Leer una sección HTML</summary>
    <p>Escribe el identificador que sigue a # en el enlace. Se conserva solo el texto de la sección. Los estilos CSS no se comprueban.</p>
    <label>Identificador de sección<input value={id} onChange={e=>edit(e.target.value)} maxLength={512} placeholder="apartado"/></label>
    <button type="button" disabled={!id.trim()} onClick={()=>open(view.url.split("#")[0]+"#"+encodeURIComponent(id.trim()))}>Abrir sección</button>
  </details>;
}

function TableReader({view,rules,openCapture}) {
  const [pointer,choose]=useState("");
  const [windowData,show]=useState(null), [busy,wait]=useState(false), [error,warn]=useState("");
  async function load(row=0,column=0) {
    wait(true);warn("");
    try {
      const result=await api("table",{url:view.url,revision:view.snapshot,row,column,...rules});
      if(result.capture?.snapshot!==view.snapshot) throw Error("La captura ha cambiado.");
      show(result);
    } catch(e) {warn(e.message);} finally {wait(false);}
  }
  if(!view.table) return <details>
    <summary>Leer como archivo de datos</summary>
    <p>Descarga directa · UTF-8 · hasta 1 MiB. Elige el formato.</p>
    <label>Ruta JSON Pointer (opcional)
      <input maxLength={512} placeholder="/items o /1" value={pointer} onChange={e=>choose(e.target.value)}/>
    </label>
    <button type="button" onClick={()=>openCapture("json",pointer)}>Leer registros JSON</button>
    <p>La ruta debe apuntar a una lista de objetos. Déjala vacía si el archivo empieza por la lista.</p>
    <div className="runbar">
      {[["csv","CSV con comas"],["semicolon","CSV con punto y coma"],["tsv","TSV"]].map(([value,label])=>
        <button type="button" key={value} onClick={()=>openCapture(value)}>{label}</button>)}
    </div>
  </details>;
  const w=windowData;
  return <section>
    {view.document_format==="json"&&<p style={{overflowWrap:"anywhere"}}>JSON · {view.table.json_pointer||"raíz"} · La primera fila contiene los campos ordenados. Los textos conservan las comillas. Una celda vacía indica un campo ausente.</p>}
    <p>Tabla · {view.table.count} filas · {view.table.columns} columnas
      {view.table.windows>0&&<> · {view.table.windows} vistas consecutivas</>}</p>
    {view.file_sha256&&<small style={{overflowWrap:"anywhere"}}>SHA-256 · {view.file_sha256}</small>}
    <div className="runbar">
      <button disabled={busy} onClick={()=>load()}>{w?"Primera fila":"Ver filas"}</button>
      {w?.next_row!=null&&<button disabled={busy} onClick={()=>load(w.next_row,w.column)}>Siguientes filas</button>}
      {w?.next_column!=null&&<button disabled={busy} onClick={()=>load(w.row,w.next_column)}>Siguientes columnas</button>}
      {w?.column>0&&<button disabled={busy} onClick={()=>load(w.row,0)}>Primera columna</button>}
    </div>
    {error&&<p role="alert">{error}</p>}
    {w&&<div className="matrix" style={{maxHeight:"50vh",overflow:"auto"}}>
      <table><caption>Desde la columna {w.column+1} · posiciones en el texto tabulado</caption>
        <tbody>{w.rows.map(r=><tr key={r.row}>
          <th scope="row">Fila {r.row+1} <small>[{r.start}, {r.end})</small></th>
          {r.cells.map((cell,j)=><td key={j} style={{whiteSpace:"pre-wrap"}}>{cell}
            {r.truncated_columns?.includes(j+w.column)&&<small>… (abreviado)</small>}</td>)}
        </tr>)}</tbody>
      </table>
    </div>}
  </section>;
}

function DocumentPage({view,rules}) {
  const [result,setResult]=useState(null);
  const [error,setError]=useState("");
  const [loading,setLoading]=useState(false);
  const first=view.passages?.find(x=>x.page)?.page||view.units[0].number;
  async function renderPage(e) {
    e.preventDefault();
    const page=Number(new FormData(e.currentTarget).get("pdf_page"));
    setResult(null);setError("");setLoading(true);
    try {
      const r=await api("document_page",{url:view.url,revision:view.snapshot,page,...rules});
      if(r.page!==page||r.snapshot!==view.snapshot||r.file_sha256!==view.file_sha256||!r.image)
        throw Error("No se pudo cotejar la página con esta lectura.");
      setResult(r);
    } catch (e) {setError(e.message);}
    finally {setLoading(false);}
  }
  return <>
    <form className="runbar" onSubmit={renderPage}>
      <label>Página <select name="pdf_page" defaultValue={first} disabled={loading} onChange={()=>{setResult(null);setError("")}}>
        {view.units.map(u=><option key={u.number} value={u.number}>{u.number}</option>)}
      </select></label>
      <button type="submit" disabled={loading}>{loading?"Cotejando…":"Mostrar página"}</button>
    </form>
    {error&&<p role="alert">{error}</p>}
    {result&&<>
      <p>Página {result.page} · PDF cotejado por SHA-256</p>
      <div style={{overflow:"auto",maxHeight:"75vh"}}>
        <img src={"data:image/jpeg;base64,"+result.image} alt={inLang("Página ")+result.page+inLang(" del PDF")} style={{width:result.width,maxWidth:"none",display:"block"}}/>
      </div>
    </>}
  </>;
}

/** The microphone of the family, on a phone: held, it talks (there is no Ctrl K there). Only where the computer can listen. */
function TalkKey() {
  const [ready, setReady] = useState(false);
  useEffect(() => {
    if (!window.matchMedia("(pointer: coarse)").matches) return undefined;
    let alive = true;
    const ask = () => window.hoardGestures?.canDictate().then((can) => alive && setReady(can));
    document.addEventListener("hoard-gestures", ask);
    ask();
    return () => {
      alive = false;
      document.removeEventListener("hoard-gestures", ask);
    };
  }, []);
  return ready ? (
    <button type="button" className="talk" data-hoard-talk="" aria-label="Hablar: mantén pulsado" title="Hablar: mantén pulsado">
      <Microphone />
    </button>
  ) : null;
}

function App() {
  const [seed, seedCase] = useState(null);
  const [live, setLive] = useState("");
  const [checkId, seedCheck] = useState(params.get("check") || "");
  const [tab, setTab] = useState(
      params.has("check")
        ? "checks"
        : params.has("evidence") || params.has("case")
          ? "cases"
          : params.has("page")
            ? "library"
            : "search",
    ),
    [text, input] = useState(""),
    [data, set] = useState(null),
    [item, pick] = useState(null),
    [page, read] = useState(null);
  const [filter, toggle] = useState(false),
    [advanced, depth] = useState(false),
    [source, mode] = useState("web"),
    [busy, wait] = useState(""),
    [err, warn] = useState(""),
    [library, list] = useState([]),
    [status, info] = useState({}),
    [note, edit] = useState(""),
    [saved, record] = useState(null),
    [copy, copied] = useState(false),
    [version, rev] = useState(0),
    [terms, find] = useState("");
  const form = useRef(),
    counter = useRef(0);
  const cards = library.filter((c) => tab !== "watch" || c.minutes);
  const visible = (tab === "search" ? data?.hits || [] : cards).filter((c) =>
    (c.title + " " + c.url + " " + (c.snippet || ""))
      .toLowerCase()
      .includes(terms.toLowerCase()),
  );
  const act = (action, fields = {}) =>
    api("library", { scope, action, ...fields });
  async function load() {
    const [book, status] = await Promise.all([act("list"), api("status")]);
    list(book.items);
    info(status);
  }
  useEffect(() => {
    load()
      .then(openAddressed)
      .catch((e) => warn(e.message));
    const t = setInterval(() => load().catch(() => {}), 45000);
    return () => clearInterval(t);
  }, []);
  function clear() {
    counter.current++;
    pick(null);
    read(null);
    record(null);
    rev(0);
    wait("");
    warn("");
    copied(false);
  }
  function go(t) {
    clear();
    find("");
    setTab(t);
    if (t !== "cases") seedCase(null);
    load().catch((e) => warn(e.message));
  }
  async function run(label, job, done) {
    const n = ++counter.current;
    wait(label);
    warn("");
    try {
      const res = await job();
      if (n === counter.current) {
        done(res);
        load().catch(() => {});
      }
    } catch (e) {
      if (n === counter.current) warn(e.message);
    } finally {
      if (n === counter.current) wait("");
    }
  }
  // An item of the library named in the address (`/?page=…`) opens in its own collection.
  async function openAddressed() {
    const id = params.get("page");
    if (!id) return;
    const answer = await fetch(
      "/api/family/things?uri=" +
        encodeURIComponent("hoard://magellan/page/" + id),
    );
    if (!answer.ok) throw Error("Esa página ya no está en la biblioteca");
    const [found] = (await answer.json()).things;
    const route = new URL(location.href);
    if (scope !== found.scope) {
      route.searchParams.set("scope", found.scope);
      location.replace(route);
      return;
    }
    route.searchParams.delete("page");
    history.replaceState(null, "", route);
    const card = await act("get", { id });
    pick(card);
    apply(card);
  }
  function apply(c) {
    record(c);
    edit(c.note);
    rev(0);
    if (c.versions?.length)
      read({ ...c.versions[0], url: c.url, title: c.title, links: [] });
    else read({ state: c.last_attempt, url: c.url, title: c.title });
  }
  function showReading(p) {
    if (sourceRules) set(previous=>{
      if(!previous?.domainRules) return previous;
      const pages=previous.pages?.map(old=>old.url===p.url?p:old);
      const hits=previous.hits.map(h=>h.url===p.url?{...h,readingState:p.state}:h);
      return {...previous,hits,pages};
    });
    read(p);
  }
  function select(h) {
    clear();
    pick(h);
    const existing = library.find((x) => x.url === h.url);
    const p = data?.pages?.find((p) => p.url === h.url);
    if (
      tab !== "search" ||
      (existing && !h.open_pdf && !data?.resolveDOI && !data?.domainRules && !data?.publication_window && !p?.passages?.length && !p?.snapshot)
    ) {
      run(
        "Abriendo fuente",
        () => act("get", { id: h.id || existing.id }),
        apply,
      );
      return;
    }
    if (p) read({ ...p, excerpt: true });
    else run("Leyendo página", () => api("read", { url: h.url, paper_title:h.open_pdf?h.title:undefined, resolve_doi:resolveDOI,...sourceRules }), showReading);
  }
  async function search(e) {
    e.preventDefault();
    const f = new FormData(form.current),
      q = text.trim();
    if (!q) return;
    clear();
    find("");
    set(null);
    setTab("search");
    const lines=q.split("\n").map(x=>x.trim()).filter(Boolean);
    const isURL=x=>/^https?:\/\//i.test(x);
    const urls=lines.filter(isURL);
    const seeds=(f.get("seed_urls")||"").split("\n").map(x=>x.trim()).filter(Boolean);
    if(seeds.length&&(urls.length||seeds.length>5)){
      warn("Usa hasta cinco referencias con consultas de búsqueda. Para leer solo enlaces, ponlos en la consulta principal.");
      return;
    }
    const selectors=(f.get("passage_queries")||"").split("\n").map(x=>x.trim()).filter(Boolean);
    if(selectors.length && (urls.length || selectors.length>5 || new Set(selectors.map(x=>x.toLowerCase())).size!==selectors.length)){
      warn("Usa hasta cinco frases distintas para buscar dentro de los resultados. Con enlaces, añade las frases en la consulta principal.");
      return;
    }
    const format=f.has("markdown")?"markdown":"text";
    const dates={published_from:f.get("published_from")||"",published_through:f.get("published_through")||""};
    const domains=domainOptions(f);
    const domainRules=Object.keys(domains).length?domains:undefined;
    const resolveDOI=f.has("resolve_doi");
    if (urls.length && (lines.length>1||dates.published_from||dates.published_through)) {
      const queries=lines.filter(x=>!isURL(x));
      run("Leyendo fuentes",()=>api("research",{
        urls,queries,format,follow_links:queries.length?Number(f.get("follow_links")||0):0,...dates,...domains,fresh:f.has("fresh"),resolve_doi:f.has("resolve_doi"),
        context_chars:queries.length?Number(f.get("context_chars")||0):0,
      }),v=>{
        set({...v,domainRules,resolveDOI});
        const first=Math.max(0,v.pages.findIndex(p=>p.state==="readable"));
        pick(v.hits[first]);
        read({...v.pages[first],excerpt:true});
      });
      return;
    }
    if (isURL(q)) {
      const h = { title: q, url: q };
      run("Leyendo página", () => api("read", { url: q,format,...domains,fresh:f.has("fresh"),resolve_doi:f.has("resolve_doi") }), p=>{
        set({hits:[{...h,readingState:p.state}],domainRules,resolveDOI});
        pick(h);
        read(p);
      });
      return;
    }
    const [query, ...queries] = q
      .split("\n")
      .map((s) => s.trim())
      .filter(Boolean);
    const options = {
      query,
      source,
      ...searchOptions(f, source),
      limit: advanced ? 6 : 20,
      exclude: f.get("exclude") || "",
      freshness_days: Number(f.get("days") || 0),
      fresh: f.has("fresh"),
    };
    if (!advanced && source === "images") {
      options.min_width = Number(f.get("min_width") || 0);
      options.min_height = Number(f.get("min_height") || 0);
      options.image_license = (f.get("image_license") || "").trim();
    }
    if (advanced) {
      Object.assign(options,dates);
      options.queries = queries;
      if(selectors.length) options.passage_queries=selectors;
      if(seeds.length) options.seed_urls=seeds;
      options.read_budget = Number(f.get("read_budget") || 0);
      options.preferred_reads = Number(f.get("preferred_reads") || 0);
      if (options.preferred_reads && (!options.prefer.length || options.prefer.length>2 ||
          options.preferred_reads+seeds.length>=options.limit)) {
        toggle(true);
        warn("Indica uno o dos dominios preferidos y deja sitio para otra fuente tras los enlaces aportados.");
        return;
      }
      options.cover_queries = f.has("cover_queries");
      options.prefer_open_pdf = f.has("prefer_open_pdf");
      options.resolve_doi = f.has("resolve_doi");
      options.format = format;
      options.context_chars = Number(f.get("context_chars") || 0);
    }
    run(
      advanced ? "Contrastando fuentes" : "Buscando fuentes",
      () => api(advanced ? "research" : "search", options),
      (v) => {
        set({...v,domainRules,resolveDOI});
        if (v.pages?.length) {
          const first = v.publication_window || options.prefer_open_pdf ? Math.max(0,v.pages.findIndex(p=>p.state==="readable")) : 0;
          pick(v.hits[first]);
          read({ ...v.pages[first], excerpt: true });
        }
      },
    );
  }
  function change(action, fields) {
    run("Guardando", () => act(action, { id: saved?.id, ...fields }), apply);
  }
  function explore(e) {
    e.preventDefault();
    const query = new FormData(e.target).get("explore");
    run(
      "Explorando enlaces del sitio",
      () => api("explore", { url: item.url, query, limit: 4,...sourceRules }),
      (v) => {
        if (!v.hits?.length) {
          warn("No hay enlaces coincidentes en esta página.");
          return;
        }
        find("");
        copied(false);
        set({...v,domainRules:sourceRules});
        setTab("search");
        record(null);
        rev(0);
        pick(v.hits[0]);
        read({ ...v.pages[0], excerpt: true });
      },
    );
  }
  function refresh(tier = "auto") {
    rev(0);
    if (dateWindow || ((item.open_pdf || resolveDOI) && data?.pages?.length)) {
      run(dateWindow?"Comprobando publicación":"Leyendo página", () => api("research", {
        urls: [item.url], queries:data.queries || [], paper_title:item.open_pdf?item.title:undefined, fresh:true, tier,resolve_doi:resolveDOI,...data.domainRules,
        format:page?.format==="markdown"?"markdown":"text",
        published_from:dateWindow?.from, published_through:dateWindow?.through,
      }), result=>{
        const next=result.pages?.[0];
        if(!next || next.url!==item.url || (dateWindow && !result.publication_window)) throw Error("No se pudo confirmar el periodo.");
        const pages=data.pages.map(p=>p.url===item.url?next:p);
        const states={};
        for(const p of pages) states[p.state]=(states[p.state]||0)+1;
        const hit={...item,snippet:"",title:item.open_pdf?item.title:next.title||item.title};
        set({...data,pages,hits:data.hits.map(h=>h.url===item.url?hit:h),context:undefined,
          states:data.states?states:undefined,publication_window:dateWindow?{...dateWindow,states}:undefined});
        pick(hit);
        read({...next,excerpt:true});
        copied(false);
      });
      return;
    }
    if (saved)
      run("Comprobando", () => act("refresh", { id: saved.id, tier }), apply);
    else
      run(
        "Leyendo página",
        () => api("read", { url: item.url, tier, fresh: true,resolve_doi:resolveDOI,...sourceRules }),
        showReading,
      );
  }
  function cite(h) {
    return (h.title || h.url) + " — " + h.url;
  }
  const dateWindow=tab==="search" && data?.publication_window;
  const resolveDOI=tab==="search" && !!data?.resolveDOI;
  const sourceRules=tab==="search" ? data?.domainRules : undefined;
  const filtered=!!(dateWindow||sourceRules);
  const exportable=filtered ? visible.filter(h=>
    (h.readingState || data.pages?.find(p=>p.url===h.url)?.state)==="readable") : visible;
  function exportSources() {
    const blob = new Blob(
      [
        exportable
          .map((h) => "- " + cite(h) + (h.note ? "\n  " + h.note : ""))
          .join("\n"),
      ],
      { type: "text/markdown" },
    );
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "fuentes-" + scope + ".md";
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  }
  const view = version ? saved?.versions[version] : page;
  const state = view?.state;
  const occurrence=view?.occurrence;
  function locatePhrase(query,exact,index=1) {
    const ordinal=exact && Array.from(query).length<=480 ? index : undefined;
    run("Buscando en el texto",
      ()=>api("read",{url:view.url,revision:view.snapshot,...sourceRules,query,exact,occurrence:ordinal}),
      v=>{
        copied(false);
        read({...view,query,passages:v.passages,coverage:v.coverage,occurrence:v.occurrence});
      });
  }
  function highlightedText(passage) {
    if(!occurrence?.index) return passage.text;
    const chars=Array.from(passage.text);
    const start=occurrence.start-passage.start, end=occurrence.end-passage.start;
    return <>{chars.slice(0,start).join("")}<mark>{chars.slice(start,end).join("")}</mark>{chars.slice(end).join("")}</>;
  }
  const alert = library.filter((x) => x.unread).length;
  const home = tab === "search" && !data;
  return (
    <>
      {live && (
        <Voyage
          url={typeof live === "string" ? live : live.url}
          bundle={(h) => {
            setLive("");
            seedCase(h);
            go("cases");
          }}
          session={live.session}
          workspace={live.workspace}
          recipe={live.recipe}
          scope={scope}
          api={api}
          done={() => setLive("")}
          keep={(h) => {
            setLive("");
            clear();
            find("");
            input(h.url);
            setTab("search");
            set({ hits: [h], queries: h.query ? [h.query] : [] });
            pick(h);
            if (h.snapshot) {
              read(h);
              return;
            }
            run("Leyendo página", () => api("read", { url: h.url }), read);
          }}
        />
      )}
      <header>
        <div className="bar">
          <button
            className="brand"
            onClick={() => {
              go("search");
              set(null);
              input("");
            }}
          >
            <img src="/magellan.png" width="33" height="33" alt="" />
            Magellan
          </button>
          <nav>
            {[
              ["search", "Explorar", MagnifyingGlass],
              ["cases", "Expedientes", FolderOpen],
              ["library", "Biblioteca", BookmarkSimple],
              ["watch", "Vigilancia", Binoculars],
              ["places","Lugares",MapPin],
              ["checks", "Contrastar", ListChecks],
            ].map(([k, label, Icon]) => (
              <button
                key={k}
                aria-current={tab === k ? "page" : undefined}
                onClick={() => go(k)}
              >
                <Icon />
                {label}
                {k === "library" && alert > 0 && (
                  <b className="badge">{alert}</b>
                )}
              </button>
            ))}
          </nav>
          <span className="scope" title="Colección de origen">
            <FolderOpen />
            {collection}
          </span>
          <TalkKey />
        </div>
      </header>
      <main className={item ? "selected" : ""}>
        {tab === "places" ? <Places api={api}/> : tab === "checks" ? (
          <Checks
            api={api}
            scope={scope}
            initial={checkId}
            clearInitial={() => {
              seedCheck("");
              const route = new URL(location.href);
              route.searchParams.delete("check");
              history.replaceState(null, "", route);
            }}
          />
        ) : tab === "cases" ? (
          <Cases
            api={api}
            scope={scope}
            initial={seed}
            clearInitial={() => seedCase(null)}
            openLive={setLive}
          />
        ) : (
          <>
            {tab === "search" ? (
              <section className={home ? "intro" : "trim"}>
                {home && (
                  <>
                    <Contours />
                    <div className="eyebrow">MESA DE INVESTIGACIÓN</div>
                    <h1>¿Qué quieres investigar?</h1>
                  </>
                )}
                <form ref={form} onSubmit={search}>
                  <div className="box">
                    <MagnifyingGlass size={23} />
                    <textarea
                      rows={advanced || text.includes("\n") ? 3 : 1}
                      value={text}
                      onChange={(e) => input(e.target.value)}
                      aria-label="Consulta"
                      placeholder={
                        advanced
                          ? "Hasta cinco consultas o doce URL, una por línea"
                          : "Busca un tema o pega una URL por línea"
                      }
                      onKeyDown={(e) => {
                        if (
                          e.key === "Enter" &&
                          (!advanced || e.ctrlKey || e.metaKey)
                        ) {
                          e.preventDefault();
                          form.current.requestSubmit();
                        }
                      }}
                    />
                    <button
                      className="primary"
                      disabled={!text.trim() || !!busy}
                    >
                      {advanced ? "Investigar" : "Buscar"}
                      <ArrowRight />
                    </button>
                  </div>
                  <div className="control">
                    {kinds.map(([id, label, Icon]) => (
                      <button
                        key={id}
                        type="button"
                        aria-pressed={source === id}
                        onClick={() => mode(id)}
                      >
                        <Icon />
                        {label}
                      </button>
                    ))}
                    <button
                      className="push"
                      type="button"
                      aria-pressed={advanced}
                      onClick={() => {
                        if (advanced) input(text.split("\n")[0]);
                        depth(!advanced);
                      }}
                    >
                      <Binoculars />
                      Contrastar
                    </button>
                    <button
                      type="button"
                      aria-expanded={filter}
                      onClick={() => toggle(!filter)}
                    >
                      <SlidersHorizontal />
                      Filtros
                    </button>
                  </div>
                  {advanced && (
                    <>
                      <p>
                        La búsqueda muestra hasta seis resultados. Si pegas enlaces,
                        se buscan las demás líneas en esas páginas. Puedes incluir
                        enlaces de esas páginas hasta sumar doce fuentes. Pulsa Ctrl + Intro para investigar.
                      </p>
                      {data?.pages?.length>0&&<RecallReadings
                        key={JSON.stringify([text,data.pages.map(p=>p.snapshot)])}
                        data={data} apply={p=>{
                          form.current.elements.passage_queries.value=(p.passage_queries||[]).join("\n");
                          input(p.queries.join("\n"));
                          warn("");
                        }}/>}
                      {data?.pages?.length>0&&<FollowReading
                        key={JSON.stringify([text,data.pages.map(p=>[p.snapshot,p.passages?.map(q=>q.start)])])}
                        data={data} apply={p=>{
                          form.current.elements.passage_queries.value=(p.passage_queries||[]).join("\n");
                          input(p.queries.join("\n"));
                          warn("");
                        }}/>}
                      <ResearchPlan key={text} question={text} apply={p=>{
                        form.current.elements.passage_queries.value=(p.passage_queries||[]).join("\n");
                        input(p.queries.join("\n"));
                        warn("");
                      }}/>
                      <label>Frases para localizar en las fuentes (opcional)
                        <textarea name="passage_queries" rows={2} placeholder="Hasta cinco, una por línea. Se buscan solo en el texto leído."/>
                      </label>
                      <label>Referencias para leer antes de los resultados (opcional)
                        <textarea name="seed_urls" rows={2} placeholder="Hasta cinco URL HTTPS públicas, una por línea. Cuentan para el límite de lectura."/>
                      </label>
                      <label className="runbar">
                        Páginas que comprobar al buscar
                        <select name="read_budget" defaultValue="6">
                          <option value="6">Hasta 6</option>
                          <option value="9">Hasta 9 si faltan coincidencias</option>
                          <option value="12">Hasta 12 si faltan coincidencias</option>
                        </select>
                      </label>
                      <label className="runbar">
                        Lecturas prioritarias de uno o dos dominios preferidos
                        <select name="preferred_reads" defaultValue="0" onChange={event=>{if(event.target.value!=="0")toggle(true);}}>
                          <option value="0">Orden habitual</option>
                          <option value="2">Hasta 2 páginas en total</option>
                          <option value="3">Hasta 3 páginas en total</option>
                        </select>
                      </label>
                      <label className="runbar">
                        Con enlaces y consultas, seguir páginas del mismo sitio
                        <select name="follow_links" defaultValue="0">
                          <option value="0">Solo los enlaces pegados</option>
                          {[1,2,3,4,5,6].map(n=><option key={n} value={n}>Hasta {n} más</option>)}
                        </select>
                      </label>
                      <label className="runbar"><input type="checkbox" name="cover_queries"/>Priorizar consultas sin coincidencias al buscar</label>
                      <label className="runbar"><input type="checkbox" name="prefer_open_pdf"/>En Estudios, priorizar documentos abiertos y cotejar el título</label>
                      <label className="runbar"><input type="checkbox" name="resolve_doi"/>Leer destinos DOI si la página declara el mismo identificador</label>
                      <div className="publicationDates">
                        <label>Publicado desde<input type="date" name="published_from"/></label>
                        <label>Publicado hasta<input type="date" name="published_through"/></label>
                      </div>
                      <p>Fechas opcionales e inclusivas. Si eliges alguna, solo se extraerán citas cuando la página declare una fecha de publicación compatible.</p>
                      <label className="runbar">
                        Contexto de lectura
                        <select name="context_chars" defaultValue="0">
                          <option value="0">Con vista previa</option>
                          <option value="960">Citas · 960 caracteres</option>
                          <option value="2400">Citas · 2.400 caracteres</option>
                          <option value="6000">Citas · 6.000 caracteres</option>
                        </select>
                      </label>
                    </>
                  )}
                  {filter && (
                    <div className="filters">
                      <label>
                        Excluir
                        <input
                          name="exclude"
                          placeholder="Palabras separadas por comas"
                        />
                      </label>
                      <label>
                        Antigüedad
                        <select name="days">
                          <option value="0">Cualquiera</option>
                          {[
                            [1, "Un día"],
                            [7, "Una semana"],
                            [30, "Un mes"],
                            [365, "Un año"],
                          ].map(([n, l]) => (
                            <option key={n} value={n}>
                              {l}
                            </option>
                          ))}
                        </select>
                      </label>
                      <label className="check">
                        <input type="checkbox" name="fresh" />
                        Omitir caché
                      </label>
                      {!advanced && source === "images" && <>
                        <label>Ancho mínimo (px)<input type="number" min="0" max="100000" name="min_width" /></label>
                        <label>Alto mínimo (px)<input type="number" min="0" max="100000" name="min_height" /></label>
                        <label>Licencia exacta<input name="image_license" placeholder="CC BY-SA 4.0" maxLength="80" /></label>
                      </>}
                      <label className="check">
                        <input type="checkbox" name="markdown" />
                        Leer enlaces en Markdown
                      </label>
                      <SearchOptions />
                    </div>
                  )}
                </form>
                <Commerce api={api} />
              </section>
            ) : (
              <div className="intro sub">
                <Contours />
                <div className="eyebrow">{collection.toUpperCase()}</div>
                <h1>
                  {tab === "watch" ? "Páginas vigiladas" : "Fuentes guardadas"}
                </h1>
              </div>
            )}
            {err && (
              <div role="alert">
                <WarningCircle />
                {err}
                <button onClick={() => warn("")} aria-label="Cerrar aviso">
                  <X />
                </button>
              </div>
            )}
            {busy && (
              <div className="loading" role="status">
                {busy}…
                <button
                  onClick={() => {
                    counter.current++;
                    wait("");
                  }}
                >
                  Dejar de esperar
                </button>
              </div>
            )}
            {home ? (
              <div className="start">
                <section>
                  <h2>{library.length ? "Últimas fuentes" : "Para empezar"}</h2>
                  {library.length
                    ? library.slice(0, 4).map((c) => (
                        <Source
                          key={c.id}
                          h={c}
                          onPick={() => {
                            setTab("library");
                            clear();
                            pick(c);
                            run(
                              "Abriendo fuente",
                              () => act("get", { id: c.id }),
                              apply,
                            );
                          }}
                        />
                      ))
                    : [
                        ["web", "Cartografía histórica de España", "Web"],
                        ["papers", "Migración de las aves", "Estudios"],
                        ["code", "Open source browser automation", "Código"],
                      ].map(([k, q, t]) => (
                        <button
                          key={k}
                          className="sample"
                          onClick={() => {
                            input(q);
                            mode(k);
                            form.current.querySelector("textarea").focus();
                          }}
                        >
                          <span>{t}</span>
                          {q}
                          <ArrowRight />
                        </button>
                      ))}
                </section>
                <aside>
                  <h2>Actividad</h2>
                  <dl>
                    {[
                      ["Fuentes guardadas", library.length],
                      ["Cambios sin leer", alert],
                      ["Consultas del motor", status.queries ?? "—"],
                      ["Respuestas reutilizadas", status.cache_hits ?? "—"],
                      ["Capturas en memoria",status.archive?status.archive.count+" / "+status.archive.max_count:"—"],
                    ].map(([k, v]) => (
                      <div key={k}>
                        <dt>{k}</dt>
                        <dd>{v}</dd>
                      </div>
                    ))}
                  </dl>
                </aside>
              </div>
            ) : (
              <div className="desk">
                <section className="results">
                  <div className="toolbar">
                    <h2>
                      {visible.length}{" "}
                      {visible.length === 1 ? "fuente" : "fuentes"}
                    </h2>
                    {tab === "search" && data?.cached && <small>Caché</small>}
                    <button
                      title="Exportar fuentes en Markdown"
                      aria-label="Exportar fuentes"
                      disabled={!exportable.length}
                      onClick={exportSources}
                    >
                      <FileArrowDown size={20} />
                    </button>
                  </div>
                  <input
                    type="search"
                    value={terms}
                    onChange={(e) => find(e.target.value)}
                    placeholder="Filtrar por título o dominio"
                    aria-label="Filtrar resultados"
                  />
                  {tab === "search" && data?.context && (
                    <details className="contextBreakdown">
                      <summary>
                        Citas · {data.context.used_chars} de{" "}
                        {data.context.limit_chars} caracteres
                      </summary>
                      <p>
                        Se incluyen pasajes completos. Los textos parciales son
                        indicios. El límite excluye los metadatos.
                      </p>
                      {data.context.questions.map((q) => (
                        <p key={q.index}>
                          <strong>{data.queries[q.index - 1]}</strong>
                          <br />
                          {q.selected} de {q.available} pasajes ·{" "}
                          {q.full_selected} coincidencias completas incluidas
                        </p>
                      ))}
                      <p>
                        Pasajes omitidos por espacio · {data.context.omitted}
                      </p>
                    </details>
                  )}
                  {tab === "search" && data?.domainRules && <p className="providers">
                    {[data.domainRules.include_domains?.length && inLang("Solo · ")+data.domainRules.include_domains.join(", "),
                      data.domainRules.exclude_domains?.length && inLang("Excluidos · ")+data.domainRules.exclude_domains.join(", ")]
                      .filter(Boolean).join(" · ")}
                  </p>}
                  {tab==="search"&&data?.search_queries&&<p className="providers" style={{overflowWrap:"anywhere"}}>
                    Búsquedas · {data.search_queries.join(" / ")}<br/>Frases en las fuentes · {data.queries.join(" / ")}
                  </p>}
                  {tab === "search" && data?.selection && (
                    <details className="providers" style={{overflowWrap:"anywhere"}}>
                      <summary>Comprobación inicial · {data.selection.matched_pages} seleccionadas con coincidencias completas de {data.selection.attempts.length} fuentes</summary>
                      <p>{{target:"Objetivo alcanzado",budget:"Límite de páginas alcanzado",exhausted:"Sin más resultados",cancelled:"Lectura interrumpida"}[data.selection.stop_reason]} · antes de recortar citas</p>
                      <ol>{data.selection.query_ranks?.map((ranks,i)=><li key={i}>
                        {data.queries[i]} · {ranks.length?inLang("Resultados ")+ranks.join(", "):"Sin coincidencia completa"}
                      </li>)}</ol>
                      <ol>{data.selection.attempts.map((a,i)=><li key={i}>
                        {a.preferred_pick?inLang("Prioritaria ")+a.preferred_pick+" · ":""}{a.selected_rank?inLang("Resultado ")+a.selected_rank:"Descartada"} · {a.query_indices.length?inLang("Coincide con consulta ")+a.query_indices.join(", "):a.partial_indices?.length?"Coincidencia parcial":a.state==="readable"?"Sin pasajes":a.state} · {a.url}
                      </li>)}</ol>
                    </details>
                  )}
                  {tab === "search" && data?.publication_window && <p className="providers">{data.publication_window.states.readable||0} de {data.pages.length} fuentes con publicación dentro del periodo · {data.publication_window.from||"…"} – {data.publication_window.through||"…"}</p>}
                  {tab === "search" && data?.states && (
                    <p className="providers">
                      {data.pages.length} fuentes{data.hits.some(h=>h.via) ? " · "+data.hits.filter(h=>h.via).length+inLang(" enlazadas") : " directas"} · {data.states.readable||0} leídas
                      {data.states.blocked ? " · "+data.states.blocked+inLang(" con acceso limitado") : ""}
                    </p>
                  )}
                  {tab === "search" && data?.engines?.length > 0 && (
                    <p className="providers">
                      Motores · {data.engines.join(" · ")}
                    </p>
                  )}
                  {tab === "search" &&
                    Object.keys(data?.errors || {}).length > 0 && (
                      <details>
                        <summary>Algunos motores no respondieron</summary>
                        {Object.entries(data.errors).map(([k, v]) => (
                          <p key={k}>
                            {k} · {v}
                          </p>
                        ))}
                      </details>
                    )}
                  {!visible.length && (
                    <p>
                      {terms
                        ? "Prueba otro filtro."
                        : tab === "search"
                          ? "No hay resultados utilizables. Prueba otra consulta o fuente."
                          : tab === "watch"
                            ? "Abre una fuente guardada y elige una frecuencia de revisión."
                            : "Guarda una fuente desde Explorar para leerla aquí."}
                    </p>
                  )}
                  {visible.map((h) => {
                    const state =
                      h.last_attempt ||
                      data?.pages?.find((p) => p.url === h.url)?.state;
                    return (
                      <Source
                        key={h.url}
                        h={h}
                        active={h.url === item?.url}
                        onPick={() => select(h)}
                      >
                        {state && (
                          <span className={"tag " + state}>{tags[state]}</span>
                        )}
                      </Source>
                    );
                  })}
                </section>
                <article>
                  {!item ? (
                    <div className="idle">
                      <Newspaper size={54} weight="duotone" />
                      <h2>Lectura de fuentes</h2>
                      <p>
                        Elige un resultado para comprobar el enlace, leer la
                        página y comparar sus versiones.
                      </p>
                    </div>
                  ) : (
                    <>
                      <div className="tools">
                        <button onClick={clear}>
                          <ArrowLeft />
                          Volver
                        </button>
                        <button
                          className="push"
                          disabled={!!busy}
                          onClick={() => refresh()}
                          title="Actualizar"
                        >
                          <ArrowsClockwise />
                          Revisar
                        </button>
                        <button
                          disabled={!!busy}
                          onClick={() => refresh("browser")}
                          title="Leer con el navegador del Hub"
                        >
                          <Browser />
                          Renderizar
                        </button>
                        {item.url.startsWith("https://") && (
                          <button
                            onClick={() => setLive(item.url)}
                            disabled={!!busy}
                          >
                            <CompassRose /> Navegar
                          </button>
                        )}
                        <button disabled={filtered && (state!=="readable"||!!busy)}
                          onClick={async () => {
                            try {
                              await navigator.clipboard.writeText(cite(item));
                              copied(true);
                            } catch {
                              warn("No se pudo copiar.");
                            }
                          }}
                        >
                          {copy === true ? <Check /> : <Copy />}
                          {copy === true ? "Copiada" : "Citar"}
                        </button>
                        {!saved && (filtered||view?.section_id) && state==="readable" && view?.snapshot && (
                          <button disabled={!!busy || copy==="library"} onClick={()=>run("Guardando enlace",()=>act("save",{title:item.title,url:item.url,revision:view.snapshot}),()=>copied("library"))}>
                            <BookmarkSimple />{copy==="library"?"Enlace guardado":"Guardar enlace"}
                          </button>
                        )}
                        {!saved && !filtered && !view?.section_id && (
                          <button
                            className="primary"
                            disabled={!!busy}
                            onClick={() =>
                              change("save", {
                                title: item.title,
                                url: item.url,
                              })
                            }
                          >
                            <BookmarkSimple />
                            Guardar
                          </button>
                        )}
                      </div>
                      <div className="paper">
                        <a
                          href={item.url}
                          target="_blank"
                          rel="noopener noreferrer"
                        >
                          {hostname(item.url)} <ArrowUpRight />
                        </a>
                        <h2>{view?.title || item.title}</h2>
                        {item.via && <p className="providers">Enlace de la fuente {item.via.parent_rank} · consulta {item.via.query_index} · {item.via.anchor}</p>}
                        {item.open_pdf && <p className="providers">
                          Documento abierto según {item.open_pdf.index} · {[item.open_pdf.version,item.open_pdf.license,item.doi].filter(Boolean).join(" · ")}
                          <br/>{view?.matched_paper_title?inLang("Título cotejado en la página ")+view.title_page:"Título sin confirmar"}
                        </p>}
                        {dateWindow && <p className="caution">
                          {state==="readable"?"Publicación dentro del periodo.":"Fuente excluida de las citas."} {dateWindow.from||"…"} – {dateWindow.through||"…"}
                        </p>}
                        {item.trackParent && <button onClick={()=>{
                          const parent=item.trackParent;
                          clear();pick(parent.item);read(parent.view);
                        }}><ArrowLeft/> Página del medio</button>}
                        {!dateWindow && tab==="search" && !saved && !!view?.tracks?.length && <Tracks
                          key={view.snapshot} tracks={view.tracks} busy={!!busy}
                          open={tr=>{
                            const trackParent={item,view};
                            clear();pick({url:tr.url,title:tr.label||tr.kind,trackParent});
                            run("Leyendo pista",()=>api("read",{url:tr.url,tier:"http",...data?.domainRules}),read);
                          }}
                        />}
                        {view?.publication && <details className="dateClaims">
                          <summary>Publicación · {view.publication.published_conflict?"Fechas contradictorias":view.publication.published||"Sin confirmar"}
                            {view.publication.modified && inLang(" · Actualizada ")+view.publication.modified}
                          </summary>
                          {view.publication.partial && <p>Lectura parcial de metadatos.</p>}
                          {view.publication.modified_conflict && <p>Las fechas de modificación difieren.</p>}
                          {view.publication.signals?.map((s,i)=><div key={i}>{s.source} · {s.value}</div>)}
                        </details>}
                        {item.news && <p className="caution">
                          {["unresolved","lookup_failed"].includes(item.news.match) ? "Sin enlace directo comprobado." : "Comprueba el artículo y su fecha en el medio."}{" "}
                          <a href={item.news.feed_url} target="_blank" rel="noopener noreferrer">Ver entrada del índice ↗</a>
                        </p>}
                        {item.video && <section>
                          <VideoLabel video={item.video} />
                          <p>La ficha identifica la grabación. Para citar su contenido, comprueba el vídeo o su transcripción.</p>
                        </section>}
                        {item.media && (
                          <figure className="mediaDetails">
                            {item.media.thumbnail && (
                              <img key={item.media.thumbnail} src={item.media.thumbnail} alt={item.title}
                                referrerPolicy="no-referrer" onError={e => {e.currentTarget.hidden = true}} />
                            )}
                            <figcaption>
                              {item.media.creator || "Autor sin identificar"} · {item.media.provider}
                              <br />
                              <a href={item.media.url} target="_blank" rel="noopener noreferrer">
                                Original {item.media.width && item.media.height ? item.media.width+" × "+item.media.height : ""} ↗
                              </a>{" · "}
                              {item.media.license_url ?
                                <a href={item.media.license_url} target="_blank" rel="noopener noreferrer">{item.media.license || "Licencia"} ↗</a>
                                : item.media.license || "Sin licencia indicada"}
                              <br />Comprueba la atribución y las condiciones en la página de origen antes de reutilizar la imagen.
                            </figcaption>
                          </figure>
                        )}
                        {saved && (
                          <div className="watch">
                            <label>
                              Revisar
                              <select
                                aria-label="Frecuencia"
                                disabled={!!busy}
                                value={saved.minutes}
                                onChange={(e) =>
                                  change("watch", {
                                    minutes: Number(e.target.value),
                                  })
                                }
                              >
                                {[
                                  [0, "Manualmente"],
                                  [15, "Cada 15 min"],
                                  [60, "Cada hora"],
                                  [360, "Cada 6 h"],
                                  [1440, "Cada día"],
                                ].map(([n, l]) => (
                                  <option key={n} value={n}>
                                    {l}
                                  </option>
                                ))}
                                {![0, 15, 60, 360, 1440].includes(
                                  saved.minutes,
                                ) && (
                                  <option value={saved.minutes}>
                                    {saved.minutes} min
                                  </option>
                                )}
                              </select>
                            </label>
                            {!!saved.versions?.length && (
                              <label>
                                Versión
                                <select
                                  aria-label="Versión"
                                  value={version}
                                  onChange={(e) => rev(Number(e.target.value))}
                                >
                                  {saved.versions.map((v, i) => (
                                    <option key={i} value={i}>
                                      {stamp(v.at)}
                                    </option>
                                  ))}
                                </select>
                              </label>
                            )}
                            {saved.unread && (
                              <button onClick={() => change("seen")}>
                                Marcar leído
                              </button>
                            )}
                          </div>
                        )}
                        {saved?.last_attempt &&
                          saved.last_attempt !== state && (
                            <p role="alert">
                              Último intento · {tags[saved.last_attempt]}. Se
                              conserva la lectura anterior.
                            </p>
                          )}
                        {view && (
                          <>
                            <div className="meta">
                              <span className={"tag " + state}>
                                {tags[state]}
                              </span>{" "}
                              {view.status || ""} {view.tier} · {stamp(view.at)}
                            </div>
                            {view.reader==="figure"&&view.image&&<>
                              <img src={"data:image/jpeg;base64,"+view.image} style={{maxWidth:"100%"}} alt={view.title||"Figura capturada"}/>
                              <small style={{overflowWrap:"anywhere"}}>Captura · SHA-256 {view.image_sha256}</small>
                              <p>Comprueba la imagen y las etiquetas del documento. Puedes guardarla en un expediente para analizar el gráfico.</p>
                            </>}
                            {view.resolved_doi && <p>DOI declarado por el destino · {view.resolved_doi}</p>}
                            {state === "redirect" && (
                              <p className="caution">
                                El destino ha cambiado. Comprueba que sea la
                                misma ficha antes de usarla como referencia.
                              </p>
                            )}
                            {!view.section_id && view.final_url && view.final_url !== item.url && (
                              <a
                                href={view.final_url}
                                target="_blank"
                                rel="noopener noreferrer"
                              >
                                {view.final_url} <ArrowUpRight />
                              </a>
                            )}
                            {view.error && <p>{view.error}</p>}
                            {view.section_id&&<p style={{overflowWrap:"anywhere"}}>Sección HTML · #{view.section_id}</p>}
                            {tab==="search"&&!dateWindow&&!saved&&!item.open_pdf&&!view.resolved_doi&&view.url?.startsWith("https://")&&<SectionReader key={view.url} view={view}
                              open={url=>run("Leyendo sección",()=>api("read",{url,value:"section",...sourceRules}),p=>{
                                if(!p.section_id||p.url!==url||p.state!=="readable") throw Error("No se pudo verificar la sección.");
                                pick({...item,url:p.url,title:p.title||item.title});
                                copied(false);
                                read(p);
                              })}/>}
                            {view.url?.startsWith("https://")&&(!view.table||view.snapshot)&&
                              <TableReader key={view.url+"-"+view.snapshot} view={view} rules={sourceRules}
                                openCapture={(value,target)=>run("Leyendo tabla",()=>api("table",{url:view.url,value,target,...sourceRules}),v=>read(v.capture))}/>}

                            {(view.added || view.removed) && (
                              <details open>
                                <summary>
                                  Cambios desde la versión anterior
                                </summary>
                                {view.added?.map((s) => (
                                  <ins key={s}>{s}</ins>
                                ))}
                                {view.removed?.map((s) => (
                                  <del key={s}>{s}</del>
                                ))}
                              </details>
                            )}
                          </>
                        )}
                        {saved && (
                          <details>
                            <summary>Notas de esta fuente</summary>
                            <textarea
                              rows={3}
                              value={note}
                              onChange={(e) => edit(e.target.value)}
                              aria-label="Notas"
                            />
                            <button
                              disabled={saved.note === note || !!busy}
                              onClick={() => change("note", { note })}
                            >
                              Guardar nota
                            </button>
                          </details>
                        )}
                        {view?.snapshot && (
                          <>
                            {view.document_format==="pdf" && view.units?.length>0 &&
                              <details key={view.snapshot}>
                                <summary>Ver página del PDF</summary>
                                <DocumentPage key={view.passages?.find(x=>x.page)?.page||0} view={view} rules={sourceRules}/>
                              </details>}
                            <div className="runbar">
                              <button
                                onClick={() => {
                                  seedCase({
                                    ...view,
                                    query:
                                      view.query || data?.queries?.join("\n"),
                                  });
                                  go("cases");
                                }}
                              >
                                <FolderOpen />
                                Guardar en expediente
                              </button>
                              <small>
                                {view.format==="markdown" && "Markdown · "}
                                {view.reader}{" "}
                                {view.units?.length
                                  ? view.units.length + inLang(" secciones · ")
                                  : ""}
                                {view.text_length} caracteres
                                {view.source_truncated
                                  ? " · Lectura parcial"
                                  : ""}
                              </small>
                            </div>
                            <form
                              className="box"
                              onSubmit={(e) => {
                                e.preventDefault();
                                const f = new FormData(e.target),
                                  q = f.get("phrase").trim();
                                if (q) locatePhrase(q,f.has("exact"));
                              }}
                            >
                              <input
                                required
                                name="phrase"
                                aria-label="Buscar en la lectura"
                                placeholder="Buscar en la lectura"
                              />
                              <label className="check">
                                <input type="checkbox" name="exact" />
                                Exacta
                              </label>
                              <button disabled={!!busy}>Localizar</button>
                            </form>
                            {occurrence?.index>0 && <div className="runbar">
                              <button disabled={!!busy||occurrence.index<=1}
                                onClick={()=>locatePhrase(view.query,true,occurrence.index-1)}>Anterior</button>
                              <span role="status">Aparición {occurrence.index} de {occurrence.total}{view.source_truncated?" · lectura parcial":""}</span>
                              <button disabled={!!busy||occurrence.index>=occurrence.total}
                                onClick={()=>locatePhrase(view.query,true,occurrence.index+1)}>Siguiente</button>
                            </div>}
                            {view.coverage
                              ?.filter((c) => c.match === "none")
                              .map((c) => (
                                <p key={c.query_index}>
                                  Sin coincidencia en el texto leído ·{" "}
                                  {view.query ||
                                    data?.queries?.[c.query_index - 1]}
                                </p>
                              ))}
                          </>
                        )}
                        {view?.snapshot &&
                          view.excerpt &&
                          data?.context &&
                          !view.text && (
                            <div className="runbar">
                              <button
                                className="primary"
                                onClick={() =>
                                  run(
                                    "Recuperando lectura",
                                    () =>
                                      api("read", {
                                        url: view.url,
                                        revision: view.snapshot, ...sourceRules,
                                        text_offset: Math.max(
                                          0,
                                          (view.passages?.[0]?.start || 0) -
                                            200,
                                        ),
                                      }),
                                    (p) =>
                                      read({
                                        ...p,
                                        coverage: view.coverage,
                                        passages: view.passages,
                                        query: view.query, occurrence:view.occurrence,
                                      }),
                                  )
                                }
                              >
                                Abrir lectura guardada
                              </button>
                              {view.coverage?.filter((c) => c.match !== "none")
                                .length > (view.passages?.length || 0) && (
                                <small>
                                  Hay pasajes fuera del límite. Usa Localizar
                                  para verlos.
                                </small>
                              )}
                            </div>
                          )}
                        {view?.snapshot && view.text_length>0 && (
                          <button disabled={!!busy} onClick={()=>run("Verificando la copia",()=>sourceFile(view,sourceRules),downloadSource)}>
                            <FileArrowDown /> Descargar {view.format==="markdown"?"Markdown":"texto"}{view.source_truncated?" parcial":""}
                          </button>
                        )}
                        {view?.warning && <p>{view.warning}</p>}
                        {view?.passages?.map((passage) => (
                          <section
                            className="passage"
                            key={passage.query_index}
                          >
                            <strong>
                              {view.query ||
                                data?.queries?.[passage.query_index - 1]}
                            </strong>
                            <blockquote>{highlightedText(passage)}</blockquote>
                            <footer>
                              <small>
                                {passage.match === "partial"
                                  ? "Coincidencia parcial · "
                                  : ""}
                                {passage.time_range && cueLabel(passage.time_range)+" · "}
                                {passage.page
                                  ? inLang("Pág. ") + passage.page + " · "
                                  : ""}
                                Caracteres {passage.start + 1}–{passage.end} de{" "}
                                {view.text_length}
                              </small>
                              <button
                                onClick={async () => {
                                  const ref =
                                    (passage.time_range ? cueLabel(passage.time_range)+" · " : "") +
                                    (passage.page
                                      ? inLang("Pág. ") + passage.page + " · "
                                      : "") +
                                    `${view.title || item.title} — ${view.section_id?view.url:view.final_url}\n[${passage.start}, ${passage.end}) · SHA-256 ${view.text_sha256}` +
                                    (passage.time_range && view.caption_sha256 ? "\nWebVTT · SHA-256 "+view.caption_sha256 : "") +
                                    (item.trackParent ? inLang("\nPágina del medio · ")+item.trackParent.view.final_url : "");
                                  try {
                                    await navigator.clipboard.writeText(
                                      `«${passage.text}»\n${ref}`,
                                    );
                                    copied(passage.query_index);
                                  } catch {
                                    warn("No se pudo copiar.");
                                  }
                                }}
                              >
                                <Copy />{" "}
                                {copy === passage.query_index
                                  ? "Pasaje copiado"
                                  : "Copiar pasaje"}
                              </button>
                            </footer>
                          </section>
                        ))}
                        {view?.text && view?.passages?.length > 0 && (
                          <strong>
                            Lectura desde el carácter{" "}
                            {(view.text_offset || 0) + 1}
                          </strong>
                        )}
                        {view?.text ? (
                          view.cues?.length ? <TimedText view={view}/> : <div className="story">{view.text}</div>
                        ) : (
                          item.snippet && (
                            <p>
                              <b>Extracto del buscador</b>
                              <br />
                              {item.snippet}
                            </p>
                          )
                        )}
                        {view?.next_text > 0 && (
                          <button
                            className="primary"
                            onClick={() =>
                              run(
                                "Leyendo",
                                () =>
                                  api("read", {
                                    url: view.url,
                                    revision: view.snapshot, ...sourceRules,
                                    text_offset: view.next_text,
                                  }),
                                (v) => {
                                  read({
                                    ...v,
                                    passages: view.passages,
                                    coverage: view.coverage,
                                    query: view.query, occurrence:view.occurrence,
                                  });
                                  requestAnimationFrame(() =>
                                    document
                                      .querySelector(".story")
                                      ?.scrollIntoView(),
                                  );
                                },
                              )
                            }
                          >
                            Seguir leyendo
                          </button>
                        )}
                        {view?.excerpt && !view.snapshot && !filtered && (
                          <button className="primary" onClick={() => refresh()}>
                            Ampliar lectura
                          </button>
                        )}
                        {view?.links?.length > 0 && (
                          <form className="box" onSubmit={explore}>
                            <input
                              name="explore"
                              required
                              aria-label="Explorar este sitio"
                              placeholder="Palabras en los enlaces del sitio"
                            />
                            <button disabled={!!busy}>Explorar enlaces</button>
                          </form>
                        )}
                        {item?.url && (!filtered || state==="readable") && (
                          <SiteMap
                            key={item.url}
                            url={item.url}
                            api={api}
                            run={run}
                            busy={!!busy}
                            select={select}
                            investigate={(h) => {
                              seedCase(h);
                              go("cases");
                            }}
                          />
                        )}
                        {view?.links?.length > 0 && (
                          <details>
                            <summary>
                              Enlaces de la página · {view.links.length}
                            </summary>
                            {view.links.map((h) => (
                              <a
                                className="out"
                                key={h.url}
                                href={h.url}
                                target="_blank"
                                rel="noopener noreferrer"
                              >
                                {h.title} <ArrowUpRight />
                              </a>
                            ))}
                          </details>
                        )}
                      </div>
                    </>
                  )}
                </article>
              </div>
            )}
          </>
        )}
      </main>
    </>
  );
}
createRoot(document.getElementById("root")).render(<App />);
