# Product Requirements Document: Resume Screening Automation System

## 1. Project Overview

An AI-powered resume screening system that integrates with Slack to automatically evaluate incoming resumes against open position requirements. The system reads PDF resumes, matches candidates against role-specific criteria stored as markdown files, and returns a scored summary (1-10) with reasoning -- replacing the manual screening bottleneck in the current hiring workflow.

## 2. Problem Statement

A hiring manager with 4-5 concurrent openings (and new ones arriving regularly) receives 10-20 resumes per day from a talent sourcer via Slack. Manually screening each resume is time-consuming, inconsistent, and creates a bottleneck in the hiring pipeline. The manager needs a way to quickly identify which candidates warrant an interview without reading every resume end-to-end.

## 3. Core Value Proposition

Reduce resume screening time from minutes-per-resume to seconds-per-resume while providing consistent, criteria-based evaluation with transparent reasoning. The system lives inside Slack, requiring zero workflow change from the talent sourcer or hiring manager.

## 4. System Architecture

Three components, built in phases:

- **Go Server (API Layer)**: Exposes REST APIs for resume evaluation. Handles PDF text extraction, LLM integration, and response formatting.
- **Requirements Store**: A local `open-positions/` directory containing markdown files with role-specific screening criteria, organized by position.
- **Slack Bot**: Watches for resume uploads, routes them to the Go server, and posts results back to Slack.

### Directory Structure for Requirements

```
open-positions/
  senior-backend-engineer/
    requirements.md
  product-manager/
    requirements.md
  data-analyst/
    requirements.md
```

Each `requirements.md` is free-form markdown describing the ideal candidate, must-have qualifications, nice-to-haves, and any role-specific evaluation notes the manager wants the AI to consider.

## 5. Key Features and User Stories

### Must-Have (Phase 1 -- Go Server + API)

**US-1: Resume Evaluation API**
As a hiring manager, I want to submit a PDF resume and receive a scored evaluation, so that I can quickly decide whether to interview a candidate.

Acceptance Criteria:

- API accepts a PDF file upload and an optional position identifier
- Extracts text content from the PDF
- Sends extracted text + position requirements to an LLM
- Returns a JSON response containing:
  - Score (1-10 integer)
  - 5-10 line summary of the candidate
  - Key strengths relative to the position
  - Key gaps or concerns relative to the position
  - Which position was evaluated candidate evaluate against.

**US-2: Multi-Position Matching**
As a hiring manager, I want the system to evaluate a resume for the current role and save the time for going through each resume manually.

Acceptance Criteria:

- When the channel to position mapping is specified, the system evaluates the candidate for the position, the channel is mapped to.
- When no position is specified against a channel, the system asks back the user to specify the position `open-positions/` and store it in channel to position mapping json file
- When the channel is mapped for multiple positions, evaluate the candidate against all the positions mapped in that channel and provide feedback for all of them.

**US-3: Position Requirements Management**
As a hiring manager, I want to add, update, or remove position requirements by editing markdown files or from slack directly, so that the screening criteria stay current without requiring code changes.

Acceptance Criteria:

- System reads requirements from `open-positions/<position-name>/requirements.md` at evaluation time (no caching that would require restarts)
- Adding a new subfolder with a `requirements.md` immediately makes it available
- Removing a subfolder removes it from multi-position matching

**US-4: Evaluation Reasoning**
As a hiring manager, I want to see why the system gave a particular score, so that I can trust the recommendation and catch any misalignment in criteria.

Acceptance Criteria:

- Each evaluation includes a structured reasoning section
- Reasoning references specific resume details matched (or not matched) against specific requirements
- The output makes it clear which criteria drove the score up or down

### Should-Have (Phase 2 -- Slack Integration)

**US-5: Slack Bot Resume Processing**
As a hiring manager, I want resumes shared in Slack to be automatically screened, so that I do not need to manually trigger evaluations.

Acceptance Criteria:

- Bot detects PDF attachments in configured Slack channels
- Derives the target position from the Slack channel name or context (e.g., channel `#hiring-senior-backend` maps to `senior-backend-engineer`)
- If the position cannot be determined, the bot asks the user to clarify
- Posts the evaluation summary as a threaded reply to the original message

