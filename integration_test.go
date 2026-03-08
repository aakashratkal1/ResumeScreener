// Package main_test contains integration tests that verify dual-interface
// consistency: the HTTP REST API and the Slack bot must produce identical
// evaluation results when given the same resume and position, because both
// paths share the same evaluation.Evaluator.
package main_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aakash/resume-screener/internal/api"
	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/providers"
	"github.com/aakash/resume-screener/internal/requirements"
	slackbot "github.com/aakash/resume-screener/internal/slack"
	"github.com/aakash/resume-screener/internal/testutil"
)

// dualIfaceEnv wires up the full evaluator stack used by both interfaces.
type dualIfaceEnv struct {
	evaluator  *evaluation.Evaluator
	reqManager *requirements.Manager
	matcher    *position.Matcher
	mock       *providers.MockProvider
	reqDir     string
}

func setupDualIface(t *testing.T) *dualIfaceEnv {
	t.Helper()
	dir := t.TempDir()
	reqDir := filepath.Join(dir, "open-positions")
	_ = os.MkdirAll(reqDir, 0755)
	mappingFile := filepath.Join(dir, "mapping.json")
	log := logger.New("error", os.Stderr)

	mock := &providers.MockProvider{ScoreOverride: 7}
	reqMgr := requirements.New(reqDir)
	matcher := position.NewMatcher(mappingFile, reqMgr)
	eval := evaluation.New(mock, matcher, reqMgr, log, 30*time.Second, 5*time.Second)

	return &dualIfaceEnv{
		evaluator:  eval,
		reqManager: reqMgr,
		matcher:    matcher,
		mock:       mock,
		reqDir:     reqDir,
	}
}

func (e *dualIfaceEnv) addPosition(t *testing.T, name, content string) {
	t.Helper()
	d := filepath.Join(e.reqDir, name)
	_ = os.MkdirAll(d, 0755)
	_ = os.WriteFile(filepath.Join(d, "requirements.md"), []byte(content), 0644)
}

// TestDualInterface_SameEvaluatorProducesIdenticalResults verifies that a
// direct call to the shared Evaluator (the path both interfaces take) with
// equivalent parameters returns an identical EvaluationResult. This is the
// core consistency guarantee: the REST API and the Slack bot both delegate
// to the same Evaluator.Evaluate, so they will always agree.
func TestDualInterface_SameEvaluatorProducesIdenticalResults(t *testing.T) {
	env := setupDualIface(t)
	env.addPosition(t, "backend", "# Backend Engineer\nGo, Kubernetes, distributed systems")

	pdf := testutil.MakePDF("Jane Doe — Go developer with 5 years of experience")
	ctx := context.Background()

	// REST API path: builds evaluation.Request directly.
	restReq := &evaluation.Request{
		ResumeData: pdf,
		Position:   "backend",
		ChannelID:  "",
	}
	restResp, err := env.evaluator.Evaluate(ctx, restReq)
	if err != nil {
		t.Fatalf("REST path evaluation: %v", err)
	}

	// Slack path: builds evaluation.Request via NormalizeRequest.
	slackCtx := slackbot.SlackContext{ChannelID: "C1", UserID: "U1"}
	normResult, err := slackbot.NormalizeRequest(pdf, "C1", "backend", slackCtx, env.matcher)
	if err != nil {
		t.Fatalf("Slack NormalizeRequest: %v", err)
	}
	if normResult.AmbiguityRequired {
		t.Fatal("expected no ambiguity with explicit position")
	}

	slackResp, err := env.evaluator.Evaluate(ctx, normResult.Request)
	if err != nil {
		t.Fatalf("Slack path evaluation: %v", err)
	}

	// Both responses must be identical because they use the same evaluator
	// and equivalent requests.
	if len(restResp.Evaluations) == 0 || len(slackResp.Evaluations) == 0 {
		t.Fatal("expected at least one evaluation in each response")
	}
	restEval := restResp.Evaluations[0]
	slackEval := slackResp.Evaluations[0]

	if restEval.Position != slackEval.Position {
		t.Errorf("position mismatch: REST=%q Slack=%q", restEval.Position, slackEval.Position)
	}
	if restEval.Score != slackEval.Score {
		t.Errorf("score mismatch: REST=%d Slack=%d", restEval.Score, slackEval.Score)
	}
	if restEval.Summary != slackEval.Summary {
		t.Errorf("summary mismatch: REST=%q Slack=%q", restEval.Summary, slackEval.Summary)
	}
}

