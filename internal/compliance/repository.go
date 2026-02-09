package compliance

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/shopspring/decimal"
)

// listAMLAlerts retrieves AML alerts with filtering.
func (s *Service) listAMLAlerts(ctx context.Context, filter AMLAlertFilter) ([]AMLAlert, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.Severity != nil {
		conditions = append(conditions, fmt.Sprintf("severity = $%d", argIdx))
		args = append(args, *filter.Severity)
		argIdx++
	}
	if filter.AlertType != nil {
		conditions = append(conditions, fmt.Sprintf("alert_type = $%d", argIdx))
		args = append(args, *filter.AlertType)
		argIdx++
	}
	if filter.AssignedTo != nil {
		conditions = append(conditions, fmt.Sprintf("assigned_to = $%d", argIdx))
		args = append(args, *filter.AssignedTo)
		argIdx++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM aml_alert " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, alert_type, severity, customer_id, customer_name, transaction_id,
			amount, currency, rule_triggered, rule_description, evidence,
			status, assigned_to, assigned_at, resolved_at, resolution, created_at, updated_at
		FROM aml_alert
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	alerts := []AMLAlert{}
	for rows.Next() {
		var alert AMLAlert
		var evidence sql.NullString
		err := rows.Scan(
			&alert.ID, &alert.AlertType, &alert.Severity, &alert.CustomerID, &alert.CustomerName, &alert.TransactionID,
			&alert.Amount, &alert.Currency, &alert.RuleTriggered, &alert.RuleDescription, &evidence,
			&alert.Status, &alert.AssignedTo, &alert.AssignedAt, &alert.ResolvedAt, &alert.Resolution, &alert.CreatedAt, &alert.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		if evidence.Valid {
			alert.Evidence = json.RawMessage(evidence.String)
		}
		alerts = append(alerts, alert)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return alerts, total, nil
}

// getAMLAlert retrieves an AML alert by ID.
func (s *Service) getAMLAlert(ctx context.Context, id string) (*AMLAlert, error) {
	query := `
		SELECT id, alert_type, severity, customer_id, customer_name, transaction_id,
			amount, currency, rule_triggered, rule_description, evidence,
			status, assigned_to, assigned_at, resolved_at, resolution, created_at, updated_at
		FROM aml_alert
		WHERE id = $1
	`

	var alert AMLAlert
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&alert.ID, &alert.AlertType, &alert.Severity, &alert.CustomerID, &alert.CustomerName, &alert.TransactionID,
		&alert.Amount, &alert.Currency, &alert.RuleTriggered, &alert.RuleDescription, &evidence,
		&alert.Status, &alert.AssignedTo, &alert.AssignedAt, &alert.ResolvedAt, &alert.Resolution, &alert.CreatedAt, &alert.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAMLAlertNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		alert.Evidence = json.RawMessage(evidence.String)
	}

	return &alert, nil
}

// assignAMLAlert assigns an AML alert to a user.
func (s *Service) assignAMLAlert(ctx context.Context, params AssignAlertParams) (*AMLAlert, error) {
	query := `
		UPDATE aml_alert
		SET assigned_to = $1, assigned_at = NOW(), status = 'investigating', updated_at = NOW()
		WHERE id = $2
		RETURNING id, alert_type, severity, customer_id, customer_name, transaction_id,
			amount, currency, rule_triggered, rule_description, evidence,
			status, assigned_to, assigned_at, resolved_at, resolution, created_at, updated_at
	`

	var alert AMLAlert
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query, params.AssignedTo, params.AlertID).Scan(
		&alert.ID, &alert.AlertType, &alert.Severity, &alert.CustomerID, &alert.CustomerName, &alert.TransactionID,
		&alert.Amount, &alert.Currency, &alert.RuleTriggered, &alert.RuleDescription, &evidence,
		&alert.Status, &alert.AssignedTo, &alert.AssignedAt, &alert.ResolvedAt, &alert.Resolution, &alert.CreatedAt, &alert.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAMLAlertNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		alert.Evidence = json.RawMessage(evidence.String)
	}

	return &alert, nil
}

// resolveAMLAlert resolves an AML alert.
func (s *Service) resolveAMLAlert(ctx context.Context, params ResolveAlertParams) (*AMLAlert, error) {
	query := `
		UPDATE aml_alert
		SET status = $1, resolution = $2, resolved_at = NOW(), updated_at = NOW()
		WHERE id = $3
		RETURNING id, alert_type, severity, customer_id, customer_name, transaction_id,
			amount, currency, rule_triggered, rule_description, evidence,
			status, assigned_to, assigned_at, resolved_at, resolution, created_at, updated_at
	`

	var alert AMLAlert
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query, params.Status, params.Resolution, params.AlertID).Scan(
		&alert.ID, &alert.AlertType, &alert.Severity, &alert.CustomerID, &alert.CustomerName, &alert.TransactionID,
		&alert.Amount, &alert.Currency, &alert.RuleTriggered, &alert.RuleDescription, &evidence,
		&alert.Status, &alert.AssignedTo, &alert.AssignedAt, &alert.ResolvedAt, &alert.Resolution, &alert.CreatedAt, &alert.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAMLAlertNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		alert.Evidence = json.RawMessage(evidence.String)
	}

	return &alert, nil
}

