import { LOCALE } from "./lang.js";
import React, { useState } from "react";
import { MapPin, ArrowSquareOut } from "@phosphor-icons/react";
import "./places.css";

const format = (v, suffix="") => v == null ? "—" : v.toLocaleString(LOCALE) + suffix;
const weather = code => {
  if(code==null) return "Sin dato";
  if(code===0) return "Despejado";
  if(code===1) return "Poco nuboso";
  if(code===2) return "Nubes y claros";
  if(code===3) return "Cubierto";
  if([45,48].includes(code)) return "Niebla";
  if([51,53,55].includes(code)) return "Llovizna";
  if([56,57,66,67].includes(code)) return "Lluvia engelante";
  if([61,63,65].includes(code)) return "Lluvia";
  if([71,73,75,77,85,86].includes(code)) return "Nieve";
  if([80,81,82].includes(code)) return "Chubascos";
  if([95,96,99].includes(code)) return "Tormenta";
  return "WMO "+code;
};
function Source({url,children}) {
  return <a target="_blank" rel="noopener noreferrer" href={url}>{children} <ArrowSquareOut/></a>;
}
function Days({data}){
  const p=data.place, now=data.current;
  return <article className="forecast">
    <small>{[p.admin1,p.country,p.timezone].filter(Boolean).join(" · ")}</small>
    <h2>{p.name}</h2>
    <p>{data.local_time.slice(0,16).replace("T"," · ")} hora local
      {now && <> · {weather(now.weather_code)} · {format(now.temperature_c," °C")} a las {now.time.slice(11)}</>}
    </p>
    <div className="dayLine dayLabels"><span>Día</span><span>Previsión</span><span>Mín / máx</span><span>Precip.</span><span>Viento</span><span>Sol</span></div>
    {data.daily.map(d=><div key={d.date} className="dayLine">
      <strong>{new Date(d.date+"T12:00Z").toLocaleDateString(LOCALE,{weekday:"short",day:"numeric",month:"short",timeZone:"UTC"})}</strong>
      <span>{weather(d.weather_code)}</span>
      <span>{format(d.low_c,"°")} / {format(d.high_c,"°")}</span>
      <span>{format(d.precipitation_probability_max_pct," %")}</span>
      <span>{format(d.wind_max_kmh," km/h")}</span>
      <span>{d.sunrise?.slice(11)||"—"} – {d.sunset?.slice(11)||"—"}</span>
    </div>)}
    <p className="placeNote">Predicción en °C y hora local. Se muestran la mayor probabilidad horaria de precipitación, el viento máximo y las horas de salida y puesta de sol. El guion indica que falta el dato.</p>
    <Source url={data.forecast_url}>Datos de la previsión</Source>
  </article>
}
export function Places({api}){
  const [results,set]=useState(null), [data,show]=useState(null);
  const [busy,wait]=useState(false),[error,warn]=useState("");
  const [days,range]=useState(7);
  async function lookup(args) {
    wait(true);warn("");show(null);
    if(!args.place_id) set(null);
    try {
      const v=await api("places",args);
      if(args.place_id)show(v);else set(v);
    } catch(e){warn(e.message)} finally { wait(false); }
  }
  return <section className="placeDesk">
    <h1>Lugares y tiempo</h1>
    <p>Busca una localidad y elige el lugar para consultar su previsión. Usa solo nombres públicos.</p>
    <form onSubmit={e=>{ e.preventDefault();const f=new FormData(e.currentTarget);
      lookup({query:f.get("query"),country:f.get("country"),place_language:f.get("place_language")}); }}>
      <label>Localidad<input required disabled={busy} minLength="2" maxLength="90" name="query" placeholder="Lisboa"/></label>
      <label>País opcional<input name="country" disabled={busy} placeholder="PT" pattern="[a-zA-Z]{2}" maxLength="2"/></label>
      <label>Idioma del nombre<input name="place_language" disabled={busy} placeholder="Auto (ja, en…)" pattern="[a-zA-Z]{2}" maxLength="2" size="14"/></label>
      <button className="primary" disabled={busy}>Buscar lugares</button>
    </form>
    {busy&&<p role="status">Consultando…</p>}
    {error&&<p role="alert">{error}</p>}
    {results?.attempts?.length>0&&<p className="placeNote" style={{overflowWrap:"anywhere"}}>Consultas realizadas · {results.attempts.map(a=>a.name+" ("+a.language+")").join(" → ")}</p>}
    {results?.places.length===0&&<p role="status">Sin coincidencias. Comprueba el nombre y el país.</p>}
    {results?.places.length>0&&<div className="placeGrid">
      <div>
        <label>Previsión desde hoy
          <select disabled={busy} value={days} onChange={e=>{range(Number(e.target.value));show(null)}}>
            {[1,3,7,10,16].map(d=><option key={d} value={d}>{d} {d===1?"día":"días"}</option>)}
          </select>
        </label>
        {results.places.map(p=><button type="button" className="placeChoice" key={p.id} disabled={busy}
            aria-pressed={p.id===data?.place.id} onClick={()=>lookup({place_id:p.id,country:p.country_code,place_language:results.place_language,forecast_days:days})}>
          <MapPin/><span><strong>{p.name}</strong>
          <small>{[p.admin2,p.admin1,p.country].filter(Boolean).join(" · ")}</small>
          <small>{p.feature_code} · {p.latitude.toFixed(3)}, {p.longitude.toFixed(3)}</small></span>
        </button>)}
      </div>
      {data && <Days data={data}/>}
    </div>}
    <footer><Source url="https://open-meteo.com/">Open-Meteo</Source> · <Source url="https://www.geonames.org/">GeoNames</Source> · <Source url="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</Source>
    {results&&<> · <Source url={results.lookup_url}>Consulta al proveedor</Source></>}</footer>
  </section>
}
