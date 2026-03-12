package slack

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	slackgo "github.com/slack-go/slack"

	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/linkedin"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/providers"
	"github.com/aakash/resume-screener/internal/requirements"
)

// AppMentionHandler handles app_mention events — when users @mention the bot.
type AppMentionHandler struct {
	evaluator  *evaluation.Evaluator
	reqManager *requirements.Manager
	matcher    *position.Matcher
	downloader *FileDownloader
	poster     *Poster
	log        *logger.Logger
}

// NewAppMentionHandler constructs the handler.
func NewAppMentionHandler(
	evaluator *evaluation.Evaluator,
	reqManager *requirements.Manager,
	matcher *position.Matcher,
	downloader *FileDownloader,
	poster *Poster,
	log *logger.Logger,
) *AppMentionHandler {
	return &AppMentionHandler{
		evaluator:  evaluator,
		reqManager: reqManager,
		matcher:    matcher,
		downloader: downloader,
		poster:     poster,
		log:        log,
	}
}

// Handle is called from the event router in a goroutine.
func (h *AppMentionHandler) Handle(ev InnerEvent) {
	// Strip the bot mention (<@UXXXXXXX>) from the text.
	text := strings.TrimSpace(stripMention(ev.Text))
	lower := strings.ToLower(text)

	h.log.Info("app_mention received", "channel", ev.Channel, "thread_ts", ev.ThreadTS, "text", text)

	switch {
	case lower == "help" || strings.HasPrefix(lower, "help "):
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		h.postHelp(ctx, ev)

	case lower == "list" || lower == "list positions" || strings.HasPrefix(lower, "list "):
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		h.postPositions(ctx, ev)

	case containsLinkedInURL(text):
		// Extract LinkedIn URL and evaluate the profile
		go h.evaluateLinkedInProfile(ev, text)

	case ev.ThreadTS != "":
		// Mentioned inside a thread — screen the resume PDF in that thread.
		// text (after stripping mention) is treated as an optional position name.
		go h.screenResumeInThread(ev, text)

	default:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		h.postHelp(ctx, ev)
	}
}

// screenResumeInThread finds the PDF in the thread, evaluates it, and replies.
func (h *AppMentionHandler) screenResumeInThread(ev InnerEvent, explicitPosition string) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	channelID := ev.Channel
	threadTS := ev.ThreadTS

	fileID, err := h.downloader.FindPDFIDInThread(ctx, channelID, threadTS)
	if err != nil {
		_ = h.poster.PostThreaded(ctx, channelID, threadTS, errorBlocks(err.Error()))
		return
	}

	pdfBytes, err := h.downloader.Download(ctx, fileID)
	if err != nil {
		_ = h.poster.PostThreaded(ctx, channelID, threadTS,
			errorBlocks("Couldn't download the resume: "+err.Error()))
		return
	}

	slackCtx := SlackContext{ChannelID: channelID, ThreadTS: threadTS, UserID: ev.User}

	norm, requests, err := NormalizeMultiRequest(pdfBytes, channelID, explicitPosition, slackCtx, h.matcher)
	if err != nil {
		_ = h.poster.PostThreaded(ctx, channelID, threadTS,
			errorBlocks("Couldn't resolve position: "+err.Error()))
		return
	}

	if norm.AmbiguityRequired {
		ambCtx := AmbiguityContext{FileID: fileID, ChannelID: channelID, ThreadTS: threadTS, UserID: ev.User}
		if postErr := PostAmbiguityPrompt(ctx, h.poster, norm.AvailablePositions, ambCtx); postErr != nil {
			h.log.Error("posting ambiguity prompt from app_mention", "error", postErr.Error())
		}
		return
	}

	results := make([]*providers.EvaluationResult, 0, len(requests))
	for _, req := range requests {
		resp, evalErr := h.evaluator.Evaluate(ctx, req)
		if evalErr != nil {
			h.log.Error("evaluation in app_mention", "position", req.Position, "error", evalErr.Error())
			continue
		}
		for i := range resp.Evaluations {
			results = append(results, &resp.Evaluations[i])
		}
	}

	if len(results) == 0 {
		_ = h.poster.PostThreaded(ctx, channelID, threadTS,
			errorBlocks("Evaluation failed. Please check that the file is a readable PDF."))
		return
	}

	var blocks []slackgo.Block
	if len(results) == 1 {
		blocks = FormatEvaluation(results[0])
	} else {
		blocks = FormatMultiEvaluation(results)
	}
	_ = h.poster.PostThreaded(ctx, channelID, threadTS, blocks)
}