// listSanctionsHits retrieves sanctions hits with filtering.
func (s *Service) listSanctionsHits(ctx context.Context, filter SanctionsHitFilter) ([]SanctionsHit, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.ListName != nil {
		conditions = append(conditions, fmt.Sprintf("list_name = $%d", argIdx))
		args = append(args, *filter.ListName)
		argIdx++
	}
	if filter.ScreeningType != nil {
		conditions = append(conditions, fmt.Sprintf("screening_type = $%d", argIdx))
		args = append(args, *filter.ScreeningType)
		argIdx++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM sanctions_hit " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, screening_type, customer_id, customer_name, transaction_id,
			list_name, matched_name, match_score, match_type, entity_type,
			sanctions_program, sanctions_country, status,
			cleared_by, cleared_at, clearance_reason, evidence, created_at, updated_at
		FROM sanctions_hit
		%s
		ORDER BY match_score DESC, created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	hits := []SanctionsHit{}
	for rows.Next() {
		var hit SanctionsHit
		var evidence sql.NullString
		err := rows.Scan(
			&hit.ID, &hit.ScreeningType, &hit.CustomerID, &hit.CustomerName, &hit.TransactionID,
			&hit.ListName, &hit.MatchedName, &hit.MatchScore, &hit.MatchType, &hit.EntityType,
			&hit.SanctionsProgram, &hit.SanctionsCountry, &hit.Status,
			&hit.ClearedBy, &hit.ClearedAt, &hit.ClearanceReason, &evidence, &hit.CreatedAt, &hit.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		if evidence.Valid {
			hit.Evidence = json.RawMessage(evidence.String)
		}
		hits = append(hits, hit)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return hits, total, nil
}

// getSanctionsHit retrieves a sanctions hit by ID.
func (s *Service) getSanctionsHit(ctx context.Context, id string) (*SanctionsHit, error) {
	query := `
		SELECT id, screening_type, customer_id, customer_name, transaction_id,
			list_name, matched_name, match_score, match_type, entity_type,
			sanctions_program, sanctions_country, status,
			cleared_by, cleared_at, clearance_reason, evidence, created_at, updated_at
		FROM sanctions_hit
		WHERE id = $1
	`

	var hit SanctionsHit
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&hit.ID, &hit.ScreeningType, &hit.CustomerID, &hit.CustomerName, &hit.TransactionID,
		&hit.ListName, &hit.MatchedName, &hit.MatchScore, &hit.MatchType, &hit.EntityType,
		&hit.SanctionsProgram, &hit.SanctionsCountry, &hit.Status,
		&hit.ClearedBy, &hit.ClearedAt, &hit.ClearanceReason, &evidence, &hit.CreatedAt, &hit.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSanctionsHitNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		hit.Evidence = json.RawMessage(evidence.String)
	}

	return &hit, nil
}

// clearSanctionsHit clears a sanctions screening hit.
func (s *Service) clearSanctionsHit(ctx context.Context, id string, clearedBy string, reason string) (*SanctionsHit, error) {
	query := `
		UPDATE sanctions_hit
		SET status = 'cleared', cleared_by = $1, cleared_at = NOW(), clearance_reason = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING id, screening_type, customer_id, customer_name, transaction_id,
			list_name, matched_name, match_score, match_type, entity_type,
			sanctions_program, sanctions_country, status,
			cleared_by, cleared_at, clearance_reason, evidence, created_at, updated_at
	`

	var hit SanctionsHit
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query, clearedBy, reason, id).Scan(
		&hit.ID, &hit.ScreeningType, &hit.CustomerID, &hit.CustomerName, &hit.TransactionID,
		&hit.ListName, &hit.MatchedName, &hit.MatchScore, &hit.MatchType, &hit.EntityType,
		&hit.SanctionsProgram, &hit.SanctionsCountry, &hit.Status,
		&hit.ClearedBy, &hit.ClearedAt, &hit.ClearanceReason, &evidence, &hit.CreatedAt, &hit.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSanctionsHitNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		hit.Evidence = json.RawMessage(evidence.String)
	}

	return &hit, nil
}

// listFraudAlerts retrieves fraud alerts with filtering.
func (s *Service) listFraudAlerts(ctx context.Context, filter FraudAlertFilter) ([]FraudAlert, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.Severity != nil {
		conditions = append(conditions, fmt.Sprintf("severity = $%d", argIdx))
		args = append(args, *filter.Severity)
		argIdx++
	}
	if filter.AlertType != nil {
		conditions = append(conditions, fmt.Sprintf("alert_type = $%d", argIdx))
		args = append(args, *filter.AlertType)
		argIdx++
	}
	if filter.AssignedTo != nil {
		conditions = append(conditions, fmt.Sprintf("assigned_to = $%d", argIdx))
		args = append(args, *filter.AssignedTo)
		argIdx++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM fraud_alert " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, alert_type, severity, customer_id, customer_name, transaction_id, wallet_id,
			amount, currency, risk_score, risk_factors, description, status,
			assigned_to, assigned_at, resolved_at, resolution, evidence, created_at, updated_at
		FROM fraud_alert
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	alerts := []FraudAlert{}
	for rows.Next() {
		var alert FraudAlert
		var amount decimal.NullDecimal
		var currency sql.NullString
		var walletID, transactionID, evidence, resolution sql.NullString
		var riskFactors []string
		err := rows.Scan(
			&alert.ID, &alert.AlertType, &alert.Severity, &alert.CustomerID, &alert.CustomerName, &transactionID, &walletID,
			&amount, &currency, &alert.RiskScore, &riskFactors, &alert.Description, &alert.Status,
			&alert.AssignedTo, &alert.AssignedAt, &alert.ResolvedAt, &resolution, &evidence, &alert.CreatedAt, &alert.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		if amount.Valid {
			alert.Amount = amount.Decimal
		}
		if currency.Valid {
			alert.Currency = currency.String
		}
		if walletID.Valid {
			alert.WalletID = &walletID.String
		}
		if transactionID.Valid {
			alert.TransactionID = &transactionID.String
		}
		if evidence.Valid {
			alert.Evidence = json.RawMessage(evidence.String)
		}
		if resolution.Valid {
			alert.Resolution = &resolution.String
		}
		alert.RiskFactors = riskFactors
		alerts = append(alerts, alert)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return alerts, total, nil
}

// getFraudAlert retrieves a fraud alert by ID.
func (s *Service) getFraudAlert(ctx context.Context, id string) (*FraudAlert, error) {
	query := `
		SELECT id, alert_type, severity, customer_id, customer_name, transaction_id, wallet_id,
			amount, currency, risk_score, risk_factors, description, status,
			assigned_to, assigned_at, resolved_at, resolution, evidence, created_at, updated_at
		FROM fraud_alert
		WHERE id = $1
	`

	var alert FraudAlert
	var amount decimal.NullDecimal
	var currency sql.NullString
	var walletID, transactionID, evidence, resolution sql.NullString
	var riskFactors []string
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&alert.ID, &alert.AlertType, &alert.Severity, &alert.CustomerID, &alert.CustomerName, &transactionID, &walletID,
		&amount, &currency, &alert.RiskScore, &riskFactors, &alert.Description, &alert.Status,
		&alert.AssignedTo, &alert.AssignedAt, &alert.ResolvedAt, &resolution, &evidence, &alert.CreatedAt, &alert.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFraudAlertNotFound
		}
		return nil, err
	}
	if amount.Valid {
		alert.Amount = amount.Decimal
	}
	if currency.Valid {
		alert.Currency = currency.String
	}
	if walletID.Valid {
		alert.WalletID = &walletID.String
	}
	if transactionID.Valid {
		alert.TransactionID = &transactionID.String
	}
	if evidence.Valid {
		alert.Evidence = json.RawMessage(evidence.String)
	}
	if resolution.Valid {
		alert.Resolution = &resolution.String
	}
	alert.RiskFactors = riskFactors

	return &alert, nil
}

// assignFraudAlert assigns a fraud alert to a user.
func (s *Service) assignFraudAlert(ctx context.Context, params AssignAlertParams) (*FraudAlert, error) {
	query := `
		UPDATE fraud_alert
		SET assigned_to = $1, assigned_at = NOW(), status = 'investigating', updated_at = NOW()
		WHERE id = $2
		RETURNING id, alert_type, severity, customer_id, customer_name, transaction_id, wallet_id,
			amount, currency, risk_score, risk_factors, description, status,
			assigned_to, assigned_at, resolved_at, resolution, evidence, created_at, updated_at
	`

	var alert FraudAlert
	var amount decimal.NullDecimal
	var currency sql.NullString
	var walletID, transactionID, evidence, resolution sql.NullString
	var riskFactors []string
	err := s.db.QueryRowContext(ctx, query, params.AssignedTo, params.AlertID).Scan(
		&alert.ID, &alert.AlertType, &alert.Severity, &alert.CustomerID, &alert.CustomerName, &transactionID, &walletID,
		&amount, &currency, &alert.RiskScore, &riskFactors, &alert.Description, &alert.Status,
		&alert.AssignedTo, &alert.AssignedAt, &alert.ResolvedAt, &resolution, &evidence, &alert.CreatedAt, &alert.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFraudAlertNotFound
		}
		return nil, err
	}
	if amount.Valid {
		alert.Amount = amount.Decimal
	}
	if currency.Valid {
		alert.Currency = currency.String
	}
	if walletID.Valid {
		alert.WalletID = &walletID.String
	}
	if transactionID.Valid {
		alert.TransactionID = &transactionID.String
	}
	if evidence.Valid {
		alert.Evidence = json.RawMessage(evidence.String)
	}
	if resolution.Valid {
		alert.Resolution = &resolution.String
	}
	alert.RiskFactors = riskFactors

	return &alert, nil
}

// resolveFraudAlert resolves a fraud alert.
func (s *Service) resolveFraudAlert(ctx context.Context, params ResolveAlertParams) (*FraudAlert, error) {
	query := `
		UPDATE fraud_alert
		SET status = $1, resolution = $2, resolved_at = NOW(), updated_at = NOW()
		WHERE id = $3
		RETURNING id, alert_type, severity, customer_id, customer_name, transaction_id, wallet_id,
			amount, currency, risk_score, risk_factors, description, status,
			assigned_to, assigned_at, resolved_at, resolution, evidence, created_at, updated_at
	`

	var alert FraudAlert
	var amount decimal.NullDecimal
	var currency sql.NullString
	var walletID, transactionID, evidence, resolution sql.NullString
	var riskFactors []string
	err := s.db.QueryRowContext(ctx, query, params.Status, params.Resolution, params.AlertID).Scan(
		&alert.ID, &alert.AlertType, &alert.Severity, &alert.CustomerID, &alert.CustomerName, &transactionID, &walletID,
		&amount, &currency, &alert.RiskScore, &riskFactors, &alert.Description, &alert.Status,
		&alert.AssignedTo, &alert.AssignedAt, &alert.ResolvedAt, &resolution, &evidence, &alert.CreatedAt, &alert.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFraudAlertNotFound
		}
		return nil, err
	}
	if amount.Valid {
		alert.Amount = amount.Decimal
	}
	if currency.Valid {
		alert.Currency = currency.String
	}
	if walletID.Valid {
		alert.WalletID = &walletID.String
	}
	if transactionID.Valid {
		alert.TransactionID = &transactionID.String
	}
	if evidence.Valid {
		alert.Evidence = json.RawMessage(evidence.String)
	}
	if resolution.Valid {
		alert.Resolution = &resolution.String
	}
	alert.RiskFactors = riskFactors

	return &alert, nil
}

