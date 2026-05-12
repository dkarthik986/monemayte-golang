package store

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"net/smtp"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jung-kurt/gofpdf"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/clause"

	"github.com/karthik986/moneymate-go/internal/config"
	"github.com/karthik986/moneymate-go/internal/models"
)

type Repositories struct {
	DB *gorm.DB
}

type Services struct {
	Config config.Config
	Repos  Repositories
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{DB: db}
}

func NewServices(cfg config.Config, repos Repositories) Services {
	return Services{Config: cfg, Repos: repos}
}

type AuthResponse struct {
	JWTToken     string    `json:"jwtToken"`
	RefreshToken string    `json:"refreshToken"`
	ExpiresAt    time.Time `json:"expiresAt"`
	UserID       uint64    `json:"userId"`
	Role         string    `json:"role"`
	FullName     string    `json:"fullName"`
	Email        string    `json:"email"`
	MobileNumber string    `json:"mobileNumber"`
	BranchID     *uint64   `json:"branchId"`
	OrgID        *uint64   `json:"orgId"`
}

type LoginRequest struct {
	UserName string `json:"userName"`
	Password string `json:"password"`
}

type TokenRefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type LoanRequest struct {
	Borrower struct {
		Name            string `json:"name"`
		PrimaryMobile   string `json:"primaryMobile"`
		SecondaryMobile string `json:"secondaryMobile"`
		Address         string `json:"address"`
		Photo           string `json:"photo"`
		IDProof         string `json:"idProof"`
	} `json:"borrower"`
	Guarantor struct {
		Name            string `json:"name"`
		Mobile          string `json:"mobile"`
		SecondaryMobile string `json:"secondaryMobile"`
		Address         string `json:"address"`
		Photo           string `json:"photo"`
		IDProof         string `json:"idProof"`
	} `json:"guarantor"`
	Vehicle struct {
		VehicleNumber string `json:"vehicleNumber"`
		MakeModel     string `json:"makeModel"`
		ChassisNumber string `json:"chassisNumber"`
		EngineNumber  string `json:"engineNumber"`
		PoliceFine    string `json:"policeFine"`
	} `json:"vehicle"`
	OrgID               uint64   `json:"orgId"`
	BranchID            uint64   `json:"branchId"`
	LoanAmount          decimal.Decimal  `json:"loanAmount"`
	LoanRecipit         string   `json:"loanRecipit"`
	ReferredByType      string   `json:"referredByType"`
	ReferredByID        *uint64  `json:"referredById"`
	Commission          decimal.Decimal  `json:"commission"`
	InstallmentDueDate  string   `json:"installmentDueDate"`
	InterestPerMonth    decimal.Decimal  `json:"interestPerMonth"`
	InterestRate        decimal.Decimal  `json:"interestRate"`
	InterestType        string   `json:"interestType"`
	OverduePercentage   decimal.Decimal  `json:"overduePercentage"`
	PenaltyFixedAmount  decimal.Decimal  `json:"penaltyFixedAmount"`
	DocumentCharges     decimal.Decimal  `json:"documentCharges"`
	NumberOfInstallments int     `json:"numberOfInstallments"`
}

type InstallmentPaymentRequest struct {
	LoanID             uint64   `json:"loanId"`
	InstallmentID      uint64   `json:"installmentId"`
	PaidDate           string   `json:"paidDate"`
	Amount             decimal.Decimal  `json:"amount"`
	FineAmount         decimal.Decimal  `json:"fineAmount"`
	PaymentMode        string   `json:"paymentMode"`
	PaymentReference   string   `json:"paymentReference"`
	InstallmentRecipit string   `json:"installmentRecipit"`
}

type ExpenseRequest struct {
	OrganizationID      uint64  `json:"organizationId"`
	BranchID            uint64  `json:"branchId"`
	AccountNumber       string  `json:"accountNumber"`
	TransactionCategory int8    `json:"transactionCategory"`
	TransactionType     string  `json:"transactionType"`
	Amount              decimal.Decimal `json:"amount"`
	Description         string  `json:"description"`
	TransactionTimestamp string `json:"transactionTimestamp"`
	PaymentMode         string  `json:"paymentMode"`
}

type ChangeLoanStatusRequest struct {
	LoanID              uint64  `json:"loanId"`
	NewStatus           string  `json:"newStatus"`
	Remarks             string  `json:"remarks"`
	DueAmountPaying     decimal.Decimal `json:"dueAmountPaying"`
	PreClosureCharges   decimal.Decimal `json:"preClosureCharges"`
	TotalPayable        decimal.Decimal `json:"totalPayable"`
	PaidDate            string  `json:"paidDate"`
	PaymentMode         string  `json:"paymentMode"`
	PaymentReference    string  `json:"paymentReference"`
	PaymentReceipt      string  `json:"paymentReceipt"`
	CeasingDate         string  `json:"ceasingDate"`
	CeasingPersonName   string  `json:"ceasingPersonName"`
	CeasingCharges      decimal.Decimal `json:"ceasingCharges"`
	VehiclePlaceAddress string  `json:"vehiclePlaceAddress"`
	AuctionDate         string  `json:"auctionDate"`
	BuyerName           string  `json:"buyerName"`
	BuyerMobileNumber   string  `json:"buyerMobileNumber"`
	AuctionAmount       decimal.Decimal `json:"auctionAmount"`
	RequiresApproval    bool    `json:"requiresApproval"`
}

type UserRequest struct {
	FullName       string  `json:"fullName"`
	Email          string  `json:"email"`
	MobileNumber   string  `json:"mobileNumber"`
	Address        string  `json:"address"`
	RoleID         uint64  `json:"roleId"`
	OrganizationID uint64  `json:"organizationId"`
	BranchID       *uint64 `json:"branchId"`
}

type reportAttachment struct {
	FileName string
	Bytes    []byte
}

func (s Services) Login(req LoginRequest) (AuthResponse, error) {
	var login models.LoginDetails
	err := s.Repos.DB.
		Where("is_deleted = false AND (email = ? OR mobile_number = ?)", strings.TrimSpace(req.UserName), strings.TrimSpace(req.UserName)).
		First(&login).Error
	if err != nil {
		return AuthResponse{}, fmt.Errorf("invalid credentials")
	}

	if bcrypt.CompareHashAndPassword([]byte(login.PasswordHash), []byte(req.Password)) != nil {
		return AuthResponse{}, fmt.Errorf("invalid credentials")
	}

	var user models.User
	err = s.Repos.DB.Preload("Role").Preload("Organization").Preload("Branch").First(&user, login.UserID).Error
	if err != nil || user.IsDeleted {
		return AuthResponse{}, fmt.Errorf("no user found")
	}

	accessToken, accessExpiry, err := s.issueToken(user, "access", s.Config.AccessExpiryMillis)
	if err != nil {
		return AuthResponse{}, err
	}
	refreshToken, _, err := s.issueToken(user, "refresh", s.Config.RefreshExpiryMillis)
	if err != nil {
		return AuthResponse{}, err
	}

	session := models.SessionTracking{
		UserID:            user.ID,
		LoginID:           login.ID,
		JWTToken:          accessToken,
		SessionExpiryTime: accessExpiry,
		IPAddress:         "client-ip",
		DeviceInfo:        "device-details",
		AuditableColumns: models.AuditableColumns{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			CreatedBy: user.ID,
			UpdatedBy: user.ID,
		},
	}
	if err := s.Repos.DB.Create(&session).Error; err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{
		JWTToken:     "Bearer " + accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    accessExpiry,
		UserID:       user.ID,
		Role:         user.Role.RoleName,
		FullName:     user.FullName,
		Email:        user.Email,
		MobileNumber: user.MobileNumber,
		BranchID:     user.BranchID,
		OrgID:        &user.OrganizationID,
	}, nil
}

func (s Services) RefreshToken(refreshToken string) (AuthResponse, error) {
	claims, err := s.parseToken(refreshToken, "refresh")
	if err != nil {
		return AuthResponse{}, err
	}
	userID := uint64(claims["userId"].(float64))

	var user models.User
	err = s.Repos.DB.Preload("Role").Preload("Organization").Preload("Branch").First(&user, userID).Error
	if err != nil || user.IsDeleted {
		return AuthResponse{}, fmt.Errorf("no user found")
	}

	accessToken, accessExpiry, err := s.issueToken(user, "access", s.Config.AccessExpiryMillis)
	if err != nil {
		return AuthResponse{}, err
	}
	newRefreshToken, _, err := s.issueToken(user, "refresh", s.Config.RefreshExpiryMillis)
	if err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{
		JWTToken:     accessToken,
		RefreshToken: newRefreshToken,
		ExpiresAt:    accessExpiry,
		UserID:       user.ID,
		Role:         user.Role.RoleName,
		FullName:     user.FullName,
		Email:        user.Email,
		MobileNumber: user.MobileNumber,
		BranchID:     user.BranchID,
		OrgID:        &user.OrganizationID,
	}, nil
}

func (s Services) Logout(rawHeader string) error {
	token := strings.TrimPrefix(rawHeader, "Bearer ")
	if _, err := s.parseToken(token, "access"); err != nil {
		return err
	}
	return s.Repos.DB.Model(&models.SessionTracking{}).
		Where("jwt_token = ?", token).
		Update("session_expiry_time", time.Now()).Error
}

func (s Services) issueToken(user models.User, tokenType string, expiryMillis int64) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(time.Duration(expiryMillis) * time.Millisecond)
	claims := jwt.MapClaims{
		"sub":      fmt.Sprintf("%d", user.ID),
		"userId":   user.ID,
		"fullName": user.FullName,
		"role":     user.Role.RoleName,
		"branchId": user.BranchID,
		"orgId":    user.OrganizationID,
		"type":     tokenType,
		"iat":      now.Unix(),
		"exp":      expiresAt.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS384, claims)
	signed, err := token.SignedString(s.Config.JWTSecretBytes)
	return signed, expiresAt, err
}

func (s Services) parseToken(tokenString, expectedType string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS384 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.Config.JWTSecretBytes, nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	if claims["type"] != expectedType {
		return nil, fmt.Errorf("invalid token type")
	}
	return claims, nil
}

type HTTPError struct {
	Status  int
	Message string
}

func (e HTTPError) Error() string {
	return e.Message
}

func NotFound(resource string) error {
	return HTTPError{Status: http.StatusNotFound, Message: fmt.Sprintf("%s not found", resource)}
}

func AsHTTPError(err error) (HTTPError, bool) {
	var target HTTPError
	if errors.As(err, &target) {
		return target, true
	}
	return HTTPError{}, false
}

