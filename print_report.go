package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

// Do not hold the investigation desk lock while Chromium is printing.
var reportPrinters = make(chan struct{}, 2)

func (e *Engine) printReport(ctx context.Context, r Request) (any, error) {
	if r.Version < 1 {
		return nil, fmt.Errorf("indica la edición que se va a imprimir")
	}
	r.Value = ""
	current, err := e.caseAction(ctx, r)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(current)
	if err != nil || len(data) > 3<<20 {
		return nil, fmt.Errorf("informe demasiado largo. Reduce el límite de citas")
	}
	select {
	case reportPrinters <- struct{}{}:
		defer func() { <-reportPrinters }()
	default:
		return nil, fmt.Errorf("hay otros informes en impresión. Reintenta en unos segundos")
	}
	child, cancel := context.WithTimeout(ctx, 28*time.Second)
	defer cancel()
	cmd := exec.CommandContext(child, "node", "report-pdf.cjs")
	cmd.Stdin = bytes.NewReader(data)
	cmd.WaitDelay = 2 * time.Second
	pdf, err := cmd.Output()
	if err != nil || len(pdf) > 4<<20 || !bytes.HasPrefix(pdf, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(pdf), []byte("%%EOF")) {
		return nil, fmt.Errorf("no se pudo generar el PDF. Comprueba Chrome o reduce el límite de citas")
	}
	result := M{"id": r.ID, "version": r.Version, "pdf_sha256": digest(string(pdf)), "pdf_bytes": len(pdf), "pdf": base64.StdEncoding.EncodeToString(pdf)}
	if r.ContextChars > 0 {
		result["context"] = current.(M)["context"]
	}
	return result, nil
}
