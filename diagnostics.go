package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var profile = os.Getenv("PROFILE_LATENCY") == "yes"

type phaseKey struct{}
type phases struct {
	start time.Time
	auth  time.Duration
	queue int64
}

var stall atomic.Int64

// The probe performs no database or network work. A late wakeup indicates
// process scheduling delay independent of the current query.
func probe(ctx context.Context) {
	for ctx.Err() == nil {
		t := time.Now()
		time.Sleep(50 * time.Millisecond)
		if time.Since(t) > 150*time.Millisecond {
			stall.Store(time.Now().UnixMilli())
		}
	}
}
func beginTiming(r *http.Request) *http.Request {
	if !profile {
		return r
	}
	p := &phases{start: time.Now(), queue: db.Stats().WaitCount}
	return r.WithContext(context.WithValue(r.Context(), phaseKey{}, p))
}
func authDone(r *http.Request) {
	if p, ok := r.Context().Value(phaseKey{}).(*phases); ok {
		p.auth = time.Since(p.start)
	}
}
func timing(w http.ResponseWriter, r *http.Request) {
	if p, ok := r.Context().Value(phaseKey{}).(*phases); ok {
		d := time.Since(p.start)
		w.Header().Set("Server-Timing", fmt.Sprintf("auth;dur=%.3f, dbread;dur=%.3f", float64(p.auth.Microseconds())/1000, float64((d-p.auth).Microseconds())/1000))
		w.Header().Set("X-Profile-Pool", fmt.Sprint(db.Stats().WaitCount-p.queue))
		w.Header().Set("X-Profile-Late", fmt.Sprint(stall.Load() >= p.start.UnixMilli()))
	}
}
