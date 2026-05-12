# MoneyMate Go Backend

This directory contains a Go migration scaffold for the existing Spring Boot backend.

Goals:
- Preserve existing API paths and JSON contracts.
- Preserve JWT-based auth flow and session validation.
- Reuse the existing MySQL schema.

Current scope:
- Project structure, config, DB wiring, JWT middleware
- Auth, users, organizations, branches, and master-data CRUD endpoints
- API-compatible route surface for loans, expenses, and reports

Remaining parity work:
- Full loan lifecycle parity
- Installment generation and payment history parity
- Account-position tracking parity
- Daily/monthly report generation parity
- Exhaustive contract verification against the Java backend