**US-6: Requirements Update via Slack**
As a hiring manager, I want to tag the bot in Slack to update position requirements, so that I can refine criteria without leaving Slack.

Acceptance Criteria:

- Tagging the bot with a message like "@bot update senior-backend-engineer: add requirement for Kubernetes experience" modifies the corresponding `requirements.md`
- Bot confirms the change and shows the updated requirements
- Changes take effect on the next evaluation

**US-7: Position Ambiguity Resolution**
As a hiring manager, I want the bot to ask me which position a resume should be evaluated for when it cannot determine the position automatically, so that evaluations are always targeted correctly.

Acceptance Criteria:

- When position cannot be inferred from channel name or resume content, bot replies asking the user to select from a list of open positions
- User can reply with the position name or number to proceed
- Alternatively, user can request evaluation against all positions

### Nice-to-Have (Phase 3 -- Multi-Manager and Polish)

**US-8: Multi-Manager Support**
As an organization, we want multiple hiring managers to use the system with their own position requirements, so that the tool scales beyond a single user.

Acceptance Criteria:

- Each manager has their own namespace in the requirements store
- Slack bot routes evaluations to the correct manager's requirements based on channel or explicit configuration

**US-9: Batch Summary**
As a hiring manager, I want a daily digest of all screened resumes ranked by score, so that I can quickly prioritize my interview pipeline.

**US-10: Score Calibration Feedback**
As a hiring manager, I want to provide feedback on evaluations (e.g., "this was scored too high"), so that the system's prompts or criteria can be refined over time.

## 6. API Design (Phase 1)

### POST /evaluate

**Request (Multipart Form Data - for Slack bot compatibility):**

```
Content-Type: multipart/form-data

resume: <PDF file upload>
position: "senior-backend-engineer" (optional)
channel_id: "C123456" (optional - if provided, looks up positions from channel-position-mapping.json)
```

**Alternative Request (JSON - for API clients):**

```json
{
  "resume_base64": "<base64-encoded PDF>",
  "position": "senior-backend-engineer",
  "channel_id": "C123456"
}
```

**Response:**

```json
{
  "evaluations": [
    {
      "position": "senior-backend-engineer",
      "score": 7,
      "summary": "5-10 line candidate summary...",
      "strengths": [
        "6 years Go experience",
        "distributed systems background",
        "worked on interesting project in AI space"
      ],
      "gaps": [
        "No Kubernetes experience mentioned",
        "Limited leadership experience"
      ],
      "reasoning": "Detailed reasoning referencing specific resume content against requirements..."
    }
  ]
}
```

**Behavior:**
- If `position` is provided, evaluate against that position only
- If `channel_id` is provided (and no position), look up positions from `channel-position-mapping.json` and evaluate against all mapped positions
- If both are provided, `position` takes precedence
- If neither is provided, return error asking for position or channel_id

### GET /positions

Returns list of all open positions with their requirements.

### PUT /positions/{position-name}

Updates requirements for a given position (used by Slack bot for requirement updates).

### DELETE /positions/{position-name}

Removes a position from active screening.

## 7. Constraints and Technical Considerations

### PDF Text Extraction

- Text-based extraction only (no OCR or vision capabilities needed for Phase 1)
- Go libraries to evaluate: `unipdf`, `pdfcpu`, or `ledongthuc/pdf`
- Assumption: resumes from LinkedIn and job portals are primarily text-based PDFs, not scanned images. If scanned/image-based resumes become common, vision-based extraction should be reconsidered.

### LLM Integration

- The system will use Claude Code CLI calls for LLM evaluation as the primary provider
- Architecture must support easy switching to alternative providers (OpenAI, Anthropic Claude API, Gemini) via configuration
- Provider selection controlled by environment variable (`LLM_PROVIDER`: claude-code, openai, anthropic, gemini)
- When using Claude Code CLI, use exec.Command to invoke claude code
- The prompt must include: extracted resume text, position requirements, and scoring instructions
- Prompt engineering is critical -- the scoring rubric and output format must be carefully designed and tested
- Provider-specific API keys configurable via environment variables

