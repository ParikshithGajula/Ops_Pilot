package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/lib/pq"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"

	"time"
)

type Ticket struct {
	Trace                                                                                              []string
	Rule                                                                                               Rule
	ID                                                                                                 int
	Tenant, Key, Subject, Customer, Status, Owner, Priority, Intent, Sentiment, Draft, Source, Payment string
	Cents, Attempts                                                                                    int
	Created, Next                                                                                      int64
	History                                                                                            []string
}

func (t *Ticket) note(s string) {
	t.History = append([]string{time.Now().UTC().Format(time.RFC3339) + " · " + s}, t.History...)
}

type Rule struct {
	Nodes        []Node
	Match, Owner string
	Escalate     bool
	Delay        int
}

var db *sql.DB
var keys map[string]string
var attempts, failures, requests, elapsed atomic.Int64

func env(k, d string) string {
	if s := os.Getenv(k); s != "" {
		return s
	}
	return d
}
func encode(v any) string { b, _ := json.Marshal(v); return string(b) }
func fail(w http.ResponseWriter, e error) bool {
	if e == nil {
		return false
	}
	slog.Error("storage", "type", fmt.Sprintf("%T", e))
	http.Error(w, "Storage unavailable", 503)
	return true
}
func persist(tx *sql.Tx, t Ticket) error {
	_, e := tx.Exec("UPDATE tickets SET body=$1 WHERE id=$2 AND tenant=$3", encode(t), t.ID, t.Tenant)
	if e == nil {
		_, e = tx.Exec("INSERT INTO events(tenant,ticket,message,status) VALUES($1,$2,$3,$4)", t.Tenant, t.ID, t.History[0], t.Status)
	}
	if e != nil {
		return e
	}
	if destination != "" && (t.Status == "Failed" || t.Status == "Approval" || t.Status == "Resolved" || t.Status == "Escalated") {
		_, e = tx.Exec("INSERT INTO outbox(payload) VALUES($1)", encode(map[string]any{"ticket": t.ID, "status": t.Status, "tenant": t.Tenant}))
		if e != nil {
			return e
		}
	}
	return tx.Commit()
}
func api(w http.ResponseWriter, r *http.Request) {
	tenant, role, ok := identity(r)
	if !ok {
		http.Error(w, "Sign in required", 401)
		return
	}
	if production && role != "hook" {
		role += ":" + r.Header.Get("X-Ops-Actor")
	}
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "GET" {
		authDone(r)
		q := r.URL.Query()
		offset, errOffset := optionalInt(q.Get("offset"))
		id, errID := optionalInt(q.Get("id"))
		if errOffset != nil || errID != nil || offset < 0 || id < 0 || len(q.Get("status")) > 32 || len(q.Get("q")) > 256 {
			http.Error(w, "Invalid filter", 400)
			return
		}
		rows, e := db.QueryContext(r.Context(), inboxSQL, tenant, q.Get("status"), searchPattern(q.Get("q")), id, offset)
		if fail(w, e) {
			return
		}
		defer rows.Close()
		out := []json.RawMessage{}
		for rows.Next() {
			var b []byte
			if fail(w, rows.Scan(&b)) {
				return
			}
			out = append(out, b)
		}
		if !fail(w, rows.Err()) {
			timing(w, r)
			json.NewEncoder(w).Encode(out)
		}
		return
	}
	var x struct {
		ID, Cents                        int
		Subject, Customer, Action, Owner string
	}
	if r.Method != "POST" || !decodeBody(w, r, 8192, &x) {
		http.Error(w, "Invalid request", 400)
		return
	}
	tx, e := db.BeginTx(r.Context(), nil)
	if fail(w, e) {
		return
	}
	defer tx.Rollback()
	var ticket Ticket
	var raw []byte
	if x.Action == "create" {
		key := r.Header.Get("Idempotency-Key")
		if strings.HasPrefix(key, "schedule:") || (role != "hook" && strings.HasPrefix(key, "hook:")) || key == "" || len(key) > 128 || strings.TrimSpace(x.Subject) == "" || len(x.Subject) > 4000 || strings.TrimSpace(x.Customer) == "" || len(x.Customer) > 200 || x.Cents < 0 || x.Cents > 10000000 {
			http.Error(w, "Invalid ticket", 400)
			return
		}
		var id int
		e = tx.QueryRow("INSERT INTO tickets(tenant,request_key,body) VALUES($1,$2,'{}') ON CONFLICT DO NOTHING RETURNING id", tenant, key).Scan(&id)
		if e == sql.ErrNoRows {
			if fail(w, tx.QueryRow("SELECT body FROM tickets WHERE tenant=$1 AND request_key=$2", tenant, key).Scan(&raw)) || fail(w, json.Unmarshal(raw, &ticket)) {
				return
			}
			if ticket.Subject != x.Subject || ticket.Customer != x.Customer || ticket.Cents != x.Cents {
				http.Error(w, "Key reused", 409)
				return
			}
			json.NewEncoder(w).Encode(ticket.ID)
			return
		}
		if fail(w, e) {
			return
		}
		rule, e := getRule(tx, tenant)
		if fail(w, e) {
			return
		}
		ticket = Ticket{ID: id, Tenant: tenant, Subject: x.Subject, Customer: x.Customer, Cents: x.Cents, Owner: "Unassigned", Priority: "Medium", Status: "Queued", Created: time.Now().Unix(), Next: time.Now().Unix() + int64(rule.Delay), Rule: rule}
		ticket.note(role + " created ticket")
	} else {
		e = tx.QueryRow("SELECT body FROM tickets WHERE tenant=$1 AND id=$2 FOR UPDATE", tenant, x.ID).Scan(&raw)
		if e == sql.ErrNoRows {
			http.Error(w, "Unknown ticket", 404)
			return
		}
		if fail(w, e) || fail(w, json.Unmarshal(raw, &ticket)) {
			return
		}
		t := &ticket
		switch {
		case x.Action == "assign" && strings.TrimSpace(x.Owner) != "" && len(x.Owner) <= 100:
			t.Owner = x.Owner
		case x.Action == "retry" && t.Status == "Failed":
			t.Status = "Queued"
			t.Next = 0
			t.Attempts = 0
		case (x.Action == "approve" || x.Action == "reject") && t.Status == "Approval" && (role == "admin" || strings.HasPrefix(role, "admin:")):
			if x.Action == "approve" {
				t.Payment = "Refunded"
				t.Status = "Resolved"
			} else {
				t.Payment = "Declined"
				t.Status = "Open"
			}
		case t.Status == "Open" || t.Status == "In progress" || t.Status == "Escalated":
			switch x.Action {
			case "resolve":
				t.Status = "Resolved"
			case "start":
				t.Status = "In progress"
			case "escalate":
				t.Status = "Escalated"
				t.Priority = "High"
			default:
				http.Error(w, "Invalid action", 400)
				return
			}
		default:
			http.Error(w, "Action unavailable for status or role", 409)
			return
		}

		t.note(role + " · " + x.Action + " " + x.Owner + " · " + t.Status)
	}
	if !fail(w, persist(tx, ticket)) {
		json.NewEncoder(w).Encode(ticket.ID)
	}
}
func process(t Ticket) Ticket {
	var a struct{ Intent, Priority, Sentiment, Draft, Source string }
	payment := ""
	err := execute([]Step{
		{"Triage", nil, func() error {
			b, _ := json.Marshal(map[string]string{"text": t.Subject})
			res, e := (&http.Client{Timeout: 20 * time.Second}).Post(env("AI_URL", "http://127.0.0.1:8000")+"/triage", "application/json", bytes.NewReader(b))
			if e != nil {
				return fmt.Errorf("service offline")
			}
			defer res.Body.Close()
			if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&a) != nil || a.Intent == "" {
				return fmt.Errorf("invalid response")
			}
			return nil
		}},
		{"Payment", nil, func() error {
			if t.Cents > 0 {
				payment = "Captured"
			}
			return nil
		}},
		{"Route", []string{"Triage", "Payment"}, func() error {
			t.Intent = a.Intent
			t.Priority = a.Priority
			t.Draft = a.Draft
			t.Source = a.Source
			t.Sentiment = a.Sentiment
			t.Payment = payment
			t.Status = "Open"
			if len(t.Rule.Nodes) > 0 {
				t.Trace = nil
				if e := route(&t); e != nil {
					return e
				}
			} else if t.Rule.Match != "" && (t.Rule.Match == t.Priority || t.Rule.Match == t.Intent) {
				t.Owner = t.Rule.Owner
				if t.Rule.Escalate {
					t.Status = "Escalated"
					t.Priority = "High"
				}
			}
			if payment != "" {
				t.Status = "Approval"
			}
			return nil
		}},
	})
	t.Attempts++
	if err != nil {
		t.note(err.Error())
		t.Next = time.Now().Unix() + int64(1<<t.Attempts)
		if t.Attempts >= 4 {
			t.Status = "Failed"
		}
	} else {
		t.note("Triage and payment checks complete · " + t.Status)
	}
	return t
}

