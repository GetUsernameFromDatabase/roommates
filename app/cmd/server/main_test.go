package main

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"roommates/internal/services"

	"golang.org/x/crypto/bcrypt"
)

func TestMain(m *testing.M) {
	services.BcryptCost = bcrypt.MinCost
	os.Exit(m.Run())
}

// a page comes back gzipped and whole, a CSS file as it is, and an SSE stream's headers reach
// the browser on the first flush, before any event is written
func TestCompressPages(t *testing.T) {
	t.Parallel()
	page := strings.Repeat("<p>hello</p>", 500)
	release := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/page", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, page)
	})
	mux.HandleFunc("/style.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		_, _ = io.WriteString(w, page)
	})
	mux.HandleFunc("/events", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		<-release
	})
	srv := httptest.NewServer(compressPages(mux))
	defer srv.Close()
	defer close(release)

	// get returns the Content-Encoding and, when read, the body as gzip-decoded text
	get := func(path, accept string, read bool) (string, string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		// set by hand, so the client leaves the body compressed
		req.Header.Set("Accept-Encoding", "gzip")
		req.Header.Set("Accept", accept)
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		defer func() { _ = res.Body.Close() }()
		enc := res.Header.Get("Content-Encoding")
		if !read {
			return enc, ""
		}
		zr, err := gzip.NewReader(res.Body)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		body, err := io.ReadAll(zr)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		return enc, string(body)
	}

	if enc, body := get("/page", "text/html", true); enc != "gzip" || body != page {
		t.Fatalf("page Content-Encoding %q, body %d bytes", enc, len(body))
	}
	if enc, _ := get("/style.css", "text/css", false); enc != "" {
		t.Fatalf("CSS Content-Encoding %q", enc)
	}
	// the handler is still blocked, so a response here means the flush went out
	if enc, _ := get("/events", "text/event-stream", false); enc != "" {
		t.Fatalf("stream Content-Encoding %q", enc)
	}
}