func (h *AppMentionHandler) postHelp(ctx context.Context, ev InnerEvent) {
	helpText := strings.Join([]string{
		"*Resume Screener* — available commands:",
		"",
		"*Screening resumes:*",
		"• Upload a PDF to a channel, then mention me in its thread to screen it",
		"• Reply `@screener` in the PDF's thread → re-evaluate against mapped positions",
		"• Reply `@screener <position>` in the PDF's thread → evaluate against a specific position",
		"",
		"*LinkedIn profiles:*",
		"• `@screener <LinkedIn URL>` — evaluate a LinkedIn profile",
		"• `@screener <LinkedIn URL> <position>` — evaluate against a specific position",
		"",
		"*Other mention commands:*",
		"• `@screener help` — show this message",
		"• `@screener list` — list configured positions",
		"",
		"*Slash commands (use in channel, not threads):*",
		"• `/update-requirements <position> <append|replace> <content>` — update requirements",
	}, "\n")

	blocks := []slackgo.Block{
		slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn", helpText, false, false),
			nil, nil,
		),
	}
	_ = h.poster.PostThreaded(ctx, ev.Channel, ev.ThreadTS, blocks)
}

func (h *AppMentionHandler) postPositions(ctx context.Context, ev InnerEvent) {
	positions, err := h.reqManager.List()
	if err != nil {
		h.log.Error("listing positions for app_mention", "error", err.Error())
		_ = h.poster.PostThreaded(ctx, ev.Channel, ev.ThreadTS,
			errorBlocks("Couldn't load positions. Please try again."))
		return
	}

	if len(positions) == 0 {
		_ = h.poster.PostThreaded(ctx, ev.Channel, ev.ThreadTS,
			infoBlocks("No positions configured yet. Add a directory under `open-positions/`."))
		return
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("*%d position(s) configured:*\n", len(positions)))
	for _, p := range positions {
		sb.WriteString(fmt.Sprintf("• *%s*\n", p.Name))
	}

	blocks := []slackgo.Block{
		slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn", sb.String(), false, false),
			nil, nil,
		),
	}
	_ = h.poster.PostThreaded(ctx, ev.Channel, ev.ThreadTS, blocks)
}

