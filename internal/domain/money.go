package domain

import (
	"math"
	"strings"
)

// ForeignAmount holds optional foreign-currency metadata for an expense or variable income.
type ForeignAmount struct {
	Currency     string  `json:"original_currency"`
	AmountCents  int64   `json:"original_amount_cents"`
	ExchangeRate float64 `json:"exchange_rate"`
}

// ResolvedAmount is the validated result of resolving either a base-currency amount
// or an optional foreign-currency amount into base-currency cents.
type ResolvedAmount struct {
	AmountBaseCents int64
	Foreign         *ForeignAmount
}

// ResolveAmount validates and converts a transaction amount into base-currency cents.
//
// Rules:
//   - If foreign is nil: amountBaseCents must be > 0.
//   - If foreign is non-nil:
//     - currency must be a 3-letter ISO code (normalized uppercase).
//     - if currency equals baseCurrency, foreign metadata is omitted and amountBaseCents/foreign.AmountCents is used.
//     - otherwise, foreign.ExchangeRate > 0 is required and at least one of foreign.AmountCents or amountBaseCents must be > 0.
//     - if amountBaseCents == 0, it is computed as round(foreign.AmountCents * foreign.ExchangeRate).
//     - if foreign.AmountCents == 0, it is computed as round(amountBaseCents / foreign.ExchangeRate).
//     - if both > 0 are supplied, both are preserved after validation.
func ResolveAmount(baseCurrency string, amountBaseCents int64, foreign *ForeignAmount) (ResolvedAmount, error) {
	baseCurrency = strings.ToUpper(strings.TrimSpace(baseCurrency))

	if foreign == nil {
		if amountBaseCents <= 0 {
			return ResolvedAmount{}, ValidationErrorf("amount_base_cents must be greater than zero")
		}
		return ResolvedAmount{AmountBaseCents: amountBaseCents}, nil
	}

	cur := strings.ToUpper(strings.TrimSpace(foreign.Currency))
	if len(cur) != 3 {
		return ResolvedAmount{}, ValidationErrorf("original_currency must be a 3-letter ISO code (got %q)", foreign.Currency)
	}

	if cur == baseCurrency {
		resolved := amountBaseCents
		if resolved <= 0 {
			resolved = foreign.AmountCents
		}
		if resolved <= 0 {
			return ResolvedAmount{}, ValidationErrorf("amount must be greater than zero")
		}
		return ResolvedAmount{AmountBaseCents: resolved}, nil
	}

	if foreign.ExchangeRate <= 0 || math.IsNaN(foreign.ExchangeRate) || math.IsInf(foreign.ExchangeRate, 0) {
		return ResolvedAmount{}, ValidationErrorf("exchange_rate must be a positive number")
	}

	origCents := foreign.AmountCents
	baseCents := amountBaseCents

	if origCents <= 0 && baseCents <= 0 {
		return ResolvedAmount{}, ValidationErrorf("original_amount_cents must be greater than zero")
	}
	if origCents <= 0 {
		origCents = int64(math.Round(float64(baseCents) / foreign.ExchangeRate))
		if origCents <= 0 {
			return ResolvedAmount{}, ValidationErrorf("converted original_amount_cents must be greater than zero")
		}
	}
	if baseCents <= 0 {
		baseCents = int64(math.Round(float64(origCents) * foreign.ExchangeRate))
	}
	if baseCents <= 0 {
		return ResolvedAmount{}, ValidationErrorf("converted amount_base_cents must be greater than zero")
	}

	return ResolvedAmount{
		AmountBaseCents: baseCents,
		Foreign: &ForeignAmount{
			Currency:     cur,
			AmountCents:  origCents,
			ExchangeRate: foreign.ExchangeRate,
		},
	}, nil
}

// DecimalToCents converts a major-unit float amount (e.g. 1000.50) to integer cents (100050).
func DecimalToCents(amount float64) (int64, error) {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0, ValidationErrorf("amount must be a finite number")
	}
	return int64(math.Round(amount * 100)), nil
}

// CentsToDecimal converts integer cents (100050) to major-unit float (1000.50).
func CentsToDecimal(cents int64) float64 {
	return float64(cents) / 100.0
}
