package domain

import (
	"errors"
	"testing"
)

func TestMonthParsingAndNavigation(t *testing.T) {
	m, err := ParseMonth("2026-01")
	if err != nil {
		t.Fatalf("ParseMonth valid: %v", err)
	}
	if m.Prev() != "2025-12" {
		t.Errorf("expected Prev=2025-12, got %s", m.Prev())
	}
	if m.Next() != "2026-02" {
		t.Errorf("expected Next=2026-02, got %s", m.Next())
	}

	r, err := Month("2026-02").RangeEndingAt(4)
	if err != nil {
		t.Fatalf("RangeEndingAt: %v", err)
	}
	want := []Month{"2025-11", "2025-12", "2026-01", "2026-02"}
	if len(r) != len(want) {
		t.Fatalf("expected len %d, got %d", len(want), len(r))
	}
	for i := range want {
		if r[i] != want[i] {
			t.Errorf("index %d: want %s, got %s", i, want[i], r[i])
		}
	}

	for _, bad := range []string{"2026-13", "2026-00", "26-01", "2026/01", "1999-12"} {
		if _, err := ParseMonth(bad); !errors.Is(err, ErrValidation) {
			t.Errorf("expected ErrValidation for %q, got %v", bad, err)
		}
	}
}

func TestValidateDate(t *testing.T) {
	d, m, err := ValidateDate("2026-12-16")
	if err != nil {
		t.Fatalf("ValidateDate valid: %v", err)
	}
	if d != "2026-12-16" || m != "2026-12" {
		t.Errorf("unexpected date=%s month=%s", d, m)
	}

	for _, bad := range []string{"2026-02-30", "2026-12-1", "invalid"} {
		if _, _, err := ValidateDate(bad); !errors.Is(err, ErrValidation) {
			t.Errorf("expected ErrValidation for %q, got %v", bad, err)
		}
	}
}

func TestResolveAmount(t *testing.T) {
	// Base currency only.
	res, err := ResolveAmount("ARS", 100000, nil)
	if err != nil {
		t.Fatalf("base currency: %v", err)
	}
	if res.AmountBaseCents != 100000 || res.Foreign != nil {
		t.Errorf("unexpected base result: %+v", res)
	}

	// Foreign currency auto-converted: USD 15.50 @ 1200.50 = 18607.75 ARS => 1860775 cents.
	res, err = ResolveAmount("ARS", 0, &ForeignAmount{
		Currency:     "usd",
		AmountCents:  1550,
		ExchangeRate: 1200.50,
	})
	if err != nil {
		t.Fatalf("foreign currency: %v", err)
	}
	if res.AmountBaseCents != 1860775 {
		t.Errorf("expected 1860775 cents, got %d", res.AmountBaseCents)
	}
	if res.Foreign == nil || res.Foreign.Currency != "USD" {
		t.Errorf("expected normalized USD foreign metadata, got %+v", res.Foreign)
	}

	// Base currency + exchange rate computes foreign amount (e.g. savings in ARS with day's USD rate):
	// ARS 200.000,00 @ 1200 => USD 166.67 (16667 cents), preserving exact base cents.
	res, err = ResolveAmount("ARS", 200000_00, &ForeignAmount{
		Currency:     "usd",
		ExchangeRate: 1200.0,
	})
	if err != nil {
		t.Fatalf("base-to-foreign currency: %v", err)
	}
	if res.AmountBaseCents != 200000_00 || res.Foreign == nil || res.Foreign.Currency != "USD" || res.Foreign.AmountCents != 166_67 {
		t.Errorf("unexpected base-to-foreign result: %+v (foreign=%+v)", res, res.Foreign)
	}

	// Same currency as base collapses foreign metadata.
	res, err = ResolveAmount("ARS", 0, &ForeignAmount{
		Currency:     "ars",
		AmountCents:  50000,
		ExchangeRate: 1,
	})
	if err != nil {
		t.Fatalf("same currency: %v", err)
	}
	if res.AmountBaseCents != 50000 || res.Foreign != nil {
		t.Errorf("expected base-only resolution, got %+v", res)
	}

	// Validation errors.
	if _, err := ResolveAmount("ARS", 0, nil); !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation for zero base amount, got %v", err)
	}
	if _, err := ResolveAmount("ARS", 0, &ForeignAmount{Currency: "USD", AmountCents: 1000, ExchangeRate: 0}); !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation for zero exchange rate, got %v", err)
	}
}
