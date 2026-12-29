package main

import (
	"encoding/json"
	"net"
	"net/http"
	"sync"
	"time"
)

var buckets = map[string]int{}
var bucketLock sync.Mutex
var minute int64

func allowed(r *http.Request) bool {
	cap := 0
	switch r.URL.Path {
	case "/api/session", "/auth/login", "/auth/callback":
		cap = 60
	case "/hooks/payment":
		cap = 600
	default:
		return true
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	bucketLock.Lock()
	defer bucketLock.Unlock()
	now := time.Now().Unix() / 60
	if minute != now {
		buckets = map[string]int{}
		minute = now
	}
	key := host + r.URL.Path
	if len(buckets) > 10000 && buckets[key] == 0 {
		return false
	}
	buckets[key]++
	return buckets[key] <= cap
}
func summary(w http.ResponseWriter, r *http.Request) {
	tenant, _, ok := identity(r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}
	authDone(r)
	rows, e := db.QueryContext(r.Context(), `SELECT ticket_status, created_day, count(*) FROM tickets WHERE tenant=$1 GROUP BY 1,2`, tenant)
	if fail(w, e) {
		return
	}
	defer rows.Close()
	counts, days := map[string]int{}, map[string]int{}
	for rows.Next() {
		var s string
		var d int64
		var n int
		if fail(w, rows.Scan(&s, &d, &n)) {
			return
		}
		counts[s] += n
		if d >= time.Now().Unix()/86400-15 {
			days[time.Unix(d*86400, 0).UTC().Format("2006-01-02")] += n
		}
	}
	if !fail(w, rows.Err()) {
		w.Header().Set("Content-Type", "application/json")
		timing(w, r)
		json.NewEncoder(w).Encode(map[string]any{"counts": counts, "days": days})
	}
}
