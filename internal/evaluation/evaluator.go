package evaluation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aakash/resume-screener/internal/linkedin"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/providers"
	"github.com/aakash/resume-screener/internal/requirements"
)

// Evaluator ties all components together to execute a full resume evaluation.
type Evaluator struct {
	provider        providers.Provider
	matcher         *position.Matcher
	reqManager      *requirements.Manager
	log             *logger.Logger
	llmTimeout      time.Duration
	pdfTimeout      time.Duration
	linkedInScraper *linkedin.Scraper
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
		provider:        provider,
		matcher:         matcher,
		reqManager:      reqManager,
		log:             log,
		llmTimeout:      llmTimeout,
		pdfTimeout:      pdfTimeout,
		linkedInScraper: linkedin.NewScraper(30 * time.Second),
	}
}

// Evaluate runs the full pipeline for a single evaluation request.
func (e *Evaluator) Evaluate(ctx context.Context, req *Request) (*Response, error) {
	var resumeText string

	// 1. Extract candidate information (PDF or LinkedIn).
	if req.LinkedInURL != "" {
		// Scrape LinkedIn profile
		if !linkedin.ValidateURL(req.LinkedInURL) {
			return nil, errors.New("invalid LinkedIn profile URL")
		}

		e.log.Info("scraping LinkedIn profile", "url", req.LinkedInURL)
		profile, err := e.linkedInScraper.ScrapeProfile(ctx, req.LinkedInURL)
		if err != nil {
			if errors.Is(err, linkedin.ErrProfilePrivate) {
				return nil, fmt.Errorf("LinkedIn profile is private or unavailable")
			}
			if errors.Is(err, linkedin.ErrRateLimited) {
				return nil, fmt.Errorf("rate limited by LinkedIn, please try again later")
			}
			return nil, fmt.Errorf("LinkedIn scraping failed: %w", err)
		}

		resumeText = profile.ToText()
		e.log.Info("LinkedIn profile scraped successfully", "name", profile.FullName, "url", req.LinkedInURL)
	} else if req.ResumeText != "" {
		// Use pre-extracted text
		resumeText = req.ResumeText
	} else if len(req.ResumeData) > 0 {
		// Extract from PDF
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

		resumeText = extraction.Text
	} else {
		return nil, errors.New("no resume data provided: supply resume PDF, LinkedIn URL, or resume text")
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
		result, err := providers.EvaluateWithRetry(llmCtx, e.provider, resumeText, pos.Requirements)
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