// evaluateLinkedInProfile extracts the LinkedIn URL from the message,
// scrapes the profile, evaluates it, and posts the results.
func (h *AppMentionHandler) evaluateLinkedInProfile(ev InnerEvent, text string) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	channelID := ev.Channel
	threadTS := ev.ThreadTS
	if threadTS == "" {
		threadTS = ev.Timestamp // Use the message timestamp as the thread starter
	}

	// Extract LinkedIn URL and optional position name
	linkedInURL, remainingText := extractLinkedInURL(text)
	if linkedInURL == "" {
		_ = h.poster.PostThreaded(ctx, channelID, threadTS,
			errorBlocks("No valid LinkedIn URL found in the message."))
		return
	}

	// Validate LinkedIn URL
	if !linkedin.ValidateURL(linkedInURL) {
		_ = h.poster.PostThreaded(ctx, channelID, threadTS,
			errorBlocks("Invalid LinkedIn profile URL. Please provide a valid LinkedIn profile URL (e.g., https://linkedin.com/in/username)"))
		return
	}

	h.log.Info("evaluating LinkedIn profile", "url", linkedInURL, "channel", channelID, "thread", threadTS)

	// Post acknowledgment
	_ = h.poster.PostThreaded(ctx, channelID, threadTS,
		infoBlocks(fmt.Sprintf("📊 Evaluating LinkedIn profile: %s\nThis may take a moment...", linkedInURL)))

	// Remaining text after URL is treated as optional position name
	explicitPosition := strings.TrimSpace(remainingText)

	slackCtx := SlackContext{ChannelID: channelID, ThreadTS: threadTS, UserID: ev.User}

	// Create evaluation request
	norm, requests, err := NormalizeLinkedInRequest(linkedInURL, channelID, explicitPosition, slackCtx, h.matcher)
	if err != nil {
		_ = h.poster.PostThreaded(ctx, channelID, threadTS,
			errorBlocks("Couldn't resolve position: "+err.Error()))
		return
	}

	if norm.AmbiguityRequired {
		ambCtx := AmbiguityContext{LinkedInURL: linkedInURL, ChannelID: channelID, ThreadTS: threadTS, UserID: ev.User}
		if postErr := PostAmbiguityPrompt(ctx, h.poster, norm.AvailablePositions, ambCtx); postErr != nil {
			h.log.Error("posting ambiguity prompt from LinkedIn evaluation", "error", postErr.Error())
		}
		return
	}

	// Evaluate the LinkedIn profile
	results := make([]*providers.EvaluationResult, 0, len(requests))
	for _, req := range requests {
		resp, evalErr := h.evaluator.Evaluate(ctx, req)
		if evalErr != nil {
			h.log.Error("evaluation of LinkedIn profile", "position", req.Position, "url", linkedInURL, "error", evalErr.Error())
			_ = h.poster.PostThreaded(ctx, channelID, threadTS,
				errorBlocks("Evaluation failed: "+evalErr.Error()))
			return
		}
		for i := range resp.Evaluations {
			results = append(results, &resp.Evaluations[i])
		}
	}

	if len(results) == 0 {
		_ = h.poster.PostThreaded(ctx, channelID, threadTS,
			errorBlocks("Evaluation failed. Please check that the LinkedIn profile is accessible."))
		return
	}

	var blocks []slackgo.Block
	if len(results) == 1 {
		blocks = FormatEvaluation(results[0])
	} else {
		blocks = FormatMultiEvaluation(results)
	}
	_ = h.poster.PostThreaded(ctx, channelID, threadTS, blocks)
}

// containsLinkedInURL checks if the text contains a LinkedIn profile URL.
func containsLinkedInURL(text string) bool {
	// Match LinkedIn profile URLs, including Slack's URL format <url|text>
	patterns := []string{
		`(?i)https?://(?:www\.)?linkedin\.com/in/[a-zA-Z0-9_-]+`,
		`(?i)https?://[a-z]{2}\.linkedin\.com/in/[a-zA-Z0-9_-]+`,
		`(?i)<https?://(?:www\.)?linkedin\.com/in/[a-zA-Z0-9_-]+`,
		`(?i)<https?://[a-z]{2}\.linkedin\.com/in/[a-zA-Z0-9_-]+`,
	}

	for _, pattern := range patterns {
		matched, _ := regexp.MatchString(pattern, text)
		if matched {
			return true
		}
	}
	return false
}

// extractLinkedInURL extracts the first LinkedIn URL from the text.
// Slack often wraps URLs in angle brackets like <https://...> or <https://...|text>
// Returns the URL and the remaining text with the URL removed.
func extractLinkedInURL(text string) (string, string) {
	// Try to match Slack's URL format first: <url|text> or <url>
	slackURLPattern := regexp.MustCompile(`<(https?://(?:www\.|[a-z]{2}\.)?linkedin\.com/in/[a-zA-Z0-9_-]+)(?:\|[^>]+)?>`)
	if match := slackURLPattern.FindStringSubmatch(text); len(match) > 1 {
		url := match[1]
		remainingText := slackURLPattern.ReplaceAllString(text, "")
		return url, strings.TrimSpace(remainingText)
	}

	// Try to match plain URLs
	plainURLPattern := regexp.MustCompile(`https?://(?:www\.|[a-z]{2}\.)?linkedin\.com/in/[a-zA-Z0-9_-]+`)
	if match := plainURLPattern.FindString(text); match != "" {
		remainingText := plainURLPattern.ReplaceAllString(text, "")
		return match, strings.TrimSpace(remainingText)
	}

	return "", text
}

// stripMention removes a leading <@UXXXXXXX> mention token from text.
func stripMention(text string) string {
	if strings.HasPrefix(text, "<@") {
		if end := strings.Index(text, ">"); end != -1 {
			return strings.TrimSpace(text[end+1:])
		}
	}
	return text
}
