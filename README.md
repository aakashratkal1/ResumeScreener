# Resume Screener

An AI-powered resume screening system built in Go. Hiring managers receive structured 1–10 evaluations via a REST API or directly in Slack — both interfaces share the same evaluation engine in a single process.

## Features

- **PDF ingestion** — multipart file upload or JSON base64; validates magic bytes, extracts text, warns on low-quality scans
- **LinkedIn profile scraping** — evaluate candidates directly from LinkedIn profile URLs; automatically scrapes and formats profile data
- **Multi-position matching** — evaluate a resume against one or multiple positions in a single request via `channel_id` mapping
- **Provider abstraction** — primary support for Claude Code CLI; drop-in support for OpenAI, Anthropic, and Google Gemini
- **Structured scoring** — 1–10 scale with summary, strengths, gaps, and reasoning in every response
- **Requirements management** — append or replace position requirements via API or Slack with a preview/confirm workflow
- **Audit logging** — every requirements modification is appended to a dated JSON Lines file
- **Slack bot** — screen resumes by @mentioning the bot in a thread; interactive requirements update with preview/confirm buttons; activated by setting `SLACK_BOT_TOKEN` and `SLACK_SIGNING_SECRET`

---

## Requirements

- Go 1.25+
- At least one of:
  - [Claude Code CLI](https://docs.anthropic.com/claude-code) installed and authenticated (`claude` on PATH)
  - OpenAI API key
  - Anthropic API key
  - Google Gemini API key
- *(Optional)* A Slack app with Bot Token and Signing Secret for the Slack integration

---

## Quick Start

```bash
# 1. Clone and build
git clone https://github.com/aakash/resume-screener
cd resume-screener
go build -o resume-screener .

# 2. Copy and fill in environment variables
cp .env.example .env
$EDITOR .env

# 3. Create your first position
mkdir -p open-positions/backend-engineer
cat > open-positions/backend-engineer/requirements.md << 'EOF'
# Backend Engineer
- 5+ years Go experience
- Distributed systems background
- Kubernetes/Docker familiarity
EOF

# 4. Start the server
./resume-screener
# Listening on :8080

# 5. Screen a resume (PDF or LinkedIn)
# Option 1: PDF resume
curl -X POST http://localhost:8080/evaluate \
  -F "resume=@candidate.pdf" \
  -F "position=backend-engineer"

# Option 2: LinkedIn profile URL
curl -X POST http://localhost:8080/evaluate \
  -F "linkedin_url=https://www.linkedin.com/in/candidate" \
  -F "position=backend-engineer"
```

---

## Configuration

All configuration is via environment variables. Copy `.env.example` to `.env` and edit:

| Variable | Default | Description |
|---|---|---|
| `SERVER_PORT` | `8080` | HTTP listen port |
| `LOG_LEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `LLM_PROVIDER` | `claude-code` | Provider: `claude-code`, `openai`, `anthropic`, `gemini` |
| `CLAUDE_CODE_CLI_PATH` | `claude` | Path to the `claude` binary |
| `OPENAI_API_KEY` | — | Required when `LLM_PROVIDER=openai` |
| `ANTHROPIC_API_KEY` | — | Required when `LLM_PROVIDER=anthropic` |
| `GEMINI_API_KEY` | — | Required when `LLM_PROVIDER=gemini` |
| `REQUIREMENTS_DIR` | `open-positions` | Directory containing position subdirectories |
| `MAPPING_FILE` | `channel-position-mapping.json` | Channel-to-position mapping file |
| `LOGS_DIR` | `logs` | Directory for audit and application logs |
| `LLM_TIMEOUT_SECONDS` | `30` | Per-LLM-call timeout |
| `PDF_EXTRACTION_TIMEOUT_SECS` | `5` | PDF text extraction timeout |
| `SLACK_BOT_TOKEN` | — | Slack bot OAuth token (`xoxb-…`); enables Slack integration when set |
| `SLACK_SIGNING_SECRET` | — | Slack signing secret for request verification |
| `SLACK_APP_ID` | — | Slack app ID (used in startup log) |

---

## Directory Structure

```
resume-screener/
├── open-positions/            # One subdirectory per position
│   └── backend-engineer/
│       └── requirements.md   # Free-form markdown requirements
├── channel-position-mapping.json  # Slack channel → position(s) mapping
├── logs/
│   └── modifications/        # YYYY-MM-DD.jsonl audit trail
├── test-data/                 # Sample resumes and requirements
│   ├── resumes/
│   └── open-positions/
└── internal/
    ├── api/                   # REST API handlers and router
    ├── evaluation/            # PDF extraction, evaluation pipeline
    ├── linkedin/              # LinkedIn profile scraper
    ├── position/              # Channel-to-position matcher
    ├── providers/             # LLM provider abstraction
    ├── requirements/          # Position requirements manager
    ├── slack/                 # Slack bot (event handler, downloader, formatter, commands)
    └── logger/                # Structured JSON logger
```

---

## Running Tests

```bash
# All unit and integration tests (no LLM calls — uses MockProvider)
go test ./...

# Verbose output for a specific package
go test ./internal/evaluation/ -v
go test ./internal/slack/ -v

# Dual-interface integration tests
go test -run TestDualInterface -v .
```

---

## Development

```bash
# Build
go build -o resume-screener .

# Run with live reload (requires entr or similar)
find . -name '*.go' | entr -r ./resume-screener

# Lint (requires golangci-lint)
golangci-lint run
```

---

## Adding a New Position

1. Create a directory under `open-positions/`:
   ```bash
   mkdir -p open-positions/my-new-role
   ```
2. Write a `requirements.md`:
   ```bash
   cat > open-positions/my-new-role/requirements.md << 'EOF'
   # My New Role
   - Requirement one
   - Requirement two
   EOF
   ```
3. The position is immediately available — no server restart required.

Or use the API:
```bash
# Preview a change
curl -X PUT http://localhost:8080/positions/backend-engineer \
  -H "Content-Type: application/json" \
  -d '{"mode":"append","content":"- Experience with gRPC"}'

# Confirm it
curl -X PUT http://localhost:8080/positions/backend-engineer \
  -H "Content-Type: application/json" \
  -d '{"mode":"append","content":"- Experience with gRPC","confirm":true}'
```

---

## LinkedIn Profile Scraping

The system supports evaluating candidates directly from their LinkedIn profile URLs, eliminating the need for PDF resumes.

### How it works

1. **Submit a LinkedIn URL** instead of a PDF resume:
   ```bash
   # Via curl
   curl -X POST http://localhost:8080/evaluate \
     -F "linkedin_url=https://www.linkedin.com/in/johndoe" \
     -F "position=backend-engineer"

   # Via JSON
   curl -X POST http://localhost:8080/evaluate \
     -H "Content-Type: application/json" \
     -d '{
       "linkedin_url": "https://www.linkedin.com/in/johndoe",
       "position": "backend-engineer"
     }'
   ```

2. The scraper extracts:
   - Name, headline, and location
   - About/summary section
   - Work experience (titles, companies, dates, descriptions)
   - Education (schools, degrees, fields of study)
   - Skills and languages

3. The extracted profile is formatted as text and evaluated using the same LLM pipeline as PDF resumes.

### Important notes

- **Public profiles only**: The scraper can only access publicly visible LinkedIn profiles. Private or login-required profiles will return an error.
- **Rate limiting**: LinkedIn may rate-limit or block excessive scraping requests. For production use at scale, consider using LinkedIn's official API.
- **Best effort parsing**: The scraper uses publicly available HTML content. Profile structure changes by LinkedIn may affect extraction quality.
- **Valid URL formats**:
  - `https://www.linkedin.com/in/username`
  - `https://linkedin.com/in/username`
  - `https://uk.linkedin.com/in/username` (locale-specific)

