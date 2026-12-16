package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	handler, err := newHandler(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func TestIntegrationValidEvent(t *testing.T) {
	server := newTestServer(t)

	req, err := http.NewRequest(http.MethodPost, server.URL, strings.NewReader(`{"name":"tiger","customerId":"01234"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Ce-Id", "1")
	req.Header.Set("Ce-Source", "/test/integration")
	req.Header.Set("Ce-Type", "test")
	req.Header.Set("Ce-Specversion", "1.0")

	res, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("got status %d, want 200", res.StatusCode)
	}
	for header, want := range map[string]string{
		"Content-Type": "application/json",
		"Ce-Type":      "echo",
		"Ce-Source":    "function.eventViewer",
	} {
		if got := res.Header.Get(header); got != want {
			t.Errorf("got %s %q, want %q", header, got, want)
		}
	}
	if res.Header.Get("Ce-Id") == "" {
		t.Error("response has no Ce-Id")
	}
	var got Customer
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if want := (Customer{Name: "tiger", CustomerID: "01234"}); got != want {
		t.Errorf("got body %+v, want %+v", got, want)
	}
}

func TestIntegrationNotACloudEvent(t *testing.T) {
	server := newTestServer(t)

	res, err := server.Client().Post(server.URL, "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("got status %d, want 415", res.StatusCode)
	}
}

func TestIntegrationHealth(t *testing.T) {
	server := newTestServer(t)

	for _, path := range []string{"/health/liveness", "/health/readiness"} {
		res, err := server.Client().Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Errorf("%s: got status %d, want 200", path, res.StatusCode)
		}
	}
}
