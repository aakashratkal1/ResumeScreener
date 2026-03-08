# Implementation Tasks: Resume Screening Automation System - Phase 2

**Generated from**: design.md
**Phase**: Phase 2 (Slack Bot Integration)
**Date**: March 7, 2026
**Target Deliverable**: Slack bot integrated into the existing single Go process, sharing the Phase 1 evaluation engine, requirements manager, and position matcher. Activated conditionally when `SLACK_BOT_TOKEN` and `SLACK_SIGNING_SECRET` are present in the environment.

**Phase 1 baseline**: All 57 Phase 1 tasks are complete. The existing process exposes a fully working HTTP REST API on port 8080. The `config.Config` struct already carries `SlackBotToken`, `SlackSigningSecret`, `SlackAppID`, and `SlackWebhookPath` fields, and `cfg.SlackEnabled()` is already wired into the startup log. The `internal/slack/` package directory is referenced in the design but does not yet exist.

---

## Task Checklist

### Package Scaffold & Dependencies

- [x] 1. Create the `internal/slack/` package with skeleton files
- [x] 2. Add the `slack-go/slack` SDK dependency to go.mod

### Slack Request Security

- [x] 3. Implement Slack request signature verification middleware (`internal/slack/signer.go`)

### Slack Event Types & Routing

- [x] 4. Define Slack event data structures (`internal/slack/types.go`)
- [x] 5. Implement the Slack event router (`internal/slack/handler.go`)

### File Download

- [x] 6. Implement Slack file downloader with retry logic

### Evaluation Bridge

- [x] 7. Implement the Slack-to-internal request normalizer

### Slack Message Formatting

- [x] 8. Implement Slack Block Kit evaluation result formatter
- [x] 9. Implement multi-position Slack result formatter

### Slack Message Poster

- [x] 10. Implement Slack message poster (threaded replies, DMs)

### Ambiguity Resolution Flow

- [x] 11. Implement position ambiguity interactive message (buttons)
- [x] 12. Implement Slack interactive components webhook handler (`/slack/interactive`)

### file_shared Event Handler

- [x] 13. Implement `file_shared` event handler (end-to-end evaluation trigger)

### app_mention Event Handler

- [x] 14. Implement `app_mention` event handler

### Slash Commands

- [x] 15. Implement `/screen-resume` slash command handler
- [x] 16. Implement `/update-requirements` slash command handler with preview/confirm flow in Slack

### Requirements Modification via Slack

- [x] 17. Implement Slack confirmation button handler for requirements modification

### Startup Integration

- [x] 18. Integrate Slack handler into `main.go` startup/shutdown sequence
- [x] 19. Update startup summary log to reflect Slack integration status and registered routes

### Configuration & Documentation

- [x] 20. Update `.env.example` with Slack variables and setup instructions
- [x] 21. Write Slack setup guide (Slack app creation, OAuth scopes, event subscriptions)

### Testing

- [x] 22. Write unit tests for Slack request signature verifier
- [x] 23. Write unit tests for Slack event router and type parsing
- [x] 24. Write unit tests for Slack file downloader (with mock HTTP client)
- [x] 25. Write unit tests for Slack-to-internal request normalizer
- [x] 26. Write unit tests for Slack Block Kit message formatter
- [x] 27. Write unit tests for slash command handlers
- [x] 28. Write unit tests for interactive component handlers
- [x] 29. Write integration tests for dual-interface consistency (HTTP and Slack produce identical evaluation results)

---

## Detailed Task Breakdown

### Package Scaffold & Dependencies

#### Task 1: Create the `internal/slack/` package with skeleton files

**Description**: Create the `internal/slack/` directory and establish the three files called out in the design's project structure: `handler.go`, `signer.go`, and `types.go`. Each file should declare the package and contain placeholder comments describing its role. This gives the rest of Phase 2 a clear home and prevents import-path churn as subsequent tasks fill in the implementations.

