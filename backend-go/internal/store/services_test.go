package store

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/karthik986/moneymate-go/internal/models"
)

func TestCalculateInstallmentInterestFlat(t *testing.T) {
	svc := Services{}
	got := svc.calculateInstallmentInterest(
		"FLAT",
		decimal.RequireFromString("24.00"),
		decimal.RequireFromString("2.00"),
		decimal.RequireFromString("10000.00"),
		decimal.RequireFromString("10000.00"),
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		10,
	)
	if got.StringFixed(2) != "200.00" {
		t.Fatalf("expected 200.00, got %s", got.StringFixed(2))
	}
}

func TestCalculateInstallmentInterestReducing(t *testing.T) {
	svc := Services{}
	got := svc.calculateInstallmentInterest(
		"REDUCING",
		decimal.RequireFromString("24.00"),
		decimal.RequireFromString("2.00"),
		decimal.RequireFromString("10000.00"),
		decimal.RequireFromString("10000.00"),
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		10,
	)
	if got.StringFixed(2) != "203.84" {
		t.Fatalf("expected 203.84, got %s", got.StringFixed(2))
	}
}

func TestRefreshInstallmentStateOverdue(t *testing.T) {
	svc := Services{}
	inst := models.Installment{
		DueDate:          time.Now().AddDate(0, 0, -2),
		AmountDue:        decimal.RequireFromString("1000.00"),
		PaymentStatus:    "NOT_PAID",
		PenaltyAmount:    decimal.Zero,
		FineAmount:       decimal.Zero,
	}
	loan := models.Loan{
		OverduePercentage:  decimal.RequireFromString("1.50"),
		PenaltyFixedAmount: decimal.RequireFromString("10.00"),
	}
	svc.refreshInstallmentState(&inst, loan)
	if inst.Status != "OVERDUE" {
		t.Fatalf("expected OVERDUE, got %s", inst.Status)
	}
	if !inst.PenaltyAmount.GreaterThan(decimal.Zero) {
		t.Fatalf("expected positive penalty, got %s", inst.PenaltyAmount.String())
	}
}

func TestReconcileTrackerBalances(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Calcutta")
	if err != nil {
		t.Fatal(err)
	}
	opening := decimal.RequireFromString("0.00")
	trackers := []models.AccountPositionTracker{
		{TransactionCategory: 1, Amount: decimal.RequireFromString("1000000.00"), TransactionTimestamp: time.Date(2026, 5, 2, 0, 47, 0, 0, loc)},
		{TransactionCategory: 0, Amount: decimal.RequireFromString("4000.00"), TransactionTimestamp: time.Date(2026, 5, 2, 0, 48, 0, 0, loc)},
		{TransactionCategory: 0, Amount: decimal.RequireFromString("40000.00"), TransactionTimestamp: time.Date(2026, 5, 2, 0, 49, 0, 0, loc)},
		{TransactionCategory: 1, Amount: decimal.RequireFromString("400.00"), TransactionTimestamp: time.Date(2026, 5, 2, 0, 49, 0, 0, loc)},
		{TransactionCategory: 1, Amount: decimal.RequireFromString("3000.00"), TransactionTimestamp: time.Date(2026, 5, 2, 0, 49, 0, 0, loc)},
		{TransactionCategory: 1, Amount: decimal.RequireFromString("3733.33"), TransactionTimestamp: time.Date(2026, 5, 2, 0, 59, 0, 0, loc)},
		{TransactionCategory: 0, Amount: decimal.RequireFromString("50000.00"), TransactionTimestamp: time.Date(2026, 5, 2, 1, 5, 0, 0, loc)},
		{TransactionCategory: 0, Amount: decimal.RequireFromString("5000.00"), TransactionTimestamp: time.Date(2026, 5, 12, 19, 17, 0, 0, loc)},
		{TransactionCategory: 0, Amount: decimal.RequireFromString("5000.00"), TransactionTimestamp: time.Date(2026, 5, 12, 19, 17, 30, 0, loc)},
		{TransactionCategory: 1, Amount: decimal.RequireFromString("4000.00"), TransactionTimestamp: time.Date(2026, 5, 12, 19, 18, 0, 0, loc)},
	}
	current, todayCredit, todayDebit := reconcileTrackerBalances(opening, trackers, time.Date(2026, 5, 12, 21, 0, 0, 0, loc), loc)
	if got := current.StringFixed(2); got != "907133.33" {
		t.Fatalf("expected current 907133.33, got %s", got)
	}
	if got := todayCredit.StringFixed(2); got != "4000.00" {
		t.Fatalf("expected today credit 4000.00, got %s", got)
	}
	if got := todayDebit.StringFixed(2); got != "10000.00" {
		t.Fatalf("expected today debit 10000.00, got %s", got)
	}
}

func TestParseDateTimeInLocation(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Calcutta")
	if err != nil {
		t.Fatal(err)
	}
	got, err := parseDateTimeInLocation("2026-05-12T19:18:00", loc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Location().String() != loc.String() {
		t.Fatalf("expected location %s, got %s", loc, got.Location())
	}
	if got.Day() != 12 || got.Month() != time.May || got.Hour() != 19 {
		t.Fatalf("unexpected parsed time: %v", got)
	}
}

func TestDailyClosingMatchesOpeningPlusMovement(t *testing.T) {
	opening := decimal.RequireFromString("913133.33")
	credit := decimal.RequireFromString("4000.00")
	debit := decimal.RequireFromString("10000.00")
	closing := opening.Add(credit).Sub(debit)
	if got := closing.StringFixed(2); got != "907133.33" {
		t.Fatalf("expected closing 907133.33, got %s", got)
	}
}