func (s Services) CreateLoan(req LoanRequest) (map[string]any, error) {
	returned, err := parseDate(req.InstallmentDueDate)
	if err != nil {
		return nil, HTTPError{Status: http.StatusBadRequest, Message: "invalid installmentDueDate"}
	}

	borrower := models.Borrower{
		Name: req.Borrower.Name, PrimaryMobile: req.Borrower.PrimaryMobile, SecondaryMobile: req.Borrower.SecondaryMobile,
		Address: req.Borrower.Address, Photo: req.Borrower.Photo, IDProof: req.Borrower.IDProof,
		AuditableColumns: models.AuditableColumns{CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}
	guarantor := models.Guarantor{
		Name: req.Guarantor.Name, Mobile: req.Guarantor.Mobile, SecondaryMobile: req.Guarantor.SecondaryMobile,
		Address: req.Guarantor.Address, Photo: req.Guarantor.Photo, IDProof: req.Guarantor.IDProof,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	vehicle := models.Vehicle{
		VehicleNumber: req.Vehicle.VehicleNumber, MakeModel: req.Vehicle.MakeModel, ChassisNumber: req.Vehicle.ChassisNumber,
		EngineNumber: req.Vehicle.EngineNumber, PoliceFine: req.Vehicle.PoliceFine, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	policeFineAmount := parseDecimalStringOrZero(req.Vehicle.PoliceFine)

	err = s.Repos.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&borrower).Error; err != nil {
			return err
		}
		if err := tx.Create(&guarantor).Error; err != nil {
			return err
		}
		if err := tx.Create(&vehicle).Error; err != nil {
			return err
		}

		hp, err := s.nextHPNumber(tx)
		if err != nil {
			return err
		}
		interestType := req.InterestType
		if interestType == "" {
			interestType = "FLAT"
		}
		loanStatus := "ACTIVE"
		loan := models.Loan{
			HPNumber: hp, BorrowerID: borrower.ID, GuarantorID: guarantor.ID, VehicleID: vehicle.ID,
			LoanAmount: req.LoanAmount, DocumentCharges: req.DocumentCharges, Commission: req.Commission,
			InterestPerMonth: req.InterestPerMonth, InterestRate: chooseDecimal(req.InterestRate, req.InterestPerMonth.Mul(decimal.NewFromInt(12))),
			InterestType: interestType, OverduePercentage: req.OverduePercentage, PenaltyFixedAmount: req.PenaltyFixedAmount,
			TotalInterestAmount: decimal.Zero, NumberOfInstallments: req.NumberOfInstallments, InstallmentDueDate: returned,
			LoanRecipit: chooseString(req.LoanRecipit, "NA"), ReferredByType: chooseString(req.ReferredByType, "DIRECT_CUSTOMER"),
			ReferredByID: req.ReferredByID, LoanStatus: loanStatus, RiskLevel: "LOW", BranchID: &req.BranchID, OrganizationID: &req.OrgID,
			AuditableColumns: models.AuditableColumns{CreatedAt: time.Now(), UpdatedAt: time.Now()},
		}
		if loan.ReferredByType == "DIRECT_CUSTOMER" {
			zero := uint64(0)
			loan.ReferredByID = &zero
			loan.Commission = decimal.Zero
		}
		if err := tx.Create(&loan).Error; err != nil {
			return err
		}

		if err := tx.Create(&models.LoanStatusHistory{
			LoanID: loan.ID, LoanStatus: "ACTIVE", StatusDate: time.Now(), Remarks: "Loan created and activated",
			ChangedBy: 1, RequiresApproval: false, ApprovalStatus: "APPROVED",
			AuditableColumns: models.AuditableColumns{CreatedAt: time.Now(), UpdatedAt: time.Now()},
		}).Error; err != nil {
			return err
		}

		principal := req.LoanAmount.DivRound(decimal.NewFromInt(int64(max(req.NumberOfInstallments, 1))), 2)
		prevDue := returned
		installments := make([]models.Installment, 0, req.NumberOfInstallments)
		for i := 1; i <= req.NumberOfInstallments; i++ {
			currentDue := prevDue.AddDate(0, 1, 0)
			remainingPrincipal := maxDecimal(req.LoanAmount.Sub(principal.Mul(decimal.NewFromInt(int64(i-1)))), decimal.Zero)
			interestAmount := s.calculateInstallmentInterest(interestType, req.InterestRate, req.InterestPerMonth, remainingPrincipal, req.LoanAmount, prevDue, currentDue, req.NumberOfInstallments)
			installment := models.Installment{
				LoanID: loan.ID, InstallmentNumber: i, DueDate: currentDue, AmountDue: principal.Add(interestAmount),
				AmountPaid: decimal.Zero, PrincipalAmount: principal, InterestAmount: interestAmount, FineAmount: decimal.Zero, PenaltyAmount: decimal.Zero,
				OverdueDays: 0, PaymentStatus: "NOT_PAID", Status: "PENDING", IsPaid: false,
				AuditableColumns: models.AuditableColumns{CreatedAt: time.Now(), UpdatedAt: time.Now()},
			}
			s.refreshInstallmentState(&installment, loan)
			installments = append(installments, installment)
			prevDue = currentDue
		}
		totalInterest := decimal.Zero
		if len(installments) > 0 {
			for _, inst := range installments {
				totalInterest = totalInterest.Add(inst.InterestAmount)
			}
			if err := tx.Create(&installments).Error; err != nil {
				return err
			}
		}
		loan.TotalInterestAmount = totalInterest
		loan.RiskLevel = s.calculateLoanRisk(loan, installments)
		if err := tx.Model(&loan).Updates(map[string]any{
			"total_interest_amount": loan.TotalInterestAmount,
			"risk_level":            loan.RiskLevel,
		}).Error; err != nil {
			return err
		}

		if _, err := s.applyMovementTx(tx, req.OrgID, req.BranchID, "DEBIT_LOAN_CREATION", "LOAN_DISBURSEMENT", fmt.Sprintf("loan-disbursement|%d", loan.ID), req.LoanAmount, &loan.ID, "Loan creation debit HP Number: "+loan.HPNumber, "", true, time.Now()); err != nil {
			return err
		}
		if req.Commission.GreaterThan(decimal.Zero) {
			if _, err := s.applyMovementTx(tx, req.OrgID, req.BranchID, "DEBIT_LOAN_COMMISSION", "LOAN_COMMISSION", fmt.Sprintf("loan-commission|%d", loan.ID), req.Commission, &loan.ID, "Loan commission debit HP Number: "+loan.HPNumber, "", true, time.Now()); err != nil {
				return err
			}
		}
		if req.DocumentCharges.GreaterThan(decimal.Zero) {
			if _, err := s.applyMovementTx(tx, req.OrgID, req.BranchID, "CREDIT_DOCUMENT_CHARGES", "DOCUMENT_CHARGE", fmt.Sprintf("loan-document-charge|%d", loan.ID), req.DocumentCharges, &loan.ID, "Document charges credit HP Number: "+loan.HPNumber, "", false, time.Now()); err != nil {
				return err
			}
		}
		if policeFineAmount.GreaterThan(decimal.Zero) {
			if _, err := s.applyMovementTx(tx, req.OrgID, req.BranchID, "CREDIT_POLICE_FINE", "POLICE_FINE", fmt.Sprintf("loan-police-fine|%d", loan.ID), policeFineAmount, &loan.ID, "Police fine credit HP Number: "+loan.HPNumber, "", false, time.Now()); err != nil {
				return err
			}
		}

		items := make([]map[string]any, 0, len(installments))
		for _, inst := range installments {
			items = append(items, map[string]any{
				"installmentId": inst.ID, "installmentNumber": inst.InstallmentNumber, "dueDate": inst.DueDate.Format("2006-01-02"),
				"amountDue": inst.AmountDue, "amountPaid": inst.AmountPaid, "isPaid": inst.IsPaid, "principalAmount": inst.PrincipalAmount,
				"interestAmount": inst.InterestAmount, "penaltyAmount": inst.PenaltyAmount, "overdueDays": inst.OverdueDays,
				"isOverdue": inst.OverdueDays > 0, "status": inst.Status,
			})
		}
		returned = loan.InstallmentDueDate
		resp = map[string]any{
			"loanId": loan.ID, "loanAmount": loan.LoanAmount, "numberOfInstallments": loan.NumberOfInstallments,
			"installmentDueDate": returned.Format("2006-01-02"), "interestRate": loan.InterestRate, "interestType": loan.InterestType,
			"overduePercentage": loan.OverduePercentage, "penaltyFixedAmount": loan.PenaltyFixedAmount, "riskLevel": loan.RiskLevel,
			"installments": items,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

var resp map[string]any

func (s Services) RecordInstallmentPayment(req InstallmentPaymentRequest) (map[string]any, error) {
	paidDate, err := parseDate(req.PaidDate)
	if err != nil {
		return nil, HTTPError{Status: http.StatusBadRequest, Message: "invalid paidDate"}
	}
	out := map[string]any{}
	err = s.Repos.DB.Transaction(func(tx *gorm.DB) error {
		var inst models.Installment
		if err := tx.Where("id = ? AND loan_id = ? AND is_deleted = false", req.InstallmentID, req.LoanID).First(&inst).Error; err != nil {
			return HTTPError{Status: http.StatusNotFound, Message: "Installment not found or has been deleted"}
		}
		if inst.PaymentStatus == "FULLY_PAID" {
			return HTTPError{Status: http.StatusBadRequest, Message: fmt.Sprintf("Installment %d is already marked as paid", inst.ID)}
		}
		if !req.Amount.GreaterThan(decimal.Zero) {
			return HTTPError{Status: http.StatusBadRequest, Message: "Paid amount must be greater than zero"}
		}
		var previous []models.Installment
		if err := tx.Where("loan_id = ? AND due_date < ? AND is_deleted = false", req.LoanID, inst.DueDate).Find(&previous).Error; err != nil {
			return err
		}
		for _, item := range previous {
			if item.PaymentStatus != "FULLY_PAID" {
				return HTTPError{Status: http.StatusBadRequest, Message: "Cannot record payment. Previous installments are still unpaid."}
			}
		}

		var loan models.Loan
		if err := tx.First(&loan, req.LoanID).Error; err != nil {
			return err
		}
		s.refreshInstallmentState(&inst, loan)
		sourceID := buildPaymentSourceID(req)
		var existing models.AccountPositionTracker
		if err := tx.Where("source_type = ? AND source_id = ?", "PAYMENT", sourceID).First(&existing).Error; err == nil {
			out = map[string]any{"message": inst.PaymentStatus, "installmentId": req.InstallmentID, "paidDate": req.PaidDate}
			return nil
		}

		history := models.PaymentHistory{
			InstallmentID: req.InstallmentID, LoanID: req.LoanID, PaidAmount: req.Amount, PaidDate: paidDate,
			FineAmount: req.FineAmount, PaymentMode: req.PaymentMode, PaymentReference: req.PaymentReference,
			InstallmentRecipit: chooseString(req.InstallmentRecipit, "NA"), CreatedBy: 1, CreatedAt: time.Now(),
		}
		if err := tx.Create(&history).Error; err != nil {
			return err
		}

		var payments []models.PaymentHistory
		if err := tx.Where("installment_id = ? AND (is_deleted = false OR is_deleted IS NULL)", inst.ID).Find(&payments).Error; err != nil {
			return err
		}
		totalPaid := decimal.Zero
		for _, p := range payments {
			totalPaid = totalPaid.Add(p.PaidAmount)
		}
		totalDue := inst.AmountDue.Add(inst.PenaltyAmount)
		if totalPaid.GreaterThan(totalDue) {
			return HTTPError{Status: http.StatusBadRequest, Message: fmt.Sprintf("Total paid amount exceeds the due amount for installment ID: %d", inst.ID)}
		}
		if totalPaid.Equal(totalDue) {
			inst.PaymentStatus = "FULLY_PAID"
			inst.IsPaid = true
			inst.PaidDate = &paidDate
		} else {
			inst.PaymentStatus = "PARTIALLY_PAID"
			inst.IsPaid = false
		}
		inst.AmountPaid = totalPaid
		s.refreshInstallmentState(&inst, loan)
		if err := tx.Save(&inst).Error; err != nil {
			return err
		}

		var all []models.Installment
		if err := tx.Where("loan_id = ? AND is_deleted = false", loan.ID).Find(&all).Error; err != nil {
			return err
		}
		totalInterest := decimal.Zero
		for _, item := range all {
			totalInterest = totalInterest.Add(item.InterestAmount)
		}
		loan.TotalInterestAmount = totalInterest
		loan.RiskLevel = s.calculateLoanRisk(loan, all)
		allPaid := true
		for _, item := range all {
			if item.PaymentStatus != "FULLY_PAID" {
				allPaid = false
				break
			}
		}
		if allPaid {
			loan.LoanStatus = "CLOSED"
			if err := tx.Save(&loan).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.LoanStatusHistory{
				LoanID: loan.ID, LoanStatus: "CLOSED", StatusDate: time.Now(), Remarks: "Loan closed as all installments are fully paid",
				ChangedBy: 1, AuditableColumns: models.AuditableColumns{CreatedAt: time.Now(), UpdatedAt: time.Now()},
			}).Error; err != nil {
				return err
			}
		}

		if !allPaid {
			if err := tx.Model(&loan).Updates(map[string]any{
				"total_interest_amount": loan.TotalInterestAmount,
				"risk_level":            loan.RiskLevel,
			}).Error; err != nil {
				return err
			}
		}
		if _, err := s.applyMovementTx(tx, derefUint64(loan.OrganizationID), derefUint64(loan.BranchID), "CREDIT_LOAN_INSTALLMENT", "PAYMENT", sourceID, req.Amount, &loan.ID, "Installment payment received for HP Number="+loan.HPNumber, req.PaymentMode, false, time.Now()); err != nil {
			return err
		}
		if req.FineAmount.GreaterThan(decimal.Zero) {
			if _, err := s.applyMovementTx(tx, derefUint64(loan.OrganizationID), derefUint64(loan.BranchID), "CREDIT_POLICE_FINE", "POLICE_FINE", sourceID+"|fine", req.FineAmount, &loan.ID, "Fine collected for HP Number="+loan.HPNumber, req.PaymentMode, false, time.Now()); err != nil {
				return err
			}
		}
		out = map[string]any{"message": inst.PaymentStatus, "installmentId": req.InstallmentID, "paidDate": req.PaidDate}
		return nil
	})
	return out, err
}

func (s Services) CreateExpense(req ExpenseRequest) (models.AccountPositionTracker, error) {
	ts, err := parseDateTimeInLocation(req.TransactionTimestamp, s.reportLocation())
	if err != nil {
		ts = time.Now().In(s.reportLocation())
	}
	isDebit := !strings.HasPrefix(req.TransactionType, "CREDIT")
	var tracker models.AccountPositionTracker
	err = s.Repos.DB.Transaction(func(tx *gorm.DB) error {
		var txErr error
		tracker, txErr = s.applyMovementTx(tx, req.OrganizationID, req.BranchID, chooseString(req.TransactionType, "DEBIT_EXPENSES"), "MANUAL_ADJUSTMENT", buildExpenseSourceID(req), req.Amount, nil, req.Description, req.PaymentMode, isDebit, ts)
		return txErr
	})
	return tracker, err
}

func (s Services) GetExpenseTransactions(organizationID, branchID uint64, page, size int) (map[string]any, error) {
	var trackers []models.AccountPositionTracker
	var total int64
	q := s.Repos.DB.Model(&models.AccountPositionTracker{}).Where("organization_id = ? AND branch_id = ?", organizationID, branchID)
	q.Count(&total)
	q.Order("transaction_timestamp desc").Offset((page - 1) * size).Limit(size).Find(&trackers)
	content := make([]map[string]any, 0, len(trackers))
	for _, t := range trackers {
		content = append(content, map[string]any{
			"transactionCategory": t.TransactionCategory,
			"transactionType":     t.TransactionType,
			"amount":              t.Amount,
			"description":         t.Description,
			"transactionTimestamp": t.TransactionTimestamp,
			"paymentMode":         t.PaymentMode,
		})
	}
	return map[string]any{
		"content": content, "totalElements": total, "size": size, "number": page - 1, "numberOfElements": len(content),
		"totalPages": int((total + int64(size) - 1) / int64(size)), "first": page == 1, "last": int64(page*size) >= total, "empty": len(content) == 0,
	}, nil
}

func (s Services) GetExpenseSummary(organizationID, branchID uint64) (map[string]any, error) {
	var account models.AccountPosition
	if err := s.Repos.DB.Where("organization_id = ? AND branch_id = ?", organizationID, branchID).First(&account).Error; err != nil {
		return nil, err
	}
	reconciled, credit, debit, err := s.reconcileAccountPosition(account)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"openingBalance": reconciled.OpeningBalance, "currentBalance": reconciled.CurrentBalance,
		"dailyTotalCredit": credit, "dailyTotalDebit": debit,
	}, nil
}

func (s Services) CreateUser(req UserRequest) (map[string]any, error) {
	var (
		role         models.Role
		organization models.Organization
		branch       models.Branch
	)

	if err := s.Repos.DB.First(&role, req.RoleID).Error; err != nil {
		return nil, fmt.Errorf("Failed to create user")
	}
	if err := s.Repos.DB.First(&organization, req.OrganizationID).Error; err != nil {
		return nil, fmt.Errorf("Failed to create user")
	}
	if req.BranchID == nil {
		return nil, fmt.Errorf("Failed to create user")
	}
	if err := s.Repos.DB.First(&branch, *req.BranchID).Error; err != nil {
		return nil, fmt.Errorf("Failed to create user")
	}

	user := models.User{
		FullName:       req.FullName,
		Email:          req.Email,
		MobileNumber:   req.MobileNumber,
		Address:        req.Address,
		RoleID:         req.RoleID,
		OrganizationID: req.OrganizationID,
		BranchID:       req.BranchID,
		AuditableColumns: models.AuditableColumns{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			CreatedBy: 1,
		},
	}
	if err := s.Repos.DB.Create(&user).Error; err != nil {
		return nil, fmt.Errorf("Failed to create user")
	}
	return map[string]any{
		"id":               user.ID,
		"fullName":         user.FullName,
		"email":            user.Email,
		"mobileNumber":     user.MobileNumber,
		"address":          user.Address,
		"roleName":         role.RoleName,
		"organizationName": organization.Name,
		"branchName":       branch.Name,
		"createdAt":        user.CreatedAt,
		"updatedAt":        user.UpdatedAt,
	}, nil
}

func (s Services) GetLoanSummaries(branchID, organizationID *uint64, page, size int, closed bool) (map[string]any, error) {
	var (
		loans []models.Loan
		total int64
	)

	query := s.Repos.DB.Preload("Borrower").Preload("Guarantor").Preload("Vehicle").Where("is_deleted = false")
	if closed {
		query = query.Where("loan_status IN ?", []string{"CLOSED", "PRE_CLOSE"})
	} else {
		query = query.Where("loan_status NOT IN ?", []string{"CLOSED", "PRE_CLOSE"})
	}
	if branchID != nil && *branchID != 0 {
		query = query.Where("branch_id = ?", *branchID)
	} else if organizationID != nil && *organizationID != 0 {
		query = query.Where("organization_id = ?", *organizationID)
	}

	if err := query.Model(&models.Loan{}).Count(&total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("created_at desc").Offset((page - 1) * size).Limit(size).Find(&loans).Error; err != nil {
		return nil, err
	}

	content := make([]map[string]any, 0, len(loans))
	for _, loan := range loans {
		var installments []models.Installment
		if err := s.Repos.DB.Where("loan_id = ? AND is_deleted = false", loan.ID).Find(&installments).Error; err != nil {
			return nil, err
		}
		metrics := summarizeInstallments(installments)
		content = append(content, map[string]any{
			"loanId":             loan.ID,
			"loanAmount":         loan.LoanAmount,
			"documentCharges":    loan.DocumentCharges,
			"commission":         loan.Commission,
			"numberOfInstallments": loan.NumberOfInstallments,
			"installmentStartDate": formatDateOnly(loan.InstallmentDueDate),
			"hpNumber":             loan.HPNumber,
			"loanRecipit":          loan.LoanRecipit,
			"borrowerName":         loan.Borrower.Name,
			"borrowerMobile":       loan.Borrower.PrimaryMobile,
			"guarantorName":        loan.Guarantor.Name,
			"guarantorMobile":      loan.Guarantor.Mobile,
			"vehicleNumber":        loan.Vehicle.VehicleNumber,
			"makeModel":            loan.Vehicle.MakeModel,
			"isFullyPaid":          metrics.allPaid,
			"isOverdue30Days":      loanSummaryOverdue30Days(closed, installments),
			"loanStatus":           loan.LoanStatus,
			"riskLevel":            s.calculateLoanRisk(loan, installments),
			"maxOverdueDays":       metrics.maxOverdueDays,
			"totalOverdueAmount":   metrics.totalOverdueAmount,
			"interestRate":         loan.InterestRate,
			"interestType":         loan.InterestType,
			"overduePercentage":    loan.OverduePercentage,
			"penaltyFixedAmount":   loan.PenaltyFixedAmount,
		})
	}

	return loanPageResponse(content, page-1, size, total), nil
}

func (s Services) SearchLoans(search string, page, size int) (map[string]any, error) {
	search = strings.TrimSpace(search)
	if len(search) < 3 {
		return nil, HTTPError{Status: http.StatusBadRequest, Message: "Search term must be at least 3 characters"}
	}

	var (
		loans []models.Loan
		total int64
	)

	prefix := search + "%"
	query := s.Repos.DB.Model(&models.Loan{}).
		Joins("LEFT JOIN borrower b ON b.id = loans.borrower_id").
		Joins("LEFT JOIN guarantor g ON g.id = loans.guarantor_id").
		Joins("LEFT JOIN vehicles v ON v.id = loans.vehicle_id").
		Where(`loans.hp_number LIKE ? OR b.name LIKE ? OR b.primary_mobile LIKE ? OR g.name LIKE ? OR g.mobile LIKE ? OR v.vehicle_number LIKE ? OR v.make_model LIKE ?`,
			prefix, prefix, prefix, prefix, prefix, prefix, prefix)

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	if err := query.
		Preload("Borrower").
		Preload("Guarantor").
		Preload("Vehicle").
		Order("loans.created_at desc").
		Offset((page - 1) * size).
		Limit(size).
		Find(&loans).Error; err != nil {
		return nil, err
	}

	content := make([]map[string]any, 0, len(loans))
	for _, loan := range loans {
		var installments []models.Installment
		if err := s.Repos.DB.Where("loan_id = ?", loan.ID).Find(&installments).Error; err != nil {
			return nil, err
		}
		metrics := summarizeInstallments(installments)
		content = append(content, map[string]any{
			"loanId":               loan.ID,
			"loanAmount":           loan.LoanAmount,
			"documentCharges":      loan.DocumentCharges,
			"commission":           loan.Commission,
			"numberOfInstallments": loan.NumberOfInstallments,
			"installmentStartDate": formatDateOnly(loan.InstallmentDueDate),
			"hpNumber":             loan.HPNumber,
			"loanRecipit":          loan.LoanRecipit,
			"borrowerName":         blankIfNil(loan.Borrower.Name),
			"borrowerMobile":       blankIfNil(loan.Borrower.PrimaryMobile),
			"guarantorName":        blankIfNil(loan.Guarantor.Name),
			"guarantorMobile":      blankIfNil(loan.Guarantor.Mobile),
			"vehicleNumber":        blankIfNil(loan.Vehicle.VehicleNumber),
			"makeModel":            blankIfNil(loan.Vehicle.MakeModel),
			"isFullyPaid":          loan.LoanStatus == "CLOSED",
			"isOverdue30Days":      loanSearchOverdue30Days(loan, installments),
			"loanStatus":           loan.LoanStatus,
			"riskLevel":            s.calculateLoanRisk(loan, installments),
			"maxOverdueDays":       metrics.maxOverdueDays,
			"totalOverdueAmount":   metrics.totalOverdueAmount,
			"interestRate":         loan.InterestRate,
			"interestType":         loan.InterestType,
			"overduePercentage":    loan.OverduePercentage,
			"penaltyFixedAmount":   loan.PenaltyFixedAmount,
		})
	}

	return loanPageResponse(content, page-1, size, total), nil
}

func (s Services) GetLoanDetail(loanID uint64) (map[string]any, error) {
	var loan models.Loan
	if err := s.Repos.DB.Preload("Borrower").Preload("Guarantor").Preload("Vehicle").
		Where("id = ? AND is_deleted = false", loanID).
		First(&loan).Error; err != nil {
		return nil, HTTPError{Status: http.StatusNotFound, Message: "Loan not found"}
	}

	var installments []models.Installment
	if err := s.Repos.DB.Where("loan_id = ? AND is_deleted = false", loan.ID).Order("installment_number asc").Find(&installments).Error; err != nil {
		return nil, err
	}

	var paymentRows []models.PaymentHistory
	if err := s.Repos.DB.Where("loan_id = ? AND (is_deleted = false OR is_deleted IS NULL)", loan.ID).Order("created_at asc").Find(&paymentRows).Error; err != nil {
		return nil, err
	}
	paymentsByInstallment := make(map[uint64][]map[string]any)
	overallPaidAmount := decimal.Zero
	for _, payment := range paymentRows {
		overallPaidAmount = overallPaidAmount.Add(payment.PaidAmount).Add(payment.FineAmount)
		paymentsByInstallment[payment.InstallmentID] = append(paymentsByInstallment[payment.InstallmentID], map[string]any{
			"paidAmount":         payment.PaidAmount,
			"paidDate":           formatDateOnly(payment.PaidDate),
			"fineAmount":         payment.FineAmount,
			"paymentMode":        payment.PaymentMode,
			"paymentReference":   payment.PaymentReference,
			"installmentRecipit": payment.InstallmentRecipit,
		})
	}

	overallDueAmount := decimal.Zero
	installmentDTOs := make([]map[string]any, 0, len(installments))
	for _, inst := range installments {
		remaining := inst.AmountDue.Add(inst.PenaltyAmount).Sub(inst.AmountPaid)
		overallDueAmount = overallDueAmount.Add(remaining)
		installmentDTOs = append(installmentDTOs, map[string]any{
			"installmentId":    inst.ID,
			"installmentNumber": inst.InstallmentNumber,
			"dueDate":           formatDateOnly(inst.DueDate),
			"amountDue":         inst.AmountDue,
			"amountPaid":        inst.AmountPaid,
			"isPaid":            inst.IsPaid,
			"paidDate":          formatOptionalDate(inst.PaidDate),
			"paymentReference":  inst.PaymentReference,
			"amountRemaining":   remaining,
			"paymentHistory":    paymentsByInstallment[inst.ID],
			"principalAmount":   inst.PrincipalAmount,
			"interestAmount":    inst.InterestAmount,
			"penaltyAmount":     inst.PenaltyAmount,
			"overdueDays":       inst.OverdueDays,
			"isOverdue":         inst.OverdueDays > 0,
			"status":            inst.Status,
		})
	}

	var statusHistory []models.LoanStatusHistory
	if err := s.Repos.DB.Where("loan_id = ?", loan.ID).Order("status_date desc").Find(&statusHistory).Error; err != nil {
		return nil, err
	}
	statusDTOs := make([]map[string]any, 0, len(statusHistory))
	for _, history := range statusHistory {
		item := map[string]any{
			"id":               history.ID,
			"status":           history.LoanStatus,
			"statusDate":       history.StatusDate,
			"remarks":          history.Remarks,
			"changedBy":        history.ChangedBy,
			"requiresApproval": history.RequiresApproval,
			"approvalStatus":   history.ApprovalStatus,
			"approvedBy":       history.ApprovedBy,
			"approvedDate":     history.ApprovedDate,
			"approvalRemarks":  history.ApprovalRemarks,
		}

		var preclosure models.PreclosureDetails
		if err := s.Repos.DB.Where("history_id = ?", history.ID).First(&preclosure).Error; err == nil {
			item["dueAmountPaying"] = preclosure.DueAmountPaying
			item["preClosureCharges"] = preclosure.PreclosureCharges
			item["totalPayable"] = preclosure.TotalPayable
			item["paidDate"] = formatOptionalDate(preclosure.PaidDate)
			item["paymentMode"] = preclosure.PaymentMode
			item["paymentReference"] = preclosure.PaymentReference
			item["paymentReceipt"] = preclosure.PaymentReceipt
		}

		var cease models.CeaseVehicleDetails
		if err := s.Repos.DB.Where("history_id = ?", history.ID).First(&cease).Error; err == nil {
			item["ceasingDate"] = formatOptionalDate(cease.CeasingDate)
			item["ceasingPersonName"] = cease.CeasingPersonName
			item["ceasingCharges"] = cease.CeasingCharges
			item["vehiclePlaceAddress"] = cease.VehiclePlaceAddress
		}

		var auction models.AuctionDetails
		if err := s.Repos.DB.Where("history_id = ?", history.ID).First(&auction).Error; err == nil {
			item["auctionDate"] = formatOptionalDate(auction.AuctionDate)
			item["buyerName"] = auction.BuyerName
			item["buyerMobileNumber"] = auction.BuyerMobileNumber
			item["auctionAmount"] = auction.AuctionAmount
		}
		statusDTOs = append(statusDTOs, item)
	}

	if loan.LoanStatus == "PRE_CLOSE" && len(statusHistory) > 0 {
		for _, history := range statusHistory {
			if history.LoanStatus != "PRE_CLOSE" {
				continue
			}
			var preclosure models.PreclosureDetails
			if err := s.Repos.DB.Where("history_id = ?", history.ID).First(&preclosure).Error; err == nil {
				overallPaidAmount = overallPaidAmount.Add(preclosure.DueAmountPaying).Add(preclosure.PreclosureCharges)
				overallDueAmount = decimal.Zero
				break
			}
		}
	}

	return map[string]any{
		"loanId":               loan.ID,
		"loanAmount":           loan.LoanAmount,
		"documentCharges":      loan.DocumentCharges,
		"commission":           loan.Commission,
		"numberOfInstallments": loan.NumberOfInstallments,
		"installmentStartDate": formatDateOnly(loan.InstallmentDueDate),
		"referredByType":       loan.ReferredByType,
		"referredById":         loan.ReferredByID,
		"referredByName":       s.getReferrerName(loan.ReferredByType, loan.ReferredByID),
		"status":               loan.LoanStatus,
		"hpNumber":             loan.HPNumber,
		"loanRecipit":          loan.LoanRecipit,
		"totalInterestAmount":  loan.TotalInterestAmount,
		"interestRate":         loan.InterestRate,
		"interestType":         loan.InterestType,
		"overduePercentage":    loan.OverduePercentage,
		"penaltyFixedAmount":   loan.PenaltyFixedAmount,
		"riskLevel":            s.calculateLoanRisk(loan, installments),
		"overallPaidAmount":    overallPaidAmount,
		"overallDueAmount":     overallDueAmount,
		"borrower": map[string]any{
			"name":            loan.Borrower.Name,
			"primaryMobile":   loan.Borrower.PrimaryMobile,
			"secondaryMobile": loan.Borrower.SecondaryMobile,
			"address":         loan.Borrower.Address,
			"photo":           loan.Borrower.Photo,
			"idProof":         loan.Borrower.IDProof,
		},
		"guarantor": map[string]any{
			"name":            loan.Guarantor.Name,
			"mobile":          loan.Guarantor.Mobile,
			"secondaryMobile": loan.Guarantor.SecondaryMobile,
			"address":         loan.Guarantor.Address,
			"photo":           loan.Guarantor.Photo,
			"idProof":         loan.Guarantor.IDProof,
		},
		"vehicle": map[string]any{
			"vehicleNumber": loan.Vehicle.VehicleNumber,
			"makeModel":     loan.Vehicle.MakeModel,
			"chassisNumber": loan.Vehicle.ChassisNumber,
			"engineNumber":  loan.Vehicle.EngineNumber,
			"policeFine":    loan.Vehicle.PoliceFine,
		},
		"installments": installmentDTOs,
		"statusHistory": statusDTOs,
	}, nil
}

func (s Services) SoftDeleteLoan(loanID uint64) error {
	return s.Repos.DB.Transaction(func(tx *gorm.DB) error {
		var loan models.Loan
		if err := tx.Where("id = ? AND is_deleted = false", loanID).First(&loan).Error; err != nil {
			return HTTPError{Status: http.StatusNotFound, Message: fmt.Sprintf("Loan not found with ID: %d", loanID)}
		}

		var paymentRows []models.PaymentHistory
		if err := tx.Where("loan_id = ? AND (is_deleted = false OR is_deleted IS NULL)", loanID).Find(&paymentRows).Error; err != nil {
			return err
		}
		totalPaid := decimal.Zero
		for _, payment := range paymentRows {
			totalPaid = totalPaid.Add(payment.PaidAmount).Add(payment.FineAmount)
		}
		if totalPaid.GreaterThan(decimal.Zero) {
			return HTTPError{Status: http.StatusBadRequest, Message: "Cannot delete a loan that already has payments"}
		}

		if err := tx.Model(&models.Installment{}).Where("loan_id = ? AND is_deleted = false", loanID).Updates(map[string]any{
			"is_deleted": true,
			"updated_by": 1,
		}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.PaymentHistory{}).Where("loan_id = ?", loanID).Update("is_deleted", true).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Loan{}).Where("id = ?", loanID).Updates(map[string]any{
			"is_deleted": true,
			"updated_by": 1,
		}).Error; err != nil {
			return err
		}
		return nil
	})
}

func (s Services) ChangeLoanStatus(loanID uint64, req ChangeLoanStatusRequest) (map[string]any, error) {
	var out map[string]any
	err := s.Repos.DB.Transaction(func(tx *gorm.DB) error {
		var loan models.Loan
		if err := tx.First(&loan, loanID).Error; err != nil {
			return HTTPError{Status: http.StatusNotFound, Message: fmt.Sprintf("Loan not found with ID: %d", loanID)}
		}
		previousStatus := loan.LoanStatus
		history := models.LoanStatusHistory{
			LoanID: loan.ID, LoanStatus: req.NewStatus, StatusDate: time.Now(), Remarks: req.Remarks, ChangedBy: 1,
			RequiresApproval: req.RequiresApproval, ApprovalStatus: "APPROVED",
			AuditableColumns: models.AuditableColumns{CreatedAt: time.Now(), UpdatedAt: time.Now()},
		}
		if req.RequiresApproval {
			history.ApprovalStatus = "PENDING"
		} else {
			loan.LoanStatus = req.NewStatus
			if err := tx.Save(&loan).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(&history).Error; err != nil {
			return err
		}
		if req.NewStatus == "PRE_CLOSE" {
			paidDate, _ := parseDate(req.PaidDate)
			if err := tx.Create(&models.PreclosureDetails{
				ID: history.ID, HistoryID: history.ID, DueAmountPaying: req.DueAmountPaying, PreclosureCharges: req.PreClosureCharges,
				TotalPayable: req.TotalPayable, PaidDate: &paidDate, PaymentMode: req.PaymentMode,
				PaymentReference: req.PaymentReference, PaymentReceipt: req.PaymentReceipt,
			}).Error; err != nil {
				return err
			}
		}
		if req.NewStatus == "CEASED" {
			ceasingDate, _ := parseDate(req.CeasingDate)
			if err := tx.Create(&models.CeaseVehicleDetails{
				ID: history.ID, HistoryID: history.ID, CeasingDate: &ceasingDate, CeasingPersonName: req.CeasingPersonName,
				CeasingCharges: req.CeasingCharges, VehiclePlaceAddress: req.VehiclePlaceAddress,
			}).Error; err != nil {
				return err
			}
		}
		if req.NewStatus == "AUCTION" {
			auctionDate, _ := parseDate(req.AuctionDate)
			if err := tx.Create(&models.AuctionDetails{
				ID: history.ID, HistoryID: history.ID, AuctionDate: &auctionDate, BuyerName: req.BuyerName,
				BuyerMobileNumber: req.BuyerMobileNumber, AuctionAmount: req.AuctionAmount,
			}).Error; err != nil {
				return err
			}
		}
		out = map[string]any{
			"loanId": loan.ID, "previousStatus": previousStatus, "newStatus": req.NewStatus,
			"approvalStatus": history.ApprovalStatus, "message": "Status change recorded successfully",
		}
		return nil
	})
	return out, err
}

func (s Services) GenerateDailyReports(at time.Time, sendMail bool) (map[string]any, error) {
	loc := s.reportLocation()
	at = at.In(loc)
	start := time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, loc)
	end := start
	reportDate := start.Format("2006-01-02")
	files, err := s.generateReports(start, end)
	if err != nil {
		return nil, err
	}
	if sendMail {
		_ = s.sendReportMail("Daily Loan / Cash Transaction Report - "+reportDate, files)
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, file.FileName)
	}
	return map[string]any{
			"reportDate": reportDate,
		"reportCount": len(files),
		"attachmentNames": names,
		"message": "Daily report generated and mail triggered",
	}, nil
}

func (s Services) GenerateMonthlyReports(at time.Time, sendMail bool) (map[string]any, error) {
	loc := s.reportLocation()
	at = at.In(loc)
	start := time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 1, -1)
	files, err := s.generateReports(start, end)
	if err != nil {
		return nil, err
	}
	if sendMail {
		_ = s.sendReportMail("Monthly Loan / Cash Transaction Report - "+start.Format("2006-01"), files)
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, file.FileName)
	}
	return map[string]any{
		"startDate": start.Format("2006-01-02"),
		"endDate": end.Format("2006-01-02"),
		"reportCount": len(files),
		"attachmentNames": names,
		"message": "Monthly report generated and mail triggered",
	}, nil
}

