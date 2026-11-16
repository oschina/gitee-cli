package gitee

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitee.com/oschina/gitee-cli/internal/build"
)

func newTestClient(t *testing.T, handler http.Handler) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := NewClient("test-token", WithBaseURL(srv.URL))
	return c, srv
}

func TestNewClient_defaults(t *testing.T) {
	c := NewClient("my-token")
	if c.accessToken != "my-token" {
		t.Fatalf("expected token my-token, got %s", c.accessToken)
	}
	if c.baseURL != defaultBaseURL {
		t.Fatalf("expected default base URL, got %s", c.baseURL)
	}
}

func TestWithBaseURL(t *testing.T) {
	c := NewClient("tok", WithBaseURL("https://example.com"))
	if c.baseURL != "https://example.com" {
		t.Fatalf("expected custom base URL")
	}
}

func TestDo_successJSON(t *testing.T) {
	type payload struct {
		Login string `json:"login"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("expected Bearer test-token, got %s", got)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(payload{Login: "alice"})
	}))
	defer srv.Close()

	c := NewClient("test-token", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodGet, "/user", nil, nil)
	var result payload
	if err := c.do(req, &result); err != nil {
		t.Fatal(err)
	}
	if result.Login != "alice" {
		t.Fatalf("expected alice, got %s", result.Login)
	}
}

func TestDo_errorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"message": "not found"})
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodGet, "/missing", nil, nil)
	err := c.do(req, nil)
	if err == nil {
		t.Fatal("expected error for 404")
	}
	apiErr, ok := err.(*ErrorResponse)
	if !ok {
		t.Fatalf("expected *ErrorResponse, got %T", err)
	}
	if apiErr.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", apiErr.StatusCode)
	}
}

func TestDo_noContent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodDelete, "/res/1", nil, nil)
	if err := c.do(req, nil); err != nil {
		t.Fatal(err)
	}
}

func TestDo_errorEnvelopeWith2xxBase(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string][]string{"base": {"2FA required"}})
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodPost, "/repos/o/issues", nil, nil)
	var out Issue
	err := c.do(req, &out)
	apiErr, ok := err.(*ErrorResponse)
	if !ok {
		t.Fatalf("expected *ErrorResponse, got %T (%v)", err, err)
	}
	if apiErr.StatusCode != http.StatusOK || apiErr.Message != "2FA required" {
		t.Fatalf("unexpected error: %+v", apiErr)
	}
	if out.Number != "" {
		t.Fatalf("expected zero-value result, got %+v", out)
	}
}

func TestDo_errorEnvelopeWith2xxMessages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string][]string{"messages": {"repo is invalid"}})
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodPost, "/repos/o/issues", nil, nil)
	err := c.do(req, &Issue{})
	apiErr, ok := err.(*ErrorResponse)
	if !ok {
		t.Fatalf("expected *ErrorResponse, got %T", err)
	}
	if apiErr.Message != "repo is invalid" {
		t.Fatalf("unexpected message: %q", apiErr.Message)
	}
}

func TestDo_errorEnvelopeWith2xxMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "2FA required"})
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodPost, "/repos/o/issues", nil, nil)
	err := c.do(req, &Issue{})
	apiErr, ok := err.(*ErrorResponse)
	if !ok {
		t.Fatalf("expected *ErrorResponse, got %T (%v)", err, err)
	}
	if apiErr.Message != "2FA required" {
		t.Fatalf("unexpected message: %q", apiErr.Message)
	}
}

func TestDo_errorEnvelopeWith2xxStatusData(t *testing.T) {
	// Documented error shape {"status":N,"data":null,"message":"..."}; all keys
	// are envelope fields so it must still be surfaced as an error.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"status":404,"data":null,"message":"404 Not Found"}`)
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodPost, "/repos/o/issues", nil, nil)
	err := c.do(req, &Issue{})
	apiErr, ok := err.(*ErrorResponse)
	if !ok {
		t.Fatalf("expected *ErrorResponse, got %T", err)
	}
	if apiErr.Message != "404 Not Found" {
		t.Fatalf("unexpected message: %q", apiErr.Message)
	}
}

func TestDo_successPayloadWithMessageNotError(t *testing.T) {
	// Regression: the merge success body {"sha":...,"merged":true,"message":"..."}
	// carries a "message" field and was misclassified as an error envelope.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"sha":"4dda02ff531017856d1f7c0a4769a74006f402ac","merged":true,"message":"Pull Request 已成功合并"}`)
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodPut, "/repos/o/r/pulls/1/merge", nil, nil)
	var got struct {
		Sha     string `json:"sha"`
		Merged  bool   `json:"merged"`
		Message string `json:"message"`
	}
	if err := c.do(req, &got); err != nil {
		t.Fatalf("success payload with message must not be treated as an error: %v", err)
	}
	if !got.Merged || got.Sha == "" {
		t.Fatalf("unexpected payload: %+v", got)
	}
	// Nil decode targets (MergePull and friends) must not error either.
	req2, _ := c.newRequest(context.Background(), http.MethodPut, "/repos/o/r/pulls/1/merge", nil, nil)
	if err := c.do(req2, nil); err != nil {
		t.Fatalf("success message body with nil target must not error: %v", err)
	}
}

