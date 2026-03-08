package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// ClaudeCodeProvider invokes the Claude Code CLI subprocess to perform evaluations.
type ClaudeCodeProvider struct {
	cliPath string // path to the claude executable (default: "claude")
}

// NewClaudeCodeProvider creates a provider using the given CLI path.
// Pass an empty string to use the default "claude" on $PATH.
func NewClaudeCodeProvider(cliPath string) *ClaudeCodeProvider {
	if cliPath == "" {
		cliPath = "claude"
	}
	return &ClaudeCodeProvider{cliPath: cliPath}
}

func (p *ClaudeCodeProvider) Name() string { return "claude-code" }

// Validate checks that the Claude Code CLI is installed and reachable.
func (p *ClaudeCodeProvider) Validate() error {
	path, err := exec.LookPath(p.cliPath)
	if err != nil {
		return &ErrProviderUnavailable{
			Provider: p.Name(),
			Cause:    fmt.Errorf("claude CLI not found at %q: %w", p.cliPath, err),
		}
	}
	_ = path
	return nil
}

// Evaluate sends the assembled prompt to the Claude Code CLI and parses the JSON response.
func (p *ClaudeCodeProvider) Evaluate(ctx context.Context, resumeText, requirementsText string) (*EvaluationResult, error) {
	prompt := assemblePrompt(resumeText, requirementsText)

	cmd := exec.CommandContext(ctx, p.cliPath, "--print", "--output-format", "text", prompt)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("claude CLI timed out: %w", ctx.Err())
		}
		errMsg := strings.TrimSpace(stderr.String())
		if strings.Contains(errMsg, "not logged in") || strings.Contains(errMsg, "authentication") || strings.Contains(errMsg, "unauthorized") {
			return nil, &ErrAuth{Provider: p.Name(), Cause: fmt.Errorf("%s", errMsg)}
		}
		return nil, &ErrProviderUnavailable{Provider: p.Name(), Cause: fmt.Errorf("CLI exited with error: %s", errMsg)}
	}

	raw := strings.TrimSpace(stdout.String())
	result, err := parseEvaluationResponse(p.Name(), raw)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// parseEvaluationResponse extracts JSON from the LLM output.
// The LLM is instructed to return only a JSON object; we locate the first
// '{' and last '}' to be tolerant of any surrounding whitespace or preamble.
func parseEvaluationResponse(providerName, raw string) (*EvaluationResult, error) {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start == -1 || end == -1 || end < start {
		return nil, &ErrInvalidResponse{
			Provider: providerName,
			Reason:   "response does not contain a JSON object",
			Raw:      raw,
		}
	}
	jsonStr := raw[start : end+1]

	var result EvaluationResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, &ErrInvalidResponse{
			Provider: providerName,
			Reason:   fmt.Sprintf("JSON unmarshal failed: %v", err),
			Raw:      raw,
		}
	}
	return &result, nil
}