func (s Services) reportLocation() *time.Location {
	if loc, err := time.LoadLocation(s.Config.AppTimezone); err == nil {
		return loc
	}
	return time.Local
}

func (s Services) ArchiveAccountPositions() error {
	var accounts []models.AccountPosition
	if err := s.Repos.DB.Find(&accounts).Error; err != nil {
		return err
	}
	today := time.Now()
	historyRows := make([]models.AccountPositionHistory, 0, len(accounts))
	for _, account := range accounts {
		historyRows = append(historyRows, models.AccountPositionHistory{
			AccountPositionID: account.ID,
			OrganizationID:    account.OrganizationID,
			BranchID:          account.BranchID,
			AccountNumber:     account.AccountNumber,
			RecordDate:        today,
			OpeningBalanceEOD: account.OpeningBalance,
			ClosingBalanceEOD: account.CurrentBalance,
			DailyTotalDebit:   account.DailyTotalDebit,
			DailyTotalCredit:  account.DailyTotalCredit,
		})
	}
	if len(historyRows) == 0 {
		return nil
	}
	return s.Repos.DB.Create(&historyRows).Error
}

func (s Services) generateReports(start, end time.Time) ([]reportAttachment, error) {
	var accounts []models.AccountPosition
	if err := s.Repos.DB.Find(&accounts).Error; err != nil {
		return nil, err
	}
	files := make([]reportAttachment, 0, len(accounts))
	isMonthly := start.Format("2006-01-02") != end.Format("2006-01-02")
	for _, account := range accounts {
		context, err := s.buildReportContext(account, start, end, isMonthly)
		if err != nil {
			return nil, err
		}
		pdfBytes, err := buildReportPDF(context)
		if err != nil {
			return nil, err
		}
		files = append(files, reportAttachment{FileName: context.FileName, Bytes: pdfBytes})
	}
	return files, nil
}