### Slack integration

LinkedIn URLs can also be evaluated via Slack by mentioning the bot with a LinkedIn URL (implementation depends on Slack bot configuration).

---

## Slack Integration

When `SLACK_BOT_TOKEN` and `SLACK_SIGNING_SECRET` are set, the server also registers two additional routes in the same process:

| Route | Purpose |
|---|---|
| `POST /slack/events` | Slack Event API webhook (file uploads, mentions) |
| `POST /slack/interactive` | Interactive component callbacks (button clicks) |

### How it works

- **@mention in thread** — upload a PDF to any channel, then mention the bot in that message's thread to trigger evaluation. The bot finds the PDF in the thread, evaluates it, and replies in-thread with colour-coded Block Kit results.
  ```
  @Resume Screener
  @Resume Screener backend-engineer      # explicit position
  ```
- **Ambiguous channel** — if a channel maps to multiple positions or none and no explicit position is given, the bot posts an ephemeral prompt with position-select buttons.
- **Slash command**
  - `/update-requirements <position> <append|replace> <content>` — propose a requirements change; an ephemeral preview appears with Confirm and Cancel buttons. After clicking, the preview message is updated in place (buttons replaced by a status line).

### Slack app setup

See [`docs/slack-setup.md`](docs/slack-setup.md) for step-by-step instructions on creating the Slack app, setting OAuth scopes, and registering event subscriptions.

### Channel-to-position mapping

Edit `channel-position-mapping.json` to route Slack channels to positions:

```json
{
  "C012345ABC": ["backend-engineer"],
  "C067890DEF": ["devops", "sre"]
}
```

A channel mapped to multiple positions triggers evaluation against all of them; results are displayed ranked by score.
