package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type AuditableColumns struct {
	CreatedBy uint64    `gorm:"column:created_by" json:"-"`
	UpdatedBy uint64    `gorm:"column:updated_by" json:"-"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updatedAt"`
	IsDeleted bool      `gorm:"column:is_deleted" json:"-"`
}

type Role struct {
	ID          uint64 `gorm:"column:id;primaryKey" json:"id"`
	RoleName    string `gorm:"column:role_name" json:"roleName"`
	Description string `gorm:"column:description" json:"description"`
	AuditableColumns
}

func (Role) TableName() string { return "role" }

type Organization struct {
	ID           uint64 `gorm:"column:id;primaryKey" json:"id"`
	Name         string `gorm:"column:name" json:"name"`
	Address      string `gorm:"column:address" json:"address"`
	MobileNumber string `gorm:"column:mobile_number" json:"mobileNumber"`
	PhoneNumber  string `gorm:"column:phone_number" json:"phoneNumber"`
	Email        string `gorm:"column:email" json:"email"`
	IsActive     bool   `gorm:"column:is_active" json:"isActive"`
	AuditableColumns
}

func (Organization) TableName() string { return "organization" }

type User struct {
	ID             uint64       `gorm:"column:id;primaryKey" json:"id"`
	FullName       string       `gorm:"column:full_name" json:"fullName"`
	Email          string       `gorm:"column:email" json:"email"`
	MobileNumber   string       `gorm:"column:mobile_number" json:"mobileNumber"`
	Address        string       `gorm:"column:address" json:"address"`
	RoleID         uint64       `gorm:"column:role_id" json:"-"`
	Role           Role         `gorm:"foreignKey:RoleID" json:"role"`
	OrganizationID uint64       `gorm:"column:organization_id" json:"-"`
	Organization   Organization `gorm:"foreignKey:OrganizationID" json:"organization"`
	BranchID       *uint64      `gorm:"column:branch_id" json:"-"`
	Branch         *Branch      `gorm:"foreignKey:BranchID" json:"branch"`
	AuditableColumns
}

func (User) TableName() string { return "users" }

type Branch struct {
	ID             uint64       `gorm:"column:id;primaryKey" json:"id"`
	Name           string       `gorm:"column:name" json:"name"`
	Address        string       `gorm:"column:address" json:"address"`
	MobileNumber   string       `gorm:"column:mobile_number" json:"mobileNumber"`
	PhoneNumber    string       `gorm:"column:phone_number" json:"phoneNumber"`
	Email          string       `gorm:"column:email" json:"email"`
	OrganizationID uint64       `gorm:"column:organization_id" json:"organizationId"`
	Organization   Organization `gorm:"foreignKey:OrganizationID" json:"-"`
	AuditableColumns
}

func (Branch) TableName() string { return "branch" }

type BranchHead struct {
	BranchID uint64 `gorm:"column:branch_id"`
	UserID   uint64 `gorm:"column:user_id"`
}

func (BranchHead) TableName() string { return "branch_heads" }

type LoginDetails struct {
	ID           uint64 `gorm:"column:id;primaryKey"`
	Email        string `gorm:"column:email"`
	MobileNumber string `gorm:"column:mobile_number"`
	PasswordHash string `gorm:"column:password_hash"`
	UserID       uint64 `gorm:"column:user_id"`
	AuditableColumns
}

func (LoginDetails) TableName() string { return "login_details" }

type SessionTracking struct {
	ID                uint64    `gorm:"column:id;primaryKey"`
	UserID            uint64    `gorm:"column:user_id"`
	LoginID           uint64    `gorm:"column:login_id"`
	JWTToken          string    `gorm:"column:jwt_token"`
	SessionExpiryTime time.Time `gorm:"column:session_expiry_time"`
	IPAddress         string    `gorm:"column:ip_address"`
	DeviceInfo        string    `gorm:"column:device_info"`
	AuditableColumns
}

func (SessionTracking) TableName() string { return "session_tracking" }

type Agent struct {
	ID             uint64 `gorm:"column:id;primaryKey" json:"id"`
	Name           string `gorm:"column:name" json:"name"`
	MobileNumber   string `gorm:"column:mobile_number" json:"mobileNumber"`
	Address        string `gorm:"column:address" json:"address"`
	OrganizationID uint64 `gorm:"column:organization_id" json:"organizationId"`
	BranchID       *uint64 `gorm:"column:branch_id" json:"branchId"`
	AuditableColumns
}

func (Agent) TableName() string { return "agents" }

