import { inLang, LOCALE } from "./lang.js";
import { Broadcast } from "./follow";
import { Workbench } from "./workbench";
import { SiteTools, FileControl } from "./site";
import React, { useEffect, useRef, useState } from "react";
import {
  X,
  ArrowLeft,
  ArrowRight,
  ArrowDown,
  ArrowUp,
  Plus,
  ArrowsClockwise,
  Article,
  Table,
} from "@phosphor-icons/react";
import "./voyage.css";

function OptionPicker({item, page, run, busy, recording}) {
  const [picked, pick] = useState(null);
  useEffect(()=>{ if(!page) pick(null); },[page]);
  const selected = picked ?? page?.selected ?? [];
  const load = offset => run("options", {ref:item.ref,offset,revision:page?.revision});
  if (!page) return <button disabled={busy||recording} onClick={()=>load(0)}>
    {item.name||"Opciones"} · {item.option_count} opciones{item.multiple?" · selección múltiple":""}
  </button>;
  const choose = () => run("choose", {ref:item.ref,revision:page.revision,
    ...(selected.length ? {indices:selected} : {value:"clear"})});
  return <div className="optionPicker">
    <strong>{item.name||"Opciones"}</strong>
    <p>{page.offset+1}–{page.offset+page.rows.length} de {page.total} · {selected.length} seleccionadas</p>
    <div className="optionRows">
      {page.rows.map(o=><label key={o.index}>
        <input type={page.multiple?"checkbox":"radio"} checked={selected.includes(o.index)}
          disabled={busy||o.disabled||recording} onChange={event=>pick(!page.multiple?[o.index]:
            event.target.checked?[...selected,o.index]:selected.filter(i=>i!==o.index))}/>
        <span>{o.group&&o.group+" · "}{o.name||o.value||"(sin etiqueta)"}{o.truncated?"…":""} · {o.index}</span>
      </label>)}
    </div>
    <div>
      {page.offset>0&&<button disabled={busy} onClick={()=>load(Math.max(0,page.offset-32))}>Anteriores</button>}
      {page.next!=null&&<button disabled={busy} onClick={()=>load(page.next)}>Siguientes</button>}
      {page.multiple&&<button disabled={busy||recording} onClick={()=>pick([])}>Desmarcar todas</button>}
      <button disabled={busy||recording||picked===null||selected.length>64} onClick={choose}>Aplicar selección</button>
    </div>
    {selected.length>64&&<small>Elige hasta 64 opciones.</small>}
  </div>;
}

function LocateText({run,busy,result}) {
  const [query,edit]=useState(""), [exact,match]=useState(false);
  const current=result&&result.query===query.trim()&&result.exact===exact?result:null;
  function locate(index,revision){
    run("locate_text",{query:query.trim(),exact,index,revision});
  }
  return <details className="voyageWait" style={{overflowWrap:"anywhere"}}>
    <summary>Localizar texto en la página</summary>
    <form onSubmit={e=>{e.preventDefault();locate(1);}}>
      <input type="search" aria-label="Frase de la página" placeholder="Palabra o frase" maxLength={480}
        value={query} disabled={busy} onChange={e=>edit(e.target.value)} required/>
      <label><input type="checkbox" checked={exact} disabled={busy} onChange={e=>match(e.target.checked)}/> Distinguir mayúsculas</label>
      <button disabled={busy||!query.trim()}>Ir al texto</button>
    </form>
    {current&&<div role="status">
      {current.found?<><p>{current.index} de {current.total} · {current.visible?"Visible en el marco":"Fuera de vista u oculto"}</p>
        <p>{current.before}<mark>{current.match}</mark>{current.after}</p>
        <div className="runbar">
          <button type="button" disabled={busy||current.index<=1} onClick={()=>locate(current.index-1,current.revision)}>Anterior</button>
          <button type="button" disabled={busy||current.index>=current.total} onClick={()=>locate(current.index+1,current.revision)}>Siguiente</button>
        </div></>:<p>Sin coincidencias en el texto examinado.</p>}
    </div>}
  </details>;
}

function WaitFor({ run, busy, result }) {
  const [condition, choose] = useState("text");
  const needsRole = ["visible","hidden","enabled"].includes(condition);
  return (
    <details className="voyageWait">
      <summary>Esperar un cambio</summary>
      <form onSubmit={e => {
        e.preventDefault();
        const data = new FormData(e.currentTarget);
        run("wait", { condition, value: data.get("value"), exact: data.has("exact"),
          role: data.get("role") || undefined, timeout_ms: Number(data.get("seconds")) * 1000 });
      }}>
        <select aria-label="Condición de espera" value={condition} onChange={e=>choose(e.target.value)}>
          <option value="text">Texto visible</option>
          <option value="gone">Texto ausente</option>
          <option value="url">Dirección exacta</option>
          <option value="visible">Un control visible</option>
          <option value="enabled">Un control habilitado</option>
          <option value="hidden">Control ausente u oculto</option>
        </select>
        {needsRole && <select name="role" aria-label="Tipo de control">
          {Object.entries({button:"Botón", link:"Enlace", textbox:"Campo de texto", checkbox:"Casilla",
            combobox:"Desplegable", radio:"Opción", tab:"Pestaña", heading:"Encabezado",
            dialog:"Diálogo", searchbox:"Buscador", table:"Tabla", menuitem:"Elemento de menú",
            switch:"Interruptor", option:"Opción de lista", listbox:"Lista", slider:"Deslizador",
            spinbutton:"Campo numérico", row:"Fila", cell:"Celda", region:"Región"
          }).map(([role,label])=><option key={role} value={role}>{label}</option>)}
        </select>}
        <input key={condition} name="value" aria-label="Valor esperado" required
          type={condition==="url"?"url":"text"} maxLength={condition==="url"?4096:512}
          placeholder={needsRole?"Nombre accesible exacto":condition==="url"?"https://…":"Texto de la página"} />
        {!needsRole && condition!=="url" && <label><input type="checkbox" name="exact"/> Texto exacto</label>}
        <label>Máximo <input name="seconds" type="number" defaultValue="8" min="1" max="15" required/> s
          <button disabled={busy}>Esperar</button>
        </label>
      </form>
      {result && <p role="status">{({met:"Condición cumplida",timeout:"Tiempo agotado",changed:"Cambió durante la lectura"})[result.outcome]} · {result.elapsed_ms} ms
        {result.matches != null && inLang(" · Coincidencias visibles ")+result.matches}</p>}
    </details>
  );
}

