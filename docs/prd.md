ready-for-agent

## Problem Statement

The product needs a backend-first fact-checking system for public-news claims. The first iteration should not attempt to solve full news ingestion, editorial interpretation, or broad truth evaluation. It should accept a single user-submitted text claim, validate whether the claim is in scope, retrieve relevant evidence from trusted sources and the open web, and return a structured fact-check result with an auditable trail of how the verdict was reached.

The user wants an MVP that is practical to build quickly, uses LLMs where they add leverage, but does not reduce the system to one opaque model response. The backend must preserve enough structure, persistence, and deterministic policy to support debugging, repeatability, and later expansion into a separate UI and broader claim categories.

## Solution

Build an asynchronous Go backend service that accepts one atomic text claim at a time and processes it through a staged fact-check pipeline. The system will validate the claim, classify it, choose a retrieval strategy, search trusted primary sources first when applicable, fetch and deduplicate evidence, analyze each source, apply deterministic evidence-floor and policy rules, optionally run an aggregate LLM step, and persist the full run plus staged artifacts in PostgreSQL.

The first supported vertical will be numeric official-statistics claims with explicit metric, value, time reference, and geography, starting with inflation-related claims grounded in Romania's National Institute of Statistics. The service will expose three API endpoints for job creation, status retrieval, and audit retrieval. The worker will own the full pipeline. The API layer will remain thin and job-oriented.

## User Stories

1. As an API client, I want to submit one text claim for fact-checking, so that I can verify a specific news statement.
2. As an API client, I want the service to reject non-atomic claims, so that I do not receive misleading verdicts on compound statements.
3. As an API client, I want the service to reject out-of-scope claims, so that the system stays honest about what it can verify.
4. As an API client, I want each submitted claim to create an asynchronous job, so that long-running evidence gathering does not block my request.
5. As an API client, I want a stable `job_id`, so that I can poll for status later.
6. As an API client, I want a status endpoint, so that I can see whether a run is queued, validating, retrieving, analyzing, completed, or failed.
7. As an API client, I want a final structured result with a verdict, confidence, and citations, so that I can consume the output programmatically.
8. As an API client, I want the result to include a concise summary, so that I can understand the decision quickly.
9. As an API client, I want the result to include a confidence band and numeric confidence score, so that I can distinguish stronger conclusions from weaker ones.
10. As an API client, I want the result to state what the confidence refers to, so that I do not misread high confidence in `insufficient_evidence` as confidence that the claim is false.
11. As an API client, I want the audit trail to be retrievable separately, so that normal polling stays lightweight.
12. As an API client, I want the audit endpoint to expose staged artifacts, so that I can inspect how the system reached its conclusion.
13. As an API client, I want the audit to show normalized claim fields like metric, value, time, and geography, so that I can verify claim parsing separately from evidence retrieval.
14. As an API client, I want the audit to expose high-level explanation factors, so that I can understand the main reasons behind the result.
15. As an API client, I want the audit to identify the key sources used, so that I can inspect the underlying evidence directly.
16. As an API client, I want duplicate and syndicated sources collapsed, so that repeated reporting does not artificially inflate confidence.
17. As an API client, I want primary official sources to take precedence when available, so that the system prefers authoritative factual records over secondary reporting.
18. As an API client, I want the system to fall back to the open web when trusted-source retrieval is insufficient, so that it still has a chance to complete a run.
19. As an API client, I want the backend to keep detailed internal audit artifacts even when I do not request debug output, so that runs remain debuggable later.
20. As an API client, I want a `debug` flag that only changes response verbosity, so that storage behavior stays consistent across runs.
21. As an operator, I want service-level API key authentication, so that unauthorized callers cannot consume model, search, database, and worker resources.
22. As an operator, I want per-key rate limiting, so that one approved client cannot flood the service.
23. As an operator, I want a global queue or active-job cap, so that the whole system stays protected under load.
24. As an operator, I want overload requests rejected before job creation, so that the database does not become an unbounded waiting room.
25. As an operator, I want a Postgres-backed durable job queue, so that jobs survive restarts without requiring extra infrastructure.
26. As an operator, I want workers to claim jobs safely with concurrent processing, so that multiple workers can run without duplicating work.
27. As an operator, I want bounded retries for transient failures, so that temporary provider and network issues do not require manual resubmission every time.
28. As an operator, I want terminal failures to stop promptly, so that invalid claims or unsupported situations do not waste compute.
29. As an operator, I want partial continuation when enough evidence remains, so that one failed fetch does not always kill a run.
30. As an operator, I want deterministic evidence-floor checks, so that the system can short-circuit weak cases before paying for unnecessary aggregate LLM calls.
31. As an operator, I want raw model outputs stored internally with retention limits, so that I can debug prompt and schema issues without exposing raw outputs publicly.
32. As an operator, I want structured logs and basic metrics, so that I can observe system health beyond per-run database artifacts.
33. As a future product developer, I want pluggable pipeline stage interfaces, so that new validation, retrieval, and analysis implementations can be added without rewriting the system.
34. As a future product developer, I want provider-agnostic search and model interfaces, so that I can swap or compare backends later.
35. As a future product developer, I want a typed policy layer, so that category-specific retrieval and verdict rules remain centralized and testable.
36. As a future product developer, I want metric-specific tolerance rules beneath broader category policy, so that numeric comparisons can evolve without distorting the top-level design.
37. As a future product developer, I want stage artifacts stored as structured JSON alongside normalized metadata, so that the schema can evolve without constant migrations.
38. As a future product developer, I want completed runs to be immutable, so that repeated checks over time create a traceable history instead of mutating prior conclusions.
39. As a future product developer, I want a normalized claim hash stored with each run, so that prior similar runs can be discovered later without deduplicating away time-sensitive history.
40. As a future product developer, I want the first vertical to be narrow and well-defined, so that the architecture is proven on one authoritative dataset before broader news fact-checking is attempted.