// getComplianceStats retrieves compliance statistics.
func (s *Service) getComplianceStats(ctx context.Context) (*ComplianceStats, error) {
	stats := &ComplianceStats{
		Timestamp: time.Now(),
	}

	today := time.Now().Format("2006-01-02")
	weekAgo := time.Now().AddDate(0, 0, -7).Format("2006-01-02")

	// Open AML alerts
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM aml_alert WHERE status IN ('open', 'investigating')").Scan(&stats.OpenAMLAlerts)

	// Open sanctions hits
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM sanctions_hit WHERE status = 'pending'").Scan(&stats.OpenSanctionsHits)

	// Open fraud alerts
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM fraud_alert WHERE status IN ('open', 'investigating')").Scan(&stats.OpenFraudAlerts)

	// High severity count
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM aml_alert WHERE severity = 'high' AND status IN ('open', 'investigating')").Scan(&stats.HighSeverityCount)
	var highFraud int64
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM fraud_alert WHERE severity = 'critical' AND status IN ('open', 'investigating')").Scan(&highFraud)
	stats.HighSeverityCount += highFraud

	// Pending actions (assigned but not resolved)
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM aml_alert WHERE assigned_to IS NOT NULL AND resolved_at IS NULL").Scan(&stats.PendingActions)
	var pendingFraud int64
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM fraud_alert WHERE assigned_to IS NOT NULL AND resolved_at IS NULL").Scan(&pendingFraud)
	stats.PendingActions += pendingFraud

	// Today alerts
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM aml_alert WHERE DATE(created_at) = $1", today).Scan(&stats.TodayAlerts)
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM fraud_alert WHERE DATE(created_at) = $1", today).Scan(&stats.TodayAlerts)

	// Week alerts
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM aml_alert WHERE DATE(created_at) >= $1", weekAgo).Scan(&stats.WeekAlerts)
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM fraud_alert WHERE DATE(created_at) >= $1", weekAgo).Scan(&stats.WeekAlerts)

	return stats, nil
}