export function Voyage({
  url,
  api,
  done,
  keep,
  session,
  workspace,
  recipe,
  scope,
  bundle,
}) {
  const dialog = useRef(),
    sid = useRef(session || ""),
    ended = useRef(false);
  const [state, set] = useState(null),
    [busy, wait] = useState(false),
    [error, warn] = useState(""),
    [controls, filter] = useState("");
  const [marks, draw] = useState(false),
    [point, aim] = useState(false),
    [mouse, mode] = useState("click"),
    [origin, anchor] = useState(null),
    [gesture, choose] = useState("hover");
  const [rec, record] = useState(null),
    [fields, edit] = useState("");
  const [interrupted, pause] = useState(false),
    [copied, savedCopy] = useState(false);
  const close = (id) =>
    id &&
    api("browser", { op: session ? "release" : "close", session: id }).catch(
      () => {},
    );
  async function save(e) {
    e.preventDefault();
    const f = new FormData(e.target);
    wait(true);
    try {
      await api("recipe", {
        op: "save",
        scope,
        title: f.get("title"),
        url: rec.url,
        steps: rec.steps.map((s, i) =>
          f.has("manual" + i)
            ? {
                op: "checkpoint",
                value: inLang("Completa el paso ") + (i + 1) + inLang(" en la página."),
                expect: f.get("expect" + i),
              }
            : {
                ...s,
                expect: f.get("expect" + i) || "",
              },
        ),
      });
      record(null);
    } catch (e) {
      warn(e.message);
    } finally {
      wait(false);
    }
  }
  useEffect(() => {
    dialog.current.showModal();
    if (workspace) run("workspace");
    else if (recipe) run("recipe");
    else if (session) run("handoff");
    else run("open", { url });
    return () => {
      ended.current = true;
      close(sid.current);
    };
  }, []);
  async function run(op, args = {}) {
    if (busy) return;
    wait(true);
    warn("");
    try {
      const next =
        op === "inspect" || op === "resume"
          ? await api("recipe", {
              op,
              id: recipe,
              session: sid.current,
              scope,
              image: true,
              ...args,
            })
          : op === "workspace"
            ? await api("workspace", {
                op: "restore",
                id: workspace,
                scope,
                image: true,
              })
            : op === "recipe"
              ? await api("recipe", {
                  op: "run",
                  id: recipe,
                  scope,
                  image: true,
                })
              : await api("browser", {
                  session: sid.current,
                  op,
                  image: true,
                  annotate: marks,
                  ...args,
                });
      if (ended.current) {
        close(next.session);
        return;
      }
      sid.current = next.session;
      aim(false);
      anchor(null);
      if (next.options_page) {
        set({...state,options_page:next.options_page});
        return;
      }
      if (op === "pause_recording" || op === "erase") {
        set({ ...state, recording: false, timeline: next.timeline || [] });
        return;
      }
      if (args.annotate !== undefined) draw(args.annotate);
      if (next.file) {
        const f = next.file,
          link = document.createElement("a");
        link.href = URL.createObjectURL(
          new Blob([Uint8Array.from(atob(f.base64), (c) => c.charCodeAt(0))], {
            type: f.mime,
          }),
        );
        link.download = f.name;
        link.click();
        setTimeout(() => URL.revokeObjectURL(link.href), 30000);
        delete f.base64;
      }
      if (next.observe_again) {
        warn(
          "La página cambió. Observa el resultado antes de repetir la acción.",
        );
        set({ ...state, ...next, site_tools: null, items: [] });
        return;
      }
      if (next.pdf) {
        const link = document.createElement("a");
        link.href = URL.createObjectURL(
          new Blob([Uint8Array.from(atob(next.pdf), (c) => c.charCodeAt(0))], {
            type: "application/pdf",
          }),
        );
        link.download = "magellan.pdf";
        link.click();
        setTimeout(() => URL.revokeObjectURL(link.href), 30000);
        delete next.pdf;
      }
      if (next.captures?.length) {
        bundle({ captures: next.captures, fields });
        return;
      }
      if (next.capture) {
        keep({ ...next.capture, ...(op==="figure"?{image:next.image}:{}), query: args.query });
        return;
      }
      if (recipe && ["recipe", "inspect", "resume"].includes(op))
        pause(!!next.recovery);
      if (next.reason && !next.recovery)
        warn(inLang("Paso ") + (next.stopped_at + 1) + inLang(" detenido · ") + next.reason);
      if (
        rec &&
        [
          "click",
          "fill",
          "type",
          "enter",
          "select",
          "scroll",
          "hover",
          "double",
          "key",
          "reveal",
        ].includes(op)
      ) {
        const i = state.items.find((i) => i.ref === args.ref);
        if ((args.ref && !i?.name) || rec.steps.length >= 12) {
          warn("Grabación interrumpida por falta de nombre o exceso de pasos.");
          record(null);
        } else
          record({
            ...rec,
            steps: [
              ...rec.steps,
              { op, name: i?.name, role: i?.role, value: args.value },
            ],
          });
      }
      set(next);
      if (next.control_terms) filter(next.control_terms);
      else if (op !== "observe") filter("");
    } catch (e) {
      warn(
        op === "resume" || op === "inspect"
          ? "No se ha podido confirmar el paso. Revisa la pestaña y el resultado esperado antes de continuar."
          : e.message,
      );
    } finally {
      wait(false);
    }
  }
  return (
    <dialog
      ref={dialog}
      onCancel={done}
      aria-label="Navegación en vivo"
      className="voyage"
    >
      <div className="helm">
        <button
          aria-label="Atrás"
          disabled={busy || !state || !!rec}
          onClick={() => run("back")}
        >
          <ArrowLeft />
        </button>
        <button
          aria-label="Adelante"
          disabled={busy || !state || !!rec}
          onClick={() => run("forward")}
        >
          <ArrowRight />
        </button>
        <button
          aria-label="Observar"
          disabled={busy || !state}
          onClick={() => run("observe")}
        >
          <ArrowsClockwise />
        </button>
        <strong title={state?.url || url}>
          {state?.title || "Navegación en vivo"}
          <small>{state?.url || url}</small>
        </strong>
        {state && (
          <button
            className="primary"
            disabled={busy || state.network?.testing}
            onClick={() => run("capture", { query: controls })}
          >
            <Article /> Leer fuente
          </button>
        )}
        <button
          aria-label={session ? "Devolver al agente" : "Cerrar navegación"}
          disabled={busy}
          onClick={done}
        >
          {session ? "Devolver al agente" : <X />}
        </button>
      </div>
      {busy && <div role="status">Consultando la página…</div>}
      {error && <div role="alert">{error}</div>}
      {state && (
        <>
          <div className="voyageTabs">
            {state.tabs.map((t) => (
              <React.Fragment key={t.id}>
                <button
                  disabled={busy || !!rec}
                  aria-pressed={t.active}
                  title={t.url}
                  onClick={() => run("switch", { value: t.id })}
                >
                  {t.id} · {t.url.split("/")[2] || "Pestaña"}
                </button>
                {state.tabs.length > 1 && (
                  <button
                    disabled={busy || !!rec}
                    aria-label={inLang("Cerrar pestaña ") + t.id}
                    onClick={() => run("drop", { value: t.id })}
                  >
                    <X />
                  </button>
                )}
              </React.Fragment>
            ))}
          </div>
          {state.network?.testing && (
            <div className="testNotice">
              Sesión de prueba ·{" "}
              {state.network.offline ? "Sin conexión" : "En línea"} · Evidencia
              desactivada
            </div>
          )}
          <div className="voyageBody">
            <div className="deck">
              {recipe && interrupted && (
                <section className="advanced">
                  {state.recovery && (
                    <>
                      <h3>Paso {state.stopped_at + 1} en pausa</h3>
                      <p>
                        {state.steps.length === 1
                          ? "1 paso anterior completado. "
                          : state.steps.length +
                            inLang(" pasos anteriores completados. ")}
                        {state.recovery.attempted
                          ? "La acción pudo surtir efecto. Comprueba el resultado antes de continuar."
                          : "La acción no se ha ejecutado."}
                      </p>
                      <p>
                        {state.recovery.step.name || state.recovery.step.value}{" "}
                        {state.recovery.step.expect && (
                          <>
                            {" "}
                            · Resultado esperado «{state.recovery.step.expect}»
                          </>
                        )}
                      </p>
                      {state.recovery.mode === "verify" && (
                        <button
                          disabled={busy}
                          onClick={() =>
                            run("resume", {
                              value: "verify",
                              revision: state.revision,
                            })
                          }
                        >
                          Comprobar sin repetir
                        </button>
                      )}
                      {state.recovery.mode === "replace" && (
                        <form
                          key={state.revision}
                          onSubmit={(e) => {
                            e.preventDefault();
                            run("resume", {
                              value: "replace",
                              revision: state.revision,
                              ref: new FormData(e.target).get("ref"),
                            });
                          }}
                        >
                          <select
                            aria-label="Control de sustitución"
                            name="ref"
                            required
                          >
                            <option value="">Elige el control correcto</option>
                            {state.recovery.choices.map((i) => (
                              <option key={i.ref} value={i.ref}>
                                {i.name} ·{" "}
                                {{
                                  button: "botón",
                                  link: "enlace",
                                  text: "texto",
                                  search: "búsqueda",
                                  select: "lista",
                                  checkbox: "casilla",
                                  radio: "opción",
                                  textarea: "texto",
                                  tab: "pestaña",
                                  option: "opción",
                                }[i.role] || "control"}
                              </option>
                            ))}
                          </select>
                          <button disabled={busy}>Usar y comprobar</button>
                        </form>
                      )}
                      {state.recovery.mode === "inspect" && (
                        <p>
                          No se pudo verificar una alternativa. Continúa
                          manualmente en la pestaña.
                        </p>
                      )}
                    </>
                  )}
                  <button disabled={busy} onClick={() => run("inspect")}>
                    Revisar paso
                  </button>
                </section>
              )}
              {recipe && state.revised_steps && (
                <section className="advanced">
                  <h3>Recorrido corregido</h3>
                  <ol>
                    {state.revised_steps.map((s, i) => (
                      <li key={i}>
                        {[s.op, s.name, s.value, s.expect]
                          .filter(Boolean)
                          .join(" · ")}
                      </li>
                    ))}
                  </ol>
                  {copied ? (
                    <p role="status">
                      Copia guardada. Se conserva el original.
                    </p>
                  ) : (
                    <form
                      onSubmit={async (e) => {
                        e.preventDefault();
                        const title = new FormData(e.target).get("title");
                        wait(true);
                        try {
                          await api("recipe", {
                            op: "save",
                            scope,
                            title,
                            url: state.start_url,
                            steps: state.revised_steps,
                          });
                          savedCopy(true);
                        } catch (err) {
                          warn(err.message);
                        } finally {
                          wait(false);
                        }
                      }}
                    >
                      <input
                        required
                        name="title"
                        placeholder="Nombre de la copia"
                      />
                      <button disabled={busy}>Guardar como copia</button>
                    </form>
                  )}
                </section>
              )}
              {!session && !rec && (
                <Workbench
                  state={state}
                  api={api}
                  warn={warn}
                  busy={busy}
                  scope={scope}
                  run={run}
                />
              )}
              {!session && (
                <History state={state} api={api} run={run} busy={busy} />
              )}
              <details className="advanced">
                <summary>Dirección, marcos y gestos</summary>
                <div className="helm">
                  <select
                    aria-label="Tamaño de la vista"
                    disabled={busy || !!rec}
                    value={state.viewport?.width + "x" + state.viewport?.height}
                    onChange={(e) => {
                      const [x, y] = e.target.value.split("x").map(Number);
                      run("viewport", { x, y });
                    }}
                  >
                    {[
                      ...new Set([
                        "1280x840",
                        "390x844",
                        "820x1180",
                        "1440x900",
                        state.viewport?.width + "x" + state.viewport?.height,
                      ]),
                    ].map((size) => (
                      <option key={size} value={size}>
                        {size}
                      </option>
                    ))}
                  </select>
                  {!session && (
                    <button
                      disabled={busy || !!rec}
                      aria-pressed={!!state.tracing}
                      onClick={() =>
                        run("trace", {
                          value: state.tracing ? "clear" : "start",
                        })
                      }
                    >
                      {state.tracing
                        ? "Borrar traza"
                        : "Registrar red y consola"}
                    </button>
                  )}
                </div>
                {!session && (
                  <>
                    <div className="helm">
                      <button
                        disabled={busy || !!rec}
                        onClick={() =>
                          run("profile", {
                            value: state.profiling ? "stop" : "start",
                          })
                        }
                      >
                        {state.profiling
                          ? "Descargar perfil de CPU"
                          : "Medir CPU"}
                      </button>
                      {state.profiling && (
                        <button
                          disabled={busy}
                          onClick={() => run("profile", { value: "clear" })}
                        >
                          Descartar perfil
                        </button>
                      )}
                    </div>
                    {state.profiling && (
                      <p>
                        Reproduce el problema en esta pestaña. Se registran
                        hasta 30 segundos. El archivo incluye nombres de
                        funciones y orígenes.
                      </p>
                    )}
                    {state.cpu && (
                      <div className="cpuSummary">
                        <strong>
                          {state.cpu.samples} muestras en {state.cpu.elapsed_ms}{" "}
                          ms
                        </strong>
                        {state.cpu.file_omitted && (
                          <p>
                            El perfil supera 4 MiB. Repite con una grabación más
                            corta.
                          </p>
                        )}
                        <ol>
                          {state.cpu.hot.map((item, i) => (
                            <li key={i}>
                              {item.name} · {item.samples} muestras{" "}
                              {item.origin}
                            </li>
                          ))}
                        </ol>
                      </div>
                    )}
                  </>
                )}
                {state.tracing && (
                  <p>
                    Diagnóstico muestra las últimas 60 entradas, con rutas y
                    mensajes de consola de esta pestaña. Borra la traza al
                    terminar.
                  </p>
                )}
                <details>
                  <summary>Confirmar un diálogo previsto</summary>
                  <p>
                    Durante 30 segundos se aceptará un único diálogo si su
                    mensaje coincide exactamente. Los demás se descartan.
                  </p>
                  <form
                    onSubmit={(e) => {
                      e.preventDefault();
                      const f = new FormData(e.target);
                      run("dialog", {
                        expect: f.get("expect"),
                        value: f.get("answer"),
                      });
                    }}
                  >
                    <input
                      required
                      maxLength={240}
                      placeholder="Mensaje exacto"
                      name="expect"
                    />
                    <input
                      maxLength={240}
                      placeholder="Respuesta opcional"
                      name="answer"
                    />
                    <button disabled={busy || !!rec}>
                      Preparar confirmación
                    </button>
                  </form>
                  {state.armed && <small>Confirmación preparada</small>}
                </details>
                <form
                  key={state.url}
                  onSubmit={(e) => {
                    e.preventDefault();
                    run("navigate", { url: new FormData(e.target).get("url") });
                  }}
                >
                  <input
                    aria-label="Dirección HTTPS"
                    name="url"
                    type="url"
                    defaultValue={state.url}
                    required
                    disabled={busy || !!rec}
                  />
                  <button disabled={busy || !!rec}>Ir</button>
                  <button
                    type="button"
                    disabled={busy || !!rec}
                    onClick={() => run("reload")}
                  >
                    Recargar
                  </button>
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => run("pdf")}
                  >
                    Descargar PDF
                  </button>
                </form>
                {state.frames?.length > 1 && (
                  <select
                    aria-label="Marco activo"
                    disabled={busy || !!rec}
                    value={state.frame}
                    onChange={(e) => run("frame", { value: e.target.value })}
                  >
                    {state.frames.map((f) => (
                      <option key={f.id} value={f.id}>
                        {f.id === "top" ? "Página principal" : f.name || f.id} ·{" "}
                        {f.url}
                      </option>
                    ))}
                  </select>
                )}
                <form
                  key={state.revision}
                  onSubmit={(e) => {
                    e.preventDefault();
                    const f = new FormData(e.target);
                    run(gesture, {
                      ref: f.get("ref"),
                      value: f.get("value") || "",
                      target: f.get("target") || "",
                    });
                  }}
                >
                  <select
                    aria-label="Gesto"
                    value={gesture}
                    onChange={(e) => choose(e.target.value)}
                  >
                    <option value="hover">Pasar el cursor</option>
                    <option value="double">Doble clic</option>
                    <option value="reveal">Mostrar en pantalla</option>
                    <option value="key">Pulsar tecla</option>
                    {!rec && (
                      <option value="locator">Identificar control</option>
                    )}
                    {!rec && !state.testing && (
                      <option value="screenshot">
                        Descargar imagen del control
                      </option>
                    )}
                    {!rec && <option value="drag">Arrastrar</option>}
                  </select>
                  {["ref", ...(gesture === "drag" ? ["target"] : [])].map(
                    (name) => (
                      <select
                        key={name}
                        name={name}
                        required
                        aria-label={
                          name === "ref" ? "Control" : "Destino del arrastre"
                        }
                      >
                        <option value="">
                          {name === "ref" ? "Elegir control" : "Soltar en…"}
                        </option>
                        {state.items.map((i) => (
                          <option key={i.ref} value={i.ref}>
                            {i.label ? i.label + " · " : ""}
                            {i.focused?"Foco · ":""}{i.name || i.href || i.role}
                          </option>
                        ))}
                      </select>
                    ),
                  )}
                  {gesture === "key" && (
                    <select aria-label="Tecla" name="value">
                      {"Enter Space Tab Shift+Tab Escape ArrowUp ArrowDown ArrowLeft ArrowRight Home End PageUp PageDown Backspace Delete"
                        .split(" ")
                        .map((k) => (
                          <option key={k}>{k}</option>
                        ))}
                    </select>
                  )}
                  <button disabled={busy}>Aplicar</button>
                </form>
                {state.locator && (
                  <p role="status">
                    {state.locator.unique
                      ? inLang("Localizador único · ") +
                        state.locator.by +
                        " · " +
                        (state.locator.role || "") +
                        " " +
                        state.locator.name
                      : "No hay un localizador único para este control."}
                  </p>
                )}
                {!rec && !state.testing && (
                  <button
                    disabled={busy}
                    onClick={() => run("screenshot", { value: "page" })}
                  >
                    Descargar imagen de la página completa
                  </button>
                )}
              </details>
              <div className="helm">
                <button
                  aria-pressed={marks}
                  disabled={busy}
                  onClick={() =>
                    run("observe", { query: controls, annotate: !marks })
                  }
                >
                  Numerar controles
                </button>
                {!rec && (
                  <select
                    aria-label="Acción en la imagen"
                    disabled={busy}
                    value={mouse}
                    onChange={(e) => {
                      mode(e.target.value);
                      anchor(null);
                      aim(false);
                    }}
                  >
                    <option value="click">Clic</option>
                    <option value="move">Mover cursor</option>
                    <option value="double">Doble clic</option>
                    <option value="drag">Arrastrar</option>
                    <option value="up">Rueda hacia arriba</option>
                    <option value="down">Rueda hacia abajo</option>
                    {!state.testing && (
                      <option value="crop">Recortar imagen</option>
                    )}
                  </select>
                )}
                <button
                  aria-pressed={point}
                  disabled={busy || !!rec}
                  onClick={() => {
                    anchor(null);
                    aim(!point);
                  }}
                >
                  {point
                    ? "Cancelar selección"
                    : mouse === "click"
                      ? "Pulsar en la imagen"
                      : "Elegir punto"}
                </button>
                {point && (
                  <small>
                    {origin
                      ? inLang("Elige el segundo punto desde ") +
                        origin.x +
                        ", " +
                        origin.y +
                        "."
                      : "Elige un punto de la captura actual."}
                  </small>
                )}
              </div>
              <img
                className={point ? "aim" : ""}
                style={{
                  maxWidth: state.viewport?.width,
                  marginInline: "auto",
                }}
                onClick={(e) => {
                  if (!point || busy || rec) return;
                  const box = e.currentTarget.getBoundingClientRect();
                  const x = Math.floor(
                      ((state.viewport?.width || 1280) *
                        (e.clientX - box.x - 1)) /
                        (box.width - 2),
                    ),
                    y = Math.floor(
                      ((state.viewport?.height || 840) *
                        (e.clientY - box.y - 1)) /
                        (box.height - 2),
                    );
                  const revision = state.revision;
                  if (mouse === "drag" || mouse === "crop") {
                    if (!origin) {
                      anchor({ x, y });
                      return;
                    }
                    if (mouse === "crop")
                      run("screenshot", {
                        region: [
                          Math.min(x, origin.x),
                          Math.min(y, origin.y),
                          Math.max(x, origin.x),
                          Math.max(y, origin.y),
                        ],
                        revision,
                      });
                    else
                      run("point", {
                        ...origin,
                        value: "drag",
                        region: [x, y],
                        revision,
                      });
                  } else if (mouse === "up" || mouse === "down")
                    run("point", {
                      x,
                      y,
                      value: "wheel",
                      region: [0, mouse === "up" ? -500 : 500],
                      revision,
                    });
                  else run("point", { x, y, value: mouse, revision });
                }}
                src={"data:image/jpeg;base64," + state.image}
                alt="Captura de la página actual"
              />
              <div className="helm">
                <button
                  disabled={busy}
                  onClick={() => run("scroll", { value: "-675" })}
                >
                  <ArrowUp /> Subir
                </button>
                <button disabled={busy} onClick={() => run("scroll")}>
                  <ArrowDown /> Bajar
                </button>
                <button disabled={busy} onClick={() => run("extract")}>
                  <Table /> Extraer datos
                </button>
                <button disabled={busy || !!rec} onClick={() => run("tools")}>
                  Herramientas web
                </button>
                <button disabled={busy} onClick={() => run("accessibility")}>
                  Accesibilidad
                </button>
                <button disabled={busy} onClick={() => run("diagnose")}>
                  Diagnóstico
                </button>
                <button
                  disabled={busy || state.frame !== "top"}
                  onClick={() => {
                    aim(false);
                    anchor(null);
                    choose("hover");
                    record(rec ? null : { url: state.url, steps: [] });
                  }}
                >
                  {rec ? "Descartar" : "Grabar recorrido"}
                </button>
              </div>
              {rec && (
                <form className="recorder" onSubmit={save}>
                  <p>
                    Grabando · {rec.steps.length} de 12 pasos. Revisa los
                    valores antes de guardarlos en esta colección.
                  </p>
                  <input
                    required
                    name="title"
                    placeholder="Nombre del recorrido"
                  />
                  {rec.steps.map((s, i) => (
                    <div key={i}>
                      <label>
                        {[i + 1, s.op, s.name, s.value]
                          .filter(Boolean)
                          .join(" · ")}
                        <input
                          name={"expect" + i}
                          placeholder="Texto que debe aparecer después del paso"
                        />
                      </label>
                      <label>
                        <input
                          type="checkbox"
                          name={"manual" + i}
                          onChange={(e) => {
                            e.target.form.elements.namedItem(
                              "expect" + i,
                            ).required = e.target.checked;
                          }}
                        />{" "}
                        Esperar intervención manual en lugar de grabar la acción
                        y su valor
                      </label>
                    </div>
                  ))}
                  <button
                    className="primary"
                    disabled={busy || !rec.steps.length}
                  >
                    Guardar recorrido
                  </button>
                </form>
              )}
              {state.tabs.length > 1 && (
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    run("compare", {
                      fields: fields
                        .split(",")
                        .map((x) => x.trim())
                        .filter(Boolean),
                    });
                  }}
                >
                  <input
                    required
                    value={fields}
                    onChange={(e) => edit(e.target.value)}
                    placeholder="Campos separados por comas"
                  />
                  <button disabled={busy}>Comparar pestañas</button>
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => run("bundle")}
                  >
                    Guardar pestañas
                  </button>
                </form>
              )}
              {state.comparison && (
                <div className="matrix">
                  <table>
                    <tbody>
                      {state.comparison.map((t) => (
                        <tr key={t.tab}>
                          <th>{t.title}</th>
                          {t.fields.map((f, i) => (
                            <td key={i}>
                              <strong>{f.field}</strong>
                              <br />
                              {f.line || "Sin confirmar"}
                            </td>
                          ))}
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
              <SiteTools
                key={state.revision}
                state={state}
                busy={busy}
                run={run}
                warn={warn}
              />
              {state.diagnostics && (
                <>
                  {state.diagnostics.vitals && (
                    <div className="vitals">
                      <strong>Rendimiento de esta visita</strong>
                      <ul>
                        {Object.entries({
                          TTFB: "Primer byte",
                          FCP: "Primer contenido",
                          LCP: "Contenido principal",
                          CLS: "Desplazamiento visual",
                          INP: "Respuesta a interacciones",
                        }).map(([k, label]) => {
                          const m = state.diagnostics.vitals[k];
                          return (
                            <li key={k}>
                              {label} ({k}) ·{" "}
                              {m
                                ? m.value +
                                  (k === "CLS" ? "" : " ms") +
                                  " · " +
                                  ({
                                    good: "bueno",
                                    "needs-improvement": "mejorable",
                                    poor: "deficiente",
                                  }[m.rating] || "")
                                : "sin medir"}
                            </li>
                          );
                        })}
                      </ul>
                      <p>
                        Valores provisionales. Vuelve a pulsar Diagnóstico
                        después de interactuar.
                      </p>
                    </div>
                  )}
                  <pre>{JSON.stringify(state.diagnostics, null, 2)}</pre>
                </>
              )}
              {state.data && (
                <>
                  {!!state.data.figures?.length&&<details>
                    <summary>Figuras e imágenes · {state.data.figures.length}{state.data.figures_truncated?" o más":""}</summary>
                    <p>La captura desplaza la página. Comprueba que otros elementos no oculten la figura. Las etiquetas proceden del documento.</p>
                    {state.data.figures.map(g=><section key={g.index} style={{overflowWrap:"anywhere"}}>
                      <strong>{g.title||g.caption||g.kind}</strong>
                      <p>{g.kind} · {g.width} × {g.height} · {g.label_count} etiquetas{g.truncated?" · Parcial":""}</p>
                      <button type="button" disabled={busy} onClick={()=>run("figure",{index:g.index,revision:state.revision,annotate:false})}>
                        Capturar figura {g.index+1}
                      </button>
                    </section>)}
                  </details>}
                  <strong>{state.data.table_count} tablas en la página</strong>
                  {state.data.component_tables?.length>0 && <details>
                    <summary>Tablas dentro de componentes</summary>
                    <div className="runbar">
                      {state.data.component_tables.map(t=><button type="button" disabled={busy} key={t.index}
                        onClick={()=>run("table",{table:t.index})}>Tabla {t.index+1} · {t.host}</button>)}
                    </div>
                  </details>}
                  {state.data.table_info.map((t, i) => {
                    const turn = (row, column) =>
                      run("table", {
                        table: t.index,
                        row,
                        column,
                        revision: t.revision,
                      });
                    return (
                      <section key={i}>
                        <h3>{t.caption || inLang("Tabla ") + (t.index + 1)}</h3>
                        <small>
                          {t.role && "ARIA "+t.role+" · "}
                          {t.rows} filas en el documento · {t.columns} columnas
                          · Desde fila {t.row + 1}, columna {t.column + 1}
                          {t.spans ? " · Celdas combinadas" : ""}
                          {t.truncated_cells.length
                            ? " · Celdas abreviadas"
                            : ""}
                          {t.declared_rows
                            ? inLang(" · Filas declaradas ") + (t.declared_rows==="-1"?inLang("desconocidas"):t.declared_rows)
                            : ""}
                        </small>
                        <button
                          disabled={busy || !t.rows || !t.columns}
                          onClick={() =>
                            run("dataset", {
                              table: t.index,
                              revision: t.revision,
                            })
                          }
                        >
                          Guardar tabla
                        </button>
                        {t.scroll&&<div className="runbar">
                          {t.declared_rows>0&&t.declared_columns>0&&t.row_indices&&<>
                            <button type="button" disabled={busy||t.settled===false}
                              onClick={()=>run("table_collect",{table:t.index,revision:t.revision})}>Reunir todas las filas</button>
                            <small>Recorre hasta 36 vistas consecutivas. Solo guarda si coinciden las filas compartidas y no hay huecos.</small>
                          </>}
                          {t.settled===false&&<p role="status">La tabla sigue cambiando. Vuelve a leerla antes de continuar.</p>}
                          <button type="button" disabled={busy} onClick={()=>run("table",{table:t.index})}>Releer tabla</button>
                          <small>Desplazamiento vertical · {Math.round(t.scroll.top)} / {t.scroll.maximum} px</small>
                          {[["first","Arriba"],["previous","Subir"],["next","Bajar"],["last","Abajo"]].map(([value,label],i)=>
                            <button key={value} type="button" disabled={busy||(i<2?t.scroll.top<=0:t.scroll.top>=t.scroll.maximum-0.5)}
                              onClick={()=>run("table_scroll",{table:t.index,revision:t.revision,value})}>{label}</button>)}
                        </div>}
                        {t.partial && <p role="status">Vista parcial · Pueden faltar filas o columnas.</p>}
                        {t.declared_columns && <small>Columnas declaradas {t.declared_columns===-1?"desconocidas":t.declared_columns}</small>}
                        <div className="matrix">
                          <table>
                            <tbody>
                              {state.data.tables[i].map((row, j) => (
                                <tr key={j}>
                                  {row.map((v, k) => (
                                    <td key={k}>
                                      {k===0 && !!t.row_indices?.[j] && <small>Fila {t.row_indices[j]} · </small>}
                                      {!!t.column_indices?.[j]?.[k] && <small>Col. {t.column_indices[j][k]} · </small>}
                                      {v}
                                    </td>
                                  ))}
                                </tr>
                              ))}
                            </tbody>
                          </table>
                        </div>
                        {(t.row > 0 || t.column > 0) && (
                          <button disabled={busy} onClick={() => turn(0, 0)}>
                            Inicio
                          </button>
                        )}
                        {t.next_row != null && (
                          <button
                            disabled={busy}
                            onClick={() => turn(t.next_row, t.column)}
                          >
                            Más filas
                          </button>
                        )}
                        {t.next_column != null && (
                          <button
                            disabled={busy}
                            onClick={() => turn(t.row, t.next_column)}
                          >
                            Más columnas
                          </button>
                        )}
                      </section>
                    );
                  })}
                  {state.data.table_count > state.data.table_info.length && (
                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        run("table", {
                          table:
                            Number(new FormData(e.target).get("number")) - 1,
                        });
                      }}
                    >
                      <input
                        type="number"
                        name="number"
                        min="1"
                        max={state.data.table_count}
                        required
                        placeholder="Número de tabla"
                      />
                      <button>Ver tabla</button>
                    </form>
                  )}
                  <details>
                    <summary>Encabezados y datos estructurados</summary>
                    <pre>
                      {JSON.stringify(
                        {
                          headings: state.data.headings,
                          metadata: state.data.metadata,
                          entities: state.data.entities,
                          dates: state.data.dates,
                          products: state.data.products,
                          forms: state.data.forms,
                          structured: state.data.structured,
                        },
                        null,
                        2,
                      )}
                    </pre>
                  </details>
                </>
              )}
              {state.added && (
                <p>
                  <b>Texto nuevo</b> {state.added.slice(0, 320)}
                </p>
              )}
              {state.removed && (
                <p>
                  <b>Texto anterior</b> {state.removed.slice(0, 320)}
                </p>
              )}
            </div>
            <div className="voyageTools">
              <LocateText run={run} busy={busy} result={state.text_match}/>
              <WaitFor run={run} busy={busy} result={state.wait_result}/>
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  run("observe", { query: controls });
                }}
              >
                <input
                  type="search"
                  aria-label="Buscar controles"
                  placeholder="Buscar enlaces o controles"
                  value={controls}
                  onChange={(e) => filter(e.target.value)}
                />
                <button disabled={busy}>Buscar</button>
                <button type="button" disabled={busy||!controls.trim()} onClick={()=>run("observe",{query:controls,rank_controls:true})}>Por relevancia</button>
                <button type="button" disabled={busy} onClick={()=>{filter("");run("observe",{value:"focus"});}}>Ver foco</button>
              </form>
              <small>
                {state.total} {state.total === 1 ? "control" : "controles"} · {state.control_terms && "Por relevancia · "}
                Sesión temporal
              </small>
              {state.choice_result&&<p role="status">{state.choice_result.verified
                ?inLang("Selección comprobada · ")+state.choice_result.indices.length+inLang(" opciones")
                :"No se pudo comprobar la selección. Revisa la página antes de repetir."}</p>}
              {state.items.map((i) => (
                <div key={i.ref} className="voyageRow">
                  {i.label && <b>{i.label}</b>}
                  {i.focused&&<b>Foco</b>}
                  {i.active_descendant&&<small>Opción activa · {i.active_descendant}</small>}
                  {i.value_now!=null&&<small>Valor · {i.value_now}{i.value_min!=null&&i.value_max!=null?" ("+i.value_min+" – "+i.value_max+")":""}{i.value_text&&" · "+i.value_text}</small>}
                  {i.expanded!=null&&<small>{i.expanded==="true"?"Desplegado":"Plegado"}</small>}
                  {i.read_only && <small>Solo lectura</small>}
                  {i.role === "file" ? (
                    <FileControl
                      item={i}
                      run={run}
                      state={state}
                      warn={warn}
                      busy={busy || !!rec}
                    />
                  ) : i.editable ? (
                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        run(e.nativeEvent.submitter?.value==="type"?"type":"fill", {
                          ref: i.ref,
                          value: new FormData(e.target).get("value"),
                        });
                      }}
                    >
                      <input
                        name="value"
                        placeholder={(i.name || inLang("Texto"))+(i.required?" *":"")}
                        aria-invalid={i.invalid||undefined}
                        aria-label={i.name || "Texto"}
                        autoComplete="off"
                      />
                      <button disabled={busy}>Escribir</button>
                      <button value="type" title="Sustituir el texto pulsando cada tecla para activar sugerencias" disabled={busy}>Tecla a tecla</button>
                      <button
                        type="button"
                        disabled={busy}
                        onClick={() => run("enter", { ref: i.ref })}
                      >
                        Intro
                      </button>
                    </form>
                  ) : !rec && (i.multiple || i.option_count>32) ? (
                    <OptionPicker item={i} run={run} busy={busy} recording={!!rec}
                      page={state.options_page?.ref===i.ref?state.options_page:null}/>
                  ) : i.options ? (
                    <select
                      aria-label={i.name || "Opciones"}
                      disabled={busy}
                      defaultValue=""
                      onChange={(e) =>
                        run("select", { ref: i.ref, value: e.target.value })
                      }
                    >
                      <option disabled value="">
                        {i.name || "Selecciona"}
                      </option>
                      {i.options.map((o, j) => (
                        <option key={j} value={o.value}>
                          {o.name}
                        </option>
                      ))}
                    </select>
                  ) : (
                    <>
                      <button
                        title={i.href}
                        disabled={busy}
                        onClick={() => run("click", { ref: i.ref })}
                      >
                        {i.name || i.href || i.role}
                      </button>
                      {i.href &&
                        i.href.startsWith(new URL(state.url).origin + "/") && (
                          <button
                            aria-label={inLang("Descargar enlace ") + i.name}
                            disabled={busy || !!rec}
                            onClick={() =>
                              run("download", {
                                ref: i.ref,
                                revision: state.revision,
                              })
                            }
                          >
                            ↓
                          </button>
                        )}
                      {i.href && (
                        <button
                          aria-label="Abrir en otra pestaña"
                          disabled={busy || !!rec}
                          onClick={() => run("tab", { url: i.href })}
                        >
                          <Plus />
                        </button>
                      )}
                    </>
                  )}
                </div>
              ))}
              {state.offset > 0 && (
                <button
                  disabled={busy}
                  onClick={() =>
                    run("observe", {
                      query: state.control_terms||controls,
                      rank_controls:!!state.control_terms,
                      offset: state.offset - 45,
                    })
                  }
                >
                  Anteriores
                </button>
              )}
              {state.offset + 45 < state.total && (
                <button
                  disabled={busy}
                  onClick={() =>
                    run("observe", {
                      query: state.control_terms||controls,
                      rank_controls:!!state.control_terms,
                      offset: state.offset + 45,
                    })
                  }
                >
                  Siguientes
                </button>
              )}
            </div>
          </div>
        </>
      )}
    </dialog>
  );
}
function History({ state, api, run, busy }) {
  const [sample, select] = useState(null),
    [loading, wait] = useState(false),
    [error, warn] = useState("");
  const frames = state.timeline || [];
  const active = state.tabs.find((t) => t.active)?.id;
  const [tab, filter] = useState("");
  const visible = frames.filter((f) => f.tab === (tab || active));
  const [from, pick] = useState(0),
    [to, end] = useState(0);
  const before = visible.find((f) => f.index === from) || visible[0];
  const after = visible.find((f) => f.index === to) || visible.at(-1);
  async function read(op) {
    wait(true);
    warn("");
    select(null);
    try {
      select(
        await api("browser", {
          op,
          session: state.session,
          index: before.index,
          offset: after.index,
        }),
      );
    } catch (e) {
      warn(e.message);
    } finally {
      wait(false);
    }
  }
  return (
    <details className="advanced trail">
      <summary>
        Historial visual{state.recording ? " · Grabando" : ""}
        {frames.length ? " · " + frames.length + inLang(" capturas") : ""}
      </summary>
      <p>
        Conserva hasta 32 observaciones públicas en memoria, incluido lo visible
        en pantalla. El historial caduca con la sesión. Al ceder el control se
        pausa.
      </p>
      <div className="helm">
        <button
          disabled={busy || loading}
          onClick={() => run(state.recording ? "pause_recording" : "record")}
        >
          {state.recording ? "Pausar historial" : "Iniciar historial"}
        </button>
        {!!frames.length && (
          <button
            disabled={busy || loading}
            onClick={() => {
              select(null);
              filter("");
              warn("");
              run("erase");
            }}
          >
            Borrar historial
          </button>
        )}
      </div>
      <Broadcast api={api} state={state} busy={busy || loading} />
      {!!frames.length && (
        <>
          <select
            aria-label="Pestaña del historial"
            value={tab || active}
            onChange={(e) => {
              filter(e.target.value);
              select(null);
            }}
          >
            {[...new Set([active, ...frames.map((f) => f.tab)])].map((id) => (
              <option key={id} value={id}>
                Pestaña {id}
                {id === active ? " · Actual" : ""}
              </option>
            ))}
          </select>
          {before && (
            <>
              <div className="helm">
                {[before, after].map((current, i) => (
                  <select
                    key={i}
                    aria-label={i ? "Hasta" : "Desde"}
                    value={current.index}
                    onChange={(e) => {
                      (i ? end : pick)(Number(e.target.value));
                      select(null);
                    }}
                  >
                    {visible.map((f) => (
                      <option key={f.index} value={f.index}>
                        {f.index} · {new Date(f.at_ms).toLocaleTimeString()} ·{" "}
                        {f.op} · {f.title}
                      </option>
                    ))}
                  </select>
                ))}
                <button
                  disabled={busy || loading}
                  onClick={() => read("replay")}
                >
                  Ver primera captura
                </button>
                <button
                  disabled={busy || loading || before.index === after.index}
                  onClick={() => read("diff")}
                >
                  Ver diferencias
                </button>
              </div>
              {error && <p role="alert">{error}</p>}
              {sample && (
                <figure>
                  <figcaption>
                    {sample.after
                      ? inLang("Cambios entre ") +
                        sample.sample.index +
                        " y " +
                        sample.after.index +
                        " · " +
                        (sample.pixel_comparison === "different_dimensions"
                          ? inLang("Tamaños distintos. Sin comparación de píxeles.")
                          : sample.changed_pixels.toLocaleString(LOCALE) +
                            inLang(" píxeles · ") +
                            (
                              (100 * sample.changed_pixels) /
                              sample.pixels
                            ).toFixed(2) +
                            " %")
                      : inLang("Captura ") +
                        sample.sample.index +
                        " · " +
                        sample.sample.title}
                  </figcaption>
                  {sample.image && (
                    <img
                      src={"data:image/jpeg;base64," + sample.image}
                      alt="Observación guardada"
                    />
                  )}
                  {sample.tree_added && (
                    <details>
                      <summary>
                        Árbol de accesibilidad ·{" "}
                        {sample.tree_changed ? "cambios" : "sin cambios"}
                        {sample.tree_partial ? " · tramo parcial" : ""}
                      </summary>
                      <pre>
                        {sample.tree_added.map((x) => "+ " + x).join("\n")}
                        {"\n"}
                        {sample.tree_removed.map((x) => "− " + x).join("\n")}
                      </pre>
                    </details>
                  )}
                  {sample.text_added && (
                    <details>
                      <summary>
                        Texto y controles de las dos observaciones
                      </summary>
                      <pre>
                        {[...sample.text_added, ...sample.controls_added]
                          .map((x) => "+ " + x)
                          .join("\n")}
                        {"\n"}
                        {[...sample.text_removed, ...sample.controls_removed]
                          .map((x) => "− " + x)
                          .join("\n")}
                      </pre>
                    </details>
                  )}
                  <button onClick={() => select(null)}>
                    Cerrar comparación
                  </button>
                </figure>
              )}
            </>
          )}
        </>
      )}
    </details>
  );
}
