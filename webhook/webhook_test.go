// Copyright (c) 2026 Gembit Soultan Shirazi
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 OR PolyForm-Small-Business-1.0.0 OR LicenseRef-Commercial
//
// This file is part of mimir-server-sdk, the Go client for mimir-server,
// created and owned by Gembit Soultan Shirazi.
// It is free to use for personal and other noncommercial purposes, for
// nonprofits, and for companies with fewer than 100 people and under
// 1,000,000 USD in yearly revenue, under the PolyForm Noncommercial and
// PolyForm Small Business licenses. Any other use needs a commercial
// license from Gembit Soultan Shirazi. See the LICENSE and LICENSING.md files
// at the root of this repository.

package webhook_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/mimir-server-sdk/webhook"
)

const (
	secret = "whsec_test"
	body   = `{"id":"e1","type":"test","time":"2023-11-14T22:13:20Z","data":{"message":"hi"}}`
)

// The signature the server sends for body at 1700000000 (worked out with
// HMAC-SHA256 outside Go, so Sign and Verify can't agree on a mistake).
const serverSignature = "t=1700000000,v1=a462287eea11c6821dd500143b9e8d2d0bd08c7c39c289bdbf13c59ed58588cd"

func TestSignMatchesServer(t *testing.T) {
	if got := webhook.Sign(secret, time.Unix(1700000000, 0), []byte(body)); got != serverSignature {
		t.Fatalf("Sign = %s\nwant   %s", got, serverSignature)
	}
}