func work(ctx context.Context) error {
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var raw []byte
	e = tx.QueryRow("SELECT body FROM tickets WHERE body->>'Status'='Queued' AND (body->>'Next')::bigint <= $1 ORDER BY (body->>'Next')::bigint,id LIMIT 1 FOR UPDATE SKIP LOCKED", time.Now().Unix()).Scan(&raw)
	if e != nil {
		return e
	}
	var t Ticket
	if e = json.Unmarshal(raw, &t); e != nil {
		return e
	}
	t = process(t)
	attempts.Add(1)
	if t.Status == "Failed" || t.Status == "Queued" {
		failures.Add(1)
	}
	return persist(tx, t)
}
func worker(ctx context.Context) {
	for ctx.Err() == nil {
		e := work(ctx)
		if e != nil {
			if e != sql.ErrNoRows {
				slog.Error("worker", "error", e)
			}
			time.Sleep(350 * time.Millisecond)
		}
	}
}
func main() {
	if len(os.Args) > 1 && os.Args[1] == "check" {
		res, e := http.Get("http://127.0.0.1:8080/health")
		if e != nil || res.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	if (!production && (json.Unmarshal([]byte(os.Getenv("OPS_KEYS")), &keys) != nil || len(keys) == 0)) || len(secret) < 32 || len(hook) < 32 {
		log.Fatal("Missing credentials")
	}
	for k, v := range keys {
		tenant, role, _ := strings.Cut(v, "/")
		if len(k) < 32 || tenant == "" || (role != "admin" && role != "agent") {
			log.Fatal("Invalid credentials")
		}
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	var e error
	db, e = sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal(e)
	}
	db.SetMaxOpenConns(24)
	// Keep a burst of concurrent authenticated reads from continually reopening connections.
	db.SetMaxIdleConns(24)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if os.Getenv("MIGRATE_ONLY") == "yes" || (!production && os.Getenv("SKIP_MIGRATIONS") != "yes") {
		_, e = db.Exec(schema)
	} else {
		_, e = db.Exec("SELECT id FROM tickets LIMIT 0")
	}
	if e != nil {
		log.Fatal(e)
	}
	if os.Getenv("MIGRATE_ONLY") == "yes" {
		return
	}
	if destination != "" && (!strings.HasPrefix(destination, "https://") || len(signing) < 32) {
		log.Fatal("Invalid notification configuration")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if profile {
		go probe(ctx)
	}
	for range 4 {
		go worker(ctx)
	}
	http.HandleFunc("/api/tickets", api)
	http.HandleFunc("GET /api/summary", summary)
	go background(ctx)
	go scheduler(ctx)
	http.HandleFunc("/api/schedule", schedule)
	if production {
		if e = setupSSO(ctx); e != nil {
			log.Fatal(e)
		}
	} else {
		http.HandleFunc("POST /api/session", login)
	}
	http.HandleFunc("POST /api/logout", logout)
	http.HandleFunc("GET /api/mode", func(w http.ResponseWriter, r *http.Request) {
		_, _, ok := identity(r)
		json.NewEncoder(w).Encode(map[string]bool{"sso": production, "signedIn": ok})
	})
	http.HandleFunc("/api/rule", rules)
	http.HandleFunc("POST /hooks/payment", webhook)
	http.HandleFunc("GET /api/notifications", notifications)
	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		c, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if !fail(w, db.PingContext(c)) {
			fmt.Fprint(w, "ok")
		}
	})
	http.Handle("/", http.FileServer(http.Dir("dist")))
	go func() {
		srv := &http.Server{Addr: env("METRICS_ADDR", "127.0.0.1:9100"), Handler: http.HandlerFunc(metrics), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
		log.Fatal(srv.ListenAndServe())
	}()
	srv := &http.Server{Addr: env("ADDR", "127.0.0.1:8090"), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if production {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
		if production && r.Method != "GET" && r.URL.Path != "/hooks/payment" && r.Header.Get("Origin") != origin {
			http.Error(w, "Invalid origin", 403)
			return
		}
		if !allowed(r) {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "Rate limited", 429)
			return
		}
		r = beginTiming(r)
		http.DefaultServeMux.ServeHTTP(w, r)
		requests.Add(1)
		elapsed.Add(time.Since(start).Microseconds())
		slog.Info("request", "method", r.Method, "route", r.Pattern, "ms", time.Since(start).Milliseconds())
	})}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		srv.Shutdown(c)
	}()
	if e = srv.ListenAndServe(); e != http.ErrServerClosed {
		log.Fatal(e)
	}
}
func metrics(w http.ResponseWriter, r *http.Request) {
	var dead, queued int
	if fail(w, db.QueryRow("SELECT count(*) FILTER(WHERE body->>'Status'='Failed'),count(*) FILTER(WHERE body->>'Status'='Queued') FROM tickets").Scan(&dead, &queued)) {
		return
	}
	var undelivered int64
	if fail(w, db.QueryRow("SELECT count(*) FROM outbox WHERE sent IS NULL AND retries>=8").Scan(&undelivered)) {
		return
	}
	for k, v := range map[string]int64{"undelivered": undelivered, "requests_total": requests.Load(), "request_microseconds_total": elapsed.Load(), "attempts_total": attempts.Load(), "errors_total": failures.Load(), "dead": int64(dead), "queued": int64(queued)} {
		io.WriteString(w, "opspilot_"+k+" "+strconv.FormatInt(v, 10)+"\n")
	}
}
