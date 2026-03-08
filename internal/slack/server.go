package slack

import (
	"net/http"

	"github.com/aakash/resume-screener/internal/config"
	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/requirements"
)

// RegisterRoutes wires all Slack HTTP routes onto mux when Slack is enabled.
// It is called from main.go after the shared components are initialised.
// Returns false (no-op) when cfg.SlackEnabled() is false.
func RegisterRoutes(
	mux *http.ServeMux,
	cfg *config.Config,
	evaluator *evaluation.Evaluator,
	reqManager *requirements.Manager,
	matcher *position.Matcher,
	modLogger modificationLogger,
	log *logger.Logger,
) bool {
	if !cfg.SlackEnabled() {
		log.Info("Slack integration NOT ENABLED (SLACK_BOT_TOKEN or SLACK_SIGNING_SECRET not set)")
		return false
	}

	downloader := NewFileDownloader(cfg.SlackBotToken)
	poster := NewPoster(cfg.SlackBotToken, log)
	pending := newPendingStore()

	// Build sub-handlers.
	// file_shared auto-screening is intentionally disabled; screening is
	// triggered only by @mentioning the bot in the PDF's thread.
	mention := NewAppMentionHandler(evaluator, reqManager, matcher, downloader, poster, log)
	interactive := NewInteractiveHandler(evaluator, reqManager, modLogger, downloader, poster, pending, log)
	cmds := NewCommandHandlers(evaluator, reqManager, matcher, downloader, poster, pending, log)

	// Build the event router.
	eventHandler := NewEventHandler(
		nil, // no auto-screening on file_shared
		mention.Handle,
		cmds.Map(),
		log,
	)

	// Wrap both routes with signature verification middleware.
	signed := func(h http.Handler) http.Handler {
		return SignatureMiddleware(cfg.SlackSigningSecret, h, log)
	}

	webhookPath := cfg.SlackWebhookPath
	if webhookPath == "" {
		webhookPath = "/slack/events"
	}

	mux.Handle(webhookPath, signed(eventHandler))
	mux.Handle("/slack/interactive", signed(interactive))

	log.Info("Slack integration ENABLED",
		"webhook_path", webhookPath,
		"interactive_path", "/slack/interactive",
		"events", "app_mention",
	)
	return true
}