// TestDualInterface_RESTEndpointAndSlackFormatterSameScore verifies the full
// HTTP handler path: the REST API handler evaluates a PDF and returns a score;
// the same score is what the Slack formatter would display.
func TestDualInterface_RESTEndpointAndSlackFormatterSameScore(t *testing.T) {
	env := setupDualIface(t)
	env.addPosition(t, "devops", "# DevOps Engineer\nKubernetes, CI/CD, AWS")

	pdf := testutil.MakePDF("Alex Smith — DevOps engineer with Kubernetes experience")

	// Set up the REST API handler.
	log := logger.New("error", os.Stderr)
	handler := api.NewHandler(env.evaluator, env.reqManager, env.matcher, nil, log, 30*time.Second)
	mux := http.NewServeMux()
	api.RegisterRoutes(mux, handler)

	// POST multipart to /evaluate.
	var body strings.Builder
	boundary := "testboundary"
	body.WriteString("--" + boundary + "\r\n")
	body.WriteString("Content-Disposition: form-data; name=\"position\"\r\n\r\ndevops\r\n")
	body.WriteString("--" + boundary + "\r\n")
	body.WriteString("Content-Disposition: form-data; name=\"resume\"; filename=\"resume.pdf\"\r\n")
	body.WriteString("Content-Type: application/pdf\r\n\r\n")
	body.Write(pdf)
	body.WriteString("\r\n--" + boundary + "--\r\n")

	req := httptest.NewRequest(http.MethodPost, "/evaluate",
		strings.NewReader(body.String()))
	req.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("REST /evaluate status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}

	var restResp evaluation.Response
	if err := json.NewDecoder(rec.Body).Decode(&restResp); err != nil {
		t.Fatalf("decoding REST response: %v", err)
	}
	if len(restResp.Evaluations) == 0 {
		t.Fatal("expected evaluations in REST response")
	}
	restScore := restResp.Evaluations[0].Score

	// Now evaluate via the Slack path with identical inputs.
	slackCtx := slackbot.SlackContext{ChannelID: "C1", UserID: "U1"}
	normResult, err := slackbot.NormalizeRequest(pdf, "C1", "devops", slackCtx, env.matcher)
	if err != nil {
		t.Fatalf("Slack NormalizeRequest: %v", err)
	}
	ctx := context.Background()
	slackResp, err := env.evaluator.Evaluate(ctx, normResult.Request)
	if err != nil {
		t.Fatalf("Slack evaluation: %v", err)
	}
	if len(slackResp.Evaluations) == 0 {
		t.Fatal("expected evaluations in Slack response")
	}
	slackScore := slackResp.Evaluations[0].Score

	if restScore != slackScore {
		t.Errorf("score consistency: REST=%d Slack=%d — interfaces diverged", restScore, slackScore)
	}

	// Verify the Slack formatter can render the result without panicking.
	blocks := slackbot.FormatEvaluation(&slackResp.Evaluations[0])
	if len(blocks) == 0 {
		t.Error("FormatEvaluation returned empty blocks")
	}
}

// TestDualInterface_MultiPositionChannelMapping verifies that when a channel
// maps to multiple positions, NormalizeMultiRequest fans out correctly and
// each resulting request would produce the same result as a direct REST call
// for that position.
func TestDualInterface_MultiPositionChannelMapping(t *testing.T) {
	env := setupDualIface(t)
	env.addPosition(t, "backend", "# Backend\nGo, REST APIs")
	env.addPosition(t, "devops", "# DevOps\nKubernetes, AWS")

	// Write a channel mapping: C1 → [backend, devops]
	mapping := map[string][]string{"C1": {"backend", "devops"}}
	dir := filepath.Dir(env.reqDir)
	data, _ := json.Marshal(mapping)
	_ = os.WriteFile(filepath.Join(dir, "mapping.json"), data, 0644)

	pdf := testutil.MakePDF("Jordan Lee — backend and DevOps engineer")
	slackCtx := slackbot.SlackContext{ChannelID: "C1", UserID: "U1"}

	// Slack multi-request path.
	norm, requests, err := slackbot.NormalizeMultiRequest(pdf, "C1", "", slackCtx, env.matcher)
	if err != nil {
		t.Fatalf("NormalizeMultiRequest: %v", err)
	}
	if norm.AmbiguityRequired {
		t.Fatal("expected no ambiguity for mapped channel")
	}
	if len(requests) != 2 {
		t.Fatalf("requests len = %d, want 2", len(requests))
	}

	ctx := context.Background()
	for _, req := range requests {
		// REST API path for the same position.
		restReq := &evaluation.Request{
			ResumeData: pdf,
			Position:   req.Position,
		}
		restResp, err := env.evaluator.Evaluate(ctx, restReq)
		if err != nil {
			t.Fatalf("REST evaluation for %s: %v", req.Position, err)
		}
		slackResp, err := env.evaluator.Evaluate(ctx, req)
		if err != nil {
			t.Fatalf("Slack evaluation for %s: %v", req.Position, err)
		}

		if len(restResp.Evaluations) == 0 || len(slackResp.Evaluations) == 0 {
			t.Fatalf("empty evaluations for position %s", req.Position)
		}
		restScore := restResp.Evaluations[0].Score
		slackScore := slackResp.Evaluations[0].Score
		if restScore != slackScore {
			t.Errorf("position %s: REST score=%d Slack score=%d — diverged", req.Position, restScore, slackScore)
		}
	}
}
