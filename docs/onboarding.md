# ResumeScreener Onboarding Guide

This document is a practical onboarding reference for engineers who are new to this repository.

It covers:

- What the project does
- How the system is designed
- Key components and where they live
- End-to-end workflows
- Supported functionality (API + Slack)
- Configuration and run/test entry points
- Known implementation notes and docs/code drift

---

## 1) Project at a glance

ResumeScreener is a Go-based service that evaluates PDF resumes against role requirements and returns structured screening output:

- score (1-10)
- summary
- strengths
- gaps
- reasoning

The project exposes **two interfaces** that share the same core business logic:

1. REST API
2. Slack bot integration

The core objective is to reduce manual resume triage effort while making screening criteria explicit via role requirement files.

Primary orientation docs:

- `README.md`
- `PRD.md`
- `design.md`

---

## 2) High-level architecture

The application runs as a **single process** (`main.go`) with one HTTP server/mux. API routes and Slack routes are registered into the same server and both call the same evaluator.

Text diagram:

```text
[API clients]                      [Slack]
     |                               |
     |  /evaluate, /positions...     |  /slack/events, /slack/interactive
     v                               v
                [Single HTTP Server in main.go]
                              |
          +-------------------+-------------------+
          |                                       |
   [internal/api handlers]               [internal/slack handlers]
          |                                       |
          +-------------------+-------------------+
                              v
                [evaluation.Evaluator pipeline]
                    1) PDF extraction
                    2) position resolution
                    3) requirements load
                    4) provider evaluation + retry
                    5) result validation
                              |
                              v
     [Provider abstraction: Claude CLI / OpenAI / Anthropic / Gemini]
```

---

## 3) Repository structure and key files

### Entrypoint and wiring

- `main.go`
  - Loads env config
  - Initializes logger, requirements manager, matcher, provider, evaluator
  - Registers API and Slack routes on one mux
  - Starts server and handles graceful shutdown

### Configuration

- `internal/config/config.go`
  - Environment variable loading and defaults
  - LLM provider selection validation
  - Slack enablement gate (`SlackEnabled()`)

### API layer

- `internal/api/router.go`
  - Registers:
    - `GET /health`
    - `POST /evaluate`
    - `GET /positions`
    - `PUT /positions/{name}`
    - `DELETE /positions/{name}`
- `internal/api/handlers.go`
  - Request parsing, validation, response writing
- `internal/api/errors.go`
  - Standardized JSON error helpers
- `internal/api/modification_log.go`
  - JSONL audit logging for requirements changes

### Core evaluation

- `internal/evaluation/evaluator.go`
  - Main orchestration flow
- `internal/evaluation/pdf_extractor.go`
  - PDF magic-byte check and text extraction via `ledongthuc/pdf`
  - Extraction quality scoring/warning logic
- `internal/evaluation/validator.go`
  - Enforces response shape constraints
- `internal/evaluation/types.go`
  - Shared request/response types and ambiguity error

### Requirements and position resolution

- `internal/requirements/manager.go`
  - Reads/writes `open-positions/<position>/requirements.md`
  - List/Get/Append/Replace/Delete operations
- `internal/position/matcher.go`
  - Resolves positions from explicit `position` or `channel_id` mapping
  - Reads mapping file fresh each call (no cache)

### LLM providers

- `internal/providers/provider.go`
  - Provider interface and typed errors
- `internal/providers/orchestrator.go`
  - Provider factory and retry policy
- `internal/providers/prompt.go`
  - Prompt assembly with injection-resistant delimiting
- `internal/providers/claude_code.go`
- `internal/providers/openai.go`
- `internal/providers/anthropic.go`
- `internal/providers/gemini.go`

### Slack integration

- `internal/slack/server.go`
  - Slack route registration and signature middleware wiring
- `internal/slack/handler.go`
  - Event router + slash command dispatch
- `internal/slack/signer.go`
  - Slack HMAC verification middleware
- `internal/slack/mention.go`
  - App mention logic and thread-based screening flow
- `internal/slack/commands.go`
  - Slash command handlers
- `internal/slack/interactive.go`
  - Interactive button/select handling
- `internal/slack/downloader.go`
  - Slack file/thread retrieval and download
- `internal/slack/formatter*.go`
  - Block Kit output formatting
- `internal/slack/normalizer.go`
  - Bridge from Slack context to internal evaluation requests

### Documentation and examples

- `docs/api.md`
- `docs/configuration.md`
- `docs/slack-setup.md`
- `docs/troubleshooting.md`
- `channel-position-mapping.example.json`
- `.env.example`

---

## 4) Data and storage model

The app is intentionally file-system based (no database in current implementation):

- Position requirements:
  - `open-positions/<position>/requirements.md`
- Channel mapping:
  - `channel-position-mapping.json`
  - format: `{ "CHANNEL_ID": ["position-a", "position-b"] }`
- Requirements modification audit logs:
  - `logs/modifications/YYYY-MM-DD.jsonl`

No long-lived candidate store exists in the current codebase.

---

## 5) API workflow and behavior

## `POST /evaluate`

Input modes:

1. `multipart/form-data`
   - `resume` (PDF file)
   - `position` (optional)
   - `channel_id` (optional)
