package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"
)

var destination = os.Getenv("NOTIFY_URL")
var signing = []byte(os.Getenv("NOTIFY_SECRET"))
var sender = &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}

func deliver(ctx context.Context, id int64, body string) error {
	stamp := strconv.FormatInt(time.Now().Unix(), 10)
	req, e := http.NewRequestWithContext(ctx, "POST", destination, bytes.NewBufferString(body))
	if e != nil {
		return e
	}
	mac := hmac.New(sha256.New, signing)
	mac.Write([]byte(stamp + "." + body))
	req.Header.Set("X-Signature", hex.EncodeToString(mac.Sum(nil)))
	req.Header.Set("X-Timestamp", stamp)
	req.Header.Set("Idempotency-Key", strconv.FormatInt(id, 10))
	req.Header.Set("Content-Type", "application/json")
	res, e := sender.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("delivery status %d", res.StatusCode)
	}
	return nil
}
func pump(ctx context.Context) error {
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var id int64
	var body string
	e = tx.QueryRow("SELECT id,payload FROM outbox WHERE sent IS NULL AND retries<8 AND due<=now() ORDER BY due LIMIT 1 FOR UPDATE SKIP LOCKED").Scan(&id, &body)
	if e != nil {
		return e
	}
	if deliver(ctx, id, body) == nil {
		_, e = tx.Exec("UPDATE outbox SET sent=now() WHERE id=$1", id)
	} else {
		slog.Warn("notification failed", "event", id)
		_, e = tx.Exec("UPDATE outbox SET retries=retries+1,due=now()+power(2,retries)*interval '5 seconds' WHERE id=$1", id)
	}
	if e != nil {
		return e
	}
	return tx.Commit()
}
func background(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for ctx.Err() == nil {
		select {
		case <-tick.C:
			db.ExecContext(ctx, "DELETE FROM sessions WHERE expires<now()")
		default:
		}
		if destination != "" {
			e := pump(ctx)
			if e == nil {
				continue
			}
			if e != sql.ErrNoRows {
				slog.Error("outbox storage error")
			}
		}
		time.Sleep(time.Second)
	}
}
