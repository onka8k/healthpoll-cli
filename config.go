package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Endpoint is one health check target from the INI file.
type Endpoint struct {
	Name    string
	URL     string
	Method  string
	Expect  int
	Timeout time.Duration
	Headers map[string]string
}

const (
	defaultTimeout = 3 * time.Second
	defaultMethod  = "GET"
	defaultExpect  = 200
)

// ParseConfig reads path and returns endpoints in file order.
func ParseConfig(path string) ([]Endpoint, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var (
		out     []Endpoint
		current *Endpoint
		lineNo  int
	)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("%s:%d: unterminated section", path, lineNo)
			}
			name := strings.TrimSpace(line[1 : len(line)-1])
			if name == "" {
				return nil, fmt.Errorf("%s:%d: empty section name", path, lineNo)
			}
			out = append(out, Endpoint{
				Name:    name,
				Method:  defaultMethod,
				Expect:  defaultExpect,
				Timeout: defaultTimeout,
				Headers: map[string]string{},
			})
			current = &out[len(out)-1]
			continue
		}
		if current == nil {
			return nil, fmt.Errorf("%s:%d: key outside a section", path, lineNo)
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s:%d: expected key = value", path, lineNo)
		}
		if err := applyKey(current, strings.TrimSpace(key), strings.TrimSpace(value)); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no endpoints defined", path)
	}
	for _, ep := range out {
		if ep.URL == "" {
			return nil, fmt.Errorf("%s: endpoint %q has no url", path, ep.Name)
		}
	}
	return out, nil
}

func applyKey(ep *Endpoint, key, value string) error {
	switch {
	case key == "url":
		ep.URL = value
	case key == "method":
		ep.Method = strings.ToUpper(value)
	case key == "timeout":
		d, err := time.ParseDuration(value)
		if err != nil || d <= 0 {
			return fmt.Errorf("bad timeout %q", value)
		}
		ep.Timeout = d
	case key == "expect":
		code, err := strconv.Atoi(value)
		if err != nil || code < 100 || code > 599 {
			return fmt.Errorf("bad expect %q", value)
		}
		ep.Expect = code
	case strings.HasPrefix(key, "header."):
		name := strings.TrimSpace(strings.TrimPrefix(key, "header."))
		if name == "" {
			return fmt.Errorf("empty header name")
		}
		ep.Headers[name] = value
	default:
		return fmt.Errorf("unknown key %q", key)
	}
	return nil
}
