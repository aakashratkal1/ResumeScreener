# API Reference

Base URL: `http://localhost:8080` (configurable via `SERVER_PORT`)

All responses use `Content-Type: application/json`.

---

## POST /evaluate

Screen a resume against one or more positions.

### Request

**Option A — multipart/form-data** (recommended for file uploads)

| Field | Type | Required | Description |
|---|---|---|---|
| `resume` | file | yes | PDF file (max 10 MB) |
| `position` | string | one of | Exact position name (e.g. `backend-engineer`) |
| `channel_id` | string | one of | Slack channel ID; resolved via mapping file |

At least one of `position` or `channel_id` must be provided.

**Option B — application/json** (useful for programmatic clients)

```json
{
  "resume_base64": "<base64-encoded PDF bytes>",
  "position": "backend-engineer",
  "channel_id": "C01ABC123"
}
```

### Success Response `200 OK`

```json
{
  "evaluations": [
    {
      "position": "backend-engineer",
      "score": 8,
      "summary": "Strong senior engineer with deep Go and distributed systems experience. Meets most requirements with particular strength in Kubernetes and observability.",
      "strengths": [
        "10 years Go production experience",
        "Led teams of 10+ engineers",
        "Kubernetes cluster operations at scale"
      ],
      "gaps": [
        "No explicit Kafka experience mentioned",
        "GCP not listed (AWS only)"
      ],
      "reasoning": "Candidate's background aligns well with the role requirements. Score of 8 reflects strong technical match with minor gaps in event streaming and cloud breadth."
    }
  ]
}
```

When `channel_id` maps to multiple positions, `evaluations` contains one entry per position.

### Error Responses

**400 — position required**
```json
{
  "error": "position_required",
  "message": "Position could not be determined. Please specify a position.",
  "available_positions": ["backend-engineer", "devops-engineer", "product-manager"]
}
```

**400 — invalid request**
```json
{
  "error": "invalid_request",
  "message": "'resume' file field is required"
}
```

**408 — timeout**
```json
{
  "error": "timeout",
  "message": "evaluation timed out; please retry"
}
```

**500 — internal error**
```json
{
  "error": "internal_error",
  "message": "evaluation failed; please retry"
}
```

### Examples

```bash
# Multipart upload with explicit position
curl -X POST http://localhost:8080/evaluate \
  -F "resume=@jane_doe.pdf" \
  -F "position=backend-engineer"

# Multipart upload resolved via channel mapping
curl -X POST http://localhost:8080/evaluate \
  -F "resume=@candidate.pdf" \
  -F "channel_id=C01ABC123"

# JSON with base64 resume
RESUME_B64=$(base64 -i jane_doe.pdf)
curl -X POST http://localhost:8080/evaluate \
  -H "Content-Type: application/json" \
  -d "{\"resume_base64\": \"$RESUME_B64\", \"position\": \"backend-engineer\"}"
```

---

## GET /positions

List all available positions with their requirements.

### Request

No parameters.

### Success Response `200 OK`

```json
{
  "positions": [
    {
      "name": "backend-engineer",
      "requirements": "# Backend Engineer\n- 5+ years Go experience\n...",
      "last_modified": "2025-03-07T10:30:00Z"
    },
    {
      "name": "devops-engineer",
      "requirements": "# DevOps Engineer\n- Kubernetes expertise\n...",
      "last_modified": "2025-03-06T14:15:00Z"
    }
  ]
}
```

### Example

```bash
curl http://localhost:8080/positions
```

---

## PUT /positions/{name}

Modify the requirements for an existing position. Uses a two-step preview/confirm workflow — always preview first, then confirm.

### Path Parameters

| Parameter | Description |
|---|---|
| `name` | Position name (must already exist) |

### Request Body

```json
{
  "mode": "append",
  "content": "- Must have Rust experience",
  "confirm": false
}
```

| Field | Type | Required | Values | Description |
|---|---|---|---|---|
| `mode` | string | yes | `append`, `replace` | How to apply the change |
| `content` | string | yes | non-empty | Text to append, or full replacement content |
| `confirm` | bool | yes | `false`, `true` | `false` returns preview; `true` applies the change |

**`append` mode** — adds `content` to the end of the existing requirements.

**`replace` mode** — overwrites the entire requirements file with `content`.

### Preview Response `200 OK` (`confirm: false`)

```json
{
  "status": "preview",
  "message": "Review the changes below. Re-submit with confirm:true to apply.",
  "current_requirements": "# Backend Engineer\n- 5+ years Go experience",
  "updated_requirements": "# Backend Engineer\n- 5+ years Go experience\n- Must have Rust experience",
  "diff": {
    "mode": "append",
    "content_added": "- Must have Rust experience"
  }
}
```

### Applied Response `200 OK` (`confirm: true`)

```json
{
  "status": "success",
  "message": "Requirements updated for backend-engineer"
}
```

### Error Responses

**400 — position not found**
```json
{
  "error": "not_found",
  "message": "position not found: ghost-position"
}
```

**400 — invalid mode**
```json
{
  "error": "invalid_mode",
  "message": "mode must be 'append' or 'replace'"
}
```

**400 — empty content**
```json
{
  "error": "empty_content",
  "message": "content must not be empty"
}
```

### Examples

```bash
# Step 1: preview
curl -X PUT http://localhost:8080/positions/backend-engineer \
  -H "Content-Type: application/json" \
  -d '{"mode": "append", "content": "- Must have Rust experience", "confirm": false}'

# Step 2: apply
curl -X PUT http://localhost:8080/positions/backend-engineer \
  -H "Content-Type: application/json" \
  -d '{"mode": "append", "content": "- Must have Rust experience", "confirm": true}'

# Full replace
curl -X PUT http://localhost:8080/positions/backend-engineer \
  -H "Content-Type: application/json" \
  -d '{
    "mode": "replace",
    "content": "# Backend Engineer (updated)\n- 7+ years Go experience\n- Kubernetes required",
    "confirm": true
  }'
```

---

## DELETE /positions/{name}

Remove a position. Fails if the position is referenced in the channel-position mapping.

### Path Parameters

| Parameter | Description |
|---|---|
| `name` | Position name to delete |

### Success Response `200 OK`

```json
{
  "status": "success",
  "message": "Position 'backend-engineer' removed",
  "archived_requirements": "# Backend Engineer\n- 5+ years Go experience\n..."
}
```

### Error Responses

**400 — position in use**
```json
{
  "error": "position_in_use",
  "message": "Remove the position from channel-position-mapping.json before deleting.",
  "mapped_channels": ["C01ABC123", "C02DEF456"]
}
```

**404 — not found**
```json
{
  "error": "not_found",
  "message": "position not found: ghost-position"
}
```

### Example

```bash
curl -X DELETE http://localhost:8080/positions/old-role
```

---

## GET /health

Health check and configuration summary.

### Success Response `200 OK`

```json
{
  "status": "ok",
  "positions_loaded": 3
}
```

### Example

```bash
curl http://localhost:8080/health
```

---

## Scoring Rubric

| Score | Band | Meaning |
|---|---|---|
| 9–10 | Exceptional | Exceeds all requirements; rare find |
| 7–8 | Strong | Meets all requirements; minor gaps only |
| 5–6 | Partial | Meets core requirements; notable gaps |
| 3–4 | Weak | Below requirements; significant gaps |
| 1–2 | Poor | Does not meet requirements |

---

## Rate Limits

No rate limiting is applied by the server itself. LLM provider rate limits are handled transparently via exponential backoff retry (up to 3 attempts: 1 s, 2 s, 4 s).
