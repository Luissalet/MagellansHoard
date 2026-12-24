import { inLang } from "./lang.js";
import React, { useState } from "react";
const channels = [
  ["web", "Web"],
  ["news", "Noticias"],
  ["images", "Imágenes"],
  ["videos", "Vídeos"],
  ["papers", "Estudios"],
  ["code", "Código"],
];
const list = (s) =>
  (s || "")
    .split(",")
    .map((x) => x.trim())
    .filter(Boolean);
export function domainOptions(form) {
  const include=list(form.get("include_domains"));
  const exclude=list(form.get("exclude_domains"));
  return {
    ...(include.length ? {include_domains:include}:{}),
    ...(exclude.length ? {exclude_domains:exclude}:{}),
  };
}
export function searchOptions(form, source) {
  const extra = form.getAll("extra");
  return {
    ...domainOptions(form),
    languages: list(form.get("languages")),
    prefer: list(form.get("prefer")),
    page: Number(form.get("page") || 1),
    channels: extra.length ? [...new Set([source, ...extra])] : [],
  };
}
export function SearchOptions() {
  return (
    <>
      <label>
        Idiomas web
        <input
          name="languages"
          placeholder="es-ES, en"
          title="Hasta tres códigos, separados por comas. Usa all para todos."
        />
      </label>
      <label>
        Solo estos dominios
        <input name="include_domains" placeholder="ejemplo.org, ejemplo.net" title="Incluye subdominios. Hasta seis combinaciones de dominio e idioma web."/>
      </label>
      <label>
        Excluir dominios
        <input name="exclude_domains" placeholder="foro.ejemplo.org" title="También excluye sus subdominios."/>
      </label>
      <label>
        Dominios preferidos
        <input name="prefer" placeholder="ejemplo.org, ejemplo.net" />
      </label>
      <label>
        Página de web, imágenes o vídeos
        <input type="number" name="page" min="1" max="10" defaultValue="1" />
      </label>
      <details className="combined">
        <summary>Combinar fuentes</summary>
        {channels.map(([v, name]) => (
          <label className="check" key={v}>
            <input name="extra" value={v} type="checkbox" />
            {name}
          </label>
        ))}
      </details>
    </>
  );
}
export function Planner({ api, busy, run, apply }) {
  const [draft, set] = useState(null),
    [pending, wait] = useState(false);
  return (
    <details className="planner">
      <summary>Planificar con el modelo del Hub</summary>
      <p>
        Formula una pregunta. Revisa las consultas y los campos antes de usarlos
        en el formulario.
      </p>
      <label>
        Pregunta de investigación
        <input
          name="goal"
          maxLength="600"
          onChange={() => set(null)}
          placeholder="¿Qué especificaciones cambian entre las dos variantes?"
        />
      </label>
      <button
        type="button"
        disabled={busy}
        onClick={(e) => {
          const form = e.currentTarget.form;
          const query = form.elements.goal.value.trim();
          run(async () => {
            wait(true);
            try {
              set(
                (
                  await api("plan", {
                    query,
                    budget: Number(form.elements.budget.value),
                  })
                ).plan,
              );
            } finally {
              wait(false);
            }
          });
        }}
      >
        {pending ? "Preparando…" : "Proponer plan"}
      </button>
      {draft && (
        <>
          <h3>{draft.title}</h3>
          <ul>
            {draft.queries.map((q) => (
              <li key={q}>{q}</li>
            ))}
          </ul>
          <p>
            {draft.prefer?.length > 0 && (
              <>
                Dominios sugeridos · {draft.prefer.join(", ")}
                <br />
              </>
            )}
            {draft.fields.join(" · ")}
            <br />
            {draft.channels.join(", ")} · {draft.languages?.join(", ")}
          </p>
          <button
            type="button"
            disabled={busy}
            onClick={(e) => {
              const f = e.currentTarget.form.elements;
              f.namedItem("title").value = draft.title;
              f.queries.value = draft.queries.join("\n");
              f.fields.value = draft.fields.join(", ");
              f.prefer.value = draft.prefer?.join(", ") || "";
              f.languages.value = draft.languages?.join(", ") || "";
              f.source.value = draft.channels[0];
              for (const check of Array.from(f.extra))
                check.checked = draft.channels.slice(1).includes(check.value);
              apply(draft.schema);
              set(null);
              f.queries.focus();
            }}
          >
            Usar plan en el formulario
          </button>
        </>
      )}
    </details>
  );
}
export function FieldEditor({ schema, change }) {
  return (
    <div className="specs">
      {schema.map((field, i) => (
        <div className="specRow" key={i}>
          <input
            aria-label={inLang("Campo ") + (i + 1)}
            required
            maxLength={90}
            value={field.name}
            onChange={(e) =>
              change(
                schema.map((f, k) =>
                  k === i ? { ...f, name: e.target.value } : f,
                ),
              )
            }
            placeholder="Nombre del campo"
          />
          <select
            value={field.type}
            aria-label={inLang("Tipo ") + (i + 1)}
            onChange={(e) =>
              change(
                schema.map((f, k) =>
                  k === i ? { ...f, type: e.target.value } : f,
                ),
              )
            }
          >
            <option value="text">Texto</option>
            <option value="number">Número</option>
            <option value="integer">Entero</option>
            <option value="date">Fecha ISO</option>
          </select>
          <button
            type="button"
            aria-label={inLang("Quitar campo ") + (i + 1)}
            onClick={() => change(schema.filter((_, k) => k !== i))}
          >
            ×
          </button>
        </div>
      ))}
      <button
        type="button"
        disabled={schema.length >= 12}
        onClick={() => change([...schema, { name: "", type: "text" }])}
      >
        Añadir campo
      </button>
    </div>
  );
}
