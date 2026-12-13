package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// A checkpoint contains whole rows only. Each source goes to the model
// independently, without a previous row's values in the prompt.
type matrixRow struct {
	Index     int    `json:"index"`
	URL       string `json:"url"`
	Snapshot  string `json:"snapshot"`
	Model     string `json:"model"`
	Cells     []cell `json:"cells"`
	Truncated bool   `json:"partial_input,omitempty"`
}

func (e *Engine) matrix(ctx context.Context, c dossier, a assessment, indices []int) (any, error) {
	if len(indices) < 2 || len(indices) > 12 {
		return nil, fmt.Errorf("selecciona entre 2 y 12 fuentes")
	}
	seen := map[int]bool{}
	snapshots := []string{}
	for _, i := range indices {
		if i < 0 || i >= len(c.Sources) || seen[i] || c.Sources[i].State != "readable" || c.Sources[i].Snapshot == "" {
			return nil, fmt.Errorf("elige fuentes distintas con texto de esta edición")
		}
		seen[i] = true
		snapshots = append(snapshots, c.Sources[i].Snapshot)
	}
	a.Indices = indices
	key, _ := json.Marshal([]any{a, snapshots})
	a.Key = digest(string(key))[:48]
	out, err, _ := e.flight.Do("analysis/"+a.Key, func() (any, error) {
		var prev assessment
		if e.loadRecord("analyses", a.Key, &prev) == nil {
			a = prev
		}
		v := &a.Result
		if len(v.Rows) == len(indices) {
			return a, nil
		}
		i := indices[len(v.Rows)]
		row := assessment{Question: a.Question, Schema: a.Schema}
		if err := e.extract(ctx, &row, c, i); err != nil {
			return nil, err
		}
		v.Rows = append(v.Rows, matrixRow{i, c.Sources[i].Final, row.Snapshot, row.Model, row.Result.Cells, row.Truncated})
		v.Status = "matrix"
		a.Considered += row.Considered
		a.Truncated = a.Truncated || row.Truncated
		a.At = time.Now().Unix()
		a.Model = row.Model
		v.Pending = len(indices) - len(v.Rows)
		v.Missing = 0
		for _, r := range v.Rows {
			for _, cell := range r.Cells {
				if cell.Status != "quoted" {
					v.Missing++
				}
			}
		}
		v.Explanation = fmt.Sprintf("%d de %d fuentes analizadas. %d campos sin confirmar en las filas leídas. Verifica variante, unidades y condiciones antes de comparar.", len(v.Rows), len(indices), v.Missing)
		return a, e.store("analyses", a.Key, a)
	})
	return out, err
}
