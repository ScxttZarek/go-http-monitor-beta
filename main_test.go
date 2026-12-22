package main

import (
    "bytes"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestRun(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path == "/redirect" { http.Redirect(w, r, "/", http.StatusFound); return }
        if r.URL.Path == "/fail" { w.WriteHeader(http.StatusServiceUnavailable); return }
        w.WriteHeader(http.StatusNoContent)
    }))
    defer server.Close()
    cases := []struct { path string; exit int; text string }{
        {"/", 0, "HTTP 204"}, {"/fail", 1, "HTTP 503"}, {"/redirect", 1, "HTTP 302"},
    }
    for _, c := range cases {
        var out, stderr bytes.Buffer
        if exit := run([]string{server.URL+c.path}, &out, &stderr); exit != c.exit || !strings.Contains(out.String(), c.text) {
            t.Fatalf("%s: got exit %d, output %q, error %q", c.path, exit, out.String(), stderr.String())
        }
    }
    var out, stderr bytes.Buffer
    if run([]string{"ftp://example.com"}, &out, &stderr) != 1 { t.Fatal("URL inválida aceita") }
    if run(nil, &out, &stderr) != 2 { t.Fatal("argumentos vazios aceitos") }
}