func TestVerify(t *testing.T) {
	now := time.Now()
	good := webhook.Sign(secret, now, []byte(body))
	tests := []struct {
		name   string
		secret string
		header string
		body   string
		want   error
	}{
		{"genuine", secret, good, body, nil},
		{"no header", secret, "", body, webhook.ErrNoSignature},
		{"other secret", "whsec_other", good, body, webhook.ErrBadSignature},
		{"changed body", secret, good, body + " ", webhook.ErrBadSignature},
		{"garbled", secret, "t=abc,v1=zz", body, webhook.ErrBadSignature},
		{"no v1", secret, "t=" + good[2:12], body, webhook.ErrBadSignature},
		{"old", secret, webhook.Sign(secret, now.Add(-time.Hour), []byte(body)), body, webhook.ErrExpired},
		{"future", secret, webhook.Sign(secret, now.Add(time.Hour), []byte(body)), body, webhook.ErrExpired},
		{"two signatures, one right", secret, good + ",v1=00", body, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := webhook.Verify(tt.secret, tt.header, []byte(tt.body), 0); !errors.Is(err, tt.want) {
				t.Errorf("Verify = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestParseAndDecode(t *testing.T) {
	data := `{"id":"e2","type":"training.finished","time":"2026-10-22T10:00:00Z","data":{"id":"j1","name":"churn","status":"succeeded","epoch":10,"epochs":10,"accuracy":0.91,"model_id":"m1"}}`
	ev, err := webhook.Parse(secret, webhook.Sign(secret, time.Now(), []byte(data)), []byte(data), 0)
	if err != nil {
		t.Fatal(err)
	}
	if ev.ID != "e2" || ev.Type != webhook.TrainingFinished || ev.Time.Year() != 2026 {
		t.Errorf("event = %+v", ev)
	}
	job, err := ev.Job()
	if err != nil {
		t.Fatal(err)
	}
	if job.ModelID != "m1" || job.Accuracy != 0.91 || job.Status != "succeeded" {
		t.Errorf("job = %+v", job)
	}
	if _, err := ev.Model(); err == nil {
		t.Error("a training event decoded as a model event")
	}
}

func TestAccuracyDropped(t *testing.T) {
	data := `{"id":"e3","type":"model.accuracy_dropped","time":"2026-10-27T10:00:00Z","data":{"model":{"id":"m1","name":"churn","architecture":"table","version_id":"v2"},"week":{"answers":400,"feedback":30,"accuracy":0.6},"accuracy":0.9}}`
	ev, err := webhook.Parse(secret, webhook.Sign(secret, time.Now(), []byte(data)), []byte(data), 0)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Type != webhook.AccuracyDropped {
		t.Errorf("type = %q", ev.Type)
	}
	a, err := ev.Accuracy()
	if err != nil {
		t.Fatal(err)
	}
	if a.Model.ID != "m1" || a.Model.VersionID != "v2" || a.Week.Feedback != 30 || a.Week.Accuracy != 0.6 || a.Accuracy != 0.9 {
		t.Errorf("accuracy event = %+v", a)
	}
	other := &webhook.Event{Type: webhook.ModelCreated, Data: []byte(`{}`)}
	if _, err := other.Accuracy(); err == nil {
		t.Error("a model.created event decoded as accuracy_dropped")
	}
}

func TestScoringEvent(t *testing.T) {
	// The data as the server's scoringEvent builds it.
	data := `{"id":"e4","type":"scoring.finished","time":"2026-10-30T10:00:00Z","data":{"id":"s1","name":"October customers","model_id":"m1","model":"churn","status":"succeeded","rows":1200,"done":1200,"failed":3,"error":""}}`
	ev, err := webhook.Parse(secret, webhook.Sign(secret, time.Now(), []byte(data)), []byte(data), 0)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Type != webhook.ScoringFinished {
		t.Errorf("type = %q", ev.Type)
	}
	sc, err := ev.Scoring()
	if err != nil {
		t.Fatal(err)
	}
	if sc.ID != "s1" || sc.Model != "churn" || sc.ModelID != "m1" || sc.Rows != 1200 || sc.Failed != 3 || sc.Status != "succeeded" {
		t.Errorf("scoring event = %+v", sc)
	}
	if _, err := ev.Job(); err == nil {
		t.Error("a scoring event decoded as a training event")
	}
}

func TestVisitPlanEvent(t *testing.T) {
	// The data as the server's visitPlanEvent builds it.
	data := `{"id":"e5","type":"visit_plan.finished","time":"2026-11-30T06:01:00Z","data":{"id":"p1","name":"Every morning","model_id":"m1","status":"succeeded","error":"","start_date":"2026-11-30","end_date":"2026-12-05","salespeople":4,"visits":162,"covered":0.83,"need_look":1}}`
	ev, err := webhook.Parse(secret, webhook.Sign(secret, time.Now(), []byte(data)), []byte(data), 0)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Type != webhook.VisitPlanFinished {
		t.Errorf("type = %q", ev.Type)
	}
	p, err := ev.VisitPlan()
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "p1" || p.Visits != 162 || p.Salespeople != 4 || p.Covered != 0.83 || p.NeedLook != 1 || p.StartDate != "2026-11-30" {
		t.Errorf("visit plan event = %+v", p)
	}
	if _, err := ev.Scoring(); err == nil {
		t.Error("a visit plan event decoded as a scoring event")
	}
}

func TestHandler(t *testing.T) {
	var got *webhook.Event
	fail := false
	h := webhook.Handler(secret, func(_ context.Context, ev *webhook.Event) error {
		if fail {
			return errors.New("database down")
		}
		got = ev
		return nil
	})
	send := func(method, sig, b string) int {
		req := httptest.NewRequest(method, "/hook", strings.NewReader(b))
		if sig != "" {
			req.Header.Set(webhook.SignatureHeader, sig)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}

	if code := send(http.MethodPost, webhook.Sign(secret, time.Now(), []byte(body)), body); code != http.StatusNoContent {
		t.Errorf("genuine delivery: %d", code)
	}
	if got == nil || got.ID != "e1" {
		t.Errorf("handled %+v", got)
	}
	if code := send(http.MethodPost, "", body); code != http.StatusUnauthorized {
		t.Errorf("unsigned delivery: %d", code)
	}
	if code := send(http.MethodPost, webhook.Sign("whsec_other", time.Now(), []byte(body)), body); code != http.StatusUnauthorized {
		t.Errorf("forged delivery: %d", code)
	}
	if code := send(http.MethodGet, "", ""); code != http.StatusMethodNotAllowed {
		t.Errorf("GET: %d", code)
	}
	fail = true
	if code := send(http.MethodPost, webhook.Sign(secret, time.Now(), []byte(body)), body); code != http.StatusInternalServerError {
		t.Errorf("failed handler: %d", code)
	}
}
