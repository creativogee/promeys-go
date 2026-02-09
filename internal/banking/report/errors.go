package report

import "errors"

var (
	// ErrReportNotFound is returned when a report is not found.
	ErrReportNotFound = errors.New("report not found")

	// ErrTrialBalanceImbalanced is returned when the trial balance debits don't equal credits.
	ErrTrialBalanceImbalanced = errors.New("trial balance is not balanced")

	// ErrInvalidReportType is returned when the report type is invalid.
	ErrInvalidReportType = errors.New("invalid report type")

	// ErrInvalidDateRange is returned when the date range is invalid.
	ErrInvalidDateRange = errors.New("invalid date range")

	// ErrReportGenerationFailed is returned when report generation fails.
	ErrReportGenerationFailed = errors.New("report generation failed")
)
