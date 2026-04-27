package main

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
	"time"
)

// Summary aggregates one polling round.
type Summary struct {
	CheckedAt string   `json:"checked_at"`
	Total     int      `json:"total"`
	Healthy   int      `json:"healthy"`
	Results   []Result `json:"results"`
}

// BuildSummary counts healthy results and stamps the round.
func BuildSummary(results []Result, now time.Time) Summary {
	s := Summary{CheckedAt: now.UTC().Format(time.RFC3339), Total: len(results), Results: results}
	for _, r := range results {
		if r.OK {
			s.Healthy++
		}
	}
	return s
}

// WriteJSON encodes the summary as a single line of JSON.
func WriteJSON(w io.Writer, s Summary) error {
	return json.NewEncoder(w).Encode(s)
}

// WriteTable prints one aligned row per endpoint.
func WriteTable(w io.Writer, s Summary) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tSTATUS\tCODE\tLATENCY\tNOTE")
	for _, r := range s.Results {
		note := r.Error
		if note == "" {
			note = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%d\t%.1fms\t%s\n", r.Name, statusWord(r), r.Status, r.Latency, note)
	}
	fmt.Fprintf(tw, "\n%d/%d healthy at %s\n", s.Healthy, s.Total, s.CheckedAt)
	return tw.Flush()
}

func statusWord(r Result) string {
	if r.OK {
		return "ok"
	}
	return "fail"
}
