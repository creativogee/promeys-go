package reconciliation

import (
	"math"
	"time"

	"github.com/shopspring/decimal"
)

// Matcher provides reconciliation matching algorithms.
type Matcher struct {
	// AmountTolerance is the tolerance for amount matching (default 0.01).
	AmountTolerance decimal.Decimal
	// DateToleranceDays is the tolerance for date matching in days (default 3).
	DateToleranceDays int
	// BalanceDifferenceTolerance is the tolerance for balance difference to consider matched (default 100).
	BalanceDifferenceTolerance decimal.Decimal
}

// NewMatcher creates a new matcher with default tolerances.
func NewMatcher() *Matcher {
	return &Matcher{
		AmountTolerance:            decimal.NewFromFloat(0.01),
		DateToleranceDays:          3,
		BalanceDifferenceTolerance: decimal.NewFromInt(100),
	}
}

// Match performs automatic matching between internal and external items.
// It uses a two-stage algorithm:
// 1. Exact match by reference
// 2. Fuzzy match by amount and date
func (m *Matcher) Match(internalItems, externalItems []ReconciliationItem) []MatchResult {
	var results []MatchResult

	// Create maps for tracking used items
	usedInternal := make(map[int64]bool)
	usedExternal := make(map[int64]bool)

	// Stage 1: Exact match by reference
	for _, internal := range internalItems {
		if usedInternal[internal.ID] {
			continue
		}

		for _, external := range externalItems {
			if usedExternal[external.ID] {
				continue
			}

			if m.exactReferenceMatch(internal, external) {
				results = append(results, MatchResult{
					InternalItemID: internal.ID,
					ExternalItemID: external.ID,
					Confidence:     1.0,
					MatchType:      "exact",
				})
				usedInternal[internal.ID] = true
				usedExternal[external.ID] = true
				break
			}
		}
	}

	// Stage 2: Fuzzy match by amount and date
	for _, internal := range internalItems {
		if usedInternal[internal.ID] {
			continue
		}

		var bestMatch *ReconciliationItem
		var bestConfidence float64

		for i := range externalItems {
			external := &externalItems[i]
			if usedExternal[external.ID] {
				continue
			}

			confidence := m.fuzzyMatch(internal, *external)
			if confidence > 0.5 && confidence > bestConfidence {
				bestMatch = external
				bestConfidence = confidence
			}
		}

		if bestMatch != nil {
			results = append(results, MatchResult{
				InternalItemID: internal.ID,
				ExternalItemID: bestMatch.ID,
				Confidence:     bestConfidence,
				MatchType:      "fuzzy",
			})
			usedInternal[internal.ID] = true
			usedExternal[bestMatch.ID] = true
		}
	}

	return results
}

// exactReferenceMatch checks if two items match by reference.
func (m *Matcher) exactReferenceMatch(internal, external ReconciliationItem) bool {
	// Check if references match
	if internal.Reference != "" && external.Reference != "" {
		if internal.Reference == external.Reference {
			// Verify amounts match within tolerance
			return m.amountsMatch(internal, external)
		}
	}

	// Check internal reference against external reference
	if internal.InternalReference != nil && *internal.InternalReference != "" {
		if *internal.InternalReference == external.Reference {
			return m.amountsMatch(internal, external)
		}
	}

	return false
}

// fuzzyMatch calculates match confidence based on amount and date proximity.
func (m *Matcher) fuzzyMatch(internal, external ReconciliationItem) float64 {
	// Check date tolerance
	daysDiff := int(math.Abs(float64(internal.TransactionDate.Sub(external.TransactionDate).Hours() / 24)))
	if daysDiff > m.DateToleranceDays {
		return 0
	}

	// Check amount match
	if !m.amountsMatch(internal, external) {
		return 0
	}

	// Calculate confidence based on factors
	confidence := 1.0

	// Reduce confidence based on date difference
	confidence -= float64(daysDiff) * 0.1

	// Boost confidence if descriptions have common words
	// (simplified - in real implementation would do proper text matching)

	return confidence
}

// amountsMatch checks if amounts match within tolerance.
func (m *Matcher) amountsMatch(internal, external ReconciliationItem) bool {
	// Get net amounts (credit - debit)
	internalAmount := internal.CreditAmount.Sub(internal.DebitAmount)
	externalAmount := external.CreditAmount.Sub(external.DebitAmount)

	// Check if amounts are within tolerance
	diff := internalAmount.Sub(externalAmount).Abs()
	return diff.LessThanOrEqual(m.AmountTolerance)
}

// ClassifyException determines the exception type for an unmatched item.
func (m *Matcher) ClassifyException(item ReconciliationItem, ageDays int) ExceptionType {
	// If it's internal only (our record not on bank statement)
	if item.Source == ItemSourceInternal {
		return ExceptionTypeInTransit
	}

	// If very recent (timing difference)
	if ageDays <= 1 {
		return ExceptionTypeInTransit
	}

	// If small amount (likely bank fee)
	amount := item.CreditAmount.Add(item.DebitAmount)
	if amount.Abs().LessThan(decimal.NewFromInt(100)) {
		return ExceptionTypeBankFee
	}

	// Unknown discrepancy
	return ExceptionTypeDiscrepancy
}

// CalculateAgeDays calculates the age of an item in days.
func CalculateAgeDays(itemDate time.Time) int {
	return int(time.Since(itemDate).Hours() / 24)
}
