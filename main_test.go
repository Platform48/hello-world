package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTestEndpointTopLevelWithQueryParams(t *testing.T) {
	router := setupRouter()
	req := httptest.NewRequest(http.MethodGet, "/test?hello=world&hello=again&foo=bar", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if body["path"] != "/test" {
		t.Fatalf("expected path /test, got %v", body["path"])
	}

	assertSegments(t, body["pathSegments"], []string{"test"})
	assertQueryParams(t, body["queryParams"], map[string][]string{
		"foo":   {"bar"},
		"hello": {"world", "again"},
	})
}

func TestTestEndpointThreeSegmentsWithQueryParams(t *testing.T) {
	router := setupRouter()
	req := httptest.NewRequest(http.MethodGet, "/test/waffle/syrup?flavor=maple", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if body["path"] != "/test/waffle/syrup" {
		t.Fatalf("expected path /test/waffle/syrup, got %v", body["path"])
	}

	assertSegments(t, body["pathSegments"], []string{"test", "waffle", "syrup"})
	assertQueryParams(t, body["queryParams"], map[string][]string{
		"flavor": {"maple"},
	})
}

func assertSegments(t *testing.T, actual any, expected []string) {
	t.Helper()

	values, ok := actual.([]any)
	if !ok {
		t.Fatalf("expected pathSegments to be an array, got %T", actual)
	}

	if len(values) != len(expected) {
		t.Fatalf("expected %d segments, got %d", len(expected), len(values))
	}

	for i, want := range expected {
		if values[i] != want {
			t.Fatalf("expected segment %d to be %q, got %v", i, want, values[i])
		}
	}
}

func assertQueryParams(t *testing.T, actual any, expected map[string][]string) {
	t.Helper()

	params, ok := actual.(map[string]any)
	if !ok {
		t.Fatalf("expected queryParams to be an object, got %T", actual)
	}

	if len(params) != len(expected) {
		t.Fatalf("expected %d query params, got %d", len(expected), len(params))
	}

	for key, wantValues := range expected {
		rawValues, ok := params[key]
		if !ok {
			t.Fatalf("expected query param %q to be present", key)
		}

		values, ok := rawValues.([]any)
		if !ok {
			t.Fatalf("expected query param %q to be an array, got %T", key, rawValues)
		}

		if len(values) != len(wantValues) {
			t.Fatalf("expected %d values for query param %q, got %d", len(wantValues), key, len(values))
		}

		for i, want := range wantValues {
			if values[i] != want {
				t.Fatalf("expected query param %q value %d to be %q, got %v", key, i, want, values[i])
			}
		}
	}
}
