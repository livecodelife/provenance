package remote

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/livecodelife/provenance/remote/remotetest"
)

func apiErr(status int, code string, wait time.Duration) *APIError {
	return &APIError{Status: status, Code: code, Message: "m", RetryAfter: wait}
}

func TestRateLimitWaitRecognisesTheRateLimitFailures(t *testing.T) {
	cases := []struct {
		name string
		err  error
		ok   bool
		wait time.Duration
	}{
		{"429", apiErr(429, "rate_limited", 7*time.Second), true, 7 * time.Second},
		{"429 without timing", apiErr(429, "rate_limited", 0), true, 0},
		{"today's backend: 502 upstream_error", apiErr(502, "upstream_error", 0), true, 0},
		{"wrapped", fmt.Errorf("x version 1: %w", apiErr(429, "rate_limited", 3*time.Second)), true, 3 * time.Second},
		{"502 upstream_auth is a sign-in problem", apiErr(502, "upstream_auth", 0), false, 0},
		{"500", apiErr(500, "internal", 0), false, 0},
		{"409", apiErr(409, "conflict", 0), false, 0},
		{"not an API error", errors.New("boom"), false, 0},
		{"nil", nil, false, 0},
	}
	for _, c := range cases {
		wait, ok := RateLimitWait(c.err)
		if ok != c.ok || wait != c.wait {
			t.Errorf("%s: RateLimitWait = %v, %v; want %v, %v", c.name, wait, ok, c.wait, c.ok)
		}
	}
}

// sleeps returns a Pacing sleep that records the waits and never blocks.
func recorder(log *[]time.Duration) func(context.Context, time.Duration) error {
	return func(_ context.Context, d time.Duration) error {
		*log = append(*log, d)
		return nil
	}
}