## Implementation Decisions

- The MVP is backend-only. UI implementation is out of scope for this plan. The system will be exercised through HTTP requests via `curl` or Postman.
- The backend will be written in Go.
- The system will expose exactly three initial external endpoints:
  - `POST /claims/check`
  - `GET /claims/check/{job_id}`
  - `GET /claims/check/{job_id}/audit`
- `POST /claims/check` will accept:
  - `claim_text`
  - optional `client_request_id`
  - optional `debug`
- `POST /claims/check` will return:
  - `job_id`
  - `status`
  - `created_at`
  - `claim_text`
  - paths or links to the status and audit endpoints
- `job_id` will be an opaque UUID.
- The system will process one atomic text claim per run. URL ingestion, article parsing from submitted links, and claim decomposition are deferred.
- The verdict schema will be:
  - `supported`
  - `contradicted`
  - `insufficient_evidence`
  - `mixed_context`
- The claim-validation layer will fail fast on non-atomic and out-of-scope claims.
- Claim validation will be a hybrid of deterministic heuristics and an LLM-based structured classifier. Deterministic rules only catch obvious failures and feed signals into the LLM gate.
- The claim-analysis stage will run before retrieval and will determine:
  - atomicity outcome
  - in-scope or out-of-scope status
  - `claim_type`
  - `domain_category`
  - `time_sensitivity`
  - `primary_source_applicable`
  - normalized extracted fields such as metric, value, time, and geography for the first vertical
- Extensibility will be built around clean interfaces with compile-time wiring rather than runtime plugin loading in v1.
- The main extensibility seams will be:
  - validation
  - claim analysis
  - retrieval strategy
  - source fetch
  - per-source analysis
  - finalization
- Retrieval will be provider-agnostic through internal interfaces, but only one backend needs to be implemented first.
- Retrieval policy will be enforced in application logic, not only in prompts. When `primary_source_applicable=true`, the system will search trusted sources first and fall back to broader web retrieval only when needed.
- The system will maintain an explicit trusted-source registry. For the initial vertical, it will prioritize Romania's National Institute of Statistics.
- The first end-to-end supported slice will be official-statistics claims, narrowed further to inflation-related numeric claims with explicit value, time reference, and geography.
- For the first slice, the system will accept natural phrasing, but validation and analysis must be able to extract the required structured fields reliably.
- Comparison of claim values against official values will support metric-specific tolerance rules rather than exact equality only.
- Policy will live in a typed Go policy layer using enums or typed strings plus policy structs and maps, not a generic KV configuration system.
- The policy layer will drive:
  - retrieval behavior
  - verdict constraints
  - confidence scoring