func (s Services) buildReportContext(account models.AccountPosition, start, end time.Time, isMonthly bool) (reportPDFContext, error) {
	reconciled, _, _, err := s.reconcileAccountPosition(account)
	if err == nil {
		account = reconciled
	}
	var branch models.Branch
	_ = s.Repos.DB.First(&branch, account.BranchID).Error

	var organization models.Organization
	_ = s.Repos.DB.First(&organization, account.OrganizationID).Error

	var loans []models.Loan
	if err := s.Repos.DB.
		Preload("Borrower").
		Where("organization_id = ? AND branch_id = ? AND is_deleted = false", account.OrganizationID, account.BranchID).
		Find(&loans).Error; err != nil {
		return reportPDFContext{}, err
	}

	loanByID := make(map[uint64]models.Loan, len(loans))
	loanIDs := make([]uint64, 0, len(loans))
	for _, loan := range loans {
		loanByID[loan.ID] = loan
		loanIDs = append(loanIDs, loan.ID)
	}

	payments := make([]models.PaymentHistory, 0)
	installmentByID := map[uint64]models.Installment{}
	if len(loanIDs) > 0 {
		db := s.Repos.DB.Where("loan_id IN ? AND is_deleted = false AND paid_date >= ? AND paid_date <= ?", loanIDs, start, end).Order("created_at asc")
		if err := db.Find(&payments).Error; err != nil {
			return reportPDFContext{}, err
		}

		installmentIDs := make([]uint64, 0, len(payments))
		for _, payment := range payments {
			installmentIDs = append(installmentIDs, payment.InstallmentID)
		}
		if len(installmentIDs) > 0 {
			var installments []models.Installment
			if err := s.Repos.DB.Where("id IN ?", installmentIDs).Find(&installments).Error; err != nil {
				return reportPDFContext{}, err
			}
			for _, inst := range installments {
				installmentByID[inst.ID] = inst
			}
		}
	}

	var trackers []models.AccountPositionTracker
	rangeEnd := end
	if start.Format("2006-01-02") == end.Format("2006-01-02") {
		rangeEnd = end.Add(24*time.Hour - time.Nanosecond)
	}
	if err := s.Repos.DB.
		Where("organization_id = ? AND branch_id = ? AND transaction_timestamp >= ? AND transaction_timestamp <= ?", account.OrganizationID, account.BranchID, start, rangeEnd).
		Order("transaction_timestamp asc").
		Find(&trackers).Error; err != nil {
		return reportPDFContext{}, err
	}

	openingBalance := account.OpeningBalance
	var priorTrackers []models.AccountPositionTracker
	if err := s.Repos.DB.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)}).
		Where("organization_id = ? AND branch_id = ? AND transaction_timestamp < ?", account.OrganizationID, account.BranchID, start).
		Order("transaction_timestamp asc, id asc").
		Find(&priorTrackers).Error; err == nil {
		openingBalance = account.OpeningBalance
		for _, tracker := range priorTrackers {
			if tracker.TransactionCategory == 1 {
				openingBalance = openingBalance.Add(tracker.Amount)
			} else {
				openingBalance = openingBalance.Sub(tracker.Amount)
			}
		}
	}

	ctx := reportPDFContext{
		IsMonthly:         isMonthly,
		Title:             chooseString(map[bool]string{true: "Monthly Loan / Cash Transaction Report", false: "Daily Loan / Cash Transaction Report"}[isMonthly], "Daily Loan / Cash Transaction Report"),
		BranchName:        chooseString(branch.Name, fmt.Sprintf("Branch %d", account.BranchID)),
		OrganizationName:  chooseString(organization.Name, fmt.Sprintf("Organization %d", account.OrganizationID)),
		PeriodStart:       start,
		PeriodEnd:         end,
		GeneratedAt:       time.Now(),
		OpeningBalance:    openingBalance,
		CreditModeTotals:  map[string]decimal.Decimal{},
		DebitModeTotals:   map[string]decimal.Decimal{},
		Exceptions:        []string{},
	}

	for _, payment := range payments {
		loan := loanByID[payment.LoanID]
		inst := installmentByID[payment.InstallmentID]
		principalPart := proportionalDecimal(payment.PaidAmount, inst.PrincipalAmount, inst.AmountDue)
		interestPart := payment.PaidAmount.Sub(principalPart)
		if interestPart.LessThan(decimal.Zero) {
			interestPart = decimal.Zero
		}

		ctx.TotalPrincipalCredited = ctx.TotalPrincipalCredited.Add(principalPart)
		ctx.TotalInterest = ctx.TotalInterest.Add(interestPart)
		ctx.CreditTransactionCount++
		ctx.LoanEntries++
		ctx.DueReceivedCount++
		ctx.CreditModeTotals[normalizePaymentMode(payment.PaymentMode)] = ctx.CreditModeTotals[normalizePaymentMode(payment.PaymentMode)].Add(payment.PaidAmount.Add(payment.FineAmount))

		ctx.Rows = append(ctx.Rows, reportTransactionRow{
			Timestamp:       payment.CreatedAt,
			CustomerName:    borrowerDisplayName(loan),
			HPNumber:        hpNumberDisplay(loan),
			TransactionType: "Loan Collection - " + paymentStatusLabel(inst.PaymentStatus),
			CreditAmount:    principalPart,
			InterestAmount:  interestPart,
			DebitAmount:     decimal.Zero,
			Mode:            normalizePaymentMode(payment.PaymentMode),
			Remarks:         buildPaymentRemarks(payment, inst.PaymentStatus),
		})

		if payment.FineAmount.GreaterThan(decimal.Zero) {
			ctx.FineTotal = ctx.FineTotal.Add(payment.FineAmount)
			ctx.CreditTransactionCount++
			ctx.PoliceFineCount++
			ctx.Rows = append(ctx.Rows, reportTransactionRow{
				Timestamp:       payment.CreatedAt,
				CustomerName:    borrowerDisplayName(loan),
				HPNumber:        hpNumberDisplay(loan),
				TransactionType: "Police Fine Collection",
				CreditAmount:    payment.FineAmount,
				InterestAmount:  decimal.Zero,
				DebitAmount:     decimal.Zero,
				Mode:            normalizePaymentMode(payment.PaymentMode),
				Remarks:         chooseString(payment.PaymentReference, "Fine collected"),
			})
		}
	}

	for _, tracker := range trackers {
		if strings.EqualFold(tracker.TransactionType, "CREDIT_LOAN_INSTALLMENT") {
			continue
		}
		loan := models.Loan{}
		if tracker.LoanID != nil {
			loan = loanByID[*tracker.LoanID]
		}
		amount := tracker.Amount
		isDebit := strings.HasPrefix(strings.ToUpper(tracker.TransactionType), "DEBIT")
		mode := normalizePaymentMode(tracker.PaymentMode)
		if isDebit {
			ctx.TotalDebited = ctx.TotalDebited.Add(amount)
			ctx.DebitTransactionCount++
			ctx.DebitModeTotals[mode] = ctx.DebitModeTotals[mode].Add(amount)
		} else {
			ctx.TotalPrincipalCredited = ctx.TotalPrincipalCredited.Add(amount)
			ctx.CreditTransactionCount++
			ctx.CreditModeTotals[mode] = ctx.CreditModeTotals[mode].Add(amount)
		}
		if tracker.LoanID != nil {
			ctx.LoanEntries++
		}
		switch strings.ToUpper(tracker.TransactionType) {
		case "DEBIT_LOAN_CREATION":
			ctx.LoanDisbursementCount++
		case "DEBIT_EXPENSES":
			ctx.ExpenseCount++
		case "CREDIT_DOCUMENT_CHARGES":
			ctx.DocumentChargeCount++
		case "CREDIT_CAPITIAL_AMOUNT":
			ctx.CapitalCreditCount++
		case "DEBIT_MANUAL_ADJUSTMENT":
			ctx.ManualAdjustmentCount++
		case "DEBIT_LOAN_COMMISSION":
			ctx.LoanCommissionCount++
		case "DEBIT_CEASE_CHARGES":
			ctx.CeaseChargeCount++
		case "CREDIT_AUCTION_AMOUNT":
			ctx.AuctionAmountCount++
		case "CREDIT_INTEREST":
			ctx.InterestCreditCount++
		case "CREDIT_POLICE_FINE":
			ctx.PoliceFineCount++
		}
		ctx.Rows = append(ctx.Rows, reportTransactionRow{
			Timestamp:       tracker.TransactionTimestamp,
			CustomerName:    chooseString(borrowerDisplayName(loan), ctx.BranchName),
			HPNumber:        hpNumberDisplay(loan),
			TransactionType: prettifyTrackerType(tracker.TransactionType),
			CreditAmount:    chooseDecimalValue(!isDebit, amount),
			InterestAmount:  decimal.Zero,
			DebitAmount:     chooseDecimalValue(isDebit, amount),
			Mode:            mode,
			Remarks:         chooseString(tracker.Description, "-"),
		})
	}

	sort.Slice(ctx.Rows, func(i, j int) bool { return ctx.Rows[i].Timestamp.Before(ctx.Rows[j].Timestamp) })
	ctx.TotalCredited = ctx.TotalPrincipalCredited.Add(ctx.FineTotal)
	ctx.NetChange = ctx.TotalCredited.Add(ctx.TotalInterest).Sub(ctx.TotalDebited)
	ctx.ClosingBalance = ctx.OpeningBalance.Add(ctx.NetChange)
	ctx.TotalCashInflow = ctx.TotalCredited.Add(ctx.TotalInterest)
	ctx.TotalCashOutflow = ctx.TotalDebited
	ctx.FileName = buildReportFileName(account, start, isMonthly)
	return ctx, nil
}