func TestDo_emptyBodyWithTargetErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodGet, "/repos/o", nil, nil)
	var out Issue
	if err := c.do(req, &out); err == nil {
		t.Fatal("expected error for empty 2xx body when a decode target is provided")
	}
}

func TestDo_emptyBodyWithNilTargetIsOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodDelete, "/repos/o", nil, nil)
	if err := c.do(req, nil); err != nil {
		t.Fatalf("empty 2xx body with nil target should not error: %v", err)
	}
}

func TestDo_successWithBaseObject(t *testing.T) {
	type prPayload struct {
		Number int               `json:"number"`
		Base   map[string]string `json:"base"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(prPayload{Number: 7, Base: map[string]string{"ref": "main"}})
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodGet, "/repos/o/pulls/7", nil, nil)
	var got prPayload
	if err := c.do(req, &got); err != nil {
		t.Fatalf("object-valued base field must not be treated as an error: %v", err)
	}
	if got.Number != 7 || got.Base["ref"] != "main" {
		t.Fatalf("unexpected payload: %+v", got)
	}
}

func TestDo_errorStatusWithMessagesKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string][]string{"messages": {"repo is invalid"}})
	}))
	defer srv.Close()

	c := NewClient("tok", WithBaseURL(srv.URL))
	req, _ := c.newRequest(context.Background(), http.MethodPost, "/repos/o/issues", nil, nil)
	err := c.do(req, nil)
	apiErr, ok := err.(*ErrorResponse)
	if !ok {
		t.Fatalf("expected *ErrorResponse, got %T", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Message != "repo is invalid" {
		t.Fatalf("unexpected error: %+v", apiErr)
	}
}

func TestNewRequest_queryParams(t *testing.T) {
	c := NewClient("tok", WithBaseURL("https://api.example.com"))
	req, err := c.newRequest(context.Background(), http.MethodGet, "/items", map[string]string{"page": "2", "per_page": "10"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	q := req.URL.Query()
	if q.Get("page") != "2" {
		t.Errorf("expected page=2, got %s", q.Get("page"))
	}
	if q.Get("per_page") != "10" {
		t.Errorf("expected per_page=10, got %s", q.Get("per_page"))
	}
}

func TestNewRequest_jsonBody(t *testing.T) {
	c := NewClient("tok", WithBaseURL("https://api.example.com"))
	body := map[string]string{"title": "hello"}
	req, err := c.newRequest(context.Background(), http.MethodPost, "/items", nil, body)
	if err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("Content-Type") != "application/json" {
		t.Errorf("expected application/json content type")
	}
	if got := req.Header.Get("User-Agent"); got != build.UserAgent() {
		t.Errorf("expected %q user agent, got %q", build.UserAgent(), got)
	}
}

func TestErrorResponse_Error(t *testing.T) {
	e := &ErrorResponse{StatusCode: 422, Message: "validation failed"}
	got := e.Error()
	want := "gitee: HTTP 422: validation failed"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestRawDoDoesNotAuthorizeCrossOrigin(t *testing.T) {
	var gotAuthorization string
	external := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthorization = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer external.Close()

	c := NewClient("secret-token", WithBaseURL("https://gitee.example.com/api/v5"))
	req, err := http.NewRequest(http.MethodGet, external.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if gotAuthorization != "" {
		t.Fatalf("cross-origin request leaked Authorization: %q", gotAuthorization)
	}
}

func TestRawDoAuthorizesConfiguredOrigin(t *testing.T) {
	var gotAuthorization, gotUserAgent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthorization = r.Header.Get("Authorization")
		gotUserAgent = r.Header.Get("User-Agent")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("secret-token", WithBaseURL(srv.URL+"/api/v5"))
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/user", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if gotAuthorization != "Bearer secret-token" {
		t.Fatalf("expected configured origin to receive token, got %q", gotAuthorization)
	}
	if gotUserAgent != build.UserAgent() {
		t.Fatalf("expected Gitee CLI user agent, got %q", gotUserAgent)
	}
}

func TestRawDoPreservesCustomUserAgent(t *testing.T) {
	var gotUserAgent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserAgent = r.Header.Get("User-Agent")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("secret-token", WithBaseURL(srv.URL))
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/user", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("User-Agent", "custom-client/1.0")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if gotUserAgent != "custom-client/1.0" {
		t.Fatalf("expected custom user agent to be preserved, got %q", gotUserAgent)
	}
}

func TestRedirectStripsAuthorizationAcrossOrigins(t *testing.T) {
	var redirectedAuthorization string
	external := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectedAuthorization = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer external.Close()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret-token" {
			t.Errorf("origin did not receive Authorization: %q", got)
		}
		http.Redirect(w, r, external.URL, http.StatusFound)
	}))
	defer origin.Close()

	c := NewClient("secret-token", WithBaseURL(origin.URL))
	req, err := http.NewRequest(http.MethodGet, origin.URL+"/redirect", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if redirectedAuthorization != "" {
		t.Fatalf("redirect leaked Authorization across origins: %q", redirectedAuthorization)
	}
}
