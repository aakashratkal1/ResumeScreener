# Troubleshooting Guide

---

## Server won't start

### "unknown LLM provider" / "invalid LLM_PROVIDER"

**Symptom:** Server exits immediately with a configuration error.

**Fix:** Set `LLM_PROVIDER` to one of the accepted values:
```bash
LLM_PROVIDER=claude-code   # or openai, anthropic, gemini
```

### "requirements directory does not exist"

**Symptom:** Server exits with a directory error.

**Fix:** Create the directory and add at least one position:
```bash
mkdir -p open-positions/example-role
echo "# Example Role" > open-positions/example-role/requirements.md
```
Or set `REQUIREMENTS_DIR` to the correct path.

### Port already in use

**Symptom:** `listen tcp :8080: bind: address already in use`

**Fix:** Change the port or stop the other process:
```bash
SERVER_PORT=9090 ./resume-screener
# or
lsof -ti :8080 | xargs kill
```

---

## Evaluation failures

### 400 "position_required" when position was provided

**Symptom:** `/evaluate` returns 400 even though you set `position=backend-engineer`.

**Causes & fixes:**
1. The position directory doesn't exist — check `open-positions/`:
   ```bash
   ls open-positions/
   ```
2. The `requirements.md` file is missing inside the directory:
   ```bash
   ls open-positions/backend-engineer/
   # must contain requirements.md
   ```
3. Typo in position name — names are case-sensitive and must match the directory name exactly.

### "evaluation timed out; please retry"

**Symptom:** `/evaluate` returns 408.

**Causes & fixes:**
1. LLM provider is slow — increase `LLM_TIMEOUT_SECONDS`:
   ```bash
   LLM_TIMEOUT_SECONDS=60
   ```
2. Claude Code CLI is waiting for authentication — run `claude --version` to check it's authenticated.
3. Network latency to the LLM API — check your internet connectivity.

### "evaluation failed; please retry" (500)

**Symptom:** `/evaluate` returns 500.

**Check the logs:**
```bash
tail -f logs/app.log   # if file logging is configured
# or check stderr if running in the foreground
```

**Common causes:**
- LLM provider returned an unparseable response (rare — retry usually resolves it)
- The PDF contained no extractable text (image-based scan)
- Provider rate-limited after all retries were exhausted

---

## PDF extraction issues

### "invalid PDF: file does not start with %PDF magic bytes"

**Symptom:** 400 error when uploading a resume.

**Fix:** Ensure you're uploading an actual PDF file. Some resumes are saved as `.pdf` but are actually Word documents or images — re-export from the original application as a real PDF.

### Low extraction quality warning (score < 0.5)

**Symptom:** Evaluation succeeds but the result seems to be based on very little text.

**Cause:** The PDF is likely a scanned image. The `ledongthuc/pdf` library extracts embedded text only — it cannot OCR images.

**Fix:** Ask the candidate to provide a text-based PDF (created by a word processor, not scanned). If scanning is unavoidable, use an OCR tool (e.g. Adobe Acrobat, Tesseract) to produce a searchable PDF first.

---

## LLM provider issues

### Claude Code CLI: "authentication required" / "unauthorized"

**Symptom:** Evaluation returns an internal error; logs show `auth` error from claude-code provider.

**Fix:**
```bash
claude auth login   # re-authenticate
claude --version    # verify it works
```

### OpenAI: 401 Unauthorized

**Symptom:** Evaluation fails with auth error.

**Fix:** Check that `OPENAI_API_KEY` is set correctly and has not expired:
```bash
echo $OPENAI_API_KEY   # should not be empty
```

### Rate limit errors (429)

**Symptom:** Evaluations fail intermittently; logs mention rate limit.

**Behaviour:** The server automatically retries up to 3 times with exponential backoff (1 s, 2 s, 4 s). If all retries fail, the request returns a 500 error.

**Fix:**
- Reduce concurrent evaluation load
- Upgrade to a higher tier on your LLM provider
- Switch to a provider with higher rate limits

---

## Requirements modification issues

### "position not found" on PUT /positions/{name}

**Symptom:** 404 when trying to modify a position.

**Fix:** Verify the position exists:
```bash
curl http://localhost:8080/positions | jq '.positions[].name'
```
Position names are taken from directory names in `REQUIREMENTS_DIR`.

### "position_in_use" on DELETE /positions/{name}

**Symptom:** 400 with `position_in_use` error when trying to delete.

**Fix:** Remove the position from `channel-position-mapping.json` before deleting:
```bash
# Edit the mapping file and remove references to the position
$EDITOR channel-position-mapping.json
# Then retry the delete
curl -X DELETE http://localhost:8080/positions/old-role
```

---

## Channel-to-position mapping issues

### Channel ID not resolving to any position

**Symptom:** Submitting `channel_id=C123` returns 400 with `position_required` and lists all positions.

**Cause:** The channel ID is not in `channel-position-mapping.json`, or the file doesn't exist.

**Fix:** Add the mapping:
```bash
cat channel-position-mapping.json
# Add or update the channel entry
```
See `channel-position-mapping.example.json` for the expected format.

---

## Checking logs

Application logs are written to stderr by default in JSON format:

```bash
# Run in foreground and watch logs
./resume-screener 2>&1 | jq .

# Filter for errors only
./resume-screener 2>&1 | jq 'select(.level == "error")'
```

Modification audit logs are in `logs/modifications/`:
```bash
# View today's modifications
cat logs/modifications/$(date +%Y-%m-%d).jsonl | jq .
```

---

## Running the test suite

If something seems wrong with the server behaviour, run the test suite to check for regressions:

```bash
go test ./...
```

All tests use mocked dependencies and do not make real LLM calls, so they run quickly regardless of network access.
