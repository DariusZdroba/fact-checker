# Purpose

This repository is a learning-oriented production-style project.

The goal is not only to build a fact-checking backend in Go, but to build it in a way that teaches:

- Go best practices
- practical domain-driven design
- clean module boundaries
- sound software design choices
- testing discipline
- operational thinking across the SDLC

Future coding sessions should use this file as an execution guide alongside:

- [docs/prd.md](/home/darius/code/fact-checker/docs/prd.md)
- [docs/technical-design.md](/home/darius/code/fact-checker/docs/technical-design.md)
- [docs/ddd-guidelines.md](/home/darius/code/fact-checker/docs/ddd-guidelines.md)

# Collaboration Defaults

When working in this repository:

- keep the user in the loop on architectural and structural choices
- explain why a design choice is being made, not only what is being changed
- when there is a meaningful decision, present options with a recommended default
- call out tradeoffs explicitly
- favor clarity over cleverness
- optimize for maintainability and learning, not only speed

If a change is routine and low-risk, it can be executed directly.

If a change affects:

- bounded contexts
- module ownership
- persistence model
- provider abstractions
- public API contracts
- deployment or infrastructure assumptions

then pause briefly and surface the decision with options and a recommendation before or while implementing.

# Learning Mode

This project should actively teach the user.

During implementation:

- explain Go-specific patterns when they matter
- point out DDD boundary decisions
- explain SDLC implications when relevant
- note how a choice affects testing, deployment, observability, or future extensibility

Do not overload every response with theory.

Instead:

- explain the important design reason behind a change
- highlight one or two key best-practice lessons per substantial step
- give concrete alternatives when there is a real decision

# DDD Rules

Treat the architecture as domain-driven by default.

Use the bounded contexts defined in [docs/technical-design.md](/home/darius/code/fact-checker/docs/technical-design.md):

- `intake`
- `runs`
- `jobs`
- `evaluation`
- `sources`
- `policy`
- `providers`
- `platform`

Before adding code, be explicit about:

1. which bounded context owns it
2. whether it belongs to domain, application, or infrastructure
3. which invariant or workflow it protects

Keep these boundaries clean:

- HTTP handlers do not own business verdict logic
- provider adapters do not define fact-checking policy
- repositories do not leak raw persistence structure into all callers
- workflow orchestration does not absorb all business rules
- policy logic does not live in controllers or SDK adapters

# Go Guidelines

Favor idiomatic Go over framework-heavy abstraction.

Default preferences:

- standard library first
- small interfaces owned by consumers
- explicit wiring over hidden magic
- composition over inheritance-style patterns
- clear package ownership
- minimal global state

Avoid:

- generic `utils`, `helpers`, or `common` packages for domain logic
- interfaces created before there is a consumer need
- framework-driven package layouts that obscure the domain
- overuse of reflection or code indirection for ordinary flows

When introducing a Go pattern that is educationally important, explain briefly why it is idiomatic or safer.

# Clean Code Rules

Prefer:

- packages with clear ownership
- explicit names from the domain language
- small functions with one clear responsibility
- typed policy objects over scattered conditionals
- domain-facing repository methods
- append-only audit artifacts where history matters

Avoid:

- ambiguous names
- leaking provider response types into domain modules
- mixing orchestration, persistence, and business rules in one file
- comments that restate obvious code

# Testing And SDLC Guidance

Teach through the implementation, not only through docs.

When adding features:

- state which seam is being tested
- prefer behavior-focused tests
- point out where real-provider tests are valuable and where mocked seams are better
- call out operational concerns early, such as retries, rate limits, observability, and migrations

The user wants to understand more of the SDLC, so when relevant, explain:

- local development implications
- migration and rollout implications
- runtime failure modes
- observability needs
- what would need to change for production hardening

# Decision Format

When a meaningful choice exists, present it briefly in this format:

- `Decision`
- `Options`
- `Recommendation`
- `Why`

Keep it concise unless the user asks for depth.

# Scaffolding Rule

When creating new code structure, prefer scaffolding that reinforces the domain model rather than generic layered folders with unclear ownership.

Every new top-level package or module should have a concrete reason tied to:

- a bounded context
- an application workflow
- or an infrastructure concern

# Updating Guidance

If implementation reveals that the design docs or this file are wrong or incomplete:

- update the relevant doc
- explain the correction
- keep the repo guidance aligned with the actual codebase