- Category policy and metric policy will remain distinct. Metric-specific rules such as numeric tolerances will sit beneath broader category policy.
- The worker pipeline will be asynchronous and staged in this order:
  - validation
  - claim analysis
  - retrieval strategy selection
  - retrieval
  - fetch
  - dedup and provenance collapse
  - per-source analysis
  - deterministic evidence-floor gate
  - optional aggregate analysis
  - finalization
- The worker, not the API process, will own the entire fact-checking pipeline.
- The API service will remain thin and handle:
  - request-shape validation
  - authentication and rate limiting
  - run creation
  - job enqueueing
  - status/result retrieval
  - audit retrieval
- Jobs will be backed by PostgreSQL rather than a separate broker. Workers will poll the jobs table and claim work using transactional row locking with `FOR UPDATE SKIP LOCKED`.
- Worker concurrency will be fixed by configuration in v1.
- Jobs will be processed as sequential pipelines, but page fetches and per-source analyses may run with bounded concurrency inside a job.
- Concurrency limits will be enforced both per job and globally across the worker process.
- The worker will use both local stage retries and bounded whole-job retries.
- Retry classification will distinguish retryable provider or infrastructure failures from terminal claim or logic failures.
- The system may continue with partial evidence only when enough evidence remains to satisfy the minimum evidence floor.
- The deterministic evidence floor will require at least two independent relevant source clusters after dedup and provenance collapse, plus at least one trusted primary source when `primary_source_applicable=true`, unless a category-specific rule allows a primary source alone to be sufficient.
- A single primary source may be sufficient only for narrowly scoped record-based categories where the record itself is the authoritative fact, such as official statistics, election results, court decisions, enacted laws or regulations, and company filings.
- Primary-source-first does not mean official language is accepted uncritically for interpretation-heavy claims. Interpretation-heavy claims are out of scope in v1.
- Duplicate handling will include:
  - exact URL deduplication
  - canonical URL deduplication
  - coarse content-level deduplication based on normalized extracted text and similarity heuristics
  - provenance collapse for syndicated or same-origin reporting chains
- The system will keep one representative page per duplicate cluster for analysis and record the remaining URLs as duplicates attached to that cluster.
- Per-source analysis will produce structured artifacts rather than only prose reasoning, including fields such as support or contradiction stance, evidence strength, date relevance, source type, and notes.
- The aggregate analysis step will be hybrid. An LLM may synthesize the per-source analyses, but deterministic rules will retain final authority over constraints. Deterministic rules may cap confidence or force `insufficient_evidence`, and they may also short-circuit the aggregate LLM call entirely when the evidence floor is clearly not met.
- Verdict selection and confidence scoring will be separate steps. Verdict is determined first; confidence is then computed within the chosen verdict path.
- Confidence will be stored as both:
  - a numeric score
  - a coarse band
- Confidence will also include an explicit meaning target, such as confidence in verdict correctness or confidence in the insufficiency assessment.
- Confidence will be driven by explicit factors, including:
  - independent source cluster count
  - primary-source presence
  - freshness fit
  - directness of evidence
  - agreement level
  - source tier mix
  - claim specificity
- Explanation output will include both:
  - a concise summary string
  - a structured explanation object with fixed typed explanation factors and optional short text
- The public status/result response will stay compact. The full audit trail will be returned by a separate audit endpoint.
- Full internal audit data will be stored regardless of the `debug` flag. The `debug` flag affects only user-visible response verbosity.
- The public audit endpoint will expose cleaned structured artifacts, not raw model outputs. Raw model outputs will be stored internally for debugging with retention limits.
- Persistence will use PostgreSQL with normalized top-level tables and `jsonb` stage payloads.
- The unit of persistence will be a parent run with child stage artifacts rather than one flat record.
- Queryable normalized fields will include:
  - `job_id`
  - `claim_text`
  - `normalized_claim_hash`
  - `status`
  - `verdict`
  - `confidence`
  - `claim_type`
  - `domain_category`
  - `primary_source_applicable`
  - `created_at`
  - `completed_at`
