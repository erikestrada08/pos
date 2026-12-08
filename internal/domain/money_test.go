package domain

import (
	"errors"
	"math"
	"testing"
)

func TestMultiplyMoneyDetectsOverflow(t *testing.T) {
	if _, err := MultiplyMoney(12000, 576460752303423489); !errors.Is(err, ErrAmountOutOfRange) {
		t.Fatalf("got %v, want ErrAmountOutOfRange", err)
	}
	if total, err := MultiplyMoney(12000, 3); err != nil || total != 36000 {
		t.Fatalf("got %d (%v), want 36000", total, err)
	}
}

func TestMultiplyMoneyRejectsNegativeFactors(t *testing.T) {
	if _, err := MultiplyMoney(-1, 3); !errors.Is(err, ErrAmountOutOfRange) {
		t.Fatalf("got %v, want ErrAmountOutOfRange", err)
	}
}

func TestAddMoneyDetectsOverflow(t *testing.T) {
	if _, err := AddMoney(math.MaxInt64, 1); !errors.Is(err, ErrAmountOutOfRange) {
		t.Fatalf("got %v, want ErrAmountOutOfRange", err)
	}
	if _, err := AddMoney(math.MinInt64, -1); !errors.Is(err, ErrAmountOutOfRange) {
		t.Fatalf("got %v, want ErrAmountOutOfRange", err)
	}
	if total, err := AddMoney(500000, -45000); err != nil || total != 455000 {
		t.Fatalf("got %d (%v), want 455000", total, err)
	}
}

func TestLimitsAcceptTheEdgesAndRejectBeyond(t *testing.T) {
	if !IsValidQuantity(9999) || IsValidQuantity(10000) || IsValidQuantity(0) {
		t.Fatal("quantity limits are wrong")
	}
	if !IsValidMoneyAmount(1_000_000_000) || IsValidMoneyAmount(1_000_000_001) || IsValidMoneyAmount(-1) {
		t.Fatal("money limits are wrong")
	}
}