**LLM Provider Abstraction:**
- Implement a provider interface that abstracts LLM calls (e.g., `type EvaluationProvider interface { Evaluate(resume, requirements) -> EvaluationResult }`)
- Each provider (claude-code, openai, anthropic, gemini) implements this interface
- Provider factory pattern to instantiate correct provider based on environment variable
- All providers must return standardized response format (score 1-10, summary, strengths, gaps, reasoning)
- Claude Code CLI provider should handle:
  - Command invocation via `exec.Command`
  - Input/output serialization
  - Timeout handling
  - Error handling if Claude Code CLI is not installed or not authenticated

### Scoring Rubric

- The 1-10 scale needs a clear definition to ensure consistency:
  - **9-10**: Exceptional match. Meets all must-haves, strong on nice-to-haves. Prioritize for interview.
  - **7-8**: Strong match. Meets most must-haves, some nice-to-haves. Recommend for interview.
  - **5-6**: Partial match. Meets some must-haves but has notable gaps. Manager judgment needed.
  - **3-4**: Weak match. Missing several must-haves. Likely not a fit for this specific role.
  - **1-2**: Poor match. Minimal alignment with requirements.
- This rubric should be included in the LLM prompt and can be refined based on experience.

### Slack Integration & API Compatibility

**API Design for Slack Bot Compatibility:**
- POST `/evaluate` endpoint accepts resume as multipart file upload (for direct Slack compatibility)
- Supports both base64-encoded and multipart form-data formats
- Optional `channel_id` parameter to infer position(s) from channel-to-position mapping
- Returns JSON response suitable for Slack message formatting
- PUT `/positions/{position-name}` endpoint validates and applies only changes explicitly specified by hiring manager (no unauthorized modifications)

**Channel-to-Position Mapping:**
- Stored in `channel-position-mapping.json` at project root
- Format: `{ "channel_id": ["position_1", "position_2", ...] }`
- Example:
  ```json
  {
    "C123456": ["senior-backend-engineer"],
    "C789012": ["senior-backend-engineer", "devops-engineer"],
    "C345678": ["product-manager", "product-ops"]
  }
  ```
- Slack bot queries this file to determine which positions a resume should evaluate against
- File is read at evaluation time (no caching)
- When `channel_id` is provided to `/evaluate`, system looks up all mapped positions and returns evaluations for each

**Slack Bot Requirements:**
- Slack bot will use the Slack Events API and Bot Token
- File downloads from Slack require appropriate OAuth scopes (`files:read`)
- Bot needs permissions: read messages, post messages, read files in configured channels
- Bot must include `channel_id` when calling POST `/evaluate` to enable automatic position mapping
- If `channel_id` maps to multiple positions, resume is evaluated against all of them

**Requirements Modification via Slack:**
- Bot can only modify requirements using PUT `/positions/{position-name}` endpoint
- Must include ONLY the changes explicitly specified by the hiring manager
- Any modification request must show a preview/confirmation before applying
- System must never infer, assume, or auto-generate requirement changes
- Full requirement replacement only allowed if hiring manager explicitly says "replace requirements with: ..."

### Performance

- At 10-20 resumes/day, throughput is not a concern
- Target response time: under 30 seconds per evaluation (dominated by LLM API latency)
- No need for queuing, batching, or async processing in Phase 1

## 8. Assumptions

1. Resumes are shared as PDF file attachments in Slack (not as LinkedIn profile links or other formats)
2. PDF resumes contain extractable text (not scanned images)
3. The talent sourcer's workflow does not change -- they continue sharing resumes in Slack as they do today
4. Channel-to-position mapping is managed in `channel-position-mapping.json` and updated by the hiring manager before resumes arrive
5. One Slack channel can map to multiple positions; the system evaluates against all mapped positions
6. The hiring manager is comfortable with markdown files for requirements configuration
7. Claude Code CLI is installed, authenticated, and available for LLM evaluation (alternative providers available as fallback)
8. The Go server runs on the manager's infrastructure (local machine or a small cloud instance)
9. Slack bot can access the same file system as the Go server to read requirements and mapping files

