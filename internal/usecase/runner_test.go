package usecase

import (
    "errors"
    "net/http"
    "net/http/httptest"
    "sync/atomic"
    "testing"
    "time"
)

func TestRun_All200(t *testing.T) {
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200)
    }))
    defer ts.Close()

    r := NewRunnerWithClient(ts.Client())
    rep, err := r.Run(ts.URL, 20, 5)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if rep.TotalRequests != 20 {
        t.Fatalf("expected total requests 20, got %d", rep.TotalRequests)
    }
    if rep.StatusCount[200] != 20 {
        t.Fatalf("expected 20 status 200, got %d", rep.StatusCount[200])
    }
}

func TestRun_MixedStatuses(t *testing.T) {
    var cnt int32
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        i := atomic.AddInt32(&cnt, 1)
        if i%3 == 0 {
            w.WriteHeader(500)
            return
        }
        w.WriteHeader(200)
    }))
    defer ts.Close()

    r := NewRunnerWithClient(ts.Client())
    rep, err := r.Run(ts.URL, 30, 6)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if rep.TotalRequests != 30 {
        t.Fatalf("expected total requests 30, got %d", rep.TotalRequests)
    }
    // verify counts roughly match distribution: every 3rd is 500 => ~10
    if rep.StatusCount[500] != 10 {
        t.Fatalf("expected 10 status 500, got %d", rep.StatusCount[500])
    }
    if rep.StatusCount[200] != 20 {
        t.Fatalf("expected 20 status 200, got %d", rep.StatusCount[200])
    }
}

// transport that always returns an error
type errRoundTripper struct{}

func (errRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
    return nil, errors.New("transport error")
}

func TestRun_TransportErrorCountsAsZero(t *testing.T) {
    client := &http.Client{
        Transport: errRoundTripper{},
        Timeout:   2 * time.Second,
    }
    r := NewRunnerWithClient(client)
    rep, err := r.Run("http://example.invalid", 5, 2)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if rep.TotalRequests != 5 {
        t.Fatalf("expected total requests 5, got %d", rep.TotalRequests)
    }
    if rep.StatusCount[0] != 5 {
        t.Fatalf("expected 5 transport errors (status 0), got %d", rep.StatusCount[0])
    }
}