func (s Services) sendReportMail(subject string, attachments []reportAttachment) error {
	if s.Config.MailUsername == "" || s.Config.MailPassword == "" || s.Config.DailyReportReceiver == "" || s.Config.DailyReportSender == "" {
		return nil
	}
	boundary := fmt.Sprintf("f46d043c813270fc6b04c2d223da-%d", time.Now().UnixNano())
	var body bytes.Buffer
	body.WriteString("From: " + s.Config.DailyReportSender + "\r\n")
	body.WriteString("To: " + s.Config.DailyReportReceiver + "\r\n")
	body.WriteString("Subject: " + subject + "\r\n")
	body.WriteString("MIME-Version: 1.0\r\n")
	body.WriteString("Content-Type: multipart/mixed; boundary=" + boundary + "\r\n\r\n")
	body.WriteString("--" + boundary + "\r\n")
	body.WriteString("Content-Type: text/plain; charset=utf-8\r\n\r\n")
	body.WriteString("Please find the attached report files.\r\n")
	for _, file := range attachments {
		body.WriteString("--" + boundary + "\r\n")
		body.WriteString("Content-Type: application/pdf; name=\"" + file.FileName + "\"\r\n")
		body.WriteString("Content-Transfer-Encoding: base64\r\n")
		body.WriteString("Content-Disposition: attachment; filename=\"" + file.FileName + "\"\r\n\r\n")
		encoded := base64.StdEncoding.EncodeToString(file.Bytes)
		for len(encoded) > 76 {
			body.WriteString(encoded[:76] + "\r\n")
			encoded = encoded[76:]
		}
		body.WriteString(encoded + "\r\n")
	}
	body.WriteString("--" + boundary + "--")
	addr := s.Config.MailHost + ":" + s.Config.MailPort
	auth := smtp.PlainAuth("", s.Config.MailUsername, s.Config.MailPassword, s.Config.MailHost)
	return smtp.SendMail(addr, auth, s.Config.DailyReportSender, []string{s.Config.DailyReportReceiver}, body.Bytes())
}

