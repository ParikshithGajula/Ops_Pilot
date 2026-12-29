package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"net/http"
	"os"
	"strings"
	"time"
)

var production = os.Getenv("MODE") == "production"
var origin = os.Getenv("PUBLIC_URL")
var members = map[string]string{}
var cfg oauth2.Config
var verifier *oidc.IDTokenVerifier

func digest(s string) string { v := sha256.Sum256([]byte(s)); return hex.EncodeToString(v[:]) }
func setupSSO(ctx context.Context) error {
	if !strings.HasPrefix(origin, "https://") || !strings.HasPrefix(os.Getenv("OIDC_ISSUER"), "https://") || os.Getenv("OIDC_CLIENT_ID") == "" || os.Getenv("OIDC_CLIENT_SECRET") == "" || json.Unmarshal([]byte(os.Getenv("OIDC_MEMBERS")), &members) != nil || len(members) == 0 {
		return fmt.Errorf("missing SSO settings")
	}
	for sub, v := range members {
		a, b, _ := strings.Cut(v, "/")
		if sub == "" || a == "" || (b != "admin" && b != "agent") {
			return fmt.Errorf("invalid subject mapping")
		}
	}
	p, e := oidc.NewProvider(ctx, os.Getenv("OIDC_ISSUER"))
	if e != nil {
		return e
	}
	cfg = oauth2.Config{ClientID: os.Getenv("OIDC_CLIENT_ID"), ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"), RedirectURL: origin + "/auth/callback", Scopes: []string{"openid"}, Endpoint: p.Endpoint()}
	verifier = p.Verifier(&oidc.Config{ClientID: cfg.ClientID})
	http.HandleFunc("GET /auth/login", beginSSO)
	http.HandleFunc("GET /auth/callback", finishSSO)
	return nil
}
func cookie(w http.ResponseWriter, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: "__Host-" + name, Value: value, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: age})
}
func beginSSO(w http.ResponseWriter, r *http.Request) {
	v := oauth2.GenerateVerifier()
	cookie(w, "flow", v, 300)
	http.Redirect(w, r, cfg.AuthCodeURL(digest("state"+v), oidc.Nonce(digest("nonce"+v)), oauth2.S256ChallengeOption(v)), 302)
}
func finishSSO(w http.ResponseWriter, r *http.Request) {
	v, e := r.Cookie("__Host-flow")
	cookie(w, "flow", "", -1)
	if e != nil || r.URL.Query().Get("state") != digest("state"+v.Value) {
		http.Error(w, "Invalid state", 403)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	tok, e := cfg.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(v.Value))
	if e != nil {
		http.Error(w, "Exchange failed", 403)
		return
	}
	raw, _ := tok.Extra("id_token").(string)
	id, e := verifier.Verify(ctx, raw)
	if e != nil || id.Nonce != digest("nonce"+v.Value) || members[id.Subject] == "" {
		http.Error(w, "Access denied", 403)
		return
	}
	key := rand.Text()
	_, e = db.ExecContext(ctx, "INSERT INTO sessions(id,subject,expires) VALUES($1,$2,now()+interval '30 minutes')", digest(key), id.Subject)
	if fail(w, e) {
		return
	}
	cookie(w, "session", key, 1800)
	http.Redirect(w, r, "/", 303)
}
func sessionIdentity(r *http.Request) (string, string, bool) {
	c, e := r.Cookie("__Host-session")
	if e != nil {
		return "", "", false
	}
	var sub string
	if db.QueryRowContext(r.Context(), "SELECT subject FROM sessions WHERE id=$1 AND expires>now()", digest(c.Value)).Scan(&sub) != nil {
		return "", "", false
	}
	r.Header.Set("X-Ops-Actor", digest(sub)[:16])
	return strings.Cut(members[sub], "/")
}
func logout(w http.ResponseWriter, r *http.Request) {
	if !production {
		if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
			_, err := db.ExecContext(r.Context(), "DELETE FROM sessions WHERE id=$1", digest(token))
			if fail(w, err) {
				return
			}
		}
	} else if c, e := r.Cookie("__Host-session"); e == nil {
		_, e = db.ExecContext(r.Context(), "DELETE FROM sessions WHERE id=$1", digest(c.Value))
		if fail(w, e) {
			return
		}
	}
	cookie(w, "session", "", -1)
	w.WriteHeader(204)
}
