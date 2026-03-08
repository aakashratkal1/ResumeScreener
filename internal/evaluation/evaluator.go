package evaluation

import (
	"context"
	"fmt"
	"time"

	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/providers"
	"github.com/aakash/resume-screener/internal/requirements"
)

// Evaluator ties all components together to execute a full resume evaluation.
type Evaluator struct {
	provider   providers.Provider
	matcher    *position.Matcher
	reqManager *requirements.Manager
	log        *logger.Logger
	llmTimeout time.Duration
	pdfTimeout time.Duration
}

// New creates an Evaluator.
func New(
	provider providers.Provider,
	matcher *position.Matcher,
	reqManager *requirements.Manager,
	log *logger.Logger,
	llmTimeout time.Duration,
	pdfTimeout time.Duration,
) *Evaluator {
	return &Evaluator{
		provider:   provider,
		matcher:    matcher,
		reqManager: reqManager,
		log:        log,
		llmTimeout: llmTimeout,
		pdfTimeout: pdfTimeout,
	}
}

// Evaluate runs the full pipeline for a single evaluation request.
func (e *Evaluator) Evaluate(ctx context.Context, req *Request) (*Response, error) {
	// 1. Extract PDF text.
	pdfCtx, pdfCancel := context.WithTimeout(ctx, e.pdfTimeout)
	defer pdfCancel()

	extraction, err := ExtractPDFText(pdfCtx, req.ResumeData)
	if err != nil {
		return nil, fmt.Errorf("pdf extraction failed: %w", err)
	}

	if warn := ValidateExtractionQuality(extraction); warn != nil {
		e.log.Warn("low PDF extraction quality", "quality", warn.Quality, "reason", warn.Reason)
		if extraction.Quality == 0.0 {
			return nil, fmt.Errorf("could not extract text from PDF: %s", warn.Reason)
		}
	}

	// 2. Resolve positions.
	resolved, err := e.matcher.Resolve(req.Position, req.ChannelID)
	if err != nil {
		return nil, err
	}
	if resolved.AmbiguityRequired {
		return nil, &AmbiguityError{Available: resolved.Available}
	}

	// 3. Evaluate against each position.
	var results []providers.EvaluationResult

	for _, posName := range resolved.Positions {
		pos, err := e.reqManager.Get(posName)
		if err != nil {
			return nil, fmt.Errorf("loading requirements for %q: %w", posName, err)
		}

		llmCtx, llmCancel := context.WithTimeout(ctx, e.llmTimeout)
		result, err := providers.EvaluateWithRetry(llmCtx, e.provider, extraction.Text, pos.Requirements)
		llmCancel()

		if err != nil {
			return nil, fmt.Errorf("LLM evaluation for position %q failed: %w", posName, err)
		}

		// Inject the position name (provider returns it without it).
		result.Position = posName

		if err := ValidateResult(result); err != nil {
			e.log.Warn("LLM result failed schema validation", "position", posName, "error", err.Error())
			return nil, fmt.Errorf("invalid evaluation result for %q: %w", posName, err)
		}

		e.log.Info("evaluation complete", "position", posName, "score", result.Score, "provider", e.provider.Name())
		results = append(results, *result)
	}

	return &Response{Evaluations: results}, nil
}
