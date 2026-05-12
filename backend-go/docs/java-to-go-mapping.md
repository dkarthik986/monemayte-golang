# Java to Go Migration Map

## Controllers

- `controller/AuthController.java` -> `internal/httpapi/routes.go` auth routes
- `controller/UserController.java` -> `internal/httpapi/routes.go` user routes
- `controller/OrganizationController.java` -> `internal/httpapi/routes.go` organization routes
- `controller/BranchController.java` -> `internal/httpapi/routes.go` branch routes
- `controller/AgentController.java` -> `internal/httpapi/routes.go` master-data routes
- `controller/ConsultantController.java` -> `internal/httpapi/routes.go` master-data routes
- `controller/MechanicController.java` -> `internal/httpapi/routes.go` master-data routes
- `controller/ShowroomController.java` -> `internal/httpapi/routes.go` master-data routes
- `controller/LoanController.java` -> `internal/httpapi/routes.go` loan routes
- `controller/ExpenseController.java` -> `internal/httpapi/routes.go` expense routes
- `controller/DailyReportController.java` -> `internal/httpapi/routes.go` report routes
- `controller/GlobalExceptionHandler.java` -> not fully mapped yet

## Security / Config

- `config/SecurityConfig.java` -> `internal/app/app.go`, `internal/middleware/auth.go`
- `config/JWTAuthenticationFilter.java` -> `internal/middleware/auth.go`
- `config/JWTUtil.java` -> `internal/store/services.go`
- `application.properties` -> `internal/config/config.go`

## Core Services

- `service/impl/AuthServiceImpl.java` -> `internal/store/services.go`
- `service/impl/UserServiceImpl.java` -> `internal/httpapi/routes.go` + `internal/store/services.go`
- `service/impl/OrganizationServiceImpl.java` -> `internal/httpapi/routes.go`
- `service/impl/BranchService.java` -> `internal/httpapi/routes.go`
- `service/impl/AgentService.java` -> `internal/httpapi/routes.go`
- `service/impl/ConsultantService.java` -> `internal/httpapi/routes.go`
- `service/impl/MechanicService.java` -> `internal/httpapi/routes.go`
- `service/impl/ShowroomService.java` -> `internal/httpapi/routes.go`
- `service/impl/LoanServiceImpl.java` -> `internal/store/services.go`
- `service/impl/InstallmentServiceImpl.java` -> `internal/store/services.go`
- `service/impl/LoanStatusService.java` -> `internal/store/services.go`
- `service/AccountPositionService.java` -> `internal/store/services.go`
- `service/AccountPositionTrackerService.java` -> `internal/store/services.go`
- `service/InterestCalculationService.java` -> `internal/store/services.go`
- `service/InstallmentLifecycleService.java` -> `internal/store/services.go`
- `service/LoanMonitoringService.java` -> partially mapped in `internal/store/services.go`
- `service/LoanRiskService.java` -> not fully mapped yet
- `service/DailyTransactionReportService.java` -> `internal/store/services.go`

## Models / Entities

- Java entities -> `internal/models/models.go`
- Remaining parity still required for some field types and money precision

## Schedulers

- `scheduler/DailyTransactionReportScheduler.java` -> `internal/scheduler/scheduler.go`
- `scheduler/MonthlyTransactionReportScheduler.java` -> `internal/scheduler/scheduler.go`
- `scheduler/LoanMonitoringScheduler.java` -> `internal/scheduler/scheduler.go`
- `scheduler/AccountPositionScheduler.java` -> `internal/scheduler/scheduler.go`

## Notes

- This mapping is structural, not proof of exact behavior parity.
- DTO-level and money-precision parity still requires tightening.
