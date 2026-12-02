package inertia

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

// TestPage represents the parsed JSON payload returned by an Inertia XHR response.
type TestPage struct {
	Component string         `json:"component"`
	Props     map[string]any `json:"props"`
	URL       string         `json:"url"`
	Version   string         `json:"version"`
}

// AssertableInertia provides fluent assertions for Inertia HTTP responses in tests.
type AssertableInertia struct {
	t    *testing.T
	Page TestPage
}

// AssertInertia parses an Inertia JSON response (from a request with X-Inertia: true) and returns an assertion helper.
func AssertInertia(t *testing.T, rec *httptest.ResponseRecorder) *AssertableInertia {
	t.Helper()

	if got := rec.Header().Get("X-Inertia"); got != "true" {
		t.Fatalf("expected X-Inertia response header to be 'true', got %q (status=%d, body=%s)", got, rec.Code, rec.Body.String())
	}

	var page TestPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("failed to decode Inertia JSON response: %v (body=%s)", err, rec.Body.String())
	}

	return &AssertableInertia{t: t, Page: page}
}

// Component asserts the rendered Inertia page component name.
func (a *AssertableInertia) Component(expected string) *AssertableInertia {
	a.t.Helper()
	if a.Page.Component != expected {
		a.t.Fatalf("expected Inertia component %q, got %q", expected, a.Page.Component)
	}
	return a
}

// Has asserts that a top-level prop exists.
func (a *AssertableInertia) Has(key string) *AssertableInertia {
	a.t.Helper()
	if _, ok := a.Page.Props[key]; !ok {
		a.t.Fatalf("expected Inertia props to contain key %q, props=%v", key, a.Page.Props)
	}
	return a
}

// Where asserts that a top-level prop equals the expected value.
func (a *AssertableInertia) Where(key string, expected any) *AssertableInertia {
	a.t.Helper()
	val, ok := a.Page.Props[key]
	if !ok {
		a.t.Fatalf("expected Inertia props to contain key %q", key)
	}
	gotJSON, _ := json.Marshal(val)
	expJSON, _ := json.Marshal(expected)
	if string(gotJSON) != string(expJSON) {
		a.t.Fatalf("expected prop %q to be %s, got %s", key, expJSON, gotJSON)
	}
	return a
}