type Consultant struct {
	ID             uint64 `gorm:"column:id;primaryKey" json:"id"`
	Name           string `gorm:"column:name" json:"name"`
	ShopName       string `gorm:"column:shop_name" json:"shopName"`
	Address        string `gorm:"column:address" json:"address"`
	MobileNumber   string `gorm:"column:mobile_number" json:"mobileNumber"`
	OrganizationID uint64 `gorm:"column:organization_id" json:"organizationId"`
	BranchID       *uint64 `gorm:"column:branch_id" json:"branchId"`
	AuditableColumns
}

func (Consultant) TableName() string { return "consultant" }

type Mechanic struct {
	ID             uint64 `gorm:"column:id;primaryKey" json:"id"`
	Name           string `gorm:"column:name" json:"name"`
	ShopName       string `gorm:"column:shop_name" json:"shopName"`
	Address        string `gorm:"column:address" json:"address"`
	MobileNumber   string `gorm:"column:mobile_number" json:"mobileNumber"`
	OrganizationID uint64 `gorm:"column:organization_id" json:"organizationId"`
	BranchID       *uint64 `gorm:"column:branch_id" json:"branchId"`
	AuditableColumns
}

func (Mechanic) TableName() string { return "mechanics" }

type Showroom struct {
	ID             uint64 `gorm:"column:id;primaryKey" json:"id"`
	Name           string `gorm:"column:name" json:"name"`
	MobileNumber   string `gorm:"column:mobile_number" json:"mobileNumber"`
	Address        string `gorm:"column:address" json:"address"`
	Email          string `gorm:"column:email" json:"email"`
	Website        string `gorm:"column:website" json:"website"`
	OrganizationID uint64 `gorm:"column:organization_id" json:"organizationId"`
	BranchID       *uint64 `gorm:"column:branch_id" json:"branchId"`
	AuditableColumns
}

func (Showroom) TableName() string { return "showrooms" }

type Borrower struct {
	ID              uint64 `gorm:"column:id;primaryKey" json:"id"`
	Name            string `gorm:"column:name" json:"name"`
	PrimaryMobile   string `gorm:"column:primary_mobile" json:"primaryMobile"`
	SecondaryMobile string `gorm:"column:secondary_mobile" json:"secondaryMobile"`
	Address         string `gorm:"column:address" json:"address"`
	Photo           string `gorm:"column:photo" json:"photo"`
	IDProof         string `gorm:"column:id_proof" json:"idProof"`
	AuditableColumns
}

func (Borrower) TableName() string { return "borrower" }

type Guarantor struct {
	ID              uint64    `gorm:"column:id;primaryKey" json:"id"`
	Name            string    `gorm:"column:name" json:"name"`
	Mobile          string    `gorm:"column:mobile" json:"mobile"`
	SecondaryMobile string    `gorm:"column:secondary_mobile" json:"secondaryMobile"`
	Address         string    `gorm:"column:address" json:"address"`
	Photo           string    `gorm:"column:photo" json:"photo"`
	IDProof         string    `gorm:"column:id_proof" json:"idProof"`
	CreatedBy       uint64    `gorm:"column:created_by" json:"-"`
	UpdatedBy       uint64    `gorm:"column:updated_by" json:"-"`
	CreatedAt       time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt       time.Time `gorm:"column:updated_at" json:"updatedAt"`
	IsDeleted       bool      `gorm:"column:is_deleted" json:"-"`
}

func (Guarantor) TableName() string { return "guarantor" }

type Vehicle struct {
	ID            uint64    `gorm:"column:id;primaryKey" json:"id"`
	VehicleNumber string    `gorm:"column:vehicle_number" json:"vehicleNumber"`
	MakeModel     string    `gorm:"column:make_model" json:"makeModel"`
	ChassisNumber string    `gorm:"column:chassis_number" json:"chassisNumber"`
	EngineNumber  string    `gorm:"column:engine_number" json:"engineNumber"`
	PoliceFine    string    `gorm:"column:police_fine" json:"policeFine"`
	CreatedBy     uint64    `gorm:"column:created_by" json:"-"`
	UpdatedBy     uint64    `gorm:"column:updated_by" json:"-"`
	CreatedAt     time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt     time.Time `gorm:"column:updated_at" json:"updatedAt"`
	IsDeleted     bool      `gorm:"column:is_deleted" json:"-"`
}

func (Vehicle) TableName() string { return "vehicles" }

