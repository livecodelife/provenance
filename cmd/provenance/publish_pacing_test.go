package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/livecodelife/provenance/remote"
	"github.com/livecodelife/provenance/remote/remotetest"
)

// limitedFront fronts the fake record server, refusing the first n writes (all of them when n is negative).
func limitedFront(t *testing.T, srv *remotetest.Server, n int, status int, code, retry string) *int {
	t.Helper()
	target, _ := url.Parse(srv.URL())
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: target.Scheme, Host: target.Host})
	var mu sync.Mutex
	puts := 0
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			mu.Lock()
			puts++
			refuse := n < 0 || puts <= n
			mu.Unlock()
			if refuse {
				if retry != "" {
					w.Header().Set("Retry-After", retry)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				fmt.Fprintf(w, `{"error":{"code":%q,"message":"slow down"}}`, code)
				return
			}
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(front.Close)
	t.Setenv(remote.EnvBase, front.URL+"/v1")
	return &puts
}

func TestPublishPacingDefaults(t *testing.T) {
	t.Setenv("PROVISIO_PUBLISH_INTERVAL", "")
	t.Setenv("PROVISIO_PUBLISH_MAX_WAIT", "")
	p := publishPacing(&bytes.Buffer{})
	if p.Interval != time.Second || p.MaxWait != 10*time.Minute || p.Backoff != 5*time.Second {
		t.Fatalf("defaults = %+v, want interval 1s, max wait 10m, backoff 5s", p)
	}
}

func TestPublishPacingReadsTheEnvironmentAndIgnoresBadValues(t *testing.T) {
	t.Setenv("PROVISIO_PUBLISH_INTERVAL", "250ms")
	t.Setenv("PROVISIO_PUBLISH_MAX_WAIT", "2m")
	if p := publishPacing(&bytes.Buffer{}); p.Interval != 250*time.Millisecond || p.MaxWait != 2*time.Minute {
		t.Fatalf("pacing = %+v", p)
	}
	t.Setenv("PROVISIO_PUBLISH_INTERVAL", "0")
	if p := publishPacing(&bytes.Buffer{}); p.Interval != 0 {
		t.Fatalf("an interval of 0 turns pacing off, got %v", p.Interval)
	}
	t.Setenv("PROVISIO_PUBLISH_INTERVAL", "soon")
	t.Setenv("PROVISIO_PUBLISH_MAX_WAIT", "-5s")
	if p := publishPacing(&bytes.Buffer{}); p.Interval != time.Second || p.MaxWait != 10*time.Minute {
		t.Fatalf("bad values must fall back to the defaults, got %+v", p)
	}
}

func TestPublishPacingNotifyTellsTheUserWhyItWaits(t *testing.T) {
	var out bytes.Buffer
	publishPacing(&out).Notify(12*time.Second, 2, &remote.APIError{Status: 429, Code: "rate_limited"})
	for _, want := range []string{"rate limit", "12s"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("notice %q lacks %q", out.String(), want)
		}
	}
}

func TestPublishWaitsOutARateLimit(t *testing.T) {
	t.Setenv("PROVISIO_PUBLISH_INTERVAL", "0")
	_, srv := remoteEnv(t)
	root, cfg := checkRepo(t)
	_ = root
	puts := limitedFront(t, srv, 1, 429, "rate_limited", "1")
	signedIn(t)
	out, errOut, err := runCLI(t, "", "-c", cfg, "publish", "--all", "--yes")
	if err != nil || srv.Versions(chkID) != 1 || *puts < 2 {
		t.Fatalf("publish: %v versions=%d puts=%d\n%s\n%s", err, srv.Versions(chkID), *puts, out, errOut)
	}
	if !strings.Contains(out+errOut, "rate limit") || !strings.Contains(out, "published  "+chkID+" v1") {
		t.Fatalf("the wait must be reported and the version published:\n%s\n%s", out, errOut)
	}
}

func TestPublishCopesWithTodaysBackendSending502(t *testing.T) {
	t.Setenv("PROVISIO_PUBLISH_INTERVAL", "0")
	t.Setenv("PROVISIO_PUBLISH_MAX_WAIT", "1m")
	_, srv := remoteEnv(t)
	_, cfg := checkRepo(t)
	limitedFront(t, srv, 1, 502, "upstream_error", "")
	signedIn(t)
	// With no timing from the server the first wait is the 5s backoff.
	start := time.Now()
	out, errOut, err := runCLI(t, "", "-c", cfg, "publish", "--all", "--yes")
	if err != nil || srv.Versions(chkID) != 1 {
		t.Fatalf("publish: %v versions=%d\n%s\n%s", err, srv.Versions(chkID), out, errOut)
	}
	if time.Since(start) < 4*time.Second {
		t.Fatalf("the retry came after %v, want it to back off", time.Since(start))
	}
}

func TestPublishGivesUpWithAClearMessage(t *testing.T) {
	t.Setenv("PROVISIO_PUBLISH_INTERVAL", "0")
	t.Setenv("PROVISIO_PUBLISH_MAX_WAIT", "2s")
	_, srv := remoteEnv(t)
	_, cfg := checkRepo(t)
	limitedFront(t, srv, -1, 429, "rate_limited", "30")
	signedIn(t)
	_, _, err := runCLI(t, "", "-c", cfg, "publish", "--all", "--yes")
	if err == nil {
		t.Fatal("publish must fail when the rate limit outlasts the wait")
	}
	for _, want := range []string{"rate limit", "0 write(s)", "again"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message %q lacks %q", err.Error(), want)
		}
	}
	if srv.Versions(chkID) != 0 {
		t.Fatalf("nothing should have been written, got %d versions", srv.Versions(chkID))
	}
}