## 9. Dependencies

- Go runtime and standard library
- PDF text extraction library (Go-based)
- Claude Code CLI installed and authenticated (primary LLM provider)
- Alternative LLM provider SDKs as needed (OpenAI, Anthropic, Google Gemini)
- Slack API credentials (Bot Token, App configuration) -- Phase 2
- File system access for the `open-positions/` directory
- `channel-position-mapping.json` configuration file (created at project root)
- Network access to LLM APIs

## 10. Out of Scope

- **Candidate tracking or database**: No persistent storage of candidates or screening history
- **Resume parsing into structured fields**: The system sends raw extracted text to the LLM, not parsed fields
- **LinkedIn profile scraping or link handling**: Only PDF file uploads are supported
- **Automated interview scheduling**: The system recommends; the human acts
- **Bias detection or fairness auditing**: Important but out of scope for this hobby project's initial version
- **User authentication or authorization**: Single-user system in Phase 1
- **UI/Dashboard**: All interaction is via API (Phase 1) or Slack (Phase 2)

## 11. Success Metrics

Since this is a hobby/productivity project, success is measured qualitatively:

1. **Time saved**: Resume screening drops from ~5 minutes per resume to under 30 seconds of reading the summary
2. **Accuracy alignment**: The manager agrees with the system's score direction (high/low) on at least 80% of evaluations after initial prompt tuning
3. **Adoption**: The manager stops reading full resumes for candidates scored below 5 and only deep-reads candidates scored 7+
4. **Criteria clarity**: Writing requirements in markdown forces the manager to articulate what they actually want, improving screening consistency even independent of the AI

## 12. Requirements Modification Rules

The requirements modification system has strict controls to prevent unauthorized or accidental changes:

1. **Only explicit changes are applied**: System must apply only the changes explicitly specified by the hiring manager in their Slack message
2. **No inference or auto-generation**: System never infers, assumes, or generates requirement changes beyond what was explicitly stated
3. **Two modification modes**:
   - **Append mode**: Manager says "add: <new requirement>" → System appends to existing requirements
   - **Replace mode**: Manager says "replace requirements with: <full text>" → System replaces entire requirements file
4. **Validation and preview**: Before applying ANY modification, system must:
   - Parse the requested change
   - Show preview of what will be written to the requirements file
   - Ask for confirmation from the hiring manager
   - Only apply after explicit confirmation
5. **Change logging**: Each modification is logged with timestamp, manager ID, and exact change made (for audit trail)
6. **Atomic operations**: Either the entire requirement change succeeds or fails completely (no partial updates)

## 13. Remaining Ambiguities to Resolve During Development

1. **Multi-position evaluation output in Slack**: When evaluating against all positions, the output could be verbose. Consider showing only the top 2-3 matches in the Slack message with a "see all" option.

2. **Error handling for poor PDF extraction**: What happens when text extraction yields garbage (corrupted PDF, image-only PDF)? The system should detect low-quality extraction and report it rather than hallucinate an evaluation.

3. **Confirmation UI for requirement changes**: How should the bot present a change preview? Threaded message? Modal? Reaction-based confirmation? Define interaction pattern during Phase 2.

## 14. Phase Summary

| Phase   | Scope                                                                              | Deliverable                                                  |
| ------- | ---------------------------------------------------------------------------------- | ------------------------------------------------------------ |
| Phase 1 | Go server with REST APIs, multipart file upload, PDF extraction, Claude Code CLI LLM integration, multi-position matching, channel-to-position mapping (JSON), file-based requirements, strict modification rules | Working API that accepts PDFs via multipart form or JSON, returns scored evaluations for one or multiple positions |
| Phase 2 | Slack bot integration, resume file detection, automatic position mapping, requirements modification via Slack with preview/confirmation | End-to-end Slack workflow with bot managing evaluations and requirement updates |
| Phase 3 | Multi-manager support, batch digests, feedback loop, prompt refinement, LLM provider abstraction finalization | Scalable tool for broader team use with pluggable LLM providers |
