// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type receivedRequest struct {
	path     string
	apiToken string
}

func connectTo(t *testing.T) (*Connection, <-chan receivedRequest) {
	t.Helper()
	received := make(chan receivedRequest, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- receivedRequest{path: r.URL.Path, apiToken: r.Header.Get("api-token")}
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/landing", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(server.Close)
	conn, err := newClient(t, `{"baseUrl":"`+server.URL+`","apiToken":" token-123\n"}`)
	if err != nil {
		t.Fatalf("NewClient() unexpected error: %v", err)
	}
	return conn, received
}

func statusOf(t *testing.T, conn *Connection, req *http.Request) int {
	t.Helper()
	resp, err := conn.HTTPClient.Do(req)
	if err != nil {
		t.Fatalf("Do() unexpected error: %v", err)
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

func newGet(t *testing.T, url string) *http.Request {
	t.Helper()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	return req
}

func TestHTTPClientSendsTrimmedAPITokenHeader(t *testing.T) {
	conn, received := connectTo(t)
	statusOf(t, conn, newGet(t, conn.BaseURL+"/api/v2/projects"))
	got := <-received
	if got.apiToken != "token-123" || got.path != "/api/v2/projects" {
		t.Fatalf("server received %+v, want api-token token-123 on /api/v2/projects", got)
	}
}

func TestHTTPClientSurfacesUnauthorizedResponse(t *testing.T) {
	conn, received := connectTo(t)
	status := statusOf(t, conn, newGet(t, conn.BaseURL+"/projects"))
	<-received
	if status != http.StatusUnauthorized || len(received) != 0 {
		t.Fatalf("status = %d with %d further requests, want one 401 and no retry", status, len(received))
	}
}

func TestHTTPClientDoesNotFollowRedirects(t *testing.T) {
	conn, received := connectTo(t)
	status := statusOf(t, conn, newGet(t, conn.BaseURL+"/redirect"))
	<-received
	if status != http.StatusFound || len(received) != 0 {
		t.Fatalf("status = %d with %d further requests, want the 302 itself and no request to /landing", status, len(received))
	}
}

func TestHTTPClientLeavesCallerRequestUnchanged(t *testing.T) {
	conn, received := connectTo(t)
	req := newGet(t, conn.BaseURL+"/projects")
	statusOf(t, conn, req)
	<-received
	if got := req.Header.Get("api-token"); got != "" {
		t.Fatalf("caller request api-token header = %q, want it unset", got)
	}
}
