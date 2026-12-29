package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Schedule struct {
	Subject string
	Minutes int
	Next    int64
}

// Collapse missed slots to a single run while preserving the original cadence.
func nextSlot(due, now, period int64) int64 {
	if due > now {
		return due
	}
	return due + ((now-due)/period+1)*period
}
func schedule(w http.ResponseWriter, r *http.Request) {
	tenant, role, ok := identity(r)
	if !ok {
		http.Error(w, "Sign in required", 401)
		return
	}
	var v Schedule
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "GET" {
		e := db.QueryRowContext(r.Context(), "SELECT subject,minutes,due FROM schedules WHERE tenant=$1", tenant).Scan(&v.Subject, &v.Minutes, &v.Next)
		if e != sql.ErrNoRows && fail(w, e) {
			return
		}
	} else {
		if role != "admin" {
			http.Error(w, "Admin required", 403)
			return
		}
		var data struct {
			Subject string
			Minutes int
		}
		if r.Method != "POST" || !decodeBody(w, r, 2048, &data) || data.Minutes < 0 || data.Minutes > 43200 || len(data.Subject) > 200 || (data.Minutes > 0 && strings.TrimSpace(data.Subject) == "") {
			http.Error(w, "Use a subject and an interval of 1 to 43200 minutes, or 0 to pause", 400)
			return
		}
		v.Subject = strings.TrimSpace(data.Subject)
		v.Minutes = data.Minutes
		if v.Minutes > 0 {
			v.Next = time.Now().Unix() + 60*int64(v.Minutes)
		}
		_, e := db.ExecContext(r.Context(), `INSERT INTO schedules(tenant,subject,minutes,due) VALUES($1,$2,$3,$4)
  ON CONFLICT(tenant) DO UPDATE SET subject=excluded.subject,minutes=excluded.minutes,due=excluded.due`, tenant, v.Subject, v.Minutes, v.Next)
		if fail(w, e) {
			return
		}
	}
	json.NewEncoder(w).Encode(v)
}

func dispatch(ctx context.Context) error {
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	var tenant string
	var v Schedule
	e = tx.QueryRowContext(ctx, "SELECT tenant,subject,minutes,due FROM schedules WHERE minutes>0 AND due<=$1 ORDER BY due LIMIT 1 FOR UPDATE SKIP LOCKED", now).Scan(&tenant, &v.Subject, &v.Minutes, &v.Next)
	if e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, "UPDATE schedules SET due=$1 WHERE tenant=$2", nextSlot(v.Next, now, int64(v.Minutes)*60), tenant); e != nil {
		return e
	}
	rule, e := getRule(tx, tenant)
	if e != nil {
		return e
	}
	t := Ticket{Tenant: tenant, Subject: v.Subject, Customer: "Scheduled review", Status: "Queued", Owner: "Unassigned", Priority: "Medium", Rule: rule, Created: now, Next: now + int64(rule.Delay)}
	e = tx.QueryRowContext(ctx, "INSERT INTO tickets(tenant,request_key,body) VALUES($1,$2,'{}') ON CONFLICT DO NOTHING RETURNING id", tenant, fmt.Sprintf("schedule:%d", v.Next)).Scan(&t.ID)
	if e == sql.ErrNoRows {
		return tx.Commit()
	}
	if e != nil {
		return e
	}
	t.note("Recurring workflow created this ticket")
	return persist(tx, t)
}
func scheduler(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			for n := 0; n < 32; n++ {
				if e := dispatch(ctx); e != nil {
					if e != sql.ErrNoRows {
						slog.Error("schedule dispatch failed", "type", fmt.Sprintf("%T", e))
					}
					break
				}
			}
		}
	}
}
