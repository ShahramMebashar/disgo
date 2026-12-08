package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

var httpClient = &http.Client{Timeout: 60 * time.Second}

type statusError struct {
	url    string
	status int
	body   string
}

// Error implements error.
func (e *statusError) Error() string {
	return fmt.Sprintf("POST %s: status %d: %s", e.url, e.status, e.body)
}

// postOK POSTs an empty body to url and requires a 2xx response.
func postOK(ctx context.Context, url string) error { return postJSON(ctx, url, nil) }

// postJSON POSTs body (nil: none) as JSON and fails on a non-2xx status.
func postJSON(ctx context.Context, url string, body any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
	if resp.StatusCode/100 != 2 {
		return &statusError{url: url, status: resp.StatusCode, body: string(msg)}
	}
	return nil
}

// probeTestAPI fails fast when Disgo was built without -tags disgotest.
func probeTestAPI(ctx context.Context, disgoURL string) error {
	err := postOK(ctx, disgoURL+"/__test/drain")
	var se *statusError
	if errors.As(err, &se) && se.status == http.StatusNotFound {
		return errors.New("disgo has no /__test/drain: build it with -tags disgotest")
	}
	return err
}

// disgoRevision is the build revision the Disgo test build reports.
func disgoRevision(ctx context.Context, disgoURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, disgoURL+"/__test/build", nil)
	if err != nil {
		return "", err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	var b struct {
		Revision string `json:"revision"`
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s/__test/build: status %d", disgoURL, resp.StatusCode)
	}
	err = json.NewDecoder(resp.Body).Decode(&b)
	return b.Revision, err
}