func (s Services) applyMovementTx(tx *gorm.DB, organizationID, branchID uint64, transactionType, sourceType, sourceID string, amount decimal.Decimal, loanID *uint64, description, paymentMode string, isDebit bool, ts time.Time) (models.AccountPositionTracker, error) {
	if !amount.GreaterThan(decimal.Zero) {
		return models.AccountPositionTracker{}, HTTPError{Status: http.StatusBadRequest, Message: "Amount must be greater than zero"}
	}
	var existing models.AccountPositionTracker
	if err := tx.Where("source_type = ? AND source_id = ?", sourceType, sourceID).First(&existing).Error; err == nil {
		return existing, nil
	}
	var account models.AccountPosition
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("organization_id = ? AND branch_id = ?", organizationID, branchID).First(&account).Error; err != nil {
		return models.AccountPositionTracker{}, err
	}
	prev := account.CurrentBalance
	next := prev.Add(amount)
	category := int8(1)
	if isDebit {
		next = prev.Sub(amount)
		category = 0
		if next.LessThan(decimal.Zero) {
			return models.AccountPositionTracker{}, HTTPError{Status: http.StatusBadRequest, Message: "Insufficient balance for debit transaction"}
		}
		account.DailyTotalDebit = account.DailyTotalDebit.Add(amount)
	} else {
		account.DailyTotalCredit = account.DailyTotalCredit.Add(amount)
	}
	account.CurrentBalance = next
	account.LastUpdatedTimestamp = time.Now()
	if err := tx.Save(&account).Error; err != nil {
		return models.AccountPositionTracker{}, err
	}
	tracker := models.AccountPositionTracker{
		TransactionID: fmt.Sprintf("%d", time.Now().UnixNano()), BranchID: branchID, OrganizationID: organizationID,
		AccountNumber: account.AccountNumber, TransactionCategory: category, TransactionType: transactionType, SourceType: sourceType,
		SourceID: sourceID, Amount: amount, TransactionTimestamp: ts, LoanID: loanID, PreviousBalance: prev,
		NewBalance: next, Description: description, PaymentMode: paymentMode, CreatedBy: 1, CreatedAt: time.Now(),
	}
	return tracker, tx.Create(&tracker).Error
}

func (s Services) reconcileAccountPosition(account models.AccountPosition) (models.AccountPosition, decimal.Decimal, decimal.Decimal, error) {
	var trackers []models.AccountPositionTracker
	if err := s.Repos.DB.
		Where("organization_id = ? AND branch_id = ?", account.OrganizationID, account.BranchID).
		Order("transaction_timestamp asc, id asc").
		Find(&trackers).Error; err != nil {
		return account, decimal.Zero, decimal.Zero, err
	}

	current, todayCredit, todayDebit := reconcileTrackerBalances(account.OpeningBalance, trackers, time.Now(), s.reportLocation())

	if !account.CurrentBalance.Equal(current) || !account.DailyTotalCredit.Equal(todayCredit) || !account.DailyTotalDebit.Equal(todayDebit) {
		account.CurrentBalance = current
		account.DailyTotalCredit = todayCredit
		account.DailyTotalDebit = todayDebit
		account.LastUpdatedTimestamp = time.Now()
		_ = s.Repos.DB.Model(&models.AccountPosition{}).
			Where("id = ?", account.ID).
			Updates(map[string]any{
				"current_balance":        current,
				"daily_total_credit":     todayCredit,
				"daily_total_debit":      todayDebit,
				"last_updated_timestamp": account.LastUpdatedTimestamp,
			}).Error
	}

	return account, todayCredit, todayDebit, nil
}

func reconcileTrackerBalances(opening decimal.Decimal, trackers []models.AccountPositionTracker, now time.Time, loc *time.Location) (decimal.Decimal, decimal.Decimal, decimal.Decimal) {
	current := opening
	today := now.In(loc).Format("2006-01-02")
	todayCredit := decimal.Zero
	todayDebit := decimal.Zero
	for _, t := range trackers {
		if t.TransactionCategory == 1 {
			current = current.Add(t.Amount)
			if t.TransactionTimestamp.In(loc).Format("2006-01-02") == today {
				todayCredit = todayCredit.Add(t.Amount)
			}
		} else {
			current = current.Sub(t.Amount)
			if t.TransactionTimestamp.In(loc).Format("2006-01-02") == today {
				todayDebit = todayDebit.Add(t.Amount)
			}
		}
	}
	return current, todayCredit, todayDebit
}

func (s Services) nextHPNumber(tx *gorm.DB) (string, error) {
	prefix := time.Now().Format("20060102")
	var loans []models.Loan
	if err := tx.Where("hp_number LIKE ?", prefix+"%").Find(&loans).Error; err != nil {
		return "", err
	}
	sort.Slice(loans, func(i, j int) bool { return loans[i].HPNumber > loans[j].HPNumber })
	seq := 1
	if len(loans) > 0 && len(loans[0].HPNumber) >= 13 {
		fmt.Sscanf(loans[0].HPNumber[8:], "%d", &seq)
		seq++
	}
	return fmt.Sprintf("%s%05d", prefix, seq), nil
}

func (s Services) calculateInstallmentInterest(interestType string, annualRate, monthlyRate, remainingPrincipal, loanAmount decimal.Decimal, periodStart, periodEnd time.Time, installments int) decimal.Decimal {
	if interestType == "REDUCING" {
		days := int(periodEnd.Sub(periodStart).Hours() / 24)
		return remainingPrincipal.Mul(chooseDecimal(annualRate, monthlyRate.Mul(decimal.NewFromInt(12)))).Mul(decimal.NewFromInt(int64(days))).DivRound(decimal.NewFromInt(36500), 2)
	}
	if installments <= 0 {
		return decimal.Zero
	}
	periodicRate := monthlyRate
	if periodicRate.Equal(decimal.Zero) {
		periodicRate = annualRate.DivRound(decimal.NewFromInt(12), 8)
	}
	totalInterest := loanAmount.Mul(periodicRate).Mul(decimal.NewFromInt(int64(installments))).DivRound(decimal.NewFromInt(100), 2)
	return totalInterest.DivRound(decimal.NewFromInt(int64(installments)), 2)
}