- Completed results will be immutable. Re-checking the same claim later will create a new run.
- Authentication will use operator-issued service API keys from day one. There will be no public signup or self-serve key generation in v1.
- API keys will be stored hashed in PostgreSQL and associated with internal owner metadata and optional rate-limit configuration.
- Rate limiting will be enforced at request time on `POST /claims/check`, not later in the worker.
- The system will apply both:
  - per-key rate limits
  - a global queue or active-job capacity cap
- When the system is overloaded, new requests will be rejected immediately rather than accepted into a deferred waiting state.
- Overload and rate-limit errors will use structured non-2xx responses with fields including:
  - `error_code`
  - `message`
  - `retryable`
  - optional `retry_after_seconds`
- `rate_limited` and `queue_full` will be distinct error codes.
- Observability will include structured logs and basic metrics from day one, covering request counts, job transitions, stage durations, retry counts, provider errors, queue depth, and per-stage outcome counts.

## Testing Decisions

- Good tests will verify external behavior and contract-level outcomes rather than internal implementation details or prompt wording.
- Since there is no existing application code yet, the initial test seams will align with the planned architectural boundaries:
  - API seam for the three HTTP endpoints
  - worker seam for one end-to-end async pipeline
  - policy seam for category and metric rules
  - persistence seam for Postgres-backed runs, jobs, and stage artifacts
  - provider seam for search and model adapters
- API tests should verify:
  - request validation
  - authentication behavior
  - rate-limit and overload responses
  - job creation contract
  - status progression visibility
  - audit endpoint shape
- Worker tests should verify:
  - staged progression through the pipeline
  - correct short-circuiting on validation and evidence-floor failures
  - retry behavior for transient failures
  - correct finalization and persistence
- Policy tests should verify:
  - category-based retrieval selection
  - primary-source requirements
  - primary-source-sufficient rules for approved categories
  - metric-specific tolerances
  - confidence factor weighting and verdict constraints
- Persistence tests should verify:
  - durable job claiming
  - immutability of completed runs
  - correct storage of child stage artifacts
  - correct separation of normalized fields and JSON payloads
- Provider seam tests should verify:
  - adapter contract compliance
  - dedup and provenance collapse inputs and outputs
  - structured per-source analysis ingestion
- The highest-value end-to-end test should cover a single in-scope official-statistics claim that resolves successfully against the first trusted source and returns a complete final result plus audit trail.
- Another high-value end-to-end test should cover a claim that fails the evidence floor and returns `insufficient_evidence` without running the aggregate LLM stage.
- Another high-value end-to-end test should cover a non-atomic or out-of-scope claim and confirm fail-fast behavior.
- There is currently no prior art in the codebase because the repository only contains planning docs at this stage. The initial tests will therefore establish the project conventions.

## Out of Scope

- Web UI implementation
- User signup, billing, or self-serve API key minting
- Public feed ingestion or ranking of news items
- Article URL submission as first-class input
- Automatic claim decomposition into subclaims
- Opinion, motive, fairness, predictive, or editorial interpretation claims
- Broad multi-category fact-checking beyond the first official-statistics slice
- Multi-country trusted-source support in the first implementation
- Dynamic worker autoscaling
- Distributed tracing
- Gateway or proxy infrastructure dedicated to rate limiting
- Database-configured policy editing
- Raw model output exposure through the public API

## Further Notes

- The architecture is intentionally designed to be extensible, but the implementation slice is intentionally narrow. The first working version should prove the async job model, policy layer, trusted-source-first retrieval, structured audit persistence, and deterministic-plus-LLM decision boundaries on one authoritative metric category before broader expansion.
- The most important backend success criterion is concrete: given one atomic, in-scope, official-statistics claim with explicit metric, value, time, and geography, the API should create a run, the worker should complete it, the status endpoint should return a final structured verdict with citations, and the audit endpoint should expose the staged artifacts that led to that conclusion.
