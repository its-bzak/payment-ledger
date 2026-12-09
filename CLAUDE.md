# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A Go service that serves as the system of record for a fictional payments platform. It moves money between accounts and must never create or destroy any. The core requirement (from README.md) is that the ledger stays correct under **retries, crashes and load**, and that this is *proven* with tests, SLOs and reconciliation. Judge every change against that requirement: a change that could double-apply a retried request, leave a half-applied transfer after a crash, or let balances fail to sum is a bug, even if the tests pass.

## Working agreement

I'm using this project to learn agentic development and to build the skills employers look for: Go, correctness under retries, crashes and load, testing, SLOs and reconciliation. So:

- **I make every design decision**: architecture, database, API style, schema, idempotency and consistency strategy, and dependencies. Lay out the options, their tradeoffs and your recommendation, then wait for my choice. If no ADR or doc in `docs/` records a decision, it hasn't been made yet.
- **Keep each change small and about one thing**, so I can review all of it. No refactors, renames or other edits I didn't ask for.
- **Explain every change**: what changed, why, and the Go or ledger concept behind it, well enough that I could explain it myself, for example in an interview.
- **Ask before** committing, pushing, adding a dependency or installing anything.

## Current state: early scaffold

Most of the planned structure does not exist yet. Before you assume something exists, check:

- The only code is `cmd/payment-ledger/main.go`, which prints "Payment Ledger".
- **There is no `go.mod` yet.** `go build ./...`, `go test ./...` and package imports all fail until one is created. The module path that matches the remote is `github.com/its-bzak/payment-ledger`.
- `docs/repo.md` describes the *intended* layout (`cmd/`, `internal/`, `pkg/`, `api/`, `db/` for migrations, `configs/`, `scripts/`, `tests/`, `docs/adr/`). Those directories are empty locally, so git does not track them, and `pkg/` does not exist at all. When you add or change top-level structure, keep `docs/repo.md` in sync.
- `docs/design.md`, `docs/adr/`, `.env` and `.env.example` are all empty. There is no design or ADR to follow yet.
- No linter, Makefile or CI is configured.

## Toolchain and commands

The repo lives inside WSL (`~/projects/payment-ledger` on the Ubuntu distro). Use the WSL Go toolchain: go1.27.5, installed from the official tarball at `/usr/local/go`, with `/usr/local/go/bin` and `~/go/bin` first on PATH in `~/.profile`. Windows also has Go (`C:\Program Files\Go\bin\go.exe`, go1.27.4). Don't use it for this repo: it is slow on the `\\wsl.localhost\...` path and builds Windows `.exe` files.

From a Windows-hosted session, run Go through a WSL login shell, which reads `~/.profile`:

```sh
wsl.exe -d Ubuntu -- bash -lc 'cd ~/projects/payment-ledger && <command>'
```

Commands:

```sh
go run cmd/payment-ledger/main.go                # works now, without go.mod
go mod init github.com/its-bzak/payment-ledger   # one-time; needed for everything below
go build -o bin/payment-ledger ./cmd/payment-ledger
go run ./cmd/payment-ledger
go test ./...
go test ./internal/<pkg> -run '^TestName$' -v   # single test
go vet ./... && gofmt -l .
```

## Repo conventions

- `.gitignore` ignores `/bin`, `*.exe`, `tmp/`, `vendor/`, `*.log`, and **any file or directory named `main`**. That rule is what hides the stray `cmd/payment-ledger/main` binary. Never name a package directory `main`, or git will silently ignore it. Build into `bin/` instead of next to the source.
- `.env` holds secrets and is ignored. `.env.example` is the committed template, so add every new variable there.
- `CLAUDE.local.md` and `.claude/settings.local.json` are ignored, for personal overrides.
- Changes reach `main` through GitHub PRs from topic branches (for example `docs/readme-init`).
