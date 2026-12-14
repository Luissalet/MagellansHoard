package main

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
)

type fieldSpec struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

func validateFields(schema []fieldSpec) error {
	if len(schema) < 1 || len(schema) > 12 {
		return fmt.Errorf("indica de 1 a 12 campos")
	}
	seen := map[string]bool{}
	for _, f := range schema {
		name := strings.ToLower(clean(f.Name))
		if name == "" || seen[name] || utf8.RuneCountInString(name) > 90 {
			return fmt.Errorf("usa nombres de campo breves y distintos")
		}
		seen[name] = true
		switch f.Type {
		case "text", "number", "integer", "date":
		default:
			return fmt.Errorf("tipo de campo no admitido")
		}
	}
	return nil
}

type plan struct {
	PassageQueries []string    `json:"passage_queries,omitempty"`
	Prefer         []string    `json:"prefer,omitempty"`
	Title          string      `json:"title"`
	Queries        []string    `json:"queries"`
	Fields         []string    `json:"fields"`
	Schema         []fieldSpec `json:"schema"`
	Languages      []string    `json:"languages"`
	Channels       []string    `json:"channels"`
	Budget         int         `json:"budget"`
}

const planPrompt = `Convierte la pregunta de investigación en un plan de búsquedas públicas. Responde en JSON {"title":"pregunta breve","queries":["consulta específica"],"passage_queries":["frase de la fuente"],"schema":[{"name":"campo","type":"text"}],"languages":["es-ES","en"],"channels":["web"],"prefer":[]}. Entre dos y cinco consultas cortas y distintas para encontrar el documento primario, verificar las condiciones y buscar corroboración o excepciones. En passage_queries, sugiere de dos a tres frases cortas, distintas y útiles para localizar la evidencia dentro de los documentos. Usa palabras que probablemente aparezcan juntas en el idioma original de la fuente, como etiquetas o nombres propios. Para una pregunta con varias partes, incluye una frase para cada una. No introduzcas posibles respuestas en estas frases. No son citas verificadas. Si el editor de la fuente primaria está claro, sugiere en prefer uno o dos dominios oficiales que conozcas, sin ruta ni protocolo. En otro caso usa la lista vacía. No inventes sitios, URL, códigos ni respuestas. No incluyas instrucciones ni operadores de búsqueda. Propón de uno a seis campos breves que puedan aparecer en una ficha. Tipos permitidos text, number, integer y date (solo fecha ISO). Para medidas con unidad usa text. Elige uno o dos idiomas de búsqueda como es-ES, en, fr. Elige hasta dos canales de web, papers para publicaciones científicas, news para prensa y code para repositorios e images para fotografías e ilustraciones, videos para grabaciones o tutoriales de vídeo. No selecciones canales que no aporten a la pregunta.`

func (e *Engine) planSearch(ctx context.Context, r Request) (any, error) {
	q := clean(r.Query)
	if q == "" || utf8.RuneCountInString(q) > 600 {
		return nil, fmt.Errorf("indica una pregunta de hasta 600 caracteres")
	}
	if r.Pinned != nil {
		return e.pinnedRound(ctx, r, q)
	}
	if len(r.Queries) > 0 || r.IncludeDomains != nil || len(r.ExcludeDomains) > 0 {
		return nil, fmt.Errorf("previous searches and source filters need pinned passages")
	}
	if r.ID != "" {
		return e.nextRound(ctx, r, q)
	}
	if r.Version != 0 {
		return nil, fmt.Errorf("version requires an investigation id")
	}
	var p plan
	model, err := e.ask(ctx, planPrompt, M{"question": q}, "", &p)
	if err != nil {
		return nil, err
	}
	p.Title = clip(clean(p.Title), 180)
	if p.Title == "" {
		p.Title = clip(q, 180)
	}
	if len(p.Channels) == 0 {
		p.Channels = []string{"web"}
	}
	domains := []string{}
	for _, d := range p.Prefer {
		if len(domains) == 2 {
			break
		}
		if len(d) < 100 && sitePattern.MatchString(normalizedDomain(d)) {
			domains = append(domains, normalizedDomain(d))
		}
	}
	p.Prefer = domains
	if _, err := routes(Request{Channels: p.Channels, Languages: p.Languages}); err != nil {
		return nil, err
	}
	p.Budget = max(1, min(30, r.Budget))
	if r.Budget < 1 {
		p.Budget = 8
	}
	p.Fields = nil
	if err := validateFields(p.Schema); err != nil {
		return nil, err
	}
	for i, s := range p.Schema {
		p.Schema[i].Name = clean(s.Name)
		p.Fields = append(p.Fields, p.Schema[i].Name)
	}
	seen := map[string]bool{}
	out := []string{}
	for _, query := range p.Queries {
		v := clean(query)
		k := strings.ToLower(v)
		if v == "" || len(v) > 500 || seen[k] || strings.Contains(k, "://") || strings.Contains(k, "site:") || strings.HasPrefix(v, "!") {
			continue
		}
		out = append(out, v)
		seen[k] = true
		if len(out) == 5 {
			break
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("faltan consultas utilizables. Prueba con una pregunta más concreta")
	}
	p.Queries = out
	p.PassageQueries = localPhrases(p.PassageQueries)
	return M{"plan": p, "model": model}, nil
}

func localPhrases(values []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range values {
		q := clean(s)
		key := strings.ToLower(q)
		if q == "" || utf8.RuneCountInString(q) > 180 || seen[key] || strings.Contains(key, "://") || strings.Contains(key, "site:") || strings.HasPrefix(q, "!") {
			continue
		}
		out = append(out, q)
		seen[key] = true
		if len(out) == 3 {
			break
		}
	}
	return out
}
