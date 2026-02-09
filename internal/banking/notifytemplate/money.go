package notifytemplate

import (
	"strings"

	"github.com/shopspring/decimal"
)

// AmountDisplay formats an amount for Mustache notification templates.
// Produces currency-symbol-prefixed values with thousand separators, e.g. ₦5,000.00.
func AmountDisplay(amount decimal.Decimal, code string) string {
	d := addThousandSeparators(amount.StringFixed(2))
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "NGN":
		return "₦" + d
	case "USD":
		return "$" + d
	case "GBP":
		return "£" + d
	case "EUR":
		return "€" + d
	default:
		return strings.ToUpper(code) + " " + d
	}
}

// addThousandSeparators inserts commas into the integer part of a decimal string.
// e.g. "5000.00" → "5,000.00", "1234567.89" → "1,234,567.89"
func addThousandSeparators(s string) string {
	parts := strings.SplitN(s, ".", 2)
	intPart := parts[0]

	negative := strings.HasPrefix(intPart, "-")
	if negative {
		intPart = intPart[1:]
	}

	n := len(intPart)
	var b strings.Builder
	b.Grow(n + n/3)
	for i, c := range intPart {
		if i > 0 && (n-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}

	result := b.String()
	if negative {
		result = "-" + result
	}
	if len(parts) == 2 {
		result = result + "." + parts[1]
	}
	return result
}
