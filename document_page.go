package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func pdfHeader(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	var b [5]byte
	_, err = io.ReadFull(f, b[:])
	return err == nil && string(b[:]) == "%PDF-"
}

// Accept only regular files in this invocation's temporary workspace.
func previewFile(dir, path string, maxBytes int64) (*os.File, error) {
	rel, err := filepath.Rel(dir, path)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, fmt.Errorf("unexpected file path")
	}
	f, err := os.OpenInRoot(dir, rel)
	if err != nil {
		return nil, fmt.Errorf("missing file")
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() < 1 || st.Size() > maxBytes {
		f.Close()
		return nil, fmt.Errorf("invalid file or size")
	}
	return f, nil
}

func verifiedPDF(dir, path, want string) bool {
	f, err := previewFile(dir, path, 25000000)
	if err != nil {
		return false
	}
	defer f.Close()
	var header [5]byte
	h := sha256.New()
	if _, err = io.ReadFull(io.TeeReader(f, h), header[:]); err != nil || string(header[:]) != "%PDF-" {
		return false
	}
	n, err := io.Copy(h, io.LimitReader(f, 25000000))
	return err == nil && n+5 <= 25000000 && hex.EncodeToString(h.Sum(nil)) == want
}

func (e *Engine) documentPage(ctx context.Context, r Request) (any, error) {
	if err := r.domainRules(); err != nil {
		return nil, err
	}
	if r.Revision == "" || r.Page < 1 || !r.allowsSource(r.URL) {
		return nil, fmt.Errorf("use an allowed URL, snapshot revision and a positive page number")
	}
	p, err := e.snapshot(r.Revision, r.URL)
	if err != nil {
		return nil, err
	}
	r.checkSource(&p)
	found := false
	for _, u := range p.Units {
		if u.Number == r.Page {
			found = true
			break
		}
	}
	if p.State != "readable" || p.DocumentFormat != "pdf" || !found || len(p.FileSHA) != 64 || !strings.HasPrefix(p.Final, "https://") {
		return nil, fmt.Errorf("choose a page from a readable HTTPS PDF within the allowed domains")
	}
	dir, err := os.MkdirTemp("", "magellan-doc-")
	if err != nil {
		return nil, fmt.Errorf("temporary directory unavailable")
	}
	defer os.RemoveAll(dir)
	req, _ := json.Marshal(M{"url": p.Final, "profile": "public", "dest_dir": dir, "max_bytes": 25000000, "timeout": 22})
	var file struct {
		OK           bool
		Path, SHA256 string
		Final        string `json:"final_url"`
	}
	if e.json(ctx, e.cfg.Hub+"/api/web/fetch_file", string(req), e.hubAuth(), &file) != nil || !file.OK ||
		file.Final != p.Final || file.SHA256 != p.FileSHA || !verifiedPDF(dir, file.Path, p.FileSHA) {
		return nil, fmt.Errorf("document unavailable or changed. Read the source again")
	}
	var rendered struct {
		OK     bool
		Output string
		Pages  int
	}
	args := M{"file": file.Path, "pages": fmt.Sprint(r.Page), "dpi": 132, "format": "jpg", "out_dir": dir}
	if e.family(ctx, "kafka", "pdf_to_images", args, &rendered) != nil || !rendered.OK || rendered.Pages != 1 {
		return nil, fmt.Errorf("could not render PDF page")
	}
	const limit = 3 << 20
	f, err := previewFile(dir, rendered.Output, limit)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit {
		return nil, fmt.Errorf("page image exceeds 3 MiB")
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 16000000 {
		return nil, fmt.Errorf("invalid page image or dimensions")
	}
	return M{"url": p.URL, "final_url": p.Final, "snapshot": p.Snapshot, "file_sha256": p.FileSHA, "text_sha256": p.TextSHA,
		"page": r.Page, "width": cfg.Width, "height": cfg.Height, "image_sha256": digest(string(data)), "image": base64.StdEncoding.EncodeToString(data)}, nil
}