**Links**: [Design Section 9.1 - Project Structure](design.md#91-project-structure)

---

#### Task 2: Add the `slack-go/slack` SDK dependency to go.mod

**Description**: Run `go get github.com/slack-go/slack` (or equivalent chosen SDK) to add the Slack Go client library to `go.mod` and `go.sum`. Verify the chosen version is compatible with Go 1.26.1 and that the SDK covers: Event API webhook parsing, Web API calls (file download, chat.postMessage, chat.postEphemeral), Block Kit message construction, and interactive payload decoding. Document the chosen SDK version in comments alongside the import.

**Links**: [Design Section 3.3 - Slack Events Handler](design.md#component-slack-events-handler), [Design Section 3.3 - Slack Message Poster](design.md#component-slack-message-poster)

---

### Slack Request Security

#### Task 3: Implement Slack request signature verification middleware (`internal/slack/signer.go`)

**Description**: Implement an HTTP middleware function that validates every inbound request from Slack using the HMAC-SHA256 signing secret protocol. The middleware must: read the raw request body (preserving it for downstream handlers), extract the `X-Slack-Request-Timestamp` and `X-Slack-Signature` headers, reject requests whose timestamp is more than five minutes old (replay protection), compute the expected signature using `SLACK_SIGNING_SECRET`, and return HTTP 401 if the signature does not match. All requests arriving at `/slack/events` and `/slack/interactive` must pass through this middleware before any event data is processed. Never log the signing secret itself.

**Links**: [Design Section 5.1 - Authentication Phase 2](design.md#api-security), [Design Section 6.3 - SLACK_SIGNING_SECRET](design.md#63-environment-configuration), [Design Section 9.2 - Startup Checklist Phase 2](design.md#92-startup-checklist)

---

### Slack Event Types & Routing

#### Task 4: Define Slack event data structures (`internal/slack/types.go`)

**Description**: Define Go structs covering all Slack payloads the system must handle: the outer Event API envelope (token, type, challenge, event), the inner `file_shared` event (file ID, channel ID, user ID, event timestamp), the `app_mention` event (text, channel, user, thread timestamp), slash command payloads (command, text, channel ID, user ID, response URL), and interactive component payloads (type, callback ID, actions array, channel, user, original message, response URL). Keep types minimal and strictly aligned with the Slack API documentation fields that the handlers actually consume.

**Links**: [Design Section 3.3 - Slack Events Handler](design.md#component-slack-events-handler), [Design Section 3.4 - Data Structures](design.md#34-data-structures-and-interfaces)

---

#### Task 5: Implement the Slack event router (`internal/slack/handler.go`)

**Description**: Implement the top-level HTTP handler registered at `SLACK_WEBHOOK_PATH` (default `/slack/events`). The router must: respond to Slack's URL verification challenge (`type: url_verification`) immediately with the `challenge` value; parse the outer event envelope to determine the event type; dispatch `file_shared` events to the file-shared handler; dispatch `app_mention` events to the mention handler; dispatch slash command POSTs to the appropriate command handler (slash commands arrive as form-encoded bodies at the same or a dedicated path); return HTTP 200 promptly for all recognized events to prevent Slack from retrying; and log unrecognized event types at WARN level without returning an error.

**Links**: [Design Section 3.3 - Slack Events Handler](design.md#component-slack-events-handler), [Design Section 6.3 - SLACK_WEBHOOK_PATH](design.md#63-environment-configuration), [Design Section 9.2 - Startup Checklist Phase 2](design.md#92-startup-checklist)

---

### File Download

#### Task 6: Implement Slack file downloader with retry logic

**Description**: Implement a function that accepts a Slack file ID, calls the Slack `files.info` API to retrieve the file's `url_private_download` URL, then downloads the file bytes using an authenticated HTTP GET (Bearer token from `SLACK_BOT_TOKEN`). The downloaded bytes must be validated as a PDF (magic bytes `%PDF`). Implement retry logic for transient download failures: up to three attempts with exponential backoff (1 s, 2 s, 4 s). If all attempts fail, return a structured error so the caller can post a failure message back to the channel. Do not persist the downloaded bytes to disk; keep them in memory for handoff to the PDF extractor.

**Links**: [Design Section 5.3 - Fault Tolerance (Slack Bot: File download fails)](design.md#fault-tolerance), [Design Section 11 - Phase 2: Slack File Downloader](design.md#phase-2-slack-integration)

---

### Evaluation Bridge

#### Task 7: Implement the Slack-to-internal request normalizer

**Description**: Implement the Request Normalizer component for Slack events. This function accepts a downloaded PDF byte slice, a Slack channel ID, an optional explicit position string, and Slack context metadata (user ID, channel ID, thread timestamp), then constructs the same internal `EvaluationRequest` type that the Phase 1 HTTP handlers already produce. It must call the existing `position.Matcher` to resolve which positions the channel maps to, and propagate the Slack context metadata so that response formatters and message posters can thread replies correctly. This function is the seam that lets the shared evaluation engine operate without any knowledge of Slack.

**Links**: [Design Section 3.3 - Request Normalizer](design.md#component-request-normalizer), [Design Section 3.2 - Component Architecture](design.md#32-component-architecture), [Design Section 7.1 - Resume Evaluation Flow](design.md#71-resume-evaluation-flow-phase-1-http-api)

---

### Slack Message Formatting

#### Task 8: Implement Slack Block Kit evaluation result formatter

**Description**: Implement a formatter that converts a single `EvaluationResult` struct into a Slack Block Kit message payload. The formatted message must include: the position name and score as a header section, color coding based on the score band (green for 7-10, yellow for 5-6, red for 1-4), the summary as a text block, strengths and gaps as bullet-point sections, and a collapsed or linked section for the full reasoning. The formatter must produce valid Block Kit JSON that the Slack API accepts via `chat.postMessage`. Output must never include raw filesystem paths, API keys, or internal Go error details.

**Links**: [Design Section 3.3 - Response Formatter](design.md#component-response-formatter), [Design Section 13 - Risk: Multi-position evaluation verbose in Slack](design.md#13-known-risks-and-mitigations)

---

#### Task 9: Implement multi-position Slack result formatter

**Description**: Implement a formatter for the case where a resume is evaluated against multiple positions (channel mapped to more than one position). The formatter must: display the top two or three results prominently in the threaded reply, include score and a one-line summary for each, and provide a "See all results" affordance (either an additional message or a button that expands detail) so the thread does not become unreadably long. The design flags verbosity as a high-probability UX risk for this case; the formatter is the primary mitigation.

**Links**: [Design Section 13 - Risk: Multi-position evaluation verbose in Slack](design.md#13-known-risks-and-mitigations), [Design Section 14 - Open Question: Slack Message Format](design.md#14-open-questions-and-decisions-pending)

---

### Slack Message Poster

#### Task 10: Implement Slack message poster (threaded replies, DMs)

**Description**: Implement a component wrapping the Slack Web API client that provides: posting a message as a thread reply to a given channel and thread timestamp (`chat.postMessage` with `thread_ts`), posting an ephemeral message visible only to a specific user (`chat.postEphemeral`) for ambiguity prompts, and posting a direct message to a user for out-of-channel notifications. All post operations must retry on transient Slack API failures (5xx, rate limit 429) using exponential backoff. The poster must never block the event processing goroutine beyond a reasonable timeout; use a context with deadline. Log all post outcomes (success or failure) at INFO or ERROR level respectively.

**Links**: [Design Section 3.3 - Slack Message Poster](design.md#component-slack-message-poster), [Design Section 5.3 - Retry Logic](design.md#retry-logic)

---

### Ambiguity Resolution Flow

#### Task 11: Implement position ambiguity interactive message (buttons)

**Description**: When a `file_shared` event arrives in a channel that is not mapped to any position in `channel-position-mapping.json`, the system must not silently fail. Implement the ambiguity prompt: call the Slack message poster to send an ephemeral message (visible only to the uploading user) that lists all available positions as interactive buttons. Each button's action value must encode enough context to resume the evaluation (file ID, channel ID, thread timestamp) when the user clicks it. This corresponds to the Phase 1 HTTP API's `position_required` error response, translated into an interactive Slack UX.

**Links**: [Design Section 7.4 - Position Ambiguity Resolution](design.md#74-position-ambiguity-resolution---phase-1-http-api), [Design Section 2 - Functional Requirement: Ambiguity Resolution](design.md#functional-requirements), [Design Section 3.3 - Slack Events Handler: Request ambiguity resolution](design.md#component-slack-events-handler)

---

#### Task 12: Implement Slack interactive components webhook handler (`/slack/interactive`)

**Description**: Register a new HTTP route (e.g. `/slack/interactive`) that receives Slack interactive component payloads (button clicks, select menu choices). The handler must: pass through the signature verification middleware (Task 3); parse the `payload` form field as JSON into the interactive payload struct; dispatch based on `callback_id` or `action_id` to the correct sub-handler (position selection from Task 11, requirements confirmation from Task 17, or "see all results" expansion from Task 9); and respond within three seconds (Slack's interactive payload timeout) with either an updated message or an empty 200 to acknowledge.

**Links**: [Design Section 3.3 - Slack Events Handler: Handle interactive elements](design.md#component-slack-events-handler), [Design Section 11 - Phase 2: New Endpoints](design.md#phase-2-slack-integration)

---

### file_shared Event Handler

#### Task 13: Implement `file_shared` event handler (end-to-end evaluation trigger)

**Description**: Implement the handler for `file_shared` Slack events, which is the primary evaluation trigger. The handler must: extract the file ID and channel ID from the event; call the file downloader (Task 6) to retrieve the PDF bytes; call the Slack-to-internal normalizer (Task 7) to build an evaluation request and resolve positions; if positions are resolved, invoke the existing shared `evaluation.Evaluator` with the request; format the result(s) using the Slack formatter (Tasks 8-9); and post the result as a threaded reply using the message poster (Task 10). If the channel is unmapped, trigger the ambiguity flow (Task 11) instead. If file download or PDF extraction fails, post a clear error message in the thread. The entire flow must be non-blocking from the HTTP handler's perspective: respond HTTP 200 to Slack immediately and process in a goroutine.

**Links**: [Design Section 3.3 - Slack Events Handler](design.md#component-slack-events-handler), [Design Section 9.2 - Startup Checklist: Subscribe to file_shared](design.md#92-startup-checklist), [Design Section 11 - Phase 2: Additional Components](design.md#phase-2-slack-integration)

---

### app_mention Event Handler

#### Task 14: Implement `app_mention` event handler

**Description**: Implement the handler for `app_mention` events, which allows users to trigger actions by mentioning the bot in a message. At minimum the handler must: parse the mention text to detect intent (e.g. `@screener help`, `@screener list positions`); respond with a help message listing available commands if the text is unrecognized; and respond with the list of configured positions (delegating to the existing `requirements.Manager`) if asked. Future slash commands (Tasks 15-16) are the preferred interface for structured actions; `app_mention` should be a lightweight fallback.

**Links**: [Design Section 3.3 - Slack Events Handler: Handle slash commands](design.md#component-slack-events-handler), [Design Section 9.2 - Startup Checklist: Subscribe to app_mention](design.md#92-startup-checklist)

---

### Slash Commands

#### Task 15: Implement `/screen-resume` slash command handler

**Description**: Implement the handler for the `/screen-resume` slash command. The command allows a user to explicitly trigger evaluation of a previously uploaded file against a named position, bypassing the automatic `file_shared` flow. The handler must: parse the command text for a file identifier and an optional position name; validate the position exists via the shared `requirements.Manager`; download the file and run evaluation via the shared engine; post the result as a threaded reply. If position is omitted, apply the same ambiguity resolution flow as Task 11. Respond to the slash command within three seconds with an acknowledgment message, then process asynchronously.

**Links**: [Design Section 3.3 - Slack Events Handler: Handle slash commands](design.md#component-slack-events-handler), [Design Section 11 - Phase 2: Slack Command Handler](design.md#phase-2-slack-integration)

---

#### Task 16: Implement `/update-requirements` slash command handler with preview/confirm flow in Slack

**Description**: Implement the handler for the `/update-requirements` slash command, which allows a hiring manager to modify position requirements directly from Slack. The command must accept a position name, a mode (`append` or `replace`), and the new content. Step 1: load the current requirements via the shared `requirements.Manager`, build a before/after preview, and post it as an ephemeral message containing "Confirm" and "Cancel" interactive buttons. Step 2: when the user clicks "Confirm", the interactive handler (Task 17) applies the change via the shared `requirements.Manager`, logs the modification via the existing `api.ModificationLogger`, and posts a success confirmation. If "Cancel" is clicked, discard the pending change and notify the user. This mirrors the Phase 1 HTTP `PUT /positions/{name}` preview/confirm workflow, adapted for Slack's interactive model.

**Links**: [Design Section 7.3 - Requirements Modification Flow](design.md#73-requirements-modification-flow-phase-1-http-api), [Design Section 3.3 - Slack Events Handler: Handle slash commands](design.md#component-slack-events-handler), [Design Section 3.3 - Slack Message Poster: Post confirmation messages](design.md#component-slack-message-poster)

---

### Requirements Modification via Slack

#### Task 17: Implement Slack confirmation button handler for requirements modification

**Description**: Implement the interactive component sub-handler (called by Task 12) that processes "Confirm" and "Cancel" button clicks from the `/update-requirements` preview message. On "Confirm": reconstruct the pending modification from the action payload (position name, mode, content), apply it atomically via the shared `requirements.Manager`, write the audit entry via the existing `api.ModificationLogger` (including `user_id` from the Slack payload), and update the original ephemeral message to reflect success. On "Cancel": update the original message to indicate the change was discarded. The handler must enforce the same strict modification rules as the Phase 1 REST endpoint: no inference, no auto-generation, append or replace only, atomic application.

**Links**: [Design Section 3.4 - ModificationRequest](design.md#modificationrequest), [Design Section 4.2 - ModificationLog Entry](design.md#file-format-specifications), [Design Section 2 - Requirements Modification Rules (MEMORY.md)](design.md#functional-requirements)

---

### Startup Integration

#### Task 18: Integrate Slack handler into `main.go` startup/shutdown sequence

**Description**: Modify `main.go` to conditionally initialize the Slack subsystem when `cfg.SlackEnabled()` returns true. The initialization must: construct the Slack event handler with references to the shared evaluator, requirements manager, position matcher, modification logger, and logger (no new copies of these components); register the `/slack/events` route on the existing `http.Server` mux (the same server already listening on port 8080); register the `/slack/interactive` route on the same mux; and log that Slack integration is ENABLED with the configured webhook path. When `cfg.SlackEnabled()` is false, skip all Slack initialization and log that Slack integration is NOT ENABLED. The existing graceful shutdown logic in `main.go` requires no changes because both Slack routes share the same `http.Server`.

**Links**: [Design Section 6.4 - Phase 2 Startup](design.md#64-startup-process-phase-1-api-only-phase-2-optional), [Design Section 3.1 - System Context Diagram](design.md#31-system-context-diagram), [Design Section 6.2 - Unified Architecture Benefits](design.md#62-infrastructure-requirements)

---

#### Task 19: Update startup summary log to reflect Slack integration status and registered routes

**Description**: Extend the startup summary log message in `main.go` (already logging `slack_enabled`) to include, when Slack is enabled: the webhook path (`/slack/events`), the interactive components path (`/slack/interactive`), and the list of Slack event types subscribed to (`file_shared`, `app_mention`). When Slack is disabled, the existing "NOT ENABLED" message is sufficient. This gives operators immediate visibility into the bot's configuration at process start without reading source code.

**Links**: [Design Section 6.4 - Startup Process](design.md#64-startup-process-phase-1-api-only-phase-2-optional)

---

### Configuration & Documentation

#### Task 20: Update `.env.example` with Slack variables and setup instructions

**Description**: Update the existing `.env.example` file to ensure all four Slack variables are documented with clear comments: `SLACK_BOT_TOKEN` (required for Slack, starts with `xoxb-`), `SLACK_SIGNING_SECRET` (required for Slack, from App Credentials page), `SLACK_WEBHOOK_PATH` (optional, default `/slack/events`), and `SLACK_APP_ID` (optional, for additional verification). Mark all four as optional with a note that omitting `SLACK_BOT_TOKEN` or `SLACK_SIGNING_SECRET` disables Slack entirely. The existing Phase 1 variables must remain unchanged.

**Links**: [Design Section 6.3 - Environment Configuration](design.md#63-environment-configuration), [Design Section 9.3 - Example .env.example](design.md#93-example-envexample)

---

#### Task 21: Write Slack setup guide (Slack app creation, OAuth scopes, event subscriptions)

**Description**: Write a Slack setup guide (as a section in the existing README or a dedicated `SLACK_SETUP.md`) covering the end-to-end steps to activate Phase 2: create a Slack app at api.slack.com, configure Bot Token OAuth scopes (`files:read`, `chat:write`, `chat:write.public`, `commands`, `users:read`), install the app to the workspace to obtain the Bot Token, copy the Signing Secret from App Credentials, configure Event Subscriptions to POST to `https://your-host:8080/slack/events` and subscribe to `file_shared` and `app_mention` bot events, register the `/screen-resume` and `/update-requirements` slash commands pointing to the same host, set environment variables and restart the server, and run a smoke test by uploading a PDF in a mapped channel. Include the `channel-position-mapping.json` step to map a Slack channel ID to a position before testing.

**Links**: [Design Section 9.2 - Startup Checklist Phase 2](design.md#92-startup-checklist), [Design Section 11 - Phase 2: Configuration](design.md#phase-2-slack-integration)

---

### Testing

#### Task 22: Write unit tests for Slack request signature verifier

**Description**: Create unit tests in `internal/slack/` covering the signature verification middleware: valid signature and fresh timestamp passes through; valid signature but timestamp older than five minutes is rejected with 401; invalid signature is rejected with 401; missing headers return 401; request body is preserved intact for downstream handlers after verification. Use a fixed test signing secret and pre-computed HMAC values rather than calling any external service.

**Links**: [Design Section 10.1 - Slack Handler Tests](design.md#101-unit-tests)

---

#### Task 23: Write unit tests for Slack event router and type parsing

**Description**: Create unit tests for the event router covering: URL verification challenge returns the challenge value; `file_shared` event dispatches to the file-shared handler; `app_mention` event dispatches to the mention handler; unknown event type returns HTTP 200 without error; slash command payload is parsed correctly from form-encoded body. Use `httptest.NewRecorder` and synthetic JSON payloads; mock the downstream handlers with stubs that record invocations.

**Links**: [Design Section 10.1 - Slack Handler Tests](design.md#101-unit-tests)

---

#### Task 24: Write unit tests for Slack file downloader (with mock HTTP client)

**Description**: Create unit tests for the file downloader covering: successful download returns valid PDF bytes; `files.info` API error returns a descriptive error; download URL returns non-200 status triggers retry and eventually returns error; file content fails PDF magic bytes check returns error; retry logic attempts exactly three times before giving up; exponential backoff delays are applied between retries. Use an injectable HTTP client interface so tests do not make real Slack API calls.

**Links**: [Design Section 10.1 - Slack Handler Tests](design.md#101-unit-tests), [Design Section 5.3 - Fault Tolerance: Slack Bot file download](design.md#fault-tolerance)

---

#### Task 25: Write unit tests for Slack-to-internal request normalizer

**Description**: Create unit tests for the request normalizer covering: channel mapped to one position produces a single-position evaluation request; channel mapped to multiple positions produces a multi-position request; unmapped channel returns an ambiguity error (not a crash); explicit position parameter overrides channel mapping; Slack context metadata (user ID, thread timestamp) is preserved in the normalized request. Mock the `position.Matcher` to avoid filesystem access.

**Links**: [Design Section 10.1 - Slack Handler Tests](design.md#101-unit-tests), [Design Section 3.3 - Request Normalizer](design.md#component-request-normalizer)

---

#### Task 26: Write unit tests for Slack Block Kit message formatter

**Description**: Create unit tests for the Block Kit formatter covering: score 9 produces a green-coded header block; score 5 produces a yellow-coded header block; score 2 produces a red-coded header block; strengths and gaps appear as bullet items; summary text is present and within Slack's block character limits; multi-position formatter shows top results and includes a "See all" affordance; produced JSON is valid Block Kit structure (no unrecognized block types). Do not call the Slack API; validate the output struct directly.

**Links**: [Design Section 10.1 - Slack Handler Tests](design.md#101-unit-tests), [Design Section 3.3 - Response Formatter](design.md#component-response-formatter)

---

#### Task 27: Write unit tests for slash command handlers

**Description**: Create unit tests for `/screen-resume` and `/update-requirements` command handlers covering: valid command with known position dispatches evaluation; command with unknown position returns a position-not-found message; command with no position in unmapped channel triggers ambiguity prompt; `/update-requirements` with `append` mode generates a preview message; `/update-requirements` with `replace` mode generates a preview message; malformed command text returns a usage help message. Mock the evaluator, requirements manager, and message poster.

**Links**: [Design Section 10.1 - Slack Handler Tests](design.md#101-unit-tests)

---

#### Task 28: Write unit tests for interactive component handlers

**Description**: Create unit tests for the interactive component webhook handler covering: position selection button click resumes evaluation with selected position; requirements "Confirm" button applies the modification and updates the ephemeral message to success; requirements "Cancel" button discards the change and updates the ephemeral message to cancelled; modification log entry is written when confirm is clicked (verify via mock logger); unknown `callback_id` returns HTTP 200 without error (graceful no-op); stale or replayed interactive payload (timestamp check) is rejected.

**Links**: [Design Section 10.1 - Slack Handler Tests](design.md#101-unit-tests)

---

#### Task 29: Write integration tests for dual-interface consistency (HTTP and Slack produce identical evaluation results)

**Description**: Write integration tests that start the full server process with both the REST API and Slack handler active (using a mock Slack client to avoid real API calls) and verify: submitting the same PDF via `POST /evaluate` and via a synthetic `file_shared` Slack event produces `EvaluationResult` structs with identical position, score, strengths, gaps, and reasoning fields (using the mock LLM provider); a requirements modification applied via `PUT /positions/{name}` is immediately visible to a subsequent Slack evaluation in the same process; concurrent requests arriving on both interfaces simultaneously do not corrupt shared state. These tests validate the "unified single-process" architectural guarantee.

**Links**: [Design Section 10.1 - Dual Interface Tests](design.md#101-unit-tests), [Design Section 6.2 - Unified Architecture Benefits](design.md#62-infrastructure-requirements), [Design Section 1 - Unified Single-Process Design](design.md#1-executive-summary)

---

## Requirement Coverage

| Design Requirement                                                                 | Task(s)       |
| ---------------------------------------------------------------------------------- | ------------- |
| Slack Events Handler component (webhook receiver, event routing)                   | 1, 4, 5, 18   |
| Slack request signature verification (HMAC-SHA256, replay protection)              | 3, 22         |
| `file_shared` event handling (primary evaluation trigger)                          | 13, 23        |
| `app_mention` event handling                                                       | 14, 23        |
| Slack file download with retry logic (3 attempts, exponential backoff)             | 6, 24         |
| Request Normalizer (Slack-to-internal format conversion)                           | 7, 25         |
| Channel-to-position mapping integration with Slack channels                        | 7, 11, 25     |
| Position ambiguity resolution via Slack interactive buttons                        | 11, 12, 28    |
| Slack interactive components webhook handler (`/slack/interactive`)                | 12, 28        |
| Slack message poster (threaded replies, ephemeral, DMs)                            | 10, 26        |
| Response Formatter - Slack Block Kit output (color coding, score bands)            | 8, 26         |
| Multi-position Slack result formatter (top 2-3 + "see all")                        | 9, 26         |
| `/screen-resume` slash command                                                     | 15, 27        |
| `/update-requirements` slash command with preview/confirm flow in Slack            | 16, 17, 27    |
| Requirements modification via Slack reuses shared Manager and ModificationLogger   | 16, 17, 28    |
| Slack Bot Token and Signing Secret configuration (`SLACK_BOT_TOKEN`, etc.)         | 2, 20         |
| `SLACK_WEBHOOK_PATH` configurable route (`/slack/events`)                         | 5, 18, 20     |
| Conditional Slack initialization (enabled only when env vars are set)              | 18, 19        |
| Startup log reflects Slack enabled/disabled status and registered routes           | 19            |
| Graceful integration into existing `main.go` startup/shutdown (same `http.Server`) | 18            |
| `slack-go/slack` SDK (or equivalent) dependency                                    | 2             |
| `internal/slack/` package structure (`handler.go`, `signer.go`, `types.go`)       | 1             |
| Slack setup documentation (OAuth scopes, event subscriptions, slash commands)      | 21            |
| `.env.example` updated with Slack variables                                        | 20            |
| Unit tests: signature verifier                                                     | 22            |
| Unit tests: event router and type parsing                                          | 23            |
| Unit tests: file downloader                                                        | 24            |
| Unit tests: request normalizer                                                     | 25            |
| Unit tests: Block Kit formatter                                                    | 26            |
| Unit tests: slash command handlers                                                 | 27            |
| Unit tests: interactive component handlers                                         | 28            |
| Integration tests: dual-interface consistency (HTTP + Slack, same evaluation engine) | 29          |

---

## Implementation Notes

### Dependency Order

Tasks are ordered to respect component dependencies:

1. **Scaffold** (Tasks 1-2): Must be done first; establishes package and SDK.
2. **Security** (Task 3): Must be in place before any event handler is registered.
3. **Types & Routing** (Tasks 4-5): Must exist before event-specific handlers.
4. **Infrastructure** (Tasks 6-7, 10): File downloader, normalizer, and message poster are shared utilities consumed by all event handlers.
5. **Formatters** (Tasks 8-9): Needed by the evaluation trigger (Task 13) and slash commands (Tasks 15-16).
6. **Event Handlers** (Tasks 11-17): Can largely be developed in parallel once Tasks 1-10 are complete.
7. **Startup Integration** (Tasks 18-19): Wires everything into `main.go`; done after handlers are implemented.
8. **Configuration & Docs** (Tasks 20-21): Can be done in parallel with development.
9. **Tests** (Tasks 22-29): Unit tests (22-28) should be written alongside each component; integration test (29) written last.

### Reuse of Phase 1 Components

Phase 2 must not duplicate Phase 1 logic. The following Phase 1 components are called directly by Phase 2 code with no modification:

- `evaluation.Evaluator` - called by the file-shared handler and `/screen-resume` command
- `requirements.Manager` - called by the normalizer, `/update-requirements` command, and `app_mention` handler
- `position.Matcher` - called by the normalizer
- `api.ModificationLogger` - called by the interactive confirmation handler
- `config.Config.SlackEnabled()` - gate in `main.go`

### Open Design Question: Multi-Position Display Format

Section 14 of the design leaves open how multi-position results should be displayed in Slack. Task 9 implements the "top 2-3 + see all" option cited in Section 13 as the preferred UX mitigation for verbosity. If the hiring manager prefers a different format (separate thread per position, or full detail inline), Task 9 is the only task that needs to change.

### Slack App Configuration (Outside Code Scope)

The Slack app itself (OAuth scopes, event subscription URL, slash command registration) must be configured at api.slack.com by a human operator. Task 21 documents these steps but no code automates them. The server must be publicly reachable (or tunneled via ngrok) before Slack can verify the event subscription URL.

---

## Success Criteria

Phase 2 implementation is complete when:

- [ ] All 29 tasks are marked completed
- [ ] Uploading a PDF to a mapped Slack channel triggers an evaluation and posts a threaded result within 30 seconds
- [ ] Uploading a PDF to an unmapped Slack channel prompts the user with position-selection buttons
- [ ] Clicking a position button completes the evaluation and posts the result
- [ ] `/screen-resume` slash command evaluates a file against a named position
- [ ] `/update-requirements` slash command shows a preview and applies the change on confirm
- [ ] Requirements change applied via Slack is immediately visible to subsequent HTTP API evaluations (shared state)
- [ ] Same resume evaluated via HTTP `/evaluate` and via Slack produces identical `EvaluationResult` data
- [ ] Requests with invalid Slack signatures are rejected with HTTP 401
- [ ] Requests with timestamps older than 5 minutes are rejected (replay protection)
- [ ] Server starts with Slack ENABLED log when env vars are set; NOT ENABLED when omitted
- [ ] Test coverage for Slack components is >80%
- [ ] No Phase 1 tests regress