func (s Services) refreshInstallmentState(inst *models.Installment, loan models.Loan) {
	if inst.IsPaid || inst.PaymentStatus == "FULLY_PAID" {
		inst.Status = "PAID"
		inst.OverdueDays = 0
		inst.PenaltyAmount = decimal.Zero
		inst.FineAmount = decimal.Zero
		return
	}
	today := time.Now()
	if today.After(inst.DueDate) {
		days := int(today.Sub(inst.DueDate).Hours() / 24)
		inst.OverdueDays = days
		percentage := inst.AmountDue.Mul(loan.OverduePercentage).DivRound(decimal.NewFromInt(100), 2)
		inst.PenaltyAmount = percentage.Add(loan.PenaltyFixedAmount).Mul(decimal.NewFromInt(int64(days))).Round(2)
		inst.FineAmount = inst.PenaltyAmount
		inst.Status = "OVERDUE"
		return
	}
	inst.OverdueDays = 0
	inst.PenaltyAmount = decimal.Zero
	inst.FineAmount = decimal.Zero
	inst.Status = "PENDING"
}

func parseDate(raw string) (time.Time, error) {
	return time.Parse("2006-01-02", raw)
}

func parseDateTime(raw string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	layouts := []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05"}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid")
}

func parseDateTimeInLocation(raw string, loc *time.Location) (time.Time, error) {
	if raw == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	layouts := []string{"2006-01-02T15:04:05", "2006-01-02 15:04:05"}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, loc); err == nil {
			return t, nil
		}
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.In(loc), nil
	}
	return time.Time{}, fmt.Errorf("invalid")
}

func parseDecimalStringOrZero(raw string) decimal.Decimal {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return decimal.Zero
	}
	value, err := decimal.NewFromString(raw)
	if err != nil {
		return decimal.Zero
	}
	return value
}

func chooseDecimal(primary, fallback decimal.Decimal) decimal.Decimal {
	if !primary.Equal(decimal.Zero) {
		return primary
	}
	return fallback
}

func chooseString(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return primary
	}
	return fallback
}

func derefUint64(v *uint64) uint64 {
	if v == nil {
		return 0
	}
	return *v
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func maxDecimal(a, b decimal.Decimal) decimal.Decimal {
	if a.GreaterThan(b) {
		return a
	}
	return b
}

func buildPaymentSourceID(req InstallmentPaymentRequest) string {
	if strings.TrimSpace(req.PaymentReference) != "" {
		return "payment-ref|" + strings.TrimSpace(req.PaymentReference)
	}
	if strings.TrimSpace(req.InstallmentRecipit) != "" {
		return "payment-receipt|" + strings.TrimSpace(req.InstallmentRecipit)
	}
	return fmt.Sprintf("payment|%d|%d|%s|%s|%s|%s", req.LoanID, req.InstallmentID, req.PaidDate, req.Amount.StringFixed(2), req.FineAmount.StringFixed(2), req.PaymentMode)
}

func buildExpenseSourceID(req ExpenseRequest) string {
	return fmt.Sprintf("expense|%d|%d|%s|%s|%s|%s|%s", req.OrganizationID, req.BranchID, req.TransactionType, req.Amount.StringFixed(2), req.TransactionTimestamp, req.PaymentMode, strings.TrimSpace(req.Description))
}

func loanPageResponse(content []map[string]any, page, size int, total int64) map[string]any {
	totalPages := 0
	if size > 0 {
		totalPages = int((total + int64(size) - 1) / int64(size))
	}
	return map[string]any{
		"content":          content,
		"pageable":         map[string]any{"pageNumber": page, "pageSize": size},
		"totalElements":    total,
		"totalPages":       totalPages,
		"last":             page+1 >= totalPages,
		"size":             size,
		"number":           page,
		"sort":             map[string]any{"sorted": false, "unsorted": true, "empty": true},
		"numberOfElements": len(content),
		"first":            page == 0,
		"empty":            len(content) == 0,
	}
}

type installmentMetrics struct {
	allPaid            bool
	maxOverdueDays     int
	totalOverdueAmount decimal.Decimal
}

func summarizeInstallments(installments []models.Installment) installmentMetrics {
	metrics := installmentMetrics{allPaid: len(installments) > 0, totalOverdueAmount: decimal.Zero}
	if len(installments) == 0 {
		metrics.allPaid = false
	}
	for _, installment := range installments {
		if installment.OverdueDays > metrics.maxOverdueDays {
			metrics.maxOverdueDays = installment.OverdueDays
		}
		if installment.OverdueDays > 0 {
			metrics.totalOverdueAmount = metrics.totalOverdueAmount.Add(installment.AmountDue.Add(installment.PenaltyAmount).Sub(installment.AmountPaid))
		}
		if !installment.IsPaid {
			metrics.allPaid = false
		}
	}
	return metrics
}

func loanSummaryOverdue30Days(closed bool, installments []models.Installment) bool {
	now := time.Now()
	if closed {
		for _, installment := range installments {
			if installment.IsPaid && installment.PaidDate != nil && installment.PaidDate.After(now.AddDate(0, 0, -30)) {
				return false
			}
		}
		return len(installments) > 0
	}
	for _, installment := range installments {
		if !installment.IsPaid && !installment.DueDate.IsZero() && installment.DueDate.Before(now) {
			return true
		}
	}
	return false
}

func loanSearchOverdue30Days(loan models.Loan, installments []models.Installment) bool {
	if loan.InstallmentDueDate.IsZero() {
		return false
	}
	if loan.LoanStatus == "CLOSED" {
		return false
	}
	if !loan.InstallmentDueDate.Before(time.Now().AddDate(0, 0, -30)) {
		return false
	}
	for _, installment := range installments {
		if installment.OverdueDays > 0 || !installment.IsPaid {
			return true
		}
	}
	return false
}

func formatDateOnly(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format("2006-01-02")
}

func formatOptionalDate(value *time.Time) any {
	if value == nil || value.IsZero() {
		return nil
	}
	return value.Format("2006-01-02")
}

func blankIfNil(value string) string {
	return value
}

func (s Services) getReferrerName(referrerType string, referrerID *uint64) string {
	switch strings.ToUpper(strings.TrimSpace(referrerType)) {
	case "AGENT":
		if referrerID == nil {
			return "Unknown User"
		}
		var agent models.Agent
		if err := s.Repos.DB.First(&agent, *referrerID).Error; err == nil && strings.TrimSpace(agent.Name) != "" {
			return agent.Name
		}
		return "Unknown User"
	case "CONSULTANT":
		if referrerID == nil {
			return "Unknown Agent"
		}
		var consultant models.Consultant
		if err := s.Repos.DB.First(&consultant, *referrerID).Error; err == nil && strings.TrimSpace(consultant.Name) != "" {
			return consultant.Name
		}
		return "Unknown Agent"
	case "MECHANIC":
		if referrerID == nil {
			return "Unknown Partner"
		}
		var mechanic models.Mechanic
		if err := s.Repos.DB.First(&mechanic, *referrerID).Error; err == nil && strings.TrimSpace(mechanic.Name) != "" {
			return mechanic.Name
		}
		return "Unknown Partner"
	case "SHOWROOM":
		if referrerID == nil {
			return "Unknown Partner"
		}
		var showroom models.Showroom
		if err := s.Repos.DB.First(&showroom, *referrerID).Error; err == nil && strings.TrimSpace(showroom.Name) != "" {
			return showroom.Name
		}
		return "Unknown Partner"
	case "DIRECT_CUSTOMER", "":
		return "Direct Customer"
	default:
		return "Direct Customer"
	}
}

func buildReportPDF(ctx reportPDFContext) ([]byte, error) {
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(0, 10, ctx.Title, "", 1, "C", false, 0, "")

	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(140, 7, "Branch: "+ctx.BranchName, "", 0, "L", false, 0, "")
	generatedAt := "Generated At: " + ctx.GeneratedAt.Format("02/01/2006 15:04:05")
	if ctx.IsMonthly {
		pdf.CellFormat(130, 7, "Report Period: "+ctx.PeriodStart.Format("02/01/2006")+" - "+ctx.PeriodEnd.Format("02/01/2006"), "", 0, "L", false, 0, "")
	} else {
		pdf.CellFormat(130, 7, "Report Date: "+ctx.PeriodStart.Format("02/01/2006"), "", 0, "L", false, 0, "")
	}
	pdf.CellFormat(0, 7, generatedAt, "", 1, "R", false, 0, "")

	pdf.Ln(2)
	summaryLabels := []string{"Opening Balance", "Total Credited", "Total Debited", "Closing Balance"}
	summaryValues := []string{moneyDecimal(ctx.OpeningBalance), moneyDecimal(ctx.TotalCredited), moneyDecimal(ctx.TotalDebited), moneyDecimal(ctx.ClosingBalance)}
	pdf.SetFont("Arial", "B", 10)
	for i := range summaryLabels {
		pdf.CellFormat(32, 7, summaryLabels[i], "1", 0, "C", false, 0, "")
		pdf.CellFormat(35, 7, summaryValues[i], "1", chooseInt(i == len(summaryLabels)-1, 1, 0), "C", false, 0, "")
	}
	pdf.Ln(4)

	addTwoColumnSection(pdf, "Opening Summary", [][2]string{
		{"Opening Balance", moneyDecimal(ctx.OpeningBalance)},
		{"Total Amount Credited", moneyDecimal(ctx.TotalCredited)},
		{"Total Interest Received", moneyDecimal(ctx.TotalInterest)},
		{"Total Amount Debited", moneyDecimal(ctx.TotalDebited)},
		{"Net Change for the Day", moneyDecimal(ctx.NetChange)},
		{"Closing Balance", moneyDecimal(ctx.ClosingBalance)},
	})

	addTwoColumnSection(pdf, "Daily Totals", [][2]string{
		{"Number of Credit Transactions", fmt.Sprintf("%d", ctx.CreditTransactionCount)},
		{"Number of Debit Transactions", fmt.Sprintf("%d", ctx.DebitTransactionCount)},
		{"Number of Loan Entries", fmt.Sprintf("%d", ctx.LoanEntries)},
		{"Number of Loan Disbursements", fmt.Sprintf("%d", ctx.LoanDisbursementCount)},
		{"Number of Due Received", fmt.Sprintf("%d", ctx.DueReceivedCount)},
		{"Number of Expenses / Debits", fmt.Sprintf("%d", ctx.ExpenseCount)},
		{"Number of Police Fine Entries", fmt.Sprintf("%d", ctx.PoliceFineCount)},
		{"Number of Document Charges Entries", fmt.Sprintf("%d", ctx.DocumentChargeCount)},
		{"Number of Capital Credits", fmt.Sprintf("%d", ctx.CapitalCreditCount)},
		{"Total Principal Credited", moneyDecimal(ctx.TotalPrincipalCredited)},
		{"Total Interest Collected", moneyDecimal(ctx.TotalInterest)},
		{"Total Debited", moneyDecimal(ctx.TotalDebited)},
		{"Total Cash Inflow", moneyDecimal(ctx.TotalCashInflow)},
		{"Total Cash Outflow", moneyDecimal(ctx.TotalCashOutflow)},
	})

	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 8, "Collection by Payment Mode", "", 1, "L", false, 0, "")
	modeWidths := []float64{70, 60, 60}
	modeHeaders := []string{"Mode", "Credit", "Debit"}
	pdf.SetFont("Arial", "B", 10)
	for i, h := range modeHeaders {
		pdf.CellFormat(modeWidths[i], 8, h, "1", 0, "C", false, 0, "")
	}
	pdf.Ln(-1)
	for _, mode := range []string{"CASH", "UPI", "BANK_TRANSFER"} {
		pdf.SetFont("Arial", "", 9)
		label := map[string]string{"CASH": "Cash", "UPI": "UPI", "BANK_TRANSFER": "Bank"}[mode]
		pdf.CellFormat(modeWidths[0], 7, label, "1", 0, "L", false, 0, "")
		pdf.CellFormat(modeWidths[1], 7, moneyDecimal(ctx.CreditModeTotals[mode]), "1", 0, "R", false, 0, "")
		pdf.CellFormat(modeWidths[2], 7, moneyDecimal(ctx.DebitModeTotals[mode]), "1", 1, "R", false, 0, "")
	}

	pdf.Ln(2)
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 8, "Daily Transaction Details", "", 1, "L", false, 0, "")
	headers := []string{"S.No", "Customer / Loan Name", "HP Number", "Transaction Type", "Credit Amount", "Interest Amount", "Debit Amount", "Mode", "Remarks / Description"}
	widths := []float64{12, 44, 26, 35, 26, 26, 26, 20, 58}
	pdf.SetFont("Arial", "B", 9)
	for i, h := range headers {
		pdf.CellFormat(widths[i], 8, h, "1", 0, "C", false, 0, "")
	}
	pdf.Ln(-1)

	pdf.SetFont("Arial", "", 9)
	for i, row := range ctx.Rows {
		transactionType := row.TransactionType
		rowValues := []string{
			fmt.Sprintf("%d", i+1),
			chooseString(row.CustomerName, "-"),
			chooseString(row.HPNumber, "-"),
			transactionType,
			moneyDecimal(row.CreditAmount),
			moneyDecimal(row.InterestAmount),
			moneyDecimal(row.DebitAmount),
			chooseString(row.Mode, "-"),
			chooseString(row.Remarks, "-"),
		}
		aligns := []string{"L", "L", "L", "L", "R", "R", "R", "L", "L"}
		colors := make([][3]int, len(rowValues))
		for j := range colors {
			if row.DebitAmount.GreaterThan(decimal.Zero) {
				colors[j] = [3]int{180, 0, 0}
			} else if row.CreditAmount.GreaterThan(decimal.Zero) || row.InterestAmount.GreaterThan(decimal.Zero) {
				colors[j] = [3]int{0, 120, 0}
			}
		}
		drawWrappedTableRow(pdf, widths, rowValues, aligns, colors, 7)
	}
	pdf.SetFont("Arial", "B", 9)
	pdf.CellFormat(widths[0]+widths[1]+widths[2]+widths[3], 8, "TOTAL", "1", 0, "R", false, 0, "")
	pdf.CellFormat(widths[4], 8, moneyDecimal(ctx.TotalCredited), "1", 0, "R", false, 0, "")
	pdf.CellFormat(widths[5], 8, moneyDecimal(ctx.TotalInterest), "1", 0, "R", false, 0, "")
	pdf.CellFormat(widths[6], 8, moneyDecimal(ctx.TotalDebited), "1", 0, "R", false, 0, "")
	pdf.CellFormat(widths[7], 8, "-", "1", 0, "C", false, 0, "")
	pdf.CellFormat(widths[8], 8, "Day Closing Balance: "+moneyDecimal(ctx.ClosingBalance), "1", 1, "L", false, 0, "")

	addTwoColumnSection(pdf, "End of Day Financial Summary", [][2]string{
		{"Opening Balance", moneyDecimal(ctx.OpeningBalance)},
		{"Add: Total Credits", moneyDecimal(ctx.TotalCredited)},
		{"Add: Total Interest", moneyDecimal(ctx.TotalInterest)},
		{"Less: Total Debits", moneyDecimal(ctx.TotalDebited)},
		{"Final Closing Balance", moneyDecimal(ctx.ClosingBalance)},
	})

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

