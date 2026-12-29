package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"github.com/golang-jwt/jwt/v5"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const schema = `
CREATE TABLE IF NOT EXISTS schedules(tenant text PRIMARY KEY,subject text NOT NULL,minutes int NOT NULL CHECK(minutes BETWEEN 0 AND 43200),due bigint NOT NULL);
CREATE INDEX IF NOT EXISTS scheduled_due ON schedules(due) WHERE minutes>0;
CREATE TABLE IF NOT EXISTS sessions(id text primary key,subject text NOT NULL,expires timestamptz NOT NULL);
CREATE INDEX IF NOT EXISTS expiry ON sessions(expires);
CREATE TABLE IF NOT EXISTS outbox(id bigserial primary key,payload jsonb not null,retries int default 0,due timestamptz default now(),sent timestamptz);
CREATE INDEX IF NOT EXISTS pending ON outbox(due) WHERE sent IS NULL AND retries<8;

CREATE TABLE IF NOT EXISTS tickets(id bigserial PRIMARY KEY,tenant text NOT NULL,request_key text NOT NULL,body jsonb NOT NULL, UNIQUE(tenant,request_key));
CREATE INDEX IF NOT EXISTS inbox ON tickets(tenant,id DESC);
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX IF NOT EXISTS inbox_search ON tickets USING gin ((` + searchText + `) gin_trgm_ops);
ALTER TABLE tickets
 ADD COLUMN IF NOT EXISTS ticket_status text GENERATED ALWAYS AS (body->>'Status') STORED,
 ADD COLUMN IF NOT EXISTS created_day bigint GENERATED ALWAYS AS ((body->>'Created')::bigint/86400) STORED;
CREATE INDEX IF NOT EXISTS ticket_totals ON tickets(tenant,ticket_status,created_day);
CREATE INDEX IF NOT EXISTS jobs ON tickets(((body->>'Next')::bigint),id) WHERE body->>'Status'='Queued';
CREATE TABLE IF NOT EXISTS rules(tenant text PRIMARY KEY,body jsonb NOT NULL);
CREATE TABLE IF NOT EXISTS events(id bigserial PRIMARY KEY, tenant text NOT NULL,ticket bigint REFERENCES tickets(id),message text NOT NULL,status text NOT NULL,created timestamptz DEFAULT now());
CREATE INDEX IF NOT EXISTS timeline ON events(tenant,id DESC);`

var secret = []byte(os.Getenv("JWT_SECRET"))
var hook = []byte(os.Getenv("WEBHOOK_SECRET"))

func issue(subject string) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{ID: rand.Text(), Issuer: "opspilot", Subject: subject, ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute))}).SignedString(secret)
}
func login(w http.ResponseWriter, r *http.Request) {
	var data struct{ Key string }
	if !decodeBody(w, r, 1024, &data) || keys[data.Key] == "" {
		http.Error(w, "Invalid key", 401)
		return
	}
	token, e := issue(keys[data.Key])
	if e == nil {
		_, e = db.ExecContext(r.Context(), "INSERT INTO sessions(id,subject,expires) VALUES($1,$2,now()+interval '30 minutes')", digest(token), keys[data.Key])
	}
	if !fail(w, e) {
		json.NewEncoder(w).Encode(token)
	}
}
func identity(r *http.Request) (string, string, bool) {
	if production && r.URL.Path != "/hooks/payment" {
		return sessionIdentity(r)
	}
	s, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return "", "", false
	}
	subject, valid := verifyToken(s)
	if !valid {
		return "", "", false
	}
	if r.URL.Path == "/hooks/payment" {
		return "Acme", "hook", subject == "Acme/hook"
	}
	var live string
	if db.QueryRowContext(r.Context(), "SELECT subject FROM sessions WHERE id=$1 AND expires>now()", digest(s)).Scan(&live) != nil || live != subject {
		return "", "", false
	}
	return strings.Cut(subject, "/")
}
func verifyToken(s string) (string, bool) {
	c := new(jwt.RegisteredClaims)
	t, e := jwt.ParseWithClaims(s, c, func(t *jwt.Token) (any, error) { return secret, nil }, jwt.WithExpirationRequired(), jwt.WithIssuer("opspilot"), jwt.WithValidMethods([]string{"HS256"}))
	if e != nil || !t.Valid || c.ID == "" {
		return "", false
	}
	return c.Subject, true
}

