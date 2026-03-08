# Slack Setup Guide (Phase 2)

This guide walks through everything needed to connect the Resume Screener to your Slack workspace. The server must already be running with Phase 1 working before you start.

---

## Prerequisites

- A publicly reachable server URL (or an ngrok tunnel for local development)
- A Slack workspace where you have permission to install apps

---

## Step 1 — Create a Slack App

1. Go to [api.slack.com/apps](https://api.slack.com/apps) and click **Create New App**
2. Choose **From scratch**
3. Name it (e.g. *Resume Screener*) and select your workspace
4. Click **Create App**

---

## Step 2 — Configure OAuth Scopes

1. In the left sidebar, go to **OAuth & Permissions**
2. Under **Bot Token Scopes**, add the following scopes:

| Scope | Purpose |
|---|---|
| `files:read` | Download uploaded PDF resumes |
| `chat:write` | Post evaluation results in channels |
| `chat:write.public` | Post in channels the bot hasn't joined |
| `commands` | Respond to `/update-requirements` |
| `users:read` | Look up user details for DMs (optional) |

3. Click **Install to Workspace** and approve the permissions
4. Copy the **Bot User OAuth Token** (starts with `xoxb-`) — you'll need this for `SLACK_BOT_TOKEN`

---

## Step 3 — Get the Signing Secret

1. In the left sidebar, go to **Basic Information**
2. Under **App Credentials**, copy the **Signing Secret**
3. This goes into `SLACK_SIGNING_SECRET`

---

## Step 4 — Configure Event Subscriptions

1. In the left sidebar, go to **Event Subscriptions**
2. Toggle **Enable Events** on
3. Set the **Request URL** to:
   ```
   https://your-server.example.com/slack/events
   ```
   Slack will immediately send a URL verification challenge. The server must be running and reachable for this to pass.
4. Under **Subscribe to bot events**, add:
   - `app_mention`
5. Click **Save Changes**

> **Local development**: use [ngrok](https://ngrok.com/) to expose your local server:
> ```bash
> ngrok http 8080
> # Use the https URL ngrok gives you as your Request URL
> ```

---

## Step 5 — Register Slash Commands

1. In the left sidebar, go to **Slash Commands**
2. Click **Create New Command** and fill in:

| Field | Value |
|---|---|
| Command | `/update-requirements` |
| Request URL | `https://your-server.example.com/slack/events` |
| Short Description | Update position requirements with preview/confirm |
| Usage Hint | `<position> <append\|replace> <content>` |

3. Click **Save**
4. **Reinstall the app** to your workspace (Slack prompts you when scopes change)

---

## Step 6 — Set Environment Variables and Restart

```bash
export SLACK_BOT_TOKEN=xoxb-your-token-here
export SLACK_SIGNING_SECRET=your-signing-secret-here
# Optional:
export SLACK_WEBHOOK_PATH=/slack/events   # default

# Restart the server
./resume-screener
```

You should see in the logs:
```json
{"level":"info","msg":"Slack integration ENABLED","webhook_path":"/slack/events","interactive_path":"/slack/interactive","events":"app_mention"}
```

---

## Step 7 — Map a Slack Channel to a Position

Create or edit `channel-position-mapping.json` in the project root:

```json
{
  "C01BACKEND123": ["backend-engineer"],
  "C02HIRING456": ["backend-engineer", "devops-engineer"]
}
```

To find a channel's ID: right-click the channel in Slack → **Copy link** — the ID appears at the end of the URL (e.g. `C01BACKEND123`).

See `channel-position-mapping.example.json` for more examples.

---

## Step 8 — Smoke Test

**Test resume screening:**
1. Upload a PDF resume to a channel mapped to a position
2. In that message's thread, mention the bot:
   ```
   @Resume Screener
   ```
3. Within 30 seconds you should see a threaded reply with the evaluation score, summary, strengths, and gaps

**Test explicit position:**
```
@Resume Screener backend-engineer
```

**Test ambiguity resolution:**
Mention the bot in a thread in an unmapped channel (or a channel mapped to multiple positions without specifying one) — you should receive an ephemeral prompt with position-select buttons.

**Test the slash command:**
```
/update-requirements backend-engineer append - Must have 5+ years Go experience
```
An ephemeral preview appears. Click **✓ Confirm** to apply — the preview message updates in place, replacing the buttons with a status line. Click **✗ Cancel** to discard.

**Test the mention handler:**
```
@Resume Screener list positions
@Resume Screener help
```

---

## Troubleshooting

### Slack returns "dispatch_failed" or the URL verification fails

- Make sure the server is running and reachable at the configured URL
- Check that `SLACK_SIGNING_SECRET` is correct
- Use ngrok for local development

### Events arrive but nothing is posted

- Check server logs for errors: `LOG_LEVEL=debug ./resume-screener`
- Verify `files:read` and `chat:write` scopes are granted
- Ensure the bot is invited to the channel (`/invite @Resume Screener`)

### Signature verification fails (HTTP 401)

- Confirm `SLACK_SIGNING_SECRET` matches the value in **Basic Information**
- Check that your server's system clock is accurate (timestamp verification requires ±5 minutes)

### "Position not found" in evaluation results

- Ensure `open-positions/<name>/requirements.md` exists
- Verify the channel is mapped correctly in `channel-position-mapping.json`

For more troubleshooting see [troubleshooting.md](troubleshooting.md).
