package claude

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

const orgUUID = "org-123"

// fakeServer accepts only the cookie stored in *valid.
func fakeServer(t *testing.T, valid *atomic.Value, orgCalls *atomic.Int32) *httptest.Server {
	t.Helper()
	auth := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Cookie") != valid.Load().(string) {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			next(w, r)
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/organizations", auth(func(w http.ResponseWriter, _ *http.Request) {
		orgCalls.Add(1)
		fmt.Fprintf(w, `[{"uuid":%q,"name":"Personal"}]`, orgUUID)
	}))
	mux.HandleFunc("GET /api/organizations/{org}/usage", auth(func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("org") != orgUUID {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{
			"five_hour": {"utilization": 42.5, "resets_at": "2026-01-01T15:00:00Z"},
			"seven_day": {"utilization": 7, "resets_at": "2026-01-05T00:00:00+00:00"},
			"seven_day_opus": null
		}`)
	}))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestUsage(t *testing.T) {
	var valid atomic.Value
	valid.Store("sessionKey=good")
	var orgCalls atomic.Int32
	srv := fakeServer(t, &valid, &orgCalls)

	c := New(func(context.Context) (string, error) { return "sessionKey=good", nil }, "test").WithBaseURL(srv.URL)
	for range 2 {
		u, err := c.Usage(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if u.FiveHour == nil || u.FiveHour.Utilization != 42.5 {
			t.Fatalf("FiveHour = %+v", u.FiveHour)
		}
		if want := time.Date(2026, 1, 1, 15, 0, 0, 0, time.UTC); !u.FiveHour.ResetsAt.Equal(want) {
			t.Fatalf("ResetsAt = %v, want %v", u.FiveHour.ResetsAt, want)
		}
		if u.SevenDay == nil || u.SevenDay.Utilization != 7 {
			t.Fatalf("SevenDay = %+v", u.SevenDay)
		}
	}
	if n := orgCalls.Load(); n != 1 {
		t.Fatalf("organization looked up %d times, want 1 (should be cached)", n)
	}
}

func TestUsageRefreshesRejectedCookie(t *testing.T) {
	var valid atomic.Value
	valid.Store("sessionKey=old")
	var orgCalls atomic.Int32
	srv := fakeServer(t, &valid, &orgCalls)

	var sourceCalls atomic.Int32
	src := func(context.Context) (string, error) {
		sourceCalls.Add(1)
		return valid.Load().(string), nil
	}
	c := New(src, "test").WithBaseURL(srv.URL)
	if _, err := c.Usage(context.Background()); err != nil {
		t.Fatal(err)
	}

	// The user signs in again: the old cookie stops working.
	valid.Store("sessionKey=new")
	if _, err := c.Usage(context.Background()); err != nil {
		t.Fatalf("expected transparent re-auth, got %v", err)
	}
	if n := sourceCalls.Load(); n != 2 {
		t.Fatalf("cookie source called %d times, want 2", n)
	}
}

func TestUsageUnauthorized(t *testing.T) {
	var valid atomic.Value
	valid.Store("sessionKey=good")
	var orgCalls atomic.Int32
	srv := fakeServer(t, &valid, &orgCalls)

	c := New(func(context.Context) (string, error) { return "sessionKey=bad", nil }, "test").WithBaseURL(srv.URL)
	_, err := c.Usage(context.Background())
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("err = %v, want ErrUnauthorized", err)
	}
}

func TestUsageCookieSourceError(t *testing.T) {
	boom := errors.New("keychain locked")
	c := New(func(context.Context) (string, error) { return "", boom }, "test").WithBaseURL("http://127.0.0.1:0")
	if _, err := c.Usage(context.Background()); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}

func TestUsageServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "overloaded", http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)

	c := New(func(context.Context) (string, error) { return "x", nil }, "test").WithBaseURL(srv.URL)
	_, err := c.Usage(context.Background())
	if err == nil || errors.Is(err, ErrUnauthorized) {
		t.Fatalf("err = %v, want a non-auth HTTP error", err)
	}
}

func TestUserAgent(t *testing.T) {
	var got atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.Store(r.UserAgent())
		http.Error(w, "", http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	c := New(func(context.Context) (string, error) { return "x", nil }, "claude-tokens/1.0").WithBaseURL(srv.URL)
	_, _ = c.Usage(context.Background())
	if ua := got.Load(); ua != "claude-tokens/1.0" {
		t.Fatalf("User-Agent = %v", ua)
	}
}