type reportPDFContext struct {
	FileName               string
	Title                  string
	IsMonthly              bool
	OrganizationName       string
	BranchName             string
	PeriodStart            time.Time
	PeriodEnd              time.Time
	GeneratedAt            time.Time
	OpeningBalance         decimal.Decimal
	TotalCredited          decimal.Decimal
	TotalInterest          decimal.Decimal
	TotalDebited           decimal.Decimal
	NetChange              decimal.Decimal
	ClosingBalance         decimal.Decimal
	FineTotal              decimal.Decimal
	TotalPrincipalCredited decimal.Decimal
	TotalCashInflow        decimal.Decimal
	TotalCashOutflow       decimal.Decimal
	CreditTransactionCount int
	DebitTransactionCount  int
	LoanEntries            int
	LoanDisbursementCount  int
	DueReceivedCount       int
	ExpenseCount           int
	PoliceFineCount        int
	DocumentChargeCount    int
	CapitalCreditCount     int
	ManualAdjustmentCount  int
	LoanCommissionCount    int
	CeaseChargeCount       int
	AuctionAmountCount     int
	InterestCreditCount    int
	CreditModeTotals       map[string]decimal.Decimal
	DebitModeTotals        map[string]decimal.Decimal
	Rows                   []reportTransactionRow
	Exceptions             []string
}

type reportTransactionRow struct {
	Timestamp       time.Time
	CustomerName    string
	HPNumber        string
	TransactionType string
	CreditAmount    decimal.Decimal
	InterestAmount  decimal.Decimal
	DebitAmount     decimal.Decimal
	Mode            string
	Remarks         string
}

func addTwoColumnSection(pdf *gofpdf.Fpdf, title string, rows [][2]string) {
	pdf.Ln(2)
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 8, title, "", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 9)
	for _, row := range rows {
		pdf.CellFormat(90, 7, row[0], "1", 0, "L", false, 0, "")
		pdf.CellFormat(60, 7, row[1], "1", 1, "R", false, 0, "")
	}
}

func drawWrappedTableRow(pdf *gofpdf.Fpdf, widths []float64, values []string, aligns []string, colors [][3]int, lineHeight float64) {
	startX, startY := pdf.GetXY()
	maxLines := 1
	lineSets := make([][]string, len(values))

	for i, value := range values {
		lines := pdf.SplitLines([]byte(value), widths[i]-2)
		if len(lines) == 0 {
			lines = [][]byte{[]byte("")}
		}
		textLines := make([]string, 0, len(lines))
		for _, line := range lines {
			textLines = append(textLines, string(line))
		}
		lineSets[i] = textLines
		if len(textLines) > maxLines {
			maxLines = len(textLines)
		}
	}

	rowHeight := float64(maxLines) * lineHeight
	_, pageHeight := pdf.GetPageSize()
	_, _, _, bottomMargin := pdf.GetMargins()
	if startY+rowHeight > pageHeight-bottomMargin {
		pdf.AddPage()
		startX, startY = pdf.GetXY()
	}

	currentX := startX
	for i, value := range values {
		pdf.SetXY(currentX, startY)
		pdf.Rect(currentX, startY, widths[i], rowHeight, "")
		pdf.SetTextColor(colors[i][0], colors[i][1], colors[i][2])
		pdf.MultiCell(widths[i], lineHeight, value, "", aligns[i], false)
		currentX += widths[i]
	}
	pdf.SetTextColor(0, 0, 0)
	pdf.SetXY(startX, startY+rowHeight)
}

func moneyDecimal(value decimal.Decimal) string {
	return "Rs. " + value.Round(2).StringFixed(2)
}

func normalizePaymentMode(mode string) string {
	mode = strings.TrimSpace(strings.ToUpper(mode))
	switch mode {
	case "BANK", "BANK_TRANSFER":
		return "BANK_TRANSFER"
	case "UPI":
		return "UPI"
	case "CASH":
		return "CASH"
	case "":
		return "-"
	default:
		return mode
	}
}

func paymentStatusLabel(status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "FULLY_PAID":
		return "Paid"
	case "PARTIALLY_PAID":
		return "Partial"
	default:
		return "Pending"
	}
}

func buildPaymentRemarks(payment models.PaymentHistory, installmentStatus string) string {
	base := chooseString(payment.PaymentReference, payment.InstallmentRecipit)
	return base + " | Status: " + paymentStatusLabel(installmentStatus)
}

func buildReportFileName(account models.AccountPosition, start time.Time, isMonthly bool) string {
	if isMonthly {
		return fmt.Sprintf("monthly-transaction-report-%d-%d-%s.pdf", account.OrganizationID, account.BranchID, start.Format("2006-01"))
	}
	return fmt.Sprintf("daily-transaction-report-%d-%d-%s.pdf", account.OrganizationID, account.BranchID, start.Format("2006-01-02"))
}

func borrowerDisplayName(loan models.Loan) string {
	if strings.TrimSpace(loan.Borrower.Name) != "" {
		return loan.Borrower.Name
	}
	return "-"
}

func hpNumberDisplay(loan models.Loan) string {
	if strings.TrimSpace(loan.HPNumber) != "" {
		return loan.HPNumber
	}
	return "-"
}

func prettifyTrackerType(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "CREDIT_CAPITIAL_AMOUNT":
		return "Capital Credit"
	case "CREDIT_DOCUMENT_CHARGES":
		return "Document Charges"
	case "CREDIT_INTEREST":
		return "Interest Credit"
	case "CREDIT_AUCTION_AMOUNT":
		return "Auction Amount"
	case "CREDIT_POLICE_FINE":
		return "Police Fine Collection"
	case "CREDIT_LOAN_INSTALLMENT":
		return "Loan Collection"
	case "DEBIT_LOAN_CREATION":
		return "Loan Disbursement"
	case "DEBIT_LOAN_COMMISSION":
		return "Loan Commission"
	case "DEBIT_CEASE_CHARGES":
		return "Cease Charges"
	case "DEBIT_EXPENSES":
		return "Expenses / Debits"
	case "DEBIT_MANUAL_ADJUSTMENT":
		return "Manual Adjustment"
	default:
		return value
	}
}

func proportionalDecimal(amount, component, total decimal.Decimal) decimal.Decimal {
	if !amount.GreaterThan(decimal.Zero) || !component.GreaterThan(decimal.Zero) || !total.GreaterThan(decimal.Zero) {
		return decimal.Zero
	}
	result := amount.Mul(component).DivRound(total, 2)
	if result.GreaterThan(amount) {
		return amount
	}
	return result
}

func chooseInt(flag bool, whenTrue, whenFalse int) int {
	if flag {
		return whenTrue
	}
	return whenFalse
}

func chooseDecimalValue(flag bool, value decimal.Decimal) decimal.Decimal {
	if flag {
		return value
	}
	return decimal.Zero
}

func (s Services) calculateLoanRisk(loan models.Loan, installments []models.Installment) string {
	maxOverdueDays := 0
	missedInstallments := 0
	overdueAmount := decimal.Zero
	for _, installment := range installments {
		if installment.OverdueDays > maxOverdueDays {
			maxOverdueDays = installment.OverdueDays
		}
		if !installment.IsPaid && installment.OverdueDays > 0 {
			missedInstallments++
		}
		if installment.OverdueDays > 0 {
			overdueAmount = overdueAmount.Add(installment.AmountDue.Add(installment.PenaltyAmount).Sub(installment.AmountPaid))
		}
	}
	if maxOverdueDays > 30 || missedInstallments >= 3 || overdueAmount.GreaterThan(loan.LoanAmount.Mul(decimal.RequireFromString("0.25"))) {
		return "CRITICAL"
	}
	if maxOverdueDays >= 8 || missedInstallments >= 2 {
		return "HIGH"
	}
	if maxOverdueDays >= 1 || missedInstallments >= 1 {
		return "MEDIUM"
	}
	return "LOW"
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	if max <= 3 {
		return value[:max]
	}
	return value[:max-3] + "..."
}
