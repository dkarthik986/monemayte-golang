# MoneyMate Backend Migration Analysis

This document captures the Java backend behavior that must be preserved by the Go rewrite.

## Source Scope

Read from `D:\a-mm-golng\backend\src\main\java\com\moneymate`:

- Controllers
- Services and service implementations
- Entities
- DTOs
- Repositories
- Schedulers
- Security/auth config
- Report generation services

## Module Inventory

### Authentication / Session

- `AuthController`
- `AuthServiceImpl`
- `JWTUtil`
- `JWTAuthenticationFilter`
- `SecurityConfig`
- `LoginDetails`
- `SessionTracking`

Behavior:
- Login accepts username as email or mobile number.
- Password verified with BCrypt.
- Access token and refresh token both carry claims:
  - `type`
  - `userId`
  - `fullName`
  - `role`
  - `branchId`
  - `orgId`
- Access token is returned with `"Bearer "` prefix in login response.
- Logout expires tracked session row by token.
- Request auth depends on DB-backed session tracking, not token signature alone.
- Protected endpoints require valid token and non-expired session row.

### User / Role / Organization / Branch

- `UserController`, `OrganizationController`, `BranchController`
- `UserServiceImpl`, `OrganizationServiceImpl`, `BranchService`
- `User`, `Role`, `Organization`, `Branch`
- `branch_heads` many-to-many table

Behavior:
- Soft-delete conventions apply.
- Branch listing uses pageable contract.
- Branch heads are updated via dedicated PATCH route.

### Master Data

- `AgentController`, `ConsultantController`, `MechanicController`, `ShowroomController`
- Services under `service/impl`
- Entities: `Agent`, `Consultant`, `Mechanic`, `Showroom`

Behavior:
- CRUD-style endpoints with soft delete.
- `createdBy` / `updatedBy` behavior derived from current authenticated user where available.

### Loan Domain

- `LoanController`
- `LoanServiceImpl`
- `LoanStatusService`
- `InstallmentServiceImpl`
- `InstallmentLifecycleService`
- `InterestCalculationService`
- `LoanMonitoringService`
- `LoanRiskService`

Entities:
- `Loan`
- `Borrower`
- `Guarantor`
- `Vehicle`
- `Installment`
- `PaymentHistory`
- `LoanStatusHistory`
- `PreclosureDetails`
- `CeaseVehicleDetails`
- `AuctionDetails`

Behavior:
- Loan creation creates borrower, guarantor, vehicle, loan, initial status history, installments.
- Loan creation updates account-position tracker for:
  - loan disbursement debit
  - commission debit
  - document charges credit
  - police fine credit
- HP number format is `yyyyMMddNNNNN`.
- Installments are monthly from `installmentDueDate.plusMonths(i)`.
- Reducing and flat interest logic differs and must be preserved exactly.
- Payment sequence enforces no earlier unpaid installments.
- Partial and full installment payments both supported.
- Full payment can close loan and write loan status history row.
- Loan risk levels:
  - `LOW`
  - `MEDIUM`
  - `HIGH`
  - `CRITICAL`

### Account Position / Ledger

- `ExpenseController`
- `AccountPositionService`
- `AccountPositionTrackerService`
- `AccountPosition`, `AccountPositionTracker`, `AccountPositionHistory`

Behavior:
- Money movements are idempotent by `(source_type, source_id)`.
- Balance update uses pessimistic row lock on `AccountPosition`.
- Debit path rejects negative resulting balance.
- Tracker records previous and new balance.
- Daily summary depends on transaction date matching current day.
- Account position history is archived by scheduler.

### Reports / Mail / Schedulers

- `DailyReportController`
- `DailyTransactionReportService`
- `DailyTransactionReportScheduler`
- `MonthlyTransactionReportScheduler`
- `AccountPositionScheduler`
- `LoanMonitoringScheduler`

Behavior:
- Daily and monthly report generation APIs both support GET and POST.
- Timezone is IST (`Asia/Calcutta`).
- Daily/monthly reports are generated per account/branch.
- Mail sends one message with multiple attachments.
- Subject/body intent differs between daily and monthly.
- PDF structure includes:
  - header
  - opening summary
  - daily totals
  - payment mode summary
  - transaction table
  - end-of-day summary
  - exception section

### Error Handling

- `GlobalExceptionHandler` handles `SocketException` by returning `400 Connection reset`.
- Other endpoints often return ad hoc JSON maps:
  - `{"error": "..."}`
  - `{"message": "..."}`

## Endpoint Inventory

### Auth

- `POST /api/auth/login`
- `POST /api/auth/logout`
- `POST /api/auth/refresh-token`

### Users

- `GET /api/users/getAll`
- `GET /api/users/{id}`
- `POST /api/users?createdBy=...`

### Organizations

- `POST /api/organizations/create`
- `PUT /api/organizations/update/{id}`
- `GET /api/organizations/getAll`
- `GET /api/organizations/{id}`
- `GET /api/organizations/details/{id}`
- `DELETE /api/organizations/delete/{id}`
- `GET /api/organizations/getAllActive`

### Branches

- `POST /api/branches`
- `PUT /api/branches/{id}`
- `GET /api/branches/organization/{orgId}`
- `PATCH /api/branches/{branchId}/heads`

### Master Data

- `GET /api/agents/getAll`
- `GET /api/agents/getAllByOrganization`
- `GET /api/agents/getAllByOrganizationAndBranch`
- `GET /api/agents/getById/{id}`
- `POST /api/agents/create`
- `PUT /api/agents/update/{id}`
- `DELETE /api/agents/delete/{id}`

- same route patterns for:
  - `/api/consultants`
  - `/api/mechanics`
  - `/api/showrooms`

### Loans

- `POST /api/loans/create`
- `GET /api/loans/list`
- `GET /api/loans/closedList`
- `POST /api/loans/payInstallment`
- `GET /api/loans/{loanId}/detail`
- `POST /api/loans/{loanId}/changeStatus`
- `GET /api/loans/search`
- `DELETE /api/loans/delete/{loanId}`

### Expenses / Ledger

- `POST /api/expenses`
- `GET /api/expenses/list`
- `GET /api/expenses/summary`

### Reports

- `POST /api/reports/daily/send`
- `GET /api/reports/daily/send`
- `POST /api/reports/monthly/send`
- `GET /api/reports/monthly/send`

## Concurrency / Locking / Idempotency

- `AccountPositionRepository.findByOrganizationIdAndBranchIdForUpdate` uses pessimistic write lock.
- `AccountPositionTracker` unique constraint on `(source_type, source_id)`.
- Payment source id is built from:
  - payment reference
  - or receipt
  - or composite fallback
- Loan delete is blocked if any payment exists.

## Known Gaps To Close In Go

- Replace all `float64` money handling with decimal-safe arithmetic.
- Match Java response payloads more precisely, especially nested DTOs and paginated shapes.
- Recreate exact report totals and PDF layout more closely.
- Recreate account position history scheduler exactly.
- Recreate all repository query filters with soft-delete behavior.
- Add contract tests against Java behavior.
