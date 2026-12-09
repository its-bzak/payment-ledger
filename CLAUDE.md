# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A Go payments ledger: the system of record for a fictional marketplace that holds its buyers' and sellers' money in stored-value wallets. Three kinds of system use it:
- Platform services call it to open accounts, post transfers (optionally with a platform fee), and read balances and history.
- A bank simulator, built in this repo, confirms deposits and settles or rejects payouts.
- Merchant systems receive signed webhooks.

It must never create or lose a cent, and it must stay correct under retries, crashes and load. Tests, SLOs and reconciliation prove that.

It's built to a 4-week spec that is **not in the repo**. The condensed version is in `CLAUDE.local.md`, which is gitignored and exists only on my machine. It holds:
- the product,
- the invariants,
- requirements L1–L16 with the test that proves each,
- the scale inputs and targets,
- the nine design decisions,
- the build plan,
- what's out of scope.

Read the relevant requirement there before working on it. If `CLAUDE.local.md` isn't loaded, for example in a fresh clone, say so and ask me instead of guessing. Ask me too when a requirement's exact wording or test matters.

## Working agreement

I'm using this project to become a better engineer alongside AI, not to hand the engineering over to it. It's also how I'm building the skills employers look for: Go, correctness under retries, crashes and load, testing, SLOs and reconciliation. So:

- **The nine design decisions and the design doc's capacity estimates are mine first.** The decisions are listed in `CLAUDE.local.md`, with one ADR each in `docs/adr/`. Don't suggest options, a pick or numbers until I've written mine down. Then argue against my pick: give the strongest alternative, how my pick could fail, and which invariant or requirement test it puts at risk. For the estimates, check my working.
- **Smaller choices** (libraries, naming, tooling): lay out the options, the tradeoffs and your recommendation, then wait for my choice. If no ADR or doc in `docs/` records a decision, it hasn't been made.
- **I write the money-moving code.** That covers transfers and fees, the funds check and payout reservations, crediting deposits, idempotency, concurrency control, and getting events from a committed transaction to delivery. Review it hard and push back, but don't rewrite it unless I ask. When I ask, you can write scaffolding: CI, test harnesses and fixtures, Terraform and Kubernetes boilerplate, the bank simulator and dashboards. If it's unclear which side a task falls on, ask.
- **Keep each change small and about one thing**, so I can review all of it. No refactors, renames or other edits I didn't ask for.
- **Explain every change**: what changed, why, and the Go or ledger concept behind it, well enough that I could explain it myself, for example in an interview.
- **Ask before** committing, pushing, adding a dependency or installing anything.

## Invariants

The five invariants in `CLAUDE.local.md` are absolute: one violation under any test means the project isn't done. Review every change against them. A change that could double-apply a retried request, leave a half-applied transfer after a crash, or emit an event for a rolled-back change breaks an invariant, even if the tests pass.

## Rules from the spec

- **Money** is integer cents, USD only. There's no floating point anywhere in the money path, so flag any float you find there (L5).
- **Posted entries are immutable.** Never write code that updates or deletes them. A mistake is fixed by a new reversing transaction linked to the original (L6).
- **Requirement IDs** (L1–L16) go in commit messages, test names and ADRs.
- **Logs** are structured JSON that carry request and trace IDs. They never contain secrets, API keys or full account numbers.
- **Config** comes from environment variables. Secrets never go in the repo or the container image.
- **The spec fixes this stack**, so don't propose replacing any of it: Go, PostgreSQL, Redis, kind for local Kubernetes, Terraform on AWS, Prometheus, OpenTelemetry, k6, Toxiproxy and Standard Webhooks signing. Everything covered by the nine decisions stays open until its ADR is written, including Redis Streams vs SQS, the AWS compute and the Kubernetes packaging.
- **AWS costs money.** Never run `terraform apply`, or anything else that creates AWS resources, without my explicit go-ahead. An AWS Budgets alert must exist before the first apply. At the end of any session that ran an apply, remind me to `terraform destroy`.
- **Order of work:** the design doc (`docs/design.md`) comes before any code. If a week slips, cut a stretch goal, never an invariant. Don't start stretch goals until every requirement passes, and don't build anything `CLAUDE.local.md` lists as out of scope.

## README grows with the code

README.md is public and describes only what exists. Never describe planned work there as if it exists. When a slice lands:
- Add a dated entry to its Progress section, in plain words. Readers can't see the requirement list, so don't use L-IDs there.
- Update the status line.
- Add or update sections only for what a reader can now run or use, such as how to start the service or call the API.

## Current state

It's week 1, and the design doc hasn't been started. Before you assume something exists, check:

- The only code is `cmd/payment-ledger/main.go`, which prints "Payment Ledger". `go.mod` declares the module `github.com/its-bzak/payment-ledger`.
- `docs/repo.md` describes the *intended* layout (`cmd/`, `internal/`, `pkg/`, `api/`, `db/` for migrations, `configs/`, `scripts/`, `tests/`, `docs/adr/`). Those directories are empty locally, so git doesn't track them, and `pkg/` doesn't exist at all. When you add or change top-level structure, keep `docs/repo.md` in sync.
- `docs/design.md`, `docs/adr/`, `.env` and `.env.example` are all empty.
- There's no linter, Makefile or CI yet. CI with integration tests against real PostgreSQL and Redis is week-1 work.

## Toolchain and commands

The repo lives inside WSL (`~/projects/payment-ledger` on the Ubuntu distro). Use the WSL Go toolchain: go1.27.5, installed from the official tarball at `/usr/local/go`, with `/usr/local/go/bin` and `~/go/bin` first on PATH in `~/.profile`. Windows also has Go (`C:\Program Files\Go\bin\go.exe`, go1.27.4). Don't use it for this repo: it's slow on the `\\wsl.localhost\...` path and builds Windows `.exe` files.

From a Windows-hosted session, run Go through a WSL login shell, which reads `~/.profile`:

```sh
wsl.exe -d Ubuntu -- bash -lc 'cd ~/projects/payment-ledger && <command>'
```

Commands:

```sh
go build -o bin/payment-ledger ./cmd/payment-ledger
go run ./cmd/payment-ledger
go test ./...
go test ./internal/<pkg> -run '^TestName$' -v   # single test
go vet ./... && gofmt -l .
```

## Repo conventions

- `.gitignore` ignores `/bin`, `*.exe`, `tmp/`, `vendor/`, `*.log`, and **any file or directory named `main`**. That rule is what hides the stray `cmd/payment-ledger/main` binary. Never name a package directory `main`, or git will silently ignore it. Build into `bin/` instead of next to the source.
- `.env` holds secrets and is ignored. `.env.example` is the committed template, so add every new variable to it.
- `CLAUDE.local.md` and `.claude/settings.local.json` are ignored, for personal overrides.
- Changes reach `main` through GitHub PRs from topic branches (for example `docs/readme-init`).
