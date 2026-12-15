package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "endpoints.ini")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestParseConfigDefaults(t *testing.T) {
	eps, err := ParseConfig(writeConfig(t, "# rpc nodes\n[gateway]\nurl = http://127.0.0.1/health\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(eps) != 1 {
		t.Fatalf("want 1 endpoint, got %d", len(eps))
	}
	ep := eps[0]
	if ep.Name != "gateway" || ep.Method != "GET" || ep.Expect != 200 || ep.Timeout != defaultTimeout {
		t.Fatalf("unexpected defaults: %+v", ep)
	}
}

func TestParseConfigKeys(t *testing.T) {
	body := "[archive]\nurl = http://127.0.0.1/h\nmethod = head\nexpect = 204\ntimeout = 750ms\nheader.X-Trace = abc\n"
	eps, err := ParseConfig(writeConfig(t, body))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ep := eps[0]
	if ep.Method != "HEAD" || ep.Expect != 204 || ep.Timeout != 750*time.Millisecond {
		t.Fatalf("unexpected endpoint: %+v", ep)
	}
	if ep.Headers["X-Trace"] != "abc" {
		t.Fatalf("headers = %v", ep.Headers)
	}
}

func TestParseConfigRejects(t *testing.T) {
	cases := map[string]string{
		"empty file":  "",
		"missing url": "[gateway]\ntimeout = 1s\n",
		"bad key":     "[gateway]\nurl = http://x/\ncolour = blue\n",
		"bad timeout": "[gateway]\nurl = http://x/\ntimeout = soon\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseConfig(writeConfig(t, body)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestPollOneHealthy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	res := NewPoller(2).PollOne(context.Background(), Endpoint{
		Name: "svc", URL: srv.URL, Method: "GET", Expect: 204, Timeout: time.Second,
	})
	if !res.OK || res.Status != 204 || res.Error != "" {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestPollOneMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	res := NewPoller(1).PollOne(context.Background(), Endpoint{
		Name: "svc", URL: srv.URL, Method: "GET", Expect: 200, Timeout: time.Second,
	})
	if res.OK || res.Status != 503 {
		t.Fatalf("expected a failed check: %+v", res)
	}
	if res.Error == "" {
		t.Fatal("expected a note about the mismatch")
	}
}

func TestPollAllKeepsOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	eps := []Endpoint{
		{Name: "alpha", URL: srv.URL, Method: "GET", Expect: 200, Timeout: time.Second},
		{Name: "beta", URL: srv.URL, Method: "GET", Expect: 200, Timeout: time.Second},
		{Name: "gamma", URL: srv.URL, Method: "GET", Expect: 200, Timeout: time.Second},
	}
	results := NewPoller(3).PollAll(context.Background(), eps)
	if len(results) != len(eps) {
		t.Fatalf("want %d results, got %d", len(eps), len(results))
	}
	for i, want := range []string{"alpha", "beta", "gamma"} {
		if results[i].Name != want {
			t.Fatalf("index %d = %q, want %q", i, results[i].Name, want)
		}
		if results[i].OK {
			t.Fatalf("%s should have failed", want)
		}
	}
}

func TestBuildSummaryCounts(t *testing.T) {
	results := []Result{{Name: "alpha", OK: true}, {Name: "beta", OK: false}}
	s := BuildSummary(results, time.Unix(0, 0).UTC())
	if s.Total != 2 || s.Healthy != 1 {
		t.Fatalf("unexpected summary: %+v", s)
	}
}