2. `application/json`
   - `resume_base64`
   - `position` (optional)
   - `channel_id` (optional)

Behavior:

1. Parse request and enforce size/content checks
2. Require at least one of `position` or `channel_id`
3. Extract text from PDF
4. Resolve position(s)
5. Evaluate each resolved position with provider retry logic
6. Validate model output schema
7. Return `evaluations[]`

## `GET /positions`

Returns every discoverable position and current requirements content.

## `PUT /positions/{name}`

Two-step preview/confirm workflow:

- `confirm=false` -> preview payload only
- `confirm=true` -> append/replace applied and modification logged

## `DELETE /positions/{name}`

Deletes a position directory unless that position is still referenced in channel mapping.

## `GET /health`

Simple service health summary including `positions_loaded`.

---

## 6) Slack workflow and behavior

Slack integration is enabled only when both are present:

- `SLACK_BOT_TOKEN`
- `SLACK_SIGNING_SECRET`

Routes:

- `POST /slack/events`
- `POST /slack/interactive`

Key implemented flows:

1. **Thread screening via mention**
   - User mentions bot in a thread with a PDF
   - Bot finds PDF in thread, downloads, resolves position(s), evaluates, replies in thread
2. **Ambiguity resolution**
   - If position cannot be resolved, bot posts ephemeral position buttons
   - User selection triggers evaluation via interactive handler
3. **Requirements updates from Slack**
   - `/update-requirements <position> <append|replace> <content>`
   - Ephemeral preview + Confirm/Cancel
   - Confirm applies change and updates message status

Also supported mention utilities:

- `@bot help`
- `@bot list`

---

## 7) Provider and scoring pipeline

The provider interface standardizes output across backends:

- Claude Code CLI
- OpenAI
- Anthropic
- Gemini

Common flow:

1. Assemble prompt (`requirements` + `resume` + rubric + strict JSON output instruction)
2. Call provider
3. Parse JSON
4. Validate score and required fields

Retry behavior (`EvaluateWithRetry`):

- Retries transient failures with exponential backoff
- Does not retry auth/invalid-response failures

---

## 8) Key functional capabilities (current state)

- Resume screening from PDF input
- Multi-position evaluation
- Position inference via channel mapping
- Structured output (score, summary, strengths, gaps, reasoning)
- Position listing and requirements update/delete APIs
- Requirements change preview/confirm and audit logging
- Slack mention-based thread screening
- Slack interactive ambiguity resolution
- Slack requirements update flow with Confirm/Cancel

---

## 9) Developer quick start

Build and run:

```bash
go build -o resume-screener .
./resume-screener
```

Run tests:

```bash
go test ./...
```

Useful docs:

- `README.md` for quick usage
- `docs/api.md` for endpoint contract
- `docs/configuration.md` for env setup
- `docs/slack-setup.md` for Slack app config
- `docs/troubleshooting.md` for common failures

---

## 10) Testing overview

The repository contains unit and integration tests across:

- API handlers
- Evaluator and PDF extraction
- Position matcher and requirements manager
- Provider retry behavior
- Slack router/downloader/interactive/formatter/signature middleware
- Dual-interface consistency (`integration_test.go`)

The dual-interface tests verify API and Slack paths share the same evaluator logic and produce consistent outcomes.

---

## 11) Important implementation notes and caveats

These are useful for onboarding because they can otherwise be confusing:

1. **Slack trigger behavior**
   - `file_shared` handler code exists, but route wiring currently uses mention-driven flow as the active trigger path.
2. **Slash command registration**
   - `/update-requirements` is actively registered.
   - `/screen-resume` handler exists in code but is not currently included in the command map.
3. **Config key mismatch in docs vs code**
   - Docs/examples often use `PDF_EXTRACTION_TIMEOUT_SECS`.
   - Config loader currently reads `PDF_EXTRACTION_TIMEOUT_SECONDS`.
4. **Toolchain requirement**
   - `go.mod` requires Go `1.25`.
   - Running tests/builds with older local toolchains fails.

When in doubt, treat source code behavior as authoritative over older design/task docs.

---

## 12) Suggested reading order for a new engineer

1. `README.md` (product + quick start)
2. `main.go` (system wiring)
3. `internal/evaluation/evaluator.go` (core pipeline)
4. `internal/api/handlers.go` + `internal/api/router.go` (API behavior)
5. `internal/requirements/manager.go` + `internal/position/matcher.go` (data and routing logic)
6. `internal/providers/orchestrator.go` + specific provider files (LLM integration)
7. `internal/slack/server.go`, `internal/slack/mention.go`, `internal/slack/interactive.go` (Slack runtime path)
8. `integration_test.go` (cross-interface guarantees)

---

## 13) What to check first when debugging

1. Configuration values loaded from environment
2. Position files in `open-positions/`
3. Channel mapping in `channel-position-mapping.json`
4. PDF validity/extraction quality warnings
5. Provider auth/rate-limit errors
6. Slack signature verification and route path config
7. Modification logs in `logs/modifications/`

---

If you are onboarding and want a fast walkthrough, start with `main.go` and `internal/evaluation/evaluator.go`, then read API handlers and Slack mention flow end to end.
