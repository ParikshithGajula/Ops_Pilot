// Local integration fixture only. Never expose outside a test machine.
package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"github.com/golang-jwt/jwt/v5"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const issuer = "https://issuer.test:9443"
const callback = "https://localhost:9443/auth/callback"

var codes sync.Map
var received sync.Map

func send(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func main() {
	key, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		panic(e)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{"issuer.test", "localhost"}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true}
	der, e := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if e != nil {
		panic(e)
	}
	os.WriteFile("/certs/test.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0644)
	os.WriteFile("/tmp/test.key", pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}), 0600)
	app, _ := url.Parse("http://secure:8080")
	http.Handle("/", httputil.NewSingleHostReverseProxy(app))
	http.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		send(w, map[string]any{"issuer": issuer, "authorization_endpoint": issuer + "/authorize", "token_endpoint": issuer + "/token", "jwks_uri": issuer + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	http.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		send(w, map[string]any{"keys": []any{map[string]string{"kty": "RSA", "alg": "RS256", "kid": "test", "n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": "AQAB"}}})
	})
	http.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("redirect_uri") != callback || q.Get("client_id") != "staging" || q.Get("code_challenge_method") != "S256" {
			http.Error(w, "bad client", 400)
			return
		}
		code := rand.Text()
		codes.Store(code, q)
		http.Redirect(w, r, callback+"?state="+url.QueryEscape(q.Get("state"))+"&code="+code, 302)
	})
	http.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		client, pass, _ := r.BasicAuth()
		q, ok := codes.LoadAndDelete(r.FormValue("code"))
		sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		if !ok || client != "staging" || pass != "test-only" || q.(url.Values).Get("code_challenge") != base64.RawURLEncoding.EncodeToString(sum[:]) {
			http.Error(w, "bad exchange", 403)
			return
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{"iss": issuer, "aud": "staging", "sub": "fixture", "nonce": q.(url.Values).Get("nonce"), "exp": time.Now().Unix() + 300, "iat": time.Now().Unix()})
		tok.Header["kid"] = "test"
		raw, _ := tok.SignedString(key)
		send(w, map[string]string{"id_token": raw, "access_token": "fixture", "token_type": "Bearer"})
	})
	http.HandleFunc("/receive", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
		sig, _ := hex.DecodeString(r.Header.Get("X-Signature"))
		mac := hmac.New(sha256.New, []byte(os.Getenv("NOTIFY_SECRET")))
		mac.Write([]byte(r.Header.Get("X-Timestamp") + "."))
		mac.Write(body)
		id := r.Header.Get("Idempotency-Key")
		if id == "" || !hmac.Equal(sig, mac.Sum(nil)) || !strings.Contains(string(body), "Approval") {
			http.Error(w, "bad event", 400)
			return
		}
		if _, seen := received.LoadOrStore(id, "retry"); !seen {
			http.Error(w, "simulated outage", 503)
			return
		}
		received.Store(id, string(body))
		w.WriteHeader(204)
	})
	http.HandleFunc("/receipts", func(w http.ResponseWriter, r *http.Request) {
		var out []string
		received.Range(func(k, v any) bool { out = append(out, v.(string)); return true })
		send(w, out)
	})
	log.Fatal(http.ListenAndServeTLS(":9443", "/certs/test.pem", "/tmp/test.key", nil))
}
