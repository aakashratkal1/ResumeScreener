package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/aakash/resume-screener/internal/api"
	"github.com/aakash/resume-screener/internal/config"
	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/providers"
	"github.com/aakash/resume-screener/internal/requirements"
	slackbot "github.com/aakash/resume-screener/internal/slack"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// ---- Config & Logging ---------------------------------------------------
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	log := logger.NewDefault(cfg.LogLevel)

	// ---- Startup Validation -------------------------------------------------
	if err := validateDirectories(cfg); err != nil {
		return err
	}

	// ---- Core Components ----------------------------------------------------
	reqManager := requirements.New(cfg.RequirementsDir)
	matcher := position.NewMatcher(cfg.MappingFile, reqManager)

	provider, err := providers.NewFromConfig(cfg)
	if err != nil {
		return fmt.Errorf("initialising LLM provider: %w", err)
	}

	llmTimeout := time.Duration(cfg.LLMTimeoutSeconds) * time.Second
	pdfTimeout := time.Duration(cfg.PDFExtractionTimeoutSecs) * time.Second

	evaluator := evaluation.New(provider, matcher, reqManager, log, llmTimeout, pdfTimeout)

	modLogger := api.NewModificationLogger(cfg.LogsDir)
	handler := api.NewHandler(evaluator, reqManager, matcher, modLogger, log, llmTimeout)

	// Build a shared mux so Phase 1 and Phase 2 routes share one http.Server.
	mux := http.NewServeMux()
	api.RegisterRoutes(mux, handler)
	slackbot.RegisterRoutes(mux, cfg, evaluator, reqManager, matcher, modLogger, log)
	router := mux

	// ---- Startup Summary ----------------------------------------------------
	positions, _ := reqManager.List()
	posNames := make([]string, len(positions))
	for i, p := range positions {
		posNames[i] = p.Name
	}

	startupFields := []any{
		"port", cfg.ServerPort,
		"llm_provider", cfg.LLMProvider,
		"positions_loaded", len(positions),
		"positions", strings.Join(posNames, ", "),
		"slack_enabled", cfg.SlackEnabled(),
	}
	if cfg.SlackEnabled() {
		webhookPath := cfg.SlackWebhookPath
		if webhookPath == "" {
			webhookPath = "/slack/events"
		}
		startupFields = append(startupFields,
			"slack_webhook_path", webhookPath,
			"slack_interactive_path", "/slack/interactive",
			"slack_events", "file_shared, app_mention",
		)
	}
	log.Info("resume-screener starting", startupFields...)

	// ---- HTTP Server --------------------------------------------------------
	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// ---- Graceful Shutdown --------------------------------------------------
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	serverErr := make(chan error, 1)
	go func() {
		log.Info("server listening", "addr", "http://0.0.0.0:"+cfg.ServerPort)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("server error: %w", err)
		}
	case sig := <-stop:
		log.Info("shutdown signal received", "signal", sig.String())
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			return fmt.Errorf("graceful shutdown failed: %w", err)
		}
		log.Info("server stopped cleanly")
	}
	return nil
}

// validateDirectories ensures required directories exist and are accessible.
func validateDirectories(cfg *config.Config) error {
	for _, dir := range []string{cfg.RequirementsDir, cfg.LogsDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("cannot create directory %q: %w", dir, err)
		}
	}
	return nil
}