type Loan struct {
	ID                 uint64     `gorm:"column:id;primaryKey" json:"id"`
	HPNumber           string     `gorm:"column:hp_number" json:"hpNumber"`
	BorrowerID         uint64     `gorm:"column:borrower_id" json:"-"`
	Borrower           Borrower   `gorm:"foreignKey:BorrowerID" json:"borrower"`
	GuarantorID        uint64     `gorm:"column:guarantor_id" json:"-"`
	Guarantor          Guarantor  `gorm:"foreignKey:GuarantorID" json:"guarantor"`
	VehicleID          uint64     `gorm:"column:vehicle_id" json:"-"`
	Vehicle            Vehicle    `gorm:"foreignKey:VehicleID" json:"vehicle"`
	LoanAmount         decimal.Decimal `gorm:"column:loan_amount;type:decimal(19,4)" json:"loanAmount"`
	DocumentCharges    decimal.Decimal `gorm:"column:document_charges;type:decimal(19,4)" json:"documentCharges"`
	Commission         decimal.Decimal `gorm:"column:commission;type:decimal(19,4)" json:"commission"`
	InterestPerMonth   decimal.Decimal `gorm:"column:interest_per_month;type:decimal(19,4)" json:"interestPerMonth"`
	InterestRate       decimal.Decimal `gorm:"column:interest_rate;type:decimal(19,4)" json:"interestRate"`
	InterestType       string          `gorm:"column:interest_type" json:"interestType"`
	OverduePercentage  decimal.Decimal `gorm:"column:overdue_percentage;type:decimal(19,4)" json:"overduePercentage"`
	PenaltyFixedAmount decimal.Decimal `gorm:"column:penalty_fixed_amount;type:decimal(19,4)" json:"penaltyFixedAmount"`
	TotalInterestAmount decimal.Decimal `gorm:"column:total_interest_amount;type:decimal(19,4)" json:"totalInterestAmount"`
	NumberOfInstallments int      `gorm:"column:number_of_installments" json:"numberOfInstallments"`
	InstallmentDueDate time.Time  `gorm:"column:installment_due_date" json:"installmentDueDate"`
	LoanRecipit       string      `gorm:"column:loan_recipit" json:"loanRecipit"`
	ReferredByType    string      `gorm:"column:referred_by_type" json:"referredByType"`
	ReferredByID      *uint64     `gorm:"column:referred_by_id" json:"referredById"`
	LoanStatus        string      `gorm:"column:loan_status" json:"loanStatus"`
	RiskLevel         string      `gorm:"column:risk_level" json:"riskLevel"`
	BranchID          *uint64     `gorm:"column:branch_id" json:"branchId"`
	OrganizationID    *uint64     `gorm:"column:organization_id" json:"orgId"`
	AuditableColumns
}

func (Loan) TableName() string { return "loans" }

type Installment struct {
	ID                uint64     `gorm:"column:id;primaryKey" json:"id"`
	LoanID            uint64     `gorm:"column:loan_id" json:"loanId"`
	InstallmentNumber int        `gorm:"column:installment_number" json:"installmentNumber"`
	DueDate           time.Time  `gorm:"column:due_date" json:"dueDate"`
	AmountDue         decimal.Decimal `gorm:"column:amount_due;type:decimal(19,4)" json:"amountDue"`
	AmountPaid        decimal.Decimal `gorm:"column:amount_paid;type:decimal(19,4)" json:"amountPaid"`
	PrincipalAmount   decimal.Decimal `gorm:"column:principal_amount;type:decimal(19,4)" json:"principalAmount"`
	InterestAmount    decimal.Decimal `gorm:"column:interest_amount;type:decimal(19,4)" json:"interestAmount"`
	FineAmount        decimal.Decimal `gorm:"column:fine_amount;type:decimal(19,4)" json:"fineAmount"`
	PenaltyAmount     decimal.Decimal `gorm:"column:penalty_amount;type:decimal(19,4)" json:"penaltyAmount"`
	OverdueDays       int        `gorm:"column:overdue_days" json:"overdueDays"`
	PaymentMode       string     `gorm:"column:payment_mode" json:"paymentMode"`
	PaymentStatus     string     `gorm:"column:payment_status" json:"paymentStatus"`
	Status            string     `gorm:"column:status" json:"status"`
	IsPaid            bool       `gorm:"column:is_paid" json:"isPaid"`
	PaidDate          *time.Time `gorm:"column:paid_date" json:"paidDate"`
	PaymentReference  string     `gorm:"column:payment_reference" json:"paymentReference"`
	AuditableColumns
}

func (Installment) TableName() string { return "installments" }

