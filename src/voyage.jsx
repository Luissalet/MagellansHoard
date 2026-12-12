import React,{useEffect,useRef,useState} from "react"
import {X,ArrowLeft,ArrowRight,ArrowDown,ArrowUp,Plus,ArrowsClockwise,Article,Table} from "@phosphor-icons/react"
import "./voyage.css"

export function Voyage({url,api,done,keep}){
 const dialog=useRef(), sid=useRef(""), ended=useRef(false)
 const [state,set]=useState(null), [busy,wait]=useState(false),[error,warn]=useState(""),[controls,filter]=useState("")
 const close=session=>session&&api("browser",{op:"close",session}).catch(()=>{})
 useEffect(()=>{
  dialog.current.showModal()
  run("open",{url})
  return ()=>{ended.current=true;close(sid.current)}
 },[])
 async function run(op,args={}){
  if(busy)return
  wait(true);warn("")
  try{
   const next=await api("browser",{session:sid.current,op,image:true,...args})
   if(ended.current){close(next.session);return}
   sid.current=next.session
   set(next)
   if(op!=="observe")filter("")
  }catch(e){warn(e.message)}
  finally{wait(false)}
 }
 return <dialog ref={dialog} onCancel={done} aria-label="Navegación en vivo" className="voyage">
 <div className="helm">
  <button aria-label="Atrás" disabled={busy||!state} onClick={()=>run("back")}><ArrowLeft/></button>
  <button aria-label="Adelante" disabled={busy||!state} onClick={()=>run("forward")}><ArrowRight/></button>
  <button aria-label="Observar" disabled={busy||!state} onClick={()=>run("observe")}><ArrowsClockwise/></button>
  <strong title={state?.url||url}>{state?.title||"Navegación en vivo"}<small>{state?.url||url}</small></strong>
  {state&&<button className="primary" disabled={busy} onClick={()=>keep({url:state.url,title:state.title||state.url})}><Article/> Leer fuente</button>}
  <button aria-label="Cerrar navegación" onClick={done}><X/></button>
 </div>
 {busy&&<div role="status">Consultando la página…</div>}
 {error&&<div role="alert">{error}</div>}
 {state&&<>
 <div className="voyageTabs">
 {state.tabs.map(t=><React.Fragment key={t.id}>
  <button disabled={busy} aria-pressed={t.active} title={t.url} onClick={()=>run("switch",{value:t.id})}>{t.id} · {t.url.split("/")[2]||"Pestaña"}</button>
  {state.tabs.length>1&&<button disabled={busy} aria-label={"Cerrar pestaña "+t.id} onClick={()=>run("drop",{value:t.id})}><X/></button>}
 </React.Fragment>)}
 </div>
 <div className="voyageBody">
  <div className="deck">
   <img src={"data:image/jpeg;base64,"+state.image} alt="Captura de la página actual"/>
   <div className="helm">
    <button disabled={busy} onClick={()=>run("scroll",{value:"-675"})}><ArrowUp/> Subir</button>
    <button disabled={busy} onClick={()=>run("scroll")}><ArrowDown/> Bajar</button>
    <button disabled={busy} onClick={()=>run("extract")}><Table/> Extraer datos</button>
   </div>
   {state.data?<pre>{JSON.stringify(state.data,null,2)}</pre>:state.added&&<p><b>Texto nuevo</b> {state.added.slice(0,320)}</p>}
  </div>
  <div className="voyageTools">
   <form onSubmit={e=>{e.preventDefault();run("observe",{query:controls})}}>
    <input type="search" aria-label="Buscar controles" placeholder="Buscar enlaces o controles" value={controls} onChange={e=>filter(e.target.value)}/>
    <button disabled={busy}>Buscar</button>
   </form>
   <small>{state.total} controles · Sesión temporal</small>
   {state.items.map(i=><div key={i.ref} className="voyageRow">
    {i.editable?<form onSubmit={e=>{e.preventDefault();run("fill",{ref:i.ref,value:new FormData(e.target).get("value")})}}>
      <input name="value" placeholder={i.name||"Texto"} aria-label={i.name||"Texto"} autoComplete="off"/>
      <button disabled={busy}>Escribir</button>
      <button type="button" disabled={busy} onClick={()=>run("enter",{ref:i.ref})}>Intro</button>
    </form>:i.options?<select aria-label={i.name||"Opciones"} disabled={busy} defaultValue="" onChange={e=>run("select",{ref:i.ref,value:e.target.value})}><option disabled value="">{i.name||"Selecciona"}</option>{i.options.map((o,j)=><option key={j} value={o.value}>{o.name}</option>)}</select>:<>
     <button title={i.href} disabled={busy} onClick={()=>run("click",{ref:i.ref})}>{i.name||i.href||i.role}</button>
     {i.href&&<button aria-label="Abrir en otra pestaña" disabled={busy} onClick={()=>run("tab",{url:i.href})}><Plus/></button>}
    </>}
   </div>)}
   {state.offset>0&&<button disabled={busy} onClick={()=>run("observe",{query:controls,offset:state.offset-45})}>Anteriores</button>}
   {state.offset+45<state.total&&<button disabled={busy} onClick={()=>run("observe",{query:controls,offset:state.offset+45})}>Siguientes</button>}
  </div>
 </div>
 </>}
 </dialog>
}
