package evaluation

import "github.com/aakash/resume-screener/internal/providers"

// Request is the normalised input to the evaluation engine.
type Request struct {
	ResumeData   []byte // raw PDF bytes (for PDF resumes)
	LinkedInURL  string // LinkedIn profile URL (alternative to PDF)
	ResumeText   string // Pre-extracted text (for LinkedIn profiles)
	Position     string // explicit position name (optional)
	ChannelID    string // Slack channel ID (optional)
}

// Response is the JSON-serialisable output of an evaluation run.
type Response struct {
	Evaluations []providers.EvaluationResult `json:"evaluations"`
}

// AmbiguityError is returned when the engine cannot determine which position
// to evaluate against and needs the caller to ask the user.
type AmbiguityError struct {
	Available []string
}

func (e *AmbiguityError) Error() string {
	return "position could not be determined; user input required"
}