type AccountPosition struct {
	ID                   uint64    `gorm:"column:id;primaryKey" json:"id"`
	OrganizationID       uint64    `gorm:"column:organization_id" json:"organizationId"`
	BranchID             uint64    `gorm:"column:branch_id" json:"branchId"`
	AccountNumber        string    `gorm:"column:account_number" json:"accountNumber"`
	OpeningBalance       decimal.Decimal `gorm:"column:opening_balance;type:decimal(19,4)" json:"openingBalance"`
	CurrentBalance       decimal.Decimal `gorm:"column:current_balance;type:decimal(19,4)" json:"currentBalance"`
	DailyTotalDebit      decimal.Decimal `gorm:"column:daily_total_debit;type:decimal(19,4)" json:"dailyTotalDebit"`
	DailyTotalCredit     decimal.Decimal `gorm:"column:daily_total_credit;type:decimal(19,4)" json:"dailyTotalCredit"`
	LastUpdatedTimestamp time.Time `gorm:"column:last_updated_timestamp" json:"lastUpdatedTimestamp"`
	Version              uint64    `gorm:"column:version" json:"version"`
}

func (AccountPosition) TableName() string { return "account_position" }

type AccountPositionTracker struct {
	ID                   uint64     `gorm:"column:id;primaryKey" json:"id"`
	TransactionID        string     `gorm:"column:transaction_id" json:"transactionId"`
	BranchID             uint64     `gorm:"column:branch_id" json:"branchId"`
	OrganizationID       uint64     `gorm:"column:organization_id" json:"organizationId"`
	AccountNumber        string     `gorm:"column:account_number" json:"accountNumber"`
	TransactionCategory  int8       `gorm:"column:transaction_category" json:"transactionCategory"`
	TransactionType      string     `gorm:"column:transaction_type" json:"transactionType"`
	SourceType           string     `gorm:"column:source_type" json:"sourceType"`
	SourceID             string     `gorm:"column:source_id" json:"sourceId"`
	Amount               decimal.Decimal `gorm:"column:amount;type:decimal(19,4)" json:"amount"`
	TransactionTimestamp time.Time  `gorm:"column:transaction_timestamp" json:"transactionTimestamp"`
	LoanID               *uint64    `gorm:"column:loan_id" json:"loanId"`
	PreviousBalance      decimal.Decimal `gorm:"column:previous_balance;type:decimal(19,4)" json:"previousBalance"`
	NewBalance           decimal.Decimal `gorm:"column:new_balance;type:decimal(19,4)" json:"newBalance"`
	Description          string     `gorm:"column:description" json:"description"`
	PaymentMode          string     `gorm:"column:payment_mode" json:"paymentMode"`
	CreatedBy            uint64     `gorm:"column:created_by" json:"createdBy"`
	CreatedAt            time.Time  `gorm:"column:created_at" json:"createdAt"`
}

func (AccountPositionTracker) TableName() string { return "account_position_tracker" }

type PaymentHistory struct {
	ID                 uint64    `gorm:"column:id;primaryKey" json:"id"`
	InstallmentID      uint64    `gorm:"column:installment_id" json:"installmentId"`
	LoanID             uint64    `gorm:"column:loan_id" json:"loanId"`
	PaidAmount         decimal.Decimal `gorm:"column:paid_amount;type:decimal(19,4)" json:"paidAmount"`
	PaidDate           time.Time `gorm:"column:paid_date" json:"paidDate"`
	FineAmount         decimal.Decimal `gorm:"column:fine_amount;type:decimal(19,4)" json:"fineAmount"`
	PaymentMode        string    `gorm:"column:payment_mode" json:"paymentMode"`
	PaymentReference   string    `gorm:"column:payment_reference" json:"paymentReference"`
	InstallmentRecipit string    `gorm:"column:installment_recipit" json:"installmentRecipit"`
	CreatedBy          uint64    `gorm:"column:created_by" json:"createdBy"`
	CreatedAt          time.Time `gorm:"column:created_at" json:"createdAt"`
	IsDeleted          bool      `gorm:"column:is_deleted" json:"-"`
}

func (PaymentHistory) TableName() string { return "payment_history" }