type queryer interface{ QueryRow(string, ...any) *sql.Row }

func getRule(d queryer, tenant string) (Rule, error) {
	var b []byte
	var v Rule
	e := d.QueryRow("SELECT body FROM rules WHERE tenant=$1", tenant).Scan(&b)
	if e == sql.ErrNoRows {
		return v, nil
	}
	if e != nil {
		return v, e
	}
	e = json.Unmarshal(b, &v)
	return v, e
}
func rules(w http.ResponseWriter, r *http.Request) {
	tenant, role, ok := identity(r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}
	if r.Method == "GET" {
		v, e := getRule(db, tenant)
		if !fail(w, e) {
			json.NewEncoder(w).Encode(v)
		}
		return
	}
	if role != "admin" || r.Method != "POST" {
		http.Error(w, "Admin only", 403)
		return
	}
	var v Rule
	if !decodeBody(w, r, 65536, &v) || v.Delay < 0 || v.Delay > 86400 || len(v.Owner) > 100 || (v.Match != "" && strings.TrimSpace(v.Owner) == "") {
		http.Error(w, "Invalid route", 400)
		return
	}
	if e := validate(v.Nodes); e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	switch v.Match {
	case "", "Billing", "Access", "Technical", "General", "High", "Medium":
	default:
		http.Error(w, "Invalid condition", 400)
		return
	}
	_, e := db.Exec("INSERT INTO rules VALUES($1,$2) ON CONFLICT(tenant) DO UPDATE SET body=excluded.body", tenant, encode(v))
	if !fail(w, e) {
		json.NewEncoder(w).Encode(v)
	}
}
func webhook(w http.ResponseWriter, r *http.Request) {
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
	ts := r.Header.Get("X-Timestamp")
	stamp, err := strconv.ParseInt(ts, 10, 64)
	sig, sigErr := hex.DecodeString(r.Header.Get("X-Signature"))
	mac := hmac.New(sha256.New, hook)
	mac.Write([]byte(ts + "."))
	mac.Write(b)
	now := time.Now().Unix()
	if e != nil || err != nil || sigErr != nil || stamp < now-300 || stamp > now+300 || !hmac.Equal(sig, mac.Sum(nil)) {
		http.Error(w, "Invalid signature", 401)
		return
	}
	var v struct {
		Event, Customer, Subject string
		Cents                    int
	}
	if json.Unmarshal(b, &v) != nil || v.Event == "" || v.Cents <= 0 {
		http.Error(w, "Invalid event", 400)
		return
	}
	token, e := issue("Acme/hook")
	if fail(w, e) {
		return
	}
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Idempotency-Key", "hook:"+v.Event)
	r.Body = io.NopCloser(bytes.NewBufferString(encode(map[string]any{"Action": "create", "Subject": v.Subject, "Customer": v.Customer, "Cents": v.Cents})))
	api(w, r)
}
func notifications(w http.ResponseWriter, r *http.Request) {
	tenant, _, ok := identity(r)
	if !ok {
		http.Error(w, "Unauthorized", 401)
		return
	}
	rows, e := db.QueryContext(r.Context(), "SELECT ticket,message FROM events WHERE tenant=$1 AND status IN ('Resolved','Failed','Approval','Escalated') ORDER BY id DESC LIMIT 50", tenant)
	if fail(w, e) {
		return
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id int
		var msg string
		if fail(w, rows.Scan(&id, &msg)) {
			return
		}
		out = append(out, "#"+strconv.Itoa(id)+" "+msg)
	}
	if !fail(w, rows.Err()) {
		json.NewEncoder(w).Encode(out)
	}
}