func TestPacedWaitsAsLongAsTheServerAsksAndRetries(t *testing.T) {
	var slept []time.Duration
	var notified []int
	c := &Client{Pacing: Pacing{MaxWait: time.Hour, Backoff: 5 * time.Second, Sleep: recorder(&slept), Notify: func(_ time.Duration, attempt int, _ error) { notified = append(notified, attempt) }}}
	calls := 0
	err := c.paced(context.Background(), func() error {
		calls++
		if calls <= 2 {
			return apiErr(429, "rate_limited", 2*time.Second)
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
	if len(slept) != 2 || slept[0] != 2*time.Second || slept[1] != 2*time.Second {
		t.Fatalf("slept %v, want two waits of 2s", slept)
	}
	if len(notified) != 2 || notified[0] != 1 || notified[1] != 2 {
		t.Fatalf("notified attempts %v", notified)
	}
}

func TestPacedBacksOffWhenTheServerGivesNoTiming(t *testing.T) {
	var slept []time.Duration
	c := &Client{Pacing: Pacing{MaxWait: 24 * time.Hour, Backoff: 5 * time.Second, Sleep: recorder(&slept)}}
	calls := 0
	err := c.paced(context.Background(), func() error {
		calls++
		if calls <= 6 {
			return apiErr(502, "upstream_error", 0)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []time.Duration{5 * time.Second, 10 * time.Second, 20 * time.Second, 40 * time.Second, 60 * time.Second, 60 * time.Second}
	if fmt.Sprint(slept) != fmt.Sprint(want) {
		t.Fatalf("slept %v, want %v", slept, want)
	}
}

func TestPacedGivesUpWhenTheNextWaitWouldPassTheBound(t *testing.T) {
	var slept []time.Duration
	c := &Client{Pacing: Pacing{MaxWait: 10 * time.Second, Backoff: time.Second, Sleep: recorder(&slept)}}
	calls := 0
	err := c.paced(context.Background(), func() error {
		calls++
		return apiErr(429, "rate_limited", 6*time.Second)
	})
	var limited *RateLimitedError
	if !errors.As(err, &limited) {
		t.Fatalf("err = %v, want a RateLimitedError", err)
	}
	if limited.Waited != 6*time.Second || len(slept) != 1 || calls != 2 {
		t.Fatalf("waited=%v slept=%v calls=%d", limited.Waited, slept, calls)
	}
	var inner *APIError
	if !errors.As(err, &inner) || inner.Status != 429 {
		t.Fatalf("the rate-limit failure must stay reachable with errors.As, got %v", err)
	}
	for _, want := range []string{"rate limit", "6s"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message %q lacks %q", err.Error(), want)
		}
	}
}

func TestPacedWithoutAWaitBudgetNeverRetries(t *testing.T) {
	var slept []time.Duration
	c := &Client{Pacing: Pacing{Sleep: recorder(&slept)}}
	want := apiErr(429, "rate_limited", time.Second)
	calls := 0
	err := c.paced(context.Background(), func() error { calls++; return want })
	if err != error(want) || calls != 1 || len(slept) != 0 {
		t.Fatalf("err=%v calls=%d slept=%v", err, calls, slept)
	}
}

func TestPacedReturnsOtherFailuresAtOnce(t *testing.T) {
	var slept []time.Duration
	c := &Client{Pacing: Pacing{MaxWait: time.Hour, Sleep: recorder(&slept)}}
	want := apiErr(409, "conflict", 0)
	calls := 0
	err := c.paced(context.Background(), func() error { calls++; return want })
	if err != error(want) || calls != 1 || len(slept) != 0 {
		t.Fatalf("err=%v calls=%d slept=%v", err, calls, slept)
	}
}

func TestPacedKeepsTheIntervalBetweenWrites(t *testing.T) {
	var slept []time.Duration
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	c := &Client{Pacing: Pacing{Interval: time.Second, Sleep: func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		now = now.Add(d)
		return nil
	}, Now: func() time.Time { return now }}}
	for i := 0; i < 3; i++ {
		if err := c.paced(context.Background(), func() error { return nil }); err != nil {
			t.Fatal(err)
		}
		now = now.Add(300 * time.Millisecond)
	}
	if len(slept) != 2 || slept[0] != 700*time.Millisecond || slept[1] != 700*time.Millisecond {
		t.Fatalf("slept %v, want two waits of 700ms (none before the first write)", slept)
	}
}

func TestPacedStopsWhenTheContextEndsDuringAWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	c := &Client{Pacing: Pacing{MaxWait: time.Hour, Sleep: func(ctx context.Context, d time.Duration) error { cancel(); return ctx.Err() }}}
	err := c.paced(ctx, func() error { return apiErr(429, "rate_limited", time.Second) })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

// limiter fronts the fake record server and refuses the first n writes.
type limiter struct {
	mu     sync.Mutex
	refuse int
	status int
	code   string
	retry  string
	puts   int
}

func (l *limiter) wrap(t *testing.T, srv *remotetest.Server) *httptest.Server {
	t.Helper()
	target, _ := url.Parse(srv.URL())
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: target.Scheme, Host: target.Host})
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			l.mu.Lock()
			l.puts++
			refuse := l.puts <= l.refuse || l.refuse < 0
			l.mu.Unlock()
			if refuse {
				if l.retry != "" {
					w.Header().Set("Retry-After", l.retry)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(l.status)
				fmt.Fprintf(w, `{"error":{"code":%q,"message":"slow down"}}`, l.code)
				return
			}
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(front.Close)
	return front
}

func pacedClient(front *httptest.Server, p Pacing) *Client {
	return &Client{Base: front.URL + "/v1", Auth: func(ctx context.Context, fn func(string) error) error { return fn("tok") }, Pacing: p}
}

func TestApplyPublishWaitsOutARateLimitAndFinishes(t *testing.T) {
	_, srv := newClient(t)
	front := (&limiter{refuse: 2, status: 429, code: "rate_limited", retry: "3"}).wrap(t, srv)
	var slept []time.Duration
	c := pacedClient(front, Pacing{MaxWait: time.Hour, Backoff: time.Second, Sleep: recorder(&slept)})
	st := localStore(t, 3)
	plan, err := PlanPublish(context.Background(), st, []string{testID}, c)
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyPublish(context.Background(), plan, c, "", nil, nil); err != nil {
		t.Fatal(err)
	}
	if srv.Versions(testID) != 3 {
		t.Fatalf("server has %d versions, want 3", srv.Versions(testID))
	}
	if len(slept) != 2 || slept[0] != 3*time.Second {
		t.Fatalf("slept %v, want two waits of 3s", slept)
	}
}

func TestApplyPublishCopesWithTodaysBackendSending502(t *testing.T) {
	_, srv := newClient(t)
	front := (&limiter{refuse: 1, status: 502, code: "upstream_error"}).wrap(t, srv)
	var slept []time.Duration
	c := pacedClient(front, Pacing{MaxWait: time.Hour, Backoff: 4 * time.Second, Sleep: recorder(&slept)})
	st := localStore(t, 2)
	plan, _ := PlanPublish(context.Background(), st, []string{testID}, c)
	if err := ApplyPublish(context.Background(), plan, c, "", nil, nil); err != nil {
		t.Fatal(err)
	}
	if srv.Versions(testID) != 2 || len(slept) != 1 || slept[0] != 4*time.Second {
		t.Fatalf("versions=%d slept=%v", srv.Versions(testID), slept)
	}
}

func TestApplyPublishGivesUpWithAClearErrorAndKeepsWhatItWrote(t *testing.T) {
	_, srv := newClient(t)
	front := (&limiter{refuse: -1, status: 429, code: "rate_limited", retry: "30"}).wrap(t, srv)
	var slept []time.Duration
	c := pacedClient(front, Pacing{MaxWait: time.Minute, Sleep: recorder(&slept)})
	st := localStore(t, 2)
	plan, _ := PlanPublish(context.Background(), st, []string{testID}, c)
	err := ApplyPublish(context.Background(), plan, c, "", nil, nil)
	var limited *RateLimitedError
	if !errors.As(err, &limited) {
		t.Fatalf("err = %v, want a RateLimitedError", err)
	}
	if !strings.Contains(err.Error(), testID+" version 1") {
		t.Errorf("the error must name the record and version: %v", err)
	}
	if limited.Waited != time.Minute {
		t.Errorf("waited %v, want 1m (two 30s waits fit the bound, a third would pass it)", limited.Waited)
	}
}