type LoanStatusHistory struct {
	ID               uint64     `gorm:"column:id;primaryKey" json:"id"`
	LoanID           uint64     `gorm:"column:loan_id" json:"loanId"`
	LoanStatus       string     `gorm:"column:loan_status" json:"loanStatus"`
	StatusDate       time.Time  `gorm:"column:status_date" json:"statusDate"`
	Remarks          string     `gorm:"column:remarks" json:"remarks"`
	ChangedBy        uint64     `gorm:"column:changed_by" json:"changedBy"`
	RequiresApproval bool       `gorm:"column:requires_approval" json:"requiresApproval"`
	ApprovalStatus   string     `gorm:"column:approval_status" json:"approvalStatus"`
	ApprovedBy       *string    `gorm:"column:approved_by" json:"approvedBy"`
	ApprovedDate     *time.Time `gorm:"column:approved_date" json:"approvedDate"`
	ApprovalRemarks  *string    `gorm:"column:approvalRemarks" json:"approvalRemarks"`
	AuditableColumns
}

func (LoanStatusHistory) TableName() string { return "loan_status_history" }

type PreclosureDetails struct {
	ID                uint64    `gorm:"column:id;primaryKey" json:"id"`
	HistoryID         uint64    `gorm:"column:history_id" json:"historyId"`
	DueAmountPaying   decimal.Decimal `gorm:"column:due_amount_paying;type:decimal(19,4)" json:"dueAmountPaying"`
	PreclosureCharges decimal.Decimal `gorm:"column:preclosure_charges;type:decimal(19,4)" json:"preClosureCharges"`
	TotalPayable      decimal.Decimal `gorm:"column:total_payable;type:decimal(19,4)" json:"totalPayable"`
	PaidDate          *time.Time `gorm:"column:paid_date" json:"paidDate"`
	PaymentMode       string    `gorm:"column:payment_mode" json:"paymentMode"`
	PaymentReference  string    `gorm:"column:payment_reference" json:"paymentReference"`
	PaymentReceipt    string    `gorm:"column:payment_receipt" json:"paymentReceipt"`
}

func (PreclosureDetails) TableName() string { return "preclosure_details" }

type CeaseVehicleDetails struct {
	ID                 uint64     `gorm:"column:id;primaryKey" json:"id"`
	HistoryID          uint64     `gorm:"column:history_id" json:"historyId"`
	CeasingDate        *time.Time `gorm:"column:ceasing_date" json:"ceasingDate"`
	CeasingPersonName  string     `gorm:"column:ceasing_person_name" json:"ceasingPersonName"`
	CeasingCharges     decimal.Decimal `gorm:"column:ceasing_charges;type:decimal(19,4)" json:"ceasingCharges"`
	VehiclePlaceAddress string    `gorm:"column:vehicle_place_address" json:"vehiclePlaceAddress"`
}

func (CeaseVehicleDetails) TableName() string { return "cease_vehicle_details" }

type AuctionDetails struct {
	ID                uint64     `gorm:"column:id;primaryKey" json:"id"`
	HistoryID         uint64     `gorm:"column:history_id" json:"historyId"`
	AuctionDate       *time.Time `gorm:"column:auction_date" json:"auctionDate"`
	BuyerName         string     `gorm:"column:buyer_name" json:"buyerName"`
	BuyerMobileNumber string     `gorm:"column:buyer_mobile_number" json:"buyerMobileNumber"`
	AuctionAmount     decimal.Decimal `gorm:"column:auction_amount;type:decimal(19,4)" json:"auctionAmount"`
}

func (AuctionDetails) TableName() string { return "auction_details" }

type AccountPositionHistory struct {
	ID                uint64    `gorm:"column:id;primaryKey" json:"id"`
	AccountPositionID uint64    `gorm:"column:account_position_id" json:"accountPositionId"`
	OrganizationID    uint64    `gorm:"column:organization_id" json:"organizationId"`
	BranchID          uint64    `gorm:"column:branch_id" json:"branchId"`
	AccountNumber     string    `gorm:"column:account_number" json:"accountNumber"`
	RecordDate        time.Time `gorm:"column:record_date" json:"recordDate"`
	OpeningBalanceEOD decimal.Decimal `gorm:"column:opening_balance_eod;type:decimal(19,4)" json:"openingBalanceEOD"`
	ClosingBalanceEOD decimal.Decimal `gorm:"column:closing_balance_eod;type:decimal(19,4)" json:"closingBalanceEOD"`
	DailyTotalDebit   decimal.Decimal `gorm:"column:daily_total_debit;type:decimal(19,4)" json:"dailyTotalDebit"`
	DailyTotalCredit  decimal.Decimal `gorm:"column:daily_total_credit;type:decimal(19,4)" json:"dailyTotalCredit"`
}

func (AccountPositionHistory) TableName() string { return "account_position_history" }
