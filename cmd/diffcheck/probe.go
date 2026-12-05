package main

import (
	"context"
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
func postOK(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
	if resp.StatusCode/100 != 2 {
		return &statusError{url: url, status: resp.StatusCode, body: string(body)}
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
