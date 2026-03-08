# Implementation Tasks: Resume Screening Automation System - Phase 1

**Generated from**: design.md
**Phase**: Phase 1 (REST API HTTP Server)
**Date**: March 7, 2025
**Target Deliverable**: HTTP REST API server with PDF text extraction, LLM provider abstraction, multi-position matching, requirements management, and error handling

---

## Task Checklist

### Project Setup & Infrastructure

- [x] Task 1: Initialize Go project structure with modules
- [x] Task 2: Set up directory structure (internal/, open-positions/, logs/)
- [x] Task 3: Create environment configuration loading system (.env parsing)
- [x] Task 4: Implement structured JSON logging infrastructure

### Core Components - PDF & File Management

- [x] Task 5: Implement PDF text extractor using ledongthuc/pdf
- [x] Task 6: Implement PDF extraction quality validation
- [x] Task 7: Implement requirements manager (filesystem reader/writer)
- [x] Task 8: Implement position matcher with channel-to-position mapping logic

### LLM Provider Abstraction Layer

- [x] Task 9: Define LLM provider interface and data structures
- [x] Task 10: Implement Claude Code CLI provider (primary)
- [x] Task 11: Implement OpenAI provider (fallback)
- [x] Task 12: Implement Anthropic provider (fallback)
- [x] Task 13: Implement Google Gemini provider (fallback)
- [x] Task 14: Implement LLM provider orchestrator with provider selection logic
- [x] Task 15: Implement LLM retry logic with exponential backoff

### Evaluation Engine

- [x] Task 16: Implement response formatter for JSON output
- [x] Task 17: Implement evaluation orchestrator (ties components together)
- [x] Task 18: Implement LLM prompt assembly and scoring rubric
- [x] Task 19: Implement LLM response parsing and validation

### HTTP Server & API Endpoints

- [x] Task 20: Implement HTTP server initialization and request routing
- [x] Task 21: Implement request parsing (multipart form-data)
- [x] Task 22: Implement request parsing (JSON base64)
- [x] Task 23: Implement POST /evaluate endpoint
- [x] Task 24: Implement GET /positions endpoint
- [x] Task 25: Implement PUT /positions/{name} endpoint with preview/confirmation flow
- [x] Task 26: Implement DELETE /positions/{name} endpoint
- [x] Task 27: Implement health check endpoint

### Error Handling & Validation

- [x] Task 28: Implement input validation (PDF file format, size, content)
- [x] Task 29: Implement position validation and error responses
- [x] Task 30: Implement LLM response schema validation
- [x] Task 31: Implement timeout handling and error reporting
- [x] Task 32: Implement standardized error response formatting
- [x] Task 33: Implement security measures (prompt injection prevention)

### Modification & Audit

- [x] Task 34: Implement requirements modification logging system
- [x] Task 35: Implement modification preview/confirmation workflow
- [x] Task 36: Implement append and replace modes for requirements updates

### Startup & Graceful Shutdown

- [x] Task 37: Implement startup validation (dependencies, directories, files)
- [x] Task 38: Implement graceful shutdown handling (SIGTERM/SIGINT)
- [x] Task 39: Implement server startup message with configuration summary

### Testing

- [x] Task 40: Write unit tests for PDF extractor
- [x] Task 41: Write unit tests for requirements manager
- [x] Task 42: Write unit tests for position matcher
- [x] Task 43: Write unit tests for all LLM providers (with mocks)
- [x] Task 44: Write unit tests for API handlers
- [x] Task 45: Write unit tests for error handling and validation
- [x] Task 46: Create mock provider for isolated testing
- [x] Task 47: Create sample test resumes (strong, medium, weak, corrupted)
- [x] Task 48: Create sample requirements for test positions
- [x] Task 49: Write integration tests for full evaluation flow
- [x] Task 50: Write integration tests for requirements modification flow
- [x] Task 51: Write integration tests for multi-provider evaluation

### Documentation

- [x] Task 52: Write README with setup instructions
- [x] Task 53: Write API documentation with endpoint examples (curl)
- [x] Task 54: Write configuration guide and .env.example
- [x] Task 55: Write troubleshooting guide
- [x] Task 56: Create example channel-position-mapping.json
- [x] Task 57: Create example requirements markdown files

---

## Detailed Task Breakdown

### Project Setup & Infrastructure

#### Task 1: Initialize Go project structure with modules

**Description**: Set up a new Go module-based project with go.mod and go.sum. Configure project metadata, select appropriate Go version (1.26.1), and initialize module dependencies. This establishes the foundation for all subsequent development work.

