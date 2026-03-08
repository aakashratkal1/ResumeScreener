# Configuration Guide

All configuration is provided through environment variables. The server does not read `.env` files directly — use a tool like [`direnv`](https://direnv.net/) or export variables in your shell, or pass them to the binary directly:

```bash
LLM_PROVIDER=anthropic ANTHROPIC_API_KEY=sk-... ./resume-screener
```

Copy `.env.example` to `.env` as a reference template.

---

## Variables Reference

### Server

| Variable | Default | Description |
|---|---|---|
| `SERVER_PORT` | `8080` | TCP port the HTTP server listens on |
| `LOG_LEVEL` | `info` | Log verbosity: `debug`, `info`, `warn`, `error` |

### LLM Provider

| Variable | Default | Description |
|---|---|---|
| `LLM_PROVIDER` | `claude-code` | Active provider. Must be one of: `claude-code`, `openai`, `anthropic`, `gemini` |
| `CLAUDE_CODE_CLI_PATH` | `claude` | Filesystem path or name of the Claude Code CLI binary |
| `OPENAI_API_KEY` | — | Required when `LLM_PROVIDER=openai` |
| `ANTHROPIC_API_KEY` | — | Required when `LLM_PROVIDER=anthropic` |
| `GEMINI_API_KEY` | — | Required when `LLM_PROVIDER=gemini` |

### Timeouts

| Variable | Default | Description |
|---|---|---|
| `LLM_TIMEOUT_SECONDS` | `30` | Per-call LLM timeout (seconds). Each retry attempt gets a fresh timeout. |
| `PDF_EXTRACTION_TIMEOUT_SECS` | `5` | PDF text extraction timeout (seconds). |

### Storage

| Variable | Default | Description |
|---|---|---|
| `REQUIREMENTS_DIR` | `open-positions` | Root directory containing position subdirectories |
| `MAPPING_FILE` | `channel-position-mapping.json` | Path to channel → position JSON mapping file |
| `LOGS_DIR` | `logs` | Root directory for application and modification audit logs |

---

## Choosing an LLM Provider

### Claude Code CLI (default)

Best for local development and teams already using Claude Code.

**Prerequisites:**
- [Claude Code](https://docs.anthropic.com/claude-code) installed and authenticated
- `claude` binary available on `$PATH` (or set `CLAUDE_CODE_CLI_PATH`)

**Configuration:**
```bash
LLM_PROVIDER=claude-code
CLAUDE_CODE_CLI_PATH=claude   # or /usr/local/bin/claude
```

**Test it:**
```bash
claude --version
```

### OpenAI

```bash
LLM_PROVIDER=openai
OPENAI_API_KEY=sk-proj-...
```

Uses `gpt-4o` model by default.

### Anthropic

```bash
LLM_PROVIDER=anthropic
ANTHROPIC_API_KEY=sk-ant-...
```

Uses `claude-opus-4-5` model by default.

### Google Gemini

```bash
LLM_PROVIDER=gemini
GEMINI_API_KEY=AIza...
```

Uses `gemini-2.0-flash` model by default.

---

## Directory Layout

### Requirements Directory

The `REQUIREMENTS_DIR` (default: `open-positions/`) must contain one subdirectory per position, each with a `requirements.md` file:

```
open-positions/
├── backend-engineer/
│   └── requirements.md
├── devops-engineer/
│   └── requirements.md
└── product-manager/
    └── requirements.md
```

Position names are derived from the directory name. Valid characters: letters, digits, hyphens (`-`), underscores (`_`).

### Logs Directory

```
logs/
└── modifications/
    ├── 2025-03-07.jsonl
    └── 2025-03-08.jsonl
```

Each line in a `.jsonl` file is a JSON object:

```json
{"timestamp": "2025-03-07T14:22:01Z", "position": "backend-engineer", "mode": "append", "content": "- Rust experience preferred"}
```

---

## Startup Validation

On startup the server validates:

1. `LLM_PROVIDER` is a recognised value
2. The required API key is set for the chosen provider
3. `REQUIREMENTS_DIR` exists and is readable
4. `LOGS_DIR` can be created or written to

If validation fails, the server exits with a non-zero status and logs the reason.

---

## Production Recommendations

- Set `LOG_LEVEL=warn` or `LOG_LEVEL=error` to reduce log volume
- Use a process manager (systemd, supervisord, Docker) to restart on crash
- Mount `open-positions/` and `logs/` on persistent storage in containerised deployments
- Rotate `logs/modifications/` files with logrotate or similar; the server creates new files daily automatically
- Set `LLM_TIMEOUT_SECONDS` based on your SLA — 30 s is conservative; 15 s works well with fast providers