// createAMLAlert creates a new AML alert.
func (s *Service) createAMLAlert(ctx context.Context, alert *AMLAlert) (*AMLAlert, error) {
	id := idgen.New()

	query := `
		INSERT INTO aml_alert (
			id, alert_type, severity, customer_id, customer_name, transaction_id,
			amount, currency, rule_triggered, rule_description, evidence, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW(), NOW()
		)
		RETURNING id, alert_type, severity, customer_id, customer_name, transaction_id,
			amount, currency, rule_triggered, rule_description, evidence,
			status, assigned_to, assigned_at, resolved_at, resolution, created_at, updated_at
	`

	var created AMLAlert
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query,
		id, alert.AlertType, alert.Severity, alert.CustomerID, alert.CustomerName, alert.TransactionID,
		alert.Amount, alert.Currency, alert.RuleTriggered, alert.RuleDescription, alert.Evidence, "open",
	).Scan(
		&created.ID, &created.AlertType, &created.Severity, &created.CustomerID, &created.CustomerName, &created.TransactionID,
		&created.Amount, &created.Currency, &created.RuleTriggered, &created.RuleDescription, &evidence,
		&created.Status, &created.AssignedTo, &created.AssignedAt, &created.ResolvedAt, &created.Resolution, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if evidence.Valid {
		created.Evidence = json.RawMessage(evidence.String)
	}

	return &created, nil
}

// createFraudAlert creates a new fraud alert.
func (s *Service) createFraudAlert(ctx context.Context, alert *FraudAlert) (*FraudAlert, error) {
	id := idgen.New()

	query := `
		INSERT INTO fraud_alert (
			id, alert_type, severity, customer_id, customer_name, transaction_id, wallet_id,
			amount, currency, risk_score, risk_factors, description, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW(), NOW()
		)
		RETURNING id, alert_type, severity, customer_id, customer_name, transaction_id, wallet_id,
			amount, currency, risk_score, risk_factors, description, status,
			assigned_to, assigned_at, resolved_at, resolution, evidence, created_at, updated_at
	`

	var created FraudAlert
	var amount decimal.NullDecimal
	var currency sql.NullString
	var walletID, transactionID, evidence, resolution sql.NullString
	var riskFactors []string
	err := s.db.QueryRowContext(ctx, query,
		id, alert.AlertType, alert.Severity, alert.CustomerID, alert.CustomerName, alert.TransactionID, alert.WalletID,
		alert.Amount, alert.Currency, alert.RiskScore, alert.RiskFactors, alert.Description, "open",
	).Scan(
		&created.ID, &created.AlertType, &created.Severity, &created.CustomerID, &created.CustomerName, &transactionID, &walletID,
		&amount, &currency, &created.RiskScore, &riskFactors, &created.Description, &created.Status,
		&created.AssignedTo, &created.AssignedAt, &created.ResolvedAt, &resolution, &evidence, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if amount.Valid {
		created.Amount = amount.Decimal
	}
	if currency.Valid {
		created.Currency = currency.String
	}
	if walletID.Valid {
		created.WalletID = &walletID.String
	}
	if transactionID.Valid {
		created.TransactionID = &transactionID.String
	}
	if evidence.Valid {
		created.Evidence = json.RawMessage(evidence.String)
	}
	created.RiskFactors = riskFactors

	return &created, nil
}

// createSanctionsHit creates a new sanctions screening hit.
func (s *Service) createSanctionsHit(ctx context.Context, hit *SanctionsHit) (*SanctionsHit, error) {
	id := idgen.New()

	query := `
		INSERT INTO sanctions_hit (
			id, screening_type, customer_id, customer_name, transaction_id,
			list_name, matched_name, match_score, match_type, entity_type,
			sanctions_program, sanctions_country, status, evidence, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NOW(), NOW()
		)
		RETURNING id, screening_type, customer_id, customer_name, transaction_id,
			list_name, matched_name, match_score, match_type, entity_type,
			sanctions_program, sanctions_country, status,
			cleared_by, cleared_at, clearance_reason, evidence, created_at, updated_at
	`

	var created SanctionsHit
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query,
		id, hit.ScreeningType, hit.CustomerID, hit.CustomerName, hit.TransactionID,
		hit.ListName, hit.MatchedName, hit.MatchScore, hit.MatchType, hit.EntityType,
		hit.SanctionsProgram, hit.SanctionsCountry, "pending", hit.Evidence,
	).Scan(
		&created.ID, &created.ScreeningType, &created.CustomerID, &created.CustomerName, &created.TransactionID,
		&created.ListName, &created.MatchedName, &created.MatchScore, &created.MatchType, &created.EntityType,
		&created.SanctionsProgram, &created.SanctionsCountry, &created.Status,
		&created.ClearedBy, &created.ClearedAt, &created.ClearanceReason, &evidence, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if evidence.Valid {
		created.Evidence = json.RawMessage(evidence.String)
	}

	return &created, nil
}

// escalateAMLAlert escalates an AML alert.
func (s *Service) escalateAMLAlert(ctx context.Context, alertID string, userID string, reason string) (*AMLAlert, error) {
	query := `
		UPDATE aml_alert
		SET status = 'escalated', resolution = $1, resolved_at = NOW(), updated_at = NOW()
		WHERE id = $2
		RETURNING id, alert_type, severity, customer_id, customer_name, transaction_id,
			amount, currency, rule_triggered, rule_description, evidence,
			status, assigned_to, assigned_at, resolved_at, resolution, created_at, updated_at
	`

	var alert AMLAlert
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query, reason, alertID).Scan(
		&alert.ID, &alert.AlertType, &alert.Severity, &alert.CustomerID, &alert.CustomerName, &alert.TransactionID,
		&alert.Amount, &alert.Currency, &alert.RuleTriggered, &alert.RuleDescription, &evidence,
		&alert.Status, &alert.AssignedTo, &alert.AssignedAt, &alert.ResolvedAt, &alert.Resolution, &alert.CreatedAt, &alert.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAMLAlertNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		alert.Evidence = json.RawMessage(evidence.String)
	}

	return &alert, nil
}