**Links**: [Design Section 9.1 - Project Structure](design.md#91-project-structure)

---

#### Task 2: Set up directory structure (internal/, open-positions/, logs/)

**Description**: Create the complete directory hierarchy as specified in the design: internal/ subdirectories (api/, evaluation/, providers/, requirements/, position/, logger/), open-positions/ for requirements files, logs/ for modifications and evaluations subdirectories. Ensure proper directory permissions and gitignore configuration for runtime directories.

**Links**: [Design Section 9.1 - Project Structure](design.md#91-project-structure), [Design Section 4.2 - File System Organization](design.md#42-storage-strategy)

---

#### Task 3: Create environment configuration loading system (.env parsing)

**Description**: Implement a configuration loader that reads environment variables from system and optional .env files. Must support: SERVER_PORT, LOG_LEVEL, LLM_PROVIDER, API keys (OpenAI, Anthropic, Gemini), file paths (REQUIREMENTS_DIR, MAPPING_FILE, LOGS_DIR), timeouts (LLM_TIMEOUT_SECONDS, PDF_EXTRACTION_TIMEOUT_SECONDS), and optional Slack variables. Return structured configuration object for use throughout application.

**Links**: [Design Section 6.3 - Environment Configuration](design.md#63-environment-configuration)

---

#### Task 4: Implement structured JSON logging infrastructure

**Description**: Create a logger module that outputs structured JSON logs to stdout and optional file (logs/server.log). Support log levels (DEBUG, INFO, WARN, ERROR) controlled by LOG_LEVEL environment variable. Include context fields: timestamp, level, request_id, component, event, and custom fields. Ensure API keys are never logged.

**Links**: [Design Section 5.2 - Logging Strategy](design.md#52-observability)

---

### Core Components - PDF & File Management

#### Task 5: Implement PDF text extractor using ledongthuc/pdf

**Description**: Create PDF extractor component that accepts PDF file (multipart or base64-decoded bytes), extracts all text content using ledongthuc/pdf library, and returns extracted text with metadata. Handle file validation (magic bytes check for %PDF), set extraction timeout (< 5 seconds), and process all pages. Handle various character encodings (UTF-8, UTF-16, etc.).

**Links**: [Design Section 3.3 - PDF Text Extractor Component](design.md#component-pdf-text-extractor), [Design Section 4.1 - Data Flow Diagram](design.md#41-data-flow-diagram)

---

#### Task 6: Implement PDF extraction quality validation

**Description**: Add quality checks to PDF extraction to detect corruption and low-quality extractions. Validate: minimum extracted text length (100 characters), character set (mostly printable ASCII + UTF-8), presence of common resume sections as structure hints. Return quality score (0-1 scale) and warn if quality < 0.5. Include extraction metadata (page count, quality score) in response.

**Links**: [Design Section 5.4 - PDF Extraction Validation](design.md#54-data-validation-and-quality)

---

#### Task 7: Implement requirements manager (filesystem reader/writer)

**Description**: Create requirements manager component to handle all operations on requirements.md files in open-positions/ directory. Implement: read requirements from open-positions/{position-name}/requirements.md, list all available positions by scanning directory, validate markdown syntax, update requirements (append or replace mode), create new position directories, delete position folders, and return requirements as structured data. All operations read from filesystem at request time (no caching).

**Links**: [Design Section 3.3 - Requirements Manager Component](design.md#component-requirements-manager), [Design Section 4.2 - File System Organization](design.md#42-storage-strategy)

---

#### Task 8: Implement position matcher with channel-to-position mapping logic

**Description**: Create position matcher component that loads channel-position-mapping.json and resolves which positions a resume should be evaluated against. Implement: map channel_id to list of positions, resolve position precedence (position parameter > channel_id), validate that requested positions exist in requirements store, handle edge cases (missing mapping, unmapped channel, no position specified). Load mapping on each request for freshness (no caching).

**Links**: [Design Section 3.3 - Position Matcher Component](design.md#component-position-matcher), [Design Section 4.2 - File System Organization](design.md#42-storage-strategy)

---

### LLM Provider Abstraction Layer

#### Task 9: Define LLM provider interface and data structures

**Description**: Define the provider interface that all LLM implementations must satisfy (Evaluate method signature), create EvaluationResult struct with fields: Position, Score (1-10), Summary, Strengths, Gaps, Reasoning. Define error types for provider failures (timeout, rate limit, auth error, etc.). This ensures all providers produce standardized output regardless of underlying API differences.

**Links**: [Design Section 3.4 - Data Structures](design.md#34-data-structures-and-interfaces), [Design Section 3.3 - LLM Orchestrator](design.md#component-llm-orchestrator)

---

#### Task 10: Implement Claude Code CLI provider (primary)

**Description**: Implement provider that invokes Claude Code CLI via os/exec using exec.Command("claude", "code", prompt). Manage subprocess lifecycle (stdin/stdout/stderr), parse JSON output from Claude Code response, handle timeouts and process termination. Validate Claude Code CLI installation and authentication at startup, providing fallback error messages for missing CLI or auth failures. This is the primary provider for Phase 1.

**Links**: [Design Section 3.3 - Claude Code CLI Provider](design.md#component-claude-code-cli-provider)

---

#### Task 11: Implement OpenAI provider (fallback)

**Description**: Implement provider that calls OpenAI GPT-4 API using openai-go SDK. Manage API key from OPENAI_API_KEY environment variable, handle rate limiting and transient errors, parse OpenAI response format into standardized EvaluationResult struct. Support retries with exponential backoff for transient failures.

**Links**: [Design Section 3.3 - OpenAI Provider](design.md#component-openai-provider), [Design Section 5.3 - Retry Logic](design.md#retry-logic)

---

#### Task 12: Implement Anthropic provider (fallback)

**Description**: Implement provider that calls Anthropic Claude API using anthropic-sdk-go. Manage API key from ANTHROPIC_API_KEY environment variable, support Claude model variants (Opus, Sonnet, Haiku), handle rate limiting and transient errors. Parse Anthropic response format into standardized EvaluationResult struct with retry support.

**Links**: [Design Section 3.3 - Anthropic Provider](design.md#component-anthropic-provider), [Design Section 5.3 - Retry Logic](design.md#retry-logic)

---

#### Task 13: Implement Google Gemini provider (fallback)

**Description**: Implement provider that calls Google Gemini API using generative-ai-go SDK. Manage API key from GEMINI_API_KEY environment variable, handle rate limiting and transient errors, parse Gemini response format into standardized EvaluationResult struct. Support retries with exponential backoff.

**Links**: [Design Section 3.3 - Google Gemini Provider](design.md#component-google-gemini-provider)

---

#### Task 14: Implement LLM provider orchestrator with provider selection logic

**Description**: Create orchestrator that instantiates the correct LLM provider based on LLM_PROVIDER environment variable (options: claude-code, openai, anthropic, gemini). Format evaluation prompt with resume text + requirements + scoring rubric, execute evaluation on selected provider, parse response into standardized EvaluationResult struct. Implement timeout handling (30 seconds max per LLM call) and log provider selection for debugging.

**Links**: [Design Section 3.3 - LLM Orchestrator](design.md#component-llm-orchestrator), [Design Section 6.3 - Environment Configuration](design.md#63-environment-configuration)

---

#### Task 15: Implement LLM retry logic with exponential backoff

**Description**: Implement retry mechanism for transient LLM failures. Retry on: 429 (rate limit), 5xx server errors. Do NOT retry on permanent errors: 400, 401, 404. Use exponential backoff: 1s, 2s, 4s (max 3 retries). Set overall retry deadline: 30 seconds total per request. Log retry attempts for debugging.

**Links**: [Design Section 5.3 - Retry Logic](design.md#retry-logic)

---

### Evaluation Engine

#### Task 16: Implement response formatter for JSON output

**Description**: Create formatter that converts standardized EvaluationResult into HTTP JSON response format. Format evaluations array with proper structure (position, score, summary, strengths, gaps, reasoning). Handle multi-position evaluations (array of results). Ensure all fields are properly marshaled to valid JSON with appropriate data types.

**Links**: [Design Section 3.3 - Response Formatter](design.md#component-response-formatter), [Design Section 3.4 - EvaluationResponse](design.md#evaluationresponse-api-response)

---

#### Task 17: Implement evaluation orchestrator (ties components together)

**Description**: Create main evaluation orchestrator that orchestrates the entire evaluation flow: accept EvaluationRequest, call PDF extractor on resume file, call position matcher to get target positions, loop through positions calling requirements manager for each, call LLM orchestrator for each position, collect results into evaluations array, call response formatter, return final response. Handle errors at each stage and propagate meaningful error messages.

**Links**: [Design Section 7.1 - Resume Evaluation Flow](design.md#71-resume-evaluation-flow-phase-1-http-api)

---

#### Task 18: Implement LLM prompt assembly and scoring rubric

**Description**: Create system prompt template that defines evaluator behavior, includes scoring rubric (9-10 exceptional, 7-8 strong, 5-6 partial, 3-4 weak, 1-2 poor), and evaluation criteria (must-haves, experience level, demonstrated skills, gap analysis, growth potential). Assemble final prompt with system prompt + requirements section + resume section + output format instructions. Use structured prompt format with XML-like delimiters to prevent prompt injection.

**Links**: [Design Section 12.1 - System Prompt Template](design.md#121-system-prompt-template), [Design Section 12.2 - Prompt Assembly](design.md#122-prompt-assembly)

---

#### Task 19: Implement LLM response parsing and validation

**Description**: Parse LLM JSON response and validate against schema: score must be integer 1-10, summary 50-500 characters, strengths/gaps non-empty arrays, reasoning present. Use JSON schema validation. If parsing fails or validation fails, return 500 error and request user retry. Log unexpected response format for debugging and prompt refinement.

**Links**: [Design Section 5.4 - Prompt Engineering and Output Validation](design.md#prompt-engineering-and-output-validation), [Design Section 12.3 - Prompt Validation](design.md#123-prompt-validation)

---

### HTTP Server & API Endpoints

#### Task 20: Implement HTTP server initialization and request routing

**Description**: Create HTTP server using Go net/http standard library that listens on port 8080 (or SERVER_PORT environment variable). Set up request router that maps: GET /positions, POST /evaluate, PUT /positions/{name}, DELETE /positions/{name}, and optional health check endpoint. Handle request goroutines for concurrent request handling. Log each request (method, path, status).

**Links**: [Design Section 3.3 - HTTP API Handler](design.md#component-http-api-handler), [Design Section 8.1-8.4 - API Design Details](design.md#8-api-design-details)

---

#### Task 21: Implement request parsing (multipart form-data)

**Description**: Implement HTTP request handler that parses multipart/form-data requests for POST /evaluate. Extract: resume file (PDF), position (optional), channel_id (optional). Validate file is PDF (magic bytes check for %PDF), validate file size (max 10MB), decode file contents to bytes. Return structured EvaluationRequest object for downstream processing.

**Links**: [Design Section 3.4 - EvaluationRequest](design.md#evaluationrequest), [Design Section 8.1 - POST /evaluate (Format A: Multipart)](design.md#81-post-evaluate)

---

#### Task 22: Implement request parsing (JSON base64)

**Description**: Implement HTTP request handler that parses JSON request bodies for POST /evaluate. Extract: resume_base64 (base64-encoded PDF), position (optional), channel_id (optional). Validate JSON schema, decode base64 to binary PDF, validate decoded PDF. Return structured EvaluationRequest object matching multipart format for unified downstream processing.

**Links**: [Design Section 3.4 - EvaluationRequest](design.md#evaluationrequest), [Design Section 8.1 - POST /evaluate (Format B: JSON)](design.md#81-post-evaluate)

---

#### Task 23: Implement POST /evaluate endpoint

**Description**: Create POST /evaluate endpoint that: accepts multipart form-data or JSON request, enforces validation (either position or channel_id required, resume required), calls evaluation orchestrator, returns EvaluationResponse with evaluations array. Handle errors: missing position/channel, invalid file type, oversized file, missing requirements, position not found. Return appropriate HTTP status codes (400 for validation errors, 504 for timeouts, 500 for server errors).

**Links**: [Design Section 8.1 - POST /evaluate](design.md#81-post-evaluate), [Design Section 7.1 - Resume Evaluation Flow](design.md#71-resume-evaluation-flow-phase-1-http-api)

---

#### Task 24: Implement GET /positions endpoint

**Description**: Create GET /positions endpoint that: lists all available positions by scanning open-positions/ directory, returns array of position objects with fields: name, requirements (full markdown content), last_modified (timestamp). Load position list fresh on each request (no caching). Return 200 OK with properly formatted JSON response.

**Links**: [Design Section 8.2 - GET /positions](design.md#82-get-positions)

---

#### Task 25: Implement PUT /positions/{name} endpoint with preview/confirmation flow

**Description**: Create PUT /positions/{name} endpoint that implements two-step modification workflow: Step 1 (confirm: false) loads current requirements, builds preview (show before/after/diff), returns preview response without applying changes; Step 2 (confirm: true) applies changes, writes to filesystem, logs modification entry, returns success response. Support two modes: append (add content to end) and replace (replace entire content). Validate that position exists before processing.

**Links**: [Design Section 8.3 - PUT /positions/{name}](design.md#83-put-positionsposition-name), [Design Section 7.3 - Requirements Modification Flow](design.md#73-requirements-modification-flow-phase-1-http-api)

---

#### Task 26: Implement DELETE /positions/{name} endpoint

**Description**: Create DELETE /positions/{name} endpoint that: validates position exists, checks if position is mapped in channel-position-mapping.json (if mapped, return error with list of mapped channels), removes position directory and requirements.md file, archives requirements content in response, returns success message. Handle error case where position is in use.

**Links**: [Design Section 8.4 - DELETE /positions/{name}](design.md#84-delete-positionsposition-name)

---

#### Task 27: Implement health check endpoint

**Description**: Create health check endpoint (GET /health or GET /) that verifies: server is running, filesystem is accessible, at least one position is configured, LLM provider is accessible/configured. Return 200 OK with status information. Useful for deployment verification and monitoring.

**Links**: [Design Section 6.4 - Startup Process](design.md#64-startup-process-phase-1-api-only-phase-2-optional)

---

### Error Handling & Validation

#### Task 28: Implement input validation (PDF file format, size, content)

**Description**: Validate all PDF inputs before processing: check magic bytes (%PDF at start), validate file size (max 10MB), check Content-Type header (application/pdf for multipart), validate base64 encoding (for JSON requests). Provide clear error messages indicating which validation failed. Return 400 Bad Request with error details.

**Links**: [Design Section 5.1 - Input Validation](design.md#input-validation)

---

#### Task 29: Implement position validation and error responses

**Description**: Implement validation for position requests: ensure either position or channel_id is provided, validate position exists in requirements store, resolve channel_id to positions and handle unmapped channels, validate position names (alphanumeric, hyphens, underscores only). Return appropriate error responses: missing_position, position_not_found, position_required (with available_positions list). Never expose filesystem paths in error messages.

**Links**: [Design Section 8.1 - Error Responses](design.md#81-post-evaluate)

---

#### Task 30: Implement LLM response schema validation

**Description**: Validate all LLM responses against expected schema before returning to client: score is integer in [1, 10], summary is string 50-500 characters, strengths and gaps are non-empty string arrays, reasoning is non-empty string. If validation fails, return 500 error with "invalid_llm_response" error code. Log unexpected responses for debugging.

**Links**: [Design Section 5.4 - LLM Output Validation](design.md#llm-output-validation)

---

#### Task 31: Implement timeout handling and error reporting

**Description**: Implement timeout mechanisms: PDF extraction (5 seconds max), LLM API calls (30 seconds max). When timeout occurs, cancel operation, log timeout event with elapsed time, return appropriate HTTP response (504 Gateway Timeout for LLM, 400 Bad Request for PDF). Include timeout details in error response (provider, elapsed_ms).

**Links**: [Design Section 5.3 - Fault Tolerance](design.md#fault-tolerance)

---

#### Task 32: Implement standardized error response formatting

**Description**: Create error response formatter that returns consistent JSON error objects with structure: error (error code), message (user-friendly text), details (optional object with context). Ensure no sensitive information (filesystem paths, API keys, internal errors) is exposed in error messages. Map component failures to appropriate HTTP status codes: 400 for validation, 404 for not found, 500 for server errors, 504 for timeouts.

**Links**: [Design Section 5.3 - Error Response Format](design.md#error-response-format)

---

#### Task 33: Implement security measures (prompt injection prevention)

**Description**: Implement prompt injection prevention measures: construct prompts using structured templates (not string concatenation), clearly separate resume content, requirements, and instructions in prompt using XML-like delimiters (<resume>, <requirements>), use system prompt to define behavior (not user-supplied content), wrap resume text in delimiters to prevent instruction injection. Log prompt structure for security auditing.

**Links**: [Design Section 5.1 - LLM Prompt Injection Prevention](design.md#llm-prompt-injection-prevention)

---

### Modification & Audit

#### Task 34: Implement requirements modification logging system

**Description**: Create modification logger that records all requirements changes to logs/modifications/YYYY-MM-DD.jsonl in append-only JSON Lines format. Each entry includes: timestamp (ISO 8601), position (name), mode (append/replace), user_id, change_details (what was added/changed), status (success/failure). Never delete logs; maintain permanent audit trail for compliance.

**Links**: [Design Section 4.2 - File Format Specifications](design.md#file-format-specifications)

---

#### Task 35: Implement modification preview/confirmation workflow

**Description**: Implement two-step modification workflow for PUT /positions/{name}: preview step shows current requirements, updated requirements, and diff (mode, lines added/removed); user reviews changes and submits second request with confirm: true to apply; only apply changes when confirm: true is received. This prevents accidental modifications.

**Links**: [Design Section 7.3 - Requirements Modification Flow](design.md#73-requirements-modification-flow-phase-1-http-api)

---

#### Task 36: Implement append and replace modes for requirements updates

**Description**: Implement two modification modes: append mode adds new content to end of existing requirements.md file (preserves existing content), replace mode completely replaces requirements.md content with new text. Both modes trigger modification logging. Validate that resulting content is valid markdown.

**Links**: [Design Section 3.4 - ModificationRequest](design.md#modificationrequest)

---

### Startup & Graceful Shutdown

#### Task 37: Implement startup validation (dependencies, directories, files)

**Description**: Create startup validation sequence that: loads environment variables, validates LLM provider configuration (check CLI exists for claude-code, API keys for others), scans open-positions/ directory and builds position registry, loads channel-position-mapping.json, creates logs/ directories if missing, initializes logging system. Log comprehensive startup message with: LLM provider selected, number of positions loaded, server listening address, Slack integration status. Fail fast with clear errors if validation fails.

**Links**: [Design Section 6.4 - Startup Process](design.md#64-startup-process-phase-1-api-only-phase-2-optional)

---

#### Task 38: Implement graceful shutdown handling (SIGTERM/SIGINT)

**Description**: Implement signal handlers for SIGTERM and SIGINT that gracefully shut down the server: stop accepting new requests, wait up to 5 seconds for in-flight requests to complete, close file handles, exit cleanly. Log shutdown events. Ensure no data loss or incomplete operations.

**Links**: [Design Section 6.5 - Graceful Shutdown](design.md#65-graceful-shutdown)

---

#### Task 39: Implement server startup message with configuration summary

**Description**: Log comprehensive startup message after all validation passes that includes: timestamp, server version, LLM provider selected (with model info if applicable), number of positions loaded, server listening address (0.0.0.0:8080 or configured port), Slack integration status (NOT ENABLED for Phase 1), example curl commands for testing endpoints.

**Links**: [Design Section 6.4 - Startup Process](design.md#64-startup-process-phase-1-api-only-phase-2-optional)

---

### Testing

#### Task 40: Write unit tests for PDF extractor

**Description**: Create unit tests covering: extract text from valid text-based PDF, handle corrupted PDF gracefully, handle minimal PDF (1 page, <100 chars), handle large PDF (100+ pages), detect low-quality extraction. Use test data files from test-data/ directory. Test both success and error paths.

**Links**: [Design Section 10.1 - PDF Extractor Tests](design.md#101-unit-tests)

---

#### Task 41: Write unit tests for requirements manager

**Description**: Create unit tests covering: load existing requirements file, list available positions, create new position directory, update requirements (append mode), update requirements (replace mode), delete position, handle missing requirements.md. Use temporary directories for test isolation.

**Links**: [Design Section 10.1 - Requirements Manager Tests](design.md#101-unit-tests)

---

#### Task 42: Write unit tests for position matcher

**Description**: Create unit tests covering: resolve position from explicit position parameter, resolve position from channel_id, position parameter takes precedence over channel_id, handle unmapped channel (empty list), handle invalid position (error), handle multiple positions per channel. Mock channel-position-mapping.json for testing.

**Links**: [Design Section 10.1 - Position Matcher Tests](design.md#101-unit-tests)

---

#### Task 43: Write unit tests for all LLM providers (with mocks)

**Description**: Create unit tests for each provider (Claude Code, OpenAI, Anthropic, Gemini): mock provider responses, verify prompt format, validate response parsing, test timeout handling, test error cases (401 auth error, 429 rate limit, 5xx errors), verify retry logic. Ensure all providers return standardized EvaluationResult.

**Links**: [Design Section 10.1 - Provider Tests](design.md#101-unit-tests)

---

#### Task 44: Write unit tests for API handlers

**Description**: Create unit tests for all HTTP endpoints: POST /evaluate with multipart form-data (valid resume), POST /evaluate with JSON base64, POST /evaluate missing position/channel_id, POST /evaluate invalid file type, POST /evaluate oversized file, GET /positions, PUT /positions/{name} preview, PUT /positions/{name} confirm, DELETE /positions/{name}. Use net/http test utilities.

**Links**: [Design Section 10.1 - API Handler Tests](design.md#101-unit-tests)

---

#### Task 45: Write unit tests for error handling and validation

**Description**: Create unit tests covering: input validation (PDF magic bytes, file size, format), position validation (required, exists, valid names), timeout handling, error response formatting, security (no leaked paths/keys in errors). Test all error paths and status codes.

**Links**: [Design Section 10.1 - Unit Tests](design.md#101-unit-tests)

---

#### Task 46: Create mock provider for isolated testing

**Description**: Implement MockProvider struct that implements provider interface with configurable behavior: ScoreOverride (set custom score), ShouldError (force error), ErrorMessage (custom error text). Use for testing evaluation engine logic without calling external LLMs. Include in provider tests.

**Links**: [Design Section 10.3 - Mock Providers](design.md#103-mock-providers)

---

#### Task 47: Create sample test resumes (strong, medium, weak, corrupted)

**Description**: Create sample PDF test files: resume-strong.pdf (clear 8-9 candidate), resume-medium.pdf (clear 5-6 candidate), resume-weak.pdf (clear 2-3 candidate), resume-corrupted.pdf (invalid/unreadable PDF). Store in test-data/ directory for use in unit and integration tests.

**Links**: [Design Section 10.4 - Test Data](design.md#104-test-data)

---

#### Task 48: Create sample requirements for test positions

**Description**: Create sample requirements.md files in test-data/open-positions/{test-role}/ for testing. Include typical role requirements with must-haves and nice-to-haves sections. Use for evaluating test resumes against known criteria.

**Links**: [Design Section 10.4 - Test Data](design.md#104-test-data)

---

#### Task 49: Write integration tests for full evaluation flow

**Description**: Write integration tests that exercise complete evaluation flow: POST resume → extract PDF → match position → load requirements → call LLM → format response. Verify end-to-end response JSON structure, test with multiple test resumes, test multi-position evaluation (channel mapped to multiple positions). Use mock provider to avoid real LLM calls.

**Links**: [Design Section 10.2 - Integration Tests](design.md#102-integration-tests)

---

#### Task 50: Write integration tests for requirements modification flow

**Description**: Write integration tests for PUT /positions/{name} workflow: preview (confirm: false) returns current/updated/diff, confirm (confirm: true) applies changes and logs modification, verify file updated correctly, verify log entry created. Test both append and replace modes.

**Links**: [Design Section 10.2 - Integration Tests](design.md#102-integration-tests)

---

#### Task 51: Write integration tests for multi-provider evaluation

**Description**: Write integration tests that evaluate same resume with each provider (with mocks). Verify results are structurally identical (EvaluationResult fields present, score 1-10, etc.), though numeric scores may differ. Test provider selection logic (LLM_PROVIDER environment variable).

**Links**: [Design Section 10.2 - Integration Tests](design.md#102-integration-tests)

---

### Documentation

#### Task 52: Write README with setup instructions

**Description**: Create comprehensive README.md covering: project overview, Phase 1 capabilities, installation steps (Go 1.26.1, dependencies), quick start (environment setup, running server), configuration (environment variables), directory structure, architecture overview (reference to design.md), troubleshooting tips. Include curl examples for testing API endpoints.

**Links**: [Design Section 1 - Executive Summary](design.md#1-executive-summary)

---

#### Task 53: Write API documentation with endpoint examples (curl)

**Description**: Create API documentation (in README or separate file) with full endpoint reference: POST /evaluate (multipart and JSON examples with curl), GET /positions, PUT /positions/{name} (preview and confirm flows with curl), DELETE /positions/{name}. Include request/response examples with all fields explained. Include error response examples.

**Links**: [Design Section 8 - API Design Details](design.md#8-api-design-details)

---

#### Task 54: Write configuration guide and .env.example

**Description**: Create .env.example file with all environment variables documented: SERVER_PORT, LOG_LEVEL, LLM_PROVIDER, API keys, file paths, timeouts, Slack variables (marked optional). Create configuration guide explaining each variable: what it does, valid values, when to set it, examples.

**Links**: [Design Section 6.3 - Environment Configuration](design.md#63-environment-configuration), [Design Section 9.3 - Example .env.example](design.md#93-example-envexample)

---

#### Task 55: Write troubleshooting guide

**Description**: Create troubleshooting guide covering common issues: Claude Code CLI not found (solution: install/path), PDF extraction fails (solution: verify PDF format), position not found (solution: check open-positions/ directory), LLM API errors (solution: check API key, verify provider setup), requirements file not found, channel mapping not configured. Include how to enable DEBUG logging for investigation.

**Links**: [Design Section 13 - Known Risks and Mitigations](design.md#13-known-risks-and-mitigations)

---

#### Task 56: Create example channel-position-mapping.json

**Description**: Create example channel-position-mapping.json demonstrating valid structure: multiple channels mapped to one position, one channel mapped to multiple positions, proper JSON formatting. Use realistic Slack channel IDs (C123456 format). Include comments explaining structure.

**Links**: [Design Section 3.4 - ChannelPositionMapping](design.md#channelpositionmapping)

---

#### Task 57: Create example requirements markdown files

**Description**: Create example requirements.md files for typical roles (e.g., senior-backend-engineer, product-manager) demonstrating: Must-Have Qualifications section, Nice-to-Have section, Evaluation Notes section, proper markdown formatting. Use these in open-positions/ for testing and as templates for users.

**Links**: [Design Section 3.4 - Requirements File Structure](design.md#requirements-file-structure)

---

## Requirement Coverage Map

| Requirement                                         | Task(s)            | Status  |
| --------------------------------------------------- | ------------------ | ------- |
| HTTP REST API server on port 8080                   | 1, 2, 3, 20        | Pending |
| PDF text extraction (text-based)                    | 5, 6, 40, 47       | Pending |
| PDF extraction quality validation                   | 6, 28, 40          | Pending |
| LLM provider abstraction (pluggable)                | 9, 10-15           | Pending |
| Claude Code CLI provider (primary)                  | 10, 43             | Pending |
| OpenAI provider (fallback)                          | 11, 43             | Pending |
| Anthropic provider (fallback)                       | 12, 43             | Pending |
| Gemini provider (fallback)                          | 13, 43             | Pending |
| Multi-position matching                             | 8, 19, 24, 49      | Pending |
| Resume evaluation (1-10 score + details)            | 17, 18, 19, 23, 49 | Pending |
| Requirements management (read/write)                | 7, 25, 26, 34      | Pending |
| Requirements modification with preview/confirmation | 25, 34, 35, 50     | Pending |
| Position matching (channel to position)             | 8, 24, 42          | Pending |
| Response formatting (JSON)                          | 16, 23             | Pending |
| Error handling (validation, timeouts, retries)      | 28-33, 45          | Pending |
| Structured logging                                  | 4, 39              | Pending |
| Modification audit trail                            | 34, 35             | Pending |
| Graceful shutdown                                   | 38                 | Pending |
| Environment configuration                           | 3, 37              | Pending |
| Input validation (PDF, position, content)           | 28, 29             | Pending |
| Timeout handling (PDF, LLM)                         | 31                 | Pending |
| Retry logic with exponential backoff                | 15                 | Pending |
| Prompt injection prevention                         | 33                 | Pending |
| POST /evaluate endpoint                             | 21, 22, 23, 28, 29 | Pending |
| GET /positions endpoint                             | 24                 | Pending |
| PUT /positions/{name} endpoint                      | 25, 35, 36         | Pending |
| DELETE /positions/{name} endpoint                   | 26                 | Pending |
| Health check endpoint                               | 27                 | Pending |
| Unit test coverage                                  | 40-46              | Pending |
| Integration test coverage                           | 49-51              | Pending |
| Test data (resumes, requirements)                   | 47, 48             | Pending |
| README and setup guide                              | 52, 54             | Pending |
| API documentation                                   | 53                 | Pending |
| Troubleshooting guide                               | 55                 | Pending |
| Example configurations                              | 56, 57             | Pending |

---

## Implementation Notes

### Dependency Order

The tasks are generally ordered to respect dependencies:

1. **Phase 1** (Tasks 1-4): Project setup - must be done first
2. **Phase 2** (Tasks 5-8): Core file I/O components - independent of API
3. **Phase 3** (Tasks 9-15): LLM providers - independent of HTTP layer
4. **Phase 4** (Tasks 16-19): Evaluation logic - depends on Phase 2 & 3
5. **Phase 5** (Tasks 20-27): HTTP server - depends on Phase 1, 4
6. **Phase 6** (Tasks 28-36): Validation & error handling - can be done in parallel with Phase 5
7. **Phase 7** (Tasks 37-39): Startup & shutdown - depends on all components
8. **Phase 8** (Tasks 40-51): Testing - can be done after Phase 5
9. **Phase 9** (Tasks 52-57): Documentation - can be done in parallel with development

### Testing Strategy

- Unit tests (Tasks 40-46) should be written alongside component implementation
- Integration tests (Tasks 49-51) should be written after Phase 5 (HTTP layer)
- Mock provider (Task 46) essential for isolating tests from external LLM APIs

### Documentation Strategy

- Keep API documentation (Tasks 52-53) updated as endpoints are implemented
- Configuration guide (Task 54) should be finalized once all env vars are implemented
- Examples (Tasks 56-57) provide templates for users to customize

---

## Success Criteria

Phase 1 implementation is complete when:

- [ ] All tasks 1-57 are marked completed
- [ ] Test coverage >80% across all components
- [ ] All API endpoints return correct responses (validated with curl examples)
- [ ] All error paths tested and return appropriate status codes
- [ ] README and configuration guide are comprehensive
- [ ] Server starts cleanly with configuration summary
- [ ] Health check endpoint confirms system ready
- [ ] Integration tests pass end-to-end evaluation flow
- [ ] Modification logging works correctly (audit trail created)
- [ ] Graceful shutdown works (no orphaned processes)
