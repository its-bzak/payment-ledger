# Payment Ledger

A Go service I'm building to be the system of record for a fictional payments platform. It will move money between accounts and never create or lose a cent. The goal is a ledger that stays correct under retries, crashes and load, and proves it with tests, SLOs and reconciliation.

**Status:** Week 1: Writing the design doc, no ledger code yet.

## Build process

I'm building this in collaboration with an AI Agent (Claude Code). The goal is to build the skills that employers are looking for in today's job market. So, my goal is to build a level of comfort and experience using AI within development, while still owning the architectural decisions. The working rules can be found in [CLAUDE.md](CLAUDE.md):

- For each design decision, I assess my options and my pick in the ADR, being mindful of tradeoffs and potential consequences of each decision.
- I write the money-moving code, and the AI reviews it. It writes scaffolding, such as CI and test harnesses, when I ask.
- I review and understand every change before it's committed.

## Progress

- **2026-12-09:** Set up the repository structure and basic project scaffold
