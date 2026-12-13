package main

import (
	"fmt"
	"strings"
	"time"
)

const defaultSeconds = 480

// Active time is cumulative within an edition. Wall time spent paused or
// between runs is excluded. On restart only durable checkpoints count.
type caseClock struct {
	Started  int64 `json:"started_ms"`
	Deadline int64 `json:"deadline_ms"`
	Elapsed  int64 `json:"elapsed_ms"`
	Runs     int   `json:"runs"`
}

func (c *dossier) begin() {
	now := time.Now().UnixMilli()
	if c.Plan.Seconds == 0 {
		c.Plan.Seconds = defaultSeconds
	}
	c.Timing.Started = now
	c.Timing.Deadline = now + 1000*int64(c.Plan.Seconds)
	c.Timing.Runs++
}
func (c dossier) clockAt(now int64) caseClock {
	t := c.Timing
	if c.Status == "running" && t.Started > 0 {
		t.Elapsed += max(int64(0), now-t.Started)
	}
	return t
}
func (c *dossier) interrupted() {
	c.Timing = c.clockAt(1000 * c.Updated)
	c.Status = "paused"
	c.Stop = "interrupted"
}
func (e *Engine) extend(c *dossier, r Request) error {
	if r.Version != c.Version || c.Stop != "budget" || len(c.Queue) == 0 || r.Budget <= c.Plan.Budget || r.Budget > 30 {
		return fmt.Errorf("indica la edición actual y un límite de páginas mayor, hasta 30")
	}
	if c.Version > 1 {
		var prior dossier
		if e.loadRecord("history", versionKey(c.ID, c.Version-1), &prior) != nil || prior.ID != c.ID || prior.Version != c.Version-1 || prior.Scope != c.Scope {
			return fmt.Errorf("edición anterior no disponible")
		}
		c.Previous = prior.Sources
		c.Changes = nil
		c.Deltas = nil
	}
	keep := c.Issues[:0]
	for _, s := range c.Issues {
		if !strings.HasPrefix(s, "Sin coincidencia completa · ") && !strings.HasPrefix(s, "No se pudo comparar la fuente ") {
			keep = append(keep, s)
		}
	}
	c.Issues = keep
	c.Plan.Budget = r.Budget
	return nil
}
