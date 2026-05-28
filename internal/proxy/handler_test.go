package proxy

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestReplaceModel(t *testing.T) {
	body := []byte(`{"model":"old","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	got := replaceModel(body, "old", "new")
	if !strings.Contains(string(got), `"model":"new"`) {
		t.Fatalf("expected model to be replaced, got %s", string(got))
	}
	if !strings.Contains(string(got), `"stream":true`) {
		t.Fatalf("expected stream field preserved, got %s", string(got))
	}
}

func TestClassify429(t *testing.T) {
	tests := []struct {
		name string
		body string
		want responseAction
	}{
		{name: "spend cap", body: `{"error":{"message":"spend limit reached"}}`, want: actionStopNoRetry},
		{name: "concurrent", body: `{"error":{"message":"too many concurrent requests"}}`, want: actionRetrySameWithDelay},
		{name: "generic", body: `rate limit exceeded`, want: actionRetryNextEndpoint},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &http.Response{StatusCode: 429, Body: io.NopCloser(strings.NewReader(tt.body))}
			got := classify429(resp)
			if got != tt.want {
				t.Fatalf("classify429() = %v, want %v", got, tt.want)
			}
		})
	}
}