// escalateSanctionsHit escalates a sanctions hit.
func (s *Service) escalateSanctionsHit(ctx context.Context, hitID string, userID string, reason string) (*SanctionsHit, error) {
	query := `
		UPDATE sanctions_hit
		SET status = 'escalated', clearance_reason = $1, updated_at = NOW()
		WHERE id = $2
		RETURNING id, screening_type, customer_id, customer_name, transaction_id,
			list_name, matched_name, match_score, match_type, entity_type,
			sanctions_program, sanctions_country, status,
			cleared_by, cleared_at, clearance_reason, evidence, created_at, updated_at
	`

	var hit SanctionsHit
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query, reason, hitID).Scan(
		&hit.ID, &hit.ScreeningType, &hit.CustomerID, &hit.CustomerName, &hit.TransactionID,
		&hit.ListName, &hit.MatchedName, &hit.MatchScore, &hit.MatchType, &hit.EntityType,
		&hit.SanctionsProgram, &hit.SanctionsCountry, &hit.Status,
		&hit.ClearedBy, &hit.ClearedAt, &hit.ClearanceReason, &evidence, &hit.CreatedAt, &hit.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSanctionsHitNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		hit.Evidence = json.RawMessage(evidence.String)
	}

	return &hit, nil
}

// listAMLRules retrieves AML rules.
func (s *Service) listAMLRules(ctx context.Context) ([]AMLRule, error) {
	query := `
		SELECT id, rule_name, description, rule_type, severity, conditions, is_active, created_at, updated_at
		FROM aml_rule
		WHERE is_active = true
		ORDER BY created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules := []AMLRule{}
	for rows.Next() {
		var rule AMLRule
		var conditions sql.NullString
		err := rows.Scan(&rule.ID, &rule.RuleName, &rule.Description, &rule.RuleType, &rule.Severity, &conditions, &rule.IsActive, &rule.CreatedAt, &rule.UpdatedAt)
		if err != nil {
			return nil, err
		}
		if conditions.Valid {
			rule.Conditions = json.RawMessage(conditions.String)
		}
		rules = append(rules, rule)
	}

	return rules, rows.Err()
}

// listPEPMatches retrieves PEP matches.
func (s *Service) listPEPMatches(ctx context.Context) ([]PEPMatch, error) {
	query := `
		SELECT id, customer_id, customer_name, matched_name, match_score, pep_role, country, status, verified_by, verified_at, created_at, updated_at
		FROM pep_match
		WHERE status = 'pending'
		ORDER BY match_score DESC, created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := []PEPMatch{}
	for rows.Next() {
		var match PEPMatch
		err := rows.Scan(&match.ID, &match.CustomerID, &match.CustomerName, &match.MatchedName, &match.MatchScore, &match.PEPRole, &match.Country, &match.Status, &match.VerifiedBy, &match.VerifiedAt, &match.CreatedAt, &match.UpdatedAt)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, rows.Err()
}

// Compliance Case Repository Methods

// listComplianceCases retrieves compliance cases with filtering.
func (s *Service) listComplianceCases(ctx context.Context, filter ComplianceCaseFilter) ([]ComplianceCase, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.CaseType != nil {
		conditions = append(conditions, fmt.Sprintf("case_type = $%d", argIdx))
		args = append(args, *filter.CaseType)
		argIdx++
	}
	if filter.Priority != nil {
		conditions = append(conditions, fmt.Sprintf("priority = $%d", argIdx))
		args = append(args, *filter.Priority)
		argIdx++
	}
	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.SubjectID != nil {
		conditions = append(conditions, fmt.Sprintf("subject_id = $%d", argIdx))
		args = append(args, *filter.SubjectID)
		argIdx++
	}
	if filter.AssignedTo != nil {
		conditions = append(conditions, fmt.Sprintf("assigned_to = $%d", argIdx))
		args = append(args, *filter.AssignedTo)
		argIdx++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM compliance_case " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, case_number, case_type, priority, status, subject_id, subject_type, subject_name,
			related_alert_id, assigned_to, assigned_at, description, resolution, resolved_at,
			resolved_by, notes, created_at, updated_at
		FROM compliance_case
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	cases := []ComplianceCase{}
	for rows.Next() {
		var c ComplianceCase
		var relatedAlertID, assignedTo, resolution, resolvedBy sql.NullString
		var assignedAt, resolvedAt sql.NullTime
		var notes sql.NullString

		err := rows.Scan(
			&c.ID, &c.CaseNumber, &c.CaseType, &c.Priority, &c.Status, &c.SubjectID, &c.SubjectType,
			&c.SubjectName, &relatedAlertID, &assignedTo, &assignedAt, &c.Description, &resolution,
			&resolvedAt, &resolvedBy, &notes, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if relatedAlertID.Valid {
			c.RelatedAlertID = &relatedAlertID.String
		}
		if assignedTo.Valid {
			c.AssignedTo = &assignedTo.String
		}
		if assignedAt.Valid {
			c.AssignedAt = &assignedAt.Time
		}
		if resolution.Valid {
			c.Resolution = &resolution.String
		}
		if resolvedAt.Valid {
			c.ResolvedAt = &resolvedAt.Time
		}
		if resolvedBy.Valid {
			c.ResolvedBy = &resolvedBy.String
		}
		if notes.Valid {
			c.Notes = json.RawMessage(notes.String)
		}

		cases = append(cases, c)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return cases, total, nil
}

// getComplianceCase retrieves a compliance case by ID.
func (s *Service) getComplianceCase(ctx context.Context, id string) (*ComplianceCase, error) {
	query := `
		SELECT id, case_number, case_type, priority, status, subject_id, subject_type, subject_name,
			related_alert_id, assigned_to, assigned_at, description, resolution, resolved_at,
			resolved_by, notes, created_at, updated_at
		FROM compliance_case
		WHERE id = $1
	`

	var c ComplianceCase
	var relatedAlertID, assignedTo, resolution, resolvedBy sql.NullString
	var assignedAt, resolvedAt sql.NullTime
	var notes sql.NullString

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID, &c.CaseNumber, &c.CaseType, &c.Priority, &c.Status, &c.SubjectID, &c.SubjectType,
		&c.SubjectName, &relatedAlertID, &assignedTo, &assignedAt, &c.Description, &resolution,
		&resolvedAt, &resolvedBy, &notes, &c.CreatedAt, &c.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrComplianceCaseNotFound
		}
		return nil, err
	}

	if relatedAlertID.Valid {
		c.RelatedAlertID = &relatedAlertID.String
	}
	if assignedTo.Valid {
		c.AssignedTo = &assignedTo.String
	}
	if assignedAt.Valid {
		c.AssignedAt = &assignedAt.Time
	}
	if resolution.Valid {
		c.Resolution = &resolution.String
	}
	if resolvedAt.Valid {
		c.ResolvedAt = &resolvedAt.Time
	}
	if resolvedBy.Valid {
		c.ResolvedBy = &resolvedBy.String
	}
	if notes.Valid {
		c.Notes = json.RawMessage(notes.String)
	}

	return &c, nil
}

// createComplianceCase creates a new compliance case.
func (s *Service) createComplianceCase(ctx context.Context, params CreateComplianceCaseParams) (*ComplianceCase, error) {
	// Generate case number
	caseNumber := fmt.Sprintf("CASE-%d-%s", time.Now().Unix(), idgen.New()[:8])

	id := idgen.New()
	
	// Get subject name
	var subjectName string
	if params.SubjectType == "customer" {
		s.db.QueryRowContext(ctx, 
			"SELECT COALESCE(first_name || ' ' || last_name, first_name) FROM customer WHERE id = $1",
			params.SubjectID).Scan(&subjectName)
	} else if params.SubjectType == "business" {
		s.db.QueryRowContext(ctx,
			"SELECT name FROM business WHERE id = $1",
			params.SubjectID).Scan(&subjectName)
	}

	query := `
		INSERT INTO compliance_case (
			id, case_number, case_type, priority, status, subject_id, subject_type, subject_name,
			related_alert_id, description, assigned_to, created_at, updated_at
		) VALUES ($1, $2, $3, $4, 'open', $5, $6, $7, $8, $9, $10, NOW(), NOW())
		RETURNING id, case_number, case_type, priority, status, subject_id, subject_type, subject_name,
			related_alert_id, assigned_to, assigned_at, description, resolution, resolved_at,
			resolved_by, notes, created_at, updated_at
	`

	var c ComplianceCase
	var relatedAlertID, assignedTo, resolution, resolvedBy sql.NullString
	var assignedAt, resolvedAt sql.NullTime
	var notes sql.NullString

	err := s.db.QueryRowContext(ctx, query,
		id, caseNumber, params.CaseType, params.Priority, params.SubjectID, params.SubjectType,
		subjectName, params.RelatedAlertID, params.Description, params.AssignedTo,
	).Scan(
		&c.ID, &c.CaseNumber, &c.CaseType, &c.Priority, &c.Status, &c.SubjectID, &c.SubjectType,
		&c.SubjectName, &relatedAlertID, &assignedTo, &assignedAt, &c.Description, &resolution,
		&resolvedAt, &resolvedBy, &notes, &c.CreatedAt, &c.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	if relatedAlertID.Valid {
		c.RelatedAlertID = &relatedAlertID.String
	}
	if assignedTo.Valid {
		c.AssignedTo = &assignedTo.String
	}
	if assignedAt.Valid {
		c.AssignedAt = &assignedAt.Time
	}
	if resolution.Valid {
		c.Resolution = &resolution.String
	}
	if resolvedAt.Valid {
		c.ResolvedAt = &resolvedAt.Time
	}
	if resolvedBy.Valid {
		c.ResolvedBy = &resolvedBy.String
	}
	if notes.Valid {
		c.Notes = json.RawMessage(notes.String)
	}

	return &c, nil
}

// updateComplianceCase updates a compliance case.
func (s *Service) updateComplianceCase(ctx context.Context, id string, params UpdateComplianceCaseParams) (*ComplianceCase, error) {
	var setParts []string
	var args []any
	argIdx := 1

	if params.Priority != nil {
		setParts = append(setParts, fmt.Sprintf("priority = $%d", argIdx))
		args = append(args, *params.Priority)
		argIdx++
	}
	if params.Status != nil {
		setParts = append(setParts, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *params.Status)
		argIdx++
		
		if *params.Status == "resolved" || *params.Status == "closed" {
			setParts = append(setParts, fmt.Sprintf("resolved_at = $%d", argIdx))
			args = append(args, time.Now())
			argIdx++
		}
	}
	if params.AssignedTo != nil {
		setParts = append(setParts, fmt.Sprintf("assigned_to = $%d", argIdx))
		args = append(args, *params.AssignedTo)
		argIdx++
		setParts = append(setParts, fmt.Sprintf("assigned_at = $%d", argIdx))
		args = append(args, time.Now())
		argIdx++
	}
	if params.Resolution != nil {
		setParts = append(setParts, fmt.Sprintf("resolution = $%d", argIdx))
		args = append(args, *params.Resolution)
		argIdx++
	}
	if params.Notes != nil {
		setParts = append(setParts, fmt.Sprintf("notes = $%d", argIdx))
		args = append(args, params.Notes)
		argIdx++
	}

	if len(setParts) == 0 {
		return s.getComplianceCase(ctx, id)
	}

	setParts = append(setParts, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE compliance_case
		SET %s
		WHERE id = $%d
		RETURNING id, case_number, case_type, priority, status, subject_id, subject_type, subject_name,
			related_alert_id, assigned_to, assigned_at, description, resolution, resolved_at,
			resolved_by, notes, created_at, updated_at
	`, strings.Join(setParts, ", "), argIdx)

	var c ComplianceCase
	var relatedAlertID, assignedTo, resolution, resolvedBy sql.NullString
	var assignedAt, resolvedAt sql.NullTime
	var notes sql.NullString

	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&c.ID, &c.CaseNumber, &c.CaseType, &c.Priority, &c.Status, &c.SubjectID, &c.SubjectType,
		&c.SubjectName, &relatedAlertID, &assignedTo, &assignedAt, &c.Description, &resolution,
		&resolvedAt, &resolvedBy, &notes, &c.CreatedAt, &c.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrComplianceCaseNotFound
		}
		return nil, err
	}

	if relatedAlertID.Valid {
		c.RelatedAlertID = &relatedAlertID.String
	}
	if assignedTo.Valid {
		c.AssignedTo = &assignedTo.String
	}
	if assignedAt.Valid {
		c.AssignedAt = &assignedAt.Time
	}
	if resolution.Valid {
		c.Resolution = &resolution.String
	}
	if resolvedAt.Valid {
		c.ResolvedAt = &resolvedAt.Time
	}
	if resolvedBy.Valid {
		c.ResolvedBy = &resolvedBy.String
	}
	if notes.Valid {
		c.Notes = json.RawMessage(notes.String)
	}

	return &c, nil
}

// STR Record Repository Methods

// listSTRRecords retrieves STR records with filtering.
func (s *Service) listSTRRecords(ctx context.Context, filter STRRecordFilter) ([]STRRecord, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.CustomerID != nil {
		conditions = append(conditions, fmt.Sprintf("customer_id = $%d", argIdx))
		args = append(args, *filter.CustomerID)
		argIdx++
	}
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, *filter.FromDate)
		argIdx++
	}
	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIdx))
		args = append(args, *filter.ToDate)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM str_record " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, report_number, customer_id, customer_name, transaction_id, transaction_ref,
			amount, currency, suspicion_reason, suspicion_details, status, submitted_to,
			submitted_at, submitted_by, acknowledged_at, reference_number, closure_reason,
			closed_at, closed_by, supporting_docs, created_at, updated_at
		FROM str_record
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	records := []STRRecord{}
	for rows.Next() {
		var r STRRecord
		var transactionID, transactionRef, submittedBy, referenceNumber, closureReason, closedBy sql.NullString
		var submittedAt, acknowledgedAt, closedAt sql.NullTime
		var docs sql.NullString

		err := rows.Scan(
			&r.ID, &r.ReportNumber, &r.CustomerID, &r.CustomerName, &transactionID, &transactionRef,
			&r.Amount, &r.Currency, &r.SuspicionReason, &r.SuspicionDetails, &r.Status, &r.SubmittedTo,
			&submittedAt, &submittedBy, &acknowledgedAt, &referenceNumber, &closureReason,
			&closedAt, &closedBy, &docs, &r.CreatedAt, &r.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if transactionID.Valid {
			r.TransactionID = &transactionID.String
		}
		if transactionRef.Valid {
			r.TransactionRef = &transactionRef.String
		}
		if submittedAt.Valid {
			r.SubmittedAt = &submittedAt.Time
		}
		if submittedBy.Valid {
			r.SubmittedBy = &submittedBy.String
		}
		if acknowledgedAt.Valid {
			r.AcknowledgedAt = &acknowledgedAt.Time
		}
		if referenceNumber.Valid {
			r.ReferenceNumber = &referenceNumber.String
		}
		if closureReason.Valid {
			r.ClosureReason = &closureReason.String
		}
		if closedAt.Valid {
			r.ClosedAt = &closedAt.Time
		}
		if closedBy.Valid {
			r.ClosedBy = &closedBy.String
		}
		if docs.Valid {
			r.SupportingDocs = json.RawMessage(docs.String)
		}

		records = append(records, r)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// getSTRRecord retrieves an STR record by ID.
func (s *Service) getSTRRecord(ctx context.Context, id string) (*STRRecord, error) {
	query := `
		SELECT id, report_number, customer_id, customer_name, transaction_id, transaction_ref,
			amount, currency, suspicion_reason, suspicion_details, status, submitted_to,
			submitted_at, submitted_by, acknowledged_at, reference_number, closure_reason,
			closed_at, closed_by, supporting_docs, created_at, updated_at
		FROM str_record
		WHERE id = $1
	`

	var r STRRecord
	var transactionID, transactionRef, submittedBy, referenceNumber, closureReason, closedBy sql.NullString
	var submittedAt, acknowledgedAt, closedAt sql.NullTime
	var docs sql.NullString

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&r.ID, &r.ReportNumber, &r.CustomerID, &r.CustomerName, &transactionID, &transactionRef,
		&r.Amount, &r.Currency, &r.SuspicionReason, &r.SuspicionDetails, &r.Status, &r.SubmittedTo,
		&submittedAt, &submittedBy, &acknowledgedAt, &referenceNumber, &closureReason,
		&closedAt, &closedBy, &docs, &r.CreatedAt, &r.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSTRNotFound
		}
		return nil, err
	}

	if transactionID.Valid {
		r.TransactionID = &transactionID.String
	}
	if transactionRef.Valid {
		r.TransactionRef = &transactionRef.String
	}
	if submittedAt.Valid {
		r.SubmittedAt = &submittedAt.Time
	}
	if submittedBy.Valid {
		r.SubmittedBy = &submittedBy.String
	}
	if acknowledgedAt.Valid {
		r.AcknowledgedAt = &acknowledgedAt.Time
	}
	if referenceNumber.Valid {
		r.ReferenceNumber = &referenceNumber.String
	}
	if closureReason.Valid {
		r.ClosureReason = &closureReason.String
	}
	if closedAt.Valid {
		r.ClosedAt = &closedAt.Time
	}
	if closedBy.Valid {
		r.ClosedBy = &closedBy.String
	}
	if docs.Valid {
		r.SupportingDocs = json.RawMessage(docs.String)
	}

	return &r, nil
}

// createSTRRecord creates a new STR record.
func (s *Service) createSTRRecord(ctx context.Context, params CreateSTRParams) (*STRRecord, error) {
	// Generate report number
	reportNumber := fmt.Sprintf("STR-%d-%s", time.Now().Unix(), idgen.New()[:8])

	id := idgen.New()
	
	// Get customer name
	var customerName string
	s.db.QueryRowContext(ctx, 
		"SELECT COALESCE(first_name || ' ' || last_name, first_name) FROM customer WHERE id = $1",
		params.CustomerID).Scan(&customerName)

	query := `
		INSERT INTO str_record (
			id, report_number, customer_id, customer_name, transaction_id, transaction_ref,
			amount, currency, suspicion_reason, suspicion_details, status, submitted_to,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'draft', $11, NOW(), NOW())
		RETURNING id, report_number, customer_id, customer_name, transaction_id, transaction_ref,
			amount, currency, suspicion_reason, suspicion_details, status, submitted_to,
			submitted_at, submitted_by, acknowledged_at, reference_number, closure_reason,
			closed_at, closed_by, supporting_docs, created_at, updated_at
	`

	var r STRRecord
	var transactionID, transactionRef, submittedBy, referenceNumber, closureReason, closedBy sql.NullString
	var submittedAt, acknowledgedAt, closedAt sql.NullTime
	var docs sql.NullString

	err := s.db.QueryRowContext(ctx, query,
		id, reportNumber, params.CustomerID, customerName, params.TransactionID, params.TransactionRef,
		params.Amount, params.Currency, params.SuspicionReason, params.SuspicionDetails, params.SubmittedTo,
	).Scan(
		&r.ID, &r.ReportNumber, &r.CustomerID, &r.CustomerName, &transactionID, &transactionRef,
		&r.Amount, &r.Currency, &r.SuspicionReason, &r.SuspicionDetails, &r.Status, &r.SubmittedTo,
		&submittedAt, &submittedBy, &acknowledgedAt, &referenceNumber, &closureReason,
		&closedAt, &closedBy, &docs, &r.CreatedAt, &r.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	if transactionID.Valid {
		r.TransactionID = &transactionID.String
	}
	if transactionRef.Valid {
		r.TransactionRef = &transactionRef.String
	}
	if submittedAt.Valid {
		r.SubmittedAt = &submittedAt.Time
	}
	if submittedBy.Valid {
		r.SubmittedBy = &submittedBy.String
	}
	if acknowledgedAt.Valid {
		r.AcknowledgedAt = &acknowledgedAt.Time
	}
	if referenceNumber.Valid {
		r.ReferenceNumber = &referenceNumber.String
	}
	if closureReason.Valid {
		r.ClosureReason = &closureReason.String
	}
	if closedAt.Valid {
		r.ClosedAt = &closedAt.Time
	}
	if closedBy.Valid {
		r.ClosedBy = &closedBy.String
	}
	if docs.Valid {
		r.SupportingDocs = json.RawMessage(docs.String)
	}

	return &r, nil
}

// submitSTR submits an STR to authorities.
func (s *Service) submitSTR(ctx context.Context, id string, params SubmitSTRParams) (*STRRecord, error) {
	query := `
		UPDATE str_record
		SET status = 'submitted', submitted_at = NOW(), submitted_by = $1, updated_at = NOW()
		WHERE id = $2 AND status = 'draft'
		RETURNING id, report_number, customer_id, customer_name, transaction_id, transaction_ref,
			amount, currency, suspicion_reason, suspicion_details, status, submitted_to,
			submitted_at, submitted_by, acknowledged_at, reference_number, closure_reason,
			closed_at, closed_by, supporting_docs, created_at, updated_at
	`

	var r STRRecord
	var transactionID, transactionRef, submittedBy, referenceNumber, closureReason, closedBy sql.NullString
	var submittedAt, acknowledgedAt, closedAt sql.NullTime
	var docs sql.NullString

	err := s.db.QueryRowContext(ctx, query, params.SubmittedBy, id).Scan(
		&r.ID, &r.ReportNumber, &r.CustomerID, &r.CustomerName, &transactionID, &transactionRef,
		&r.Amount, &r.Currency, &r.SuspicionReason, &r.SuspicionDetails, &r.Status, &r.SubmittedTo,
		&submittedAt, &submittedBy, &acknowledgedAt, &referenceNumber, &closureReason,
		&closedAt, &closedBy, &docs, &r.CreatedAt, &r.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSTRNotFound
		}
		return nil, err
	}

	if transactionID.Valid {
		r.TransactionID = &transactionID.String
	}
	if transactionRef.Valid {
		r.TransactionRef = &transactionRef.String
	}
	if submittedAt.Valid {
		r.SubmittedAt = &submittedAt.Time
	}
	if submittedBy.Valid {
		r.SubmittedBy = &submittedBy.String
	}
	if acknowledgedAt.Valid {
		r.AcknowledgedAt = &acknowledgedAt.Time
	}
	if referenceNumber.Valid {
		r.ReferenceNumber = &referenceNumber.String
	}
	if closureReason.Valid {
		r.ClosureReason = &closureReason.String
	}
	if closedAt.Valid {
		r.ClosedAt = &closedAt.Time
	}
	if closedBy.Valid {
		r.ClosedBy = &closedBy.String
	}
	if docs.Valid {
		r.SupportingDocs = json.RawMessage(docs.String)
	}

	return &r, nil
}

// closeSTR closes an STR record.
func (s *Service) closeSTR(ctx context.Context, id string, params CloseSTRParams) (*STRRecord, error) {
	query := `
		UPDATE str_record
		SET status = 'closed', closure_reason = $1, closed_at = NOW(), closed_by = $2, updated_at = NOW()
		WHERE id = $3 AND status IN ('submitted', 'acknowledged', 'under_review')
		RETURNING id, report_number, customer_id, customer_name, transaction_id, transaction_ref,
			amount, currency, suspicion_reason, suspicion_details, status, submitted_to,
			submitted_at, submitted_by, acknowledged_at, reference_number, closure_reason,
			closed_at, closed_by, supporting_docs, created_at, updated_at
	`

	var r STRRecord
	var transactionID, transactionRef, submittedBy, referenceNumber, closureReason, closedBy sql.NullString
	var submittedAt, acknowledgedAt, closedAt sql.NullTime
	var docs sql.NullString

	err := s.db.QueryRowContext(ctx, query, params.ClosureReason, params.ClosedBy, id).Scan(
		&r.ID, &r.ReportNumber, &r.CustomerID, &r.CustomerName, &transactionID, &transactionRef,
		&r.Amount, &r.Currency, &r.SuspicionReason, &r.SuspicionDetails, &r.Status, &r.SubmittedTo,
		&submittedAt, &submittedBy, &acknowledgedAt, &referenceNumber, &closureReason,
		&closedAt, &closedBy, &docs, &r.CreatedAt, &r.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSTRNotFound
		}
		return nil, err
	}

	if transactionID.Valid {
		r.TransactionID = &transactionID.String
	}
	if transactionRef.Valid {
		r.TransactionRef = &transactionRef.String
	}
	if submittedAt.Valid {
		r.SubmittedAt = &submittedAt.Time
	}
	if submittedBy.Valid {
		r.SubmittedBy = &submittedBy.String
	}
	if acknowledgedAt.Valid {
		r.AcknowledgedAt = &acknowledgedAt.Time
	}
	if referenceNumber.Valid {
		r.ReferenceNumber = &referenceNumber.String
	}
	if closureReason.Valid {
		r.ClosureReason = &closureReason.String
	}
	if closedAt.Valid {
		r.ClosedAt = &closedAt.Time
	}
	if closedBy.Valid {
		r.ClosedBy = &closedBy.String
	}
	if docs.Valid {
		r.SupportingDocs = json.RawMessage(docs.String)
	}

	return &r, nil
}
