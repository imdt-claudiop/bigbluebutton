package main

import (
	"archive/tar"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A stand-in for LibreOffice: "soffice" writes the PDF where --outdir says, or sleeps when the
// document says so
func fakeProgramDir(t *testing.T) config {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
for last; do :; done
outdir=""
while [ $# -gt 0 ]; do [ "$1" = "--outdir" ] && outdir="$2"; shift; done
case "$(cat "$last")" in
  sleep*) exec sleep 30 ;;
  fail*) exit 1 ;;
esac
cp "$last" "$outdir/file.pdf"
`
	if err := os.WriteFile(filepath.Join(dir, "soffice"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return config{maxConversions: 1, maxBytes: 1 << 20, programDir: dir, workDir: t.TempDir()}
}

func post(t *testing.T, s *server, body string, timeout string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", "/", strings.NewReader(body))
	if timeout != "" {
		r.Header.Set("Conversion-Timeout", timeout)
	}
	w := httptest.NewRecorder()
	s.convert(w, r)
	return w
}

func TestConvertReturnsPdfInTar(t *testing.T) {
	s := &server{cfg: fakeProgramDir(t), slot: make(chan struct{}, 1)}
	w := post(t, s, "document", "10")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	tr := tar.NewReader(bytes.NewReader(w.Body.Bytes()))
	h, err := tr.Next()
	if err != nil || h.Name != "file.pdf" {
		t.Fatalf("first entry %v, %v", h, err)
	}
	if b, _ := io.ReadAll(tr); string(b) != "document" {
		t.Fatalf("pdf content %q", b)
	}
	if left, _ := os.ReadDir(s.cfg.workDir); len(left) != 0 {
		t.Fatalf("job directory left behind: %v", left)
	}
}

func TestBadHeaders(t *testing.T) {
	s := &server{cfg: fakeProgramDir(t), slot: make(chan struct{}, 1)}
	for _, timeout := range []string{"", "0", "998", "abc"} {
		if w := post(t, s, "document", timeout); w.Code != http.StatusBadRequest {
			t.Errorf("Conversion-Timeout %q: status %d", timeout, w.Code)
		}
	}
}

func TestFailureAndTimeout(t *testing.T) {
	s := &server{cfg: fakeProgramDir(t), slot: make(chan struct{}, 1)}
	if w := post(t, s, "fail", "10"); w.Code != http.StatusInternalServerError {
		t.Errorf("failed conversion: status %d", w.Code)
	}
	started := time.Now()
	if w := post(t, s, "sleep", "1"); w.Code != http.StatusGatewayTimeout {
		t.Errorf("timeout: status %d", w.Code)
	}
	if time.Since(started) > 5*time.Second {
		t.Errorf("the process was not killed at the deadline")
	}
}

func TestCapOnSimultaneousConversions(t *testing.T) {
	s := &server{cfg: fakeProgramDir(t), slot: make(chan struct{}, 1)}
	s.slot <- struct{}{}
	if w := post(t, s, "document", "10"); w.Code != http.StatusServiceUnavailable {
		t.Errorf("status %d", w.Code)
	}
}

func TestDocumentTooLarge(t *testing.T) {
	cfg := fakeProgramDir(t)
	cfg.maxBytes = 4
	s := &server{cfg: cfg, slot: make(chan struct{}, 1)}
	if w := post(t, s, "document", "10"); w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status %d", w.Code)
	}
}
