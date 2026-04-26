package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Result is the outcome of a single health check.
type Result struct {
	Name    string  `json:"name"`
	URL     string  `json:"url"`
	OK      bool    `json:"ok"`
	Status  int     `json:"status"`
	Latency float64 `json:"latency_ms"`
	Error   string  `json:"error,omitempty"`
	At      string  `json:"checked_at"`
}

// Poller runs checks with a bounded number of goroutines.
type Poller struct {
	Client  *http.Client
	Workers int
	Now     func() time.Time
}

// NewPoller returns a Poller that keeps workers checks in flight.
func NewPoller(workers int) *Poller {
	if workers < 1 {
		workers = 1
	}
	return &Poller{Client: &http.Client{}, Workers: workers, Now: time.Now}
}

// PollAll checks every endpoint and returns results in input order.
func (p *Poller) PollAll(ctx context.Context, eps []Endpoint) []Result {
	results := make([]Result, len(eps))
	sem := make(chan struct{}, p.Workers)
	var wg sync.WaitGroup
	for i, ep := range eps {
		wg.Add(1)
		go func(i int, ep Endpoint) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = p.PollOne(ctx, ep)
		}(i, ep)
	}
	wg.Wait()
	return results
}

// PollOne checks a single endpoint and reports failures as Result fields.
func (p *Poller) PollOne(ctx context.Context, ep Endpoint) Result {
	timeout := ep.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	res := Result{Name: ep.Name, URL: ep.URL}
	req, err := http.NewRequestWithContext(reqCtx, ep.Method, ep.URL, nil)
	if err != nil {
		res.Error = shortErr(err)
		res.At = p.Now().UTC().Format(time.RFC3339)
		return res
	}
	for k, v := range ep.Headers {
		req.Header.Set(k, v)
	}
	start := p.Now()
	resp, err := p.Client.Do(req)
	res.Latency = float64(p.Now().Sub(start).Microseconds()) / 1000
	res.At = p.Now().UTC().Format(time.RFC3339)
	if err != nil {
		res.Error = shortErr(err)
		return res
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	res.Status = resp.StatusCode
	res.OK = resp.StatusCode == ep.Expect
	if !res.OK {
		res.Error = fmt.Sprintf("expected %d, got %d", ep.Expect, resp.StatusCode)
	}
	return res
}

func shortErr(err error) string {
	msg := err.Error()
	if len(msg) > 160 {
		return msg[:160]
	}
	return msg
}
