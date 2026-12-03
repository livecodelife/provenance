package remote

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// answering starts a server that answers every request with the given status, headers and body.
func answering(t *testing.T, status int, header map[string]string, body string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for k, v := range header {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return &Client{Base: srv.URL + "/v1", Auth: func(ctx context.Context, fn func(string) error) error { return fn("tok") }}
}

func failure(t *testing.T, c *Client) *APIError {
	t.Helper()
	_, err := c.GetRecord(context.Background(), testID)
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("err = %T %v, want *APIError", err, err)
	}
	return apiErr
}

func TestAPIErrorCarriesTheRetryAfterHeader(t *testing.T) {
	c := answering(t, 429, map[string]string{"Retry-After": "17"}, `{"error":{"code":"rate_limited","message":"slow","details":{"retry_after":99}}}`)
	e := failure(t, c)
	if e.Status != 429 || e.Code != "rate_limited" || e.RetryAfter != 17*time.Second {
		t.Fatalf("%+v: the header wins over the details", e)
	}
}

func TestAPIErrorFallsBackToTheRetryAfterDetail(t *testing.T) {
	c := answering(t, 429, nil, `{"error":{"code":"rate_limited","message":"slow","details":{"retry_after":9}}}`)
	if e := failure(t, c); e.RetryAfter != 9*time.Second {
		t.Fatalf("RetryAfter = %v, want 9s", e.RetryAfter)
	}
}

func TestAPIErrorRetryAfterIsZeroWithoutTimingAndCappedAnHour(t *testing.T) {
	if e := failure(t, answering(t, 502, nil, `{"error":{"code":"upstream_error","message":"Your PDS rejected the request"}}`)); e.RetryAfter != 0 || e.Status != 502 {
		t.Fatalf("%+v: today's backend sends no timing", e)
	}
	if e := failure(t, answering(t, 429, map[string]string{"Retry-After": "Wed, 21 Oct 2026 07:28:00 GMT"}, `{}`)); e.RetryAfter != 0 {
		t.Fatalf("an HTTP-date Retry-After is not read, got %v", e.RetryAfter)
	}
	if e := failure(t, answering(t, 429, map[string]string{"Retry-After": "999999"}, `{}`)); e.RetryAfter != time.Hour {
		t.Fatalf("RetryAfter = %v, want it capped at one hour", e.RetryAfter)
	}
}

func TestAPIErrorTextIsUnchangedByRetryAfter(t *testing.T) {
	e := &APIError{Status: 429, Code: "rate_limited", Message: "slow", RequestID: "abc", RetryAfter: 5 * time.Second}
	if got := e.Error(); !strings.HasPrefix(got, "rate_limited (HTTP 429): slow") || !strings.Contains(got, "(request abc)") {
		t.Fatalf("Error() = %q", got)
	}
}
