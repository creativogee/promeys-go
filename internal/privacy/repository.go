package privacy

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

// listDSRRequests retrieves DSR requests with filtering.
func (s *Service) listDSRRequests(ctx context.Context, filter DSRFilter) ([]DSRRequest, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.RequestType != nil {
		conditions = append(conditions, fmt.Sprintf("request_type = $%d", argIdx))
		args = append(args, *filter.RequestType)
		argIdx++
	}
	if filter.Priority != nil {
		conditions = append(conditions, fmt.Sprintf("priority = $%d", argIdx))
		args = append(args, *filter.Priority)
		argIdx++
	}
	if filter.AssignedTo != nil {
		conditions = append(conditions, fmt.Sprintf("assigned_to = $%d", argIdx))
		args = append(args, *filter.AssignedTo)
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

	countQuery := "SELECT COUNT(*) FROM dsr_request " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT id, request_type, status, customer_id, customer_name, customer_email,
			description, priority, sla_deadline, submitted_at, submitted_via,
			assigned_to, assigned_at, resolution, resolved_at, resolved_by,
			data_exported_at, export_url, evidence, created_at, updated_at
		FROM dsr_request
		%s
		ORDER BY 
			CASE status WHEN 'pending' THEN 1 WHEN 'in_progress' THEN 2 WHEN 'escalated' THEN 3 ELSE 4 END,
			sla_deadline ASC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var dsrs []DSRRequest
	for rows.Next() {
		var dsr DSRRequest
		var evidence sql.NullString
		err := rows.Scan(
			&dsr.ID, &dsr.RequestType, &dsr.Status, &dsr.CustomerID, &dsr.CustomerName, &dsr.CustomerEmail,
			&dsr.Description, &dsr.Priority, &dsr.SLADeadline, &dsr.SubmittedAt, &dsr.SubmittedVia,
			&dsr.AssignedTo, &dsr.AssignedAt, &dsr.Resolution, &dsr.ResolvedAt, &dsr.ResolvedBy,
			&dsr.DataExportedAt, &dsr.ExportURL, &evidence, &dsr.CreatedAt, &dsr.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		if evidence.Valid {
			dsr.Evidence = json.RawMessage(evidence.String)
		}
		dsrs = append(dsrs, dsr)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return dsrs, total, nil
}

func (s *Service) getDSRRequest(ctx context.Context, id string) (*DSRRequest, error) {
	query := `
		SELECT id, request_type, status, customer_id, customer_name, customer_email,
			description, priority, sla_deadline, submitted_at, submitted_via,
			assigned_to, assigned_at, resolution, resolved_at, resolved_by,
			data_exported_at, export_url, evidence, created_at, updated_at
		FROM dsr_request
		WHERE id = $1
	`

	var dsr DSRRequest
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&dsr.ID, &dsr.RequestType, &dsr.Status, &dsr.CustomerID, &dsr.CustomerName, &dsr.CustomerEmail,
		&dsr.Description, &dsr.Priority, &dsr.SLADeadline, &dsr.SubmittedAt, &dsr.SubmittedVia,
		&dsr.AssignedTo, &dsr.AssignedAt, &dsr.Resolution, &dsr.ResolvedAt, &dsr.ResolvedBy,
		&dsr.DataExportedAt, &dsr.ExportURL, &evidence, &dsr.CreatedAt, &dsr.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDSRNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		dsr.Evidence = json.RawMessage(evidence.String)
	}

	return &dsr, nil
}

func (s *Service) createDSRRequest(ctx context.Context, params CreateDSRParams, slaDeadline time.Time) (*DSRRequest, error) {
	id := idgen.New()

	var customerName, customerEmail string
	if err := s.db.QueryRowContext(ctx,
		"SELECT first_name || ' ' || last_name, email FROM customer WHERE id = $1",
		params.CustomerID,
	).Scan(&customerName, &customerEmail); err != nil {
		customerName = "Unknown"
		customerEmail = ""
	}

	query := `
		INSERT INTO dsr_request (
			id, request_type, status, customer_id, customer_name, customer_email,
			description, priority, sla_deadline, submitted_at, submitted_via, created_at, updated_at
		) VALUES (
			$1, $2, 'pending', $3, $4, $5,
			$6, 'medium', $7, NOW(), $8, NOW(), NOW()
		)
		RETURNING id, request_type, status, customer_id, customer_name, customer_email,
			description, priority, sla_deadline, submitted_at, submitted_via,
			assigned_to, assigned_at, resolution, resolved_at, resolved_by,
			data_exported_at, export_url, evidence, created_at, updated_at
	`

	var dsr DSRRequest
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query,
		id, params.RequestType, params.CustomerID, customerName, customerEmail,
		params.Description, slaDeadline, params.SubmittedVia,
	).Scan(
		&dsr.ID, &dsr.RequestType, &dsr.Status, &dsr.CustomerID, &dsr.CustomerName, &dsr.CustomerEmail,
		&dsr.Description, &dsr.Priority, &dsr.SLADeadline, &dsr.SubmittedAt, &dsr.SubmittedVia,
		&dsr.AssignedTo, &dsr.AssignedAt, &dsr.Resolution, &dsr.ResolvedAt, &dsr.ResolvedBy,
		&dsr.DataExportedAt, &dsr.ExportURL, &evidence, &dsr.CreatedAt, &dsr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if evidence.Valid {
		dsr.Evidence = json.RawMessage(evidence.String)
	}

	return &dsr, nil
}

func (s *Service) assignDSRRequest(ctx context.Context, params AssignDSRParams) (*DSRRequest, error) {
	query := `
		UPDATE dsr_request
		SET assigned_to = $1, assigned_at = NOW(), status = 'in_progress', updated_at = NOW()
		WHERE id = $2
		RETURNING id, request_type, status, customer_id, customer_name, customer_email,
			description, priority, sla_deadline, submitted_at, submitted_via,
			assigned_to, assigned_at, resolution, resolved_at, resolved_by,
			data_exported_at, export_url, evidence, created_at, updated_at
	`

	var dsr DSRRequest
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query, params.AssignedTo, params.DSRID).Scan(
		&dsr.ID, &dsr.RequestType, &dsr.Status, &dsr.CustomerID, &dsr.CustomerName, &dsr.CustomerEmail,
		&dsr.Description, &dsr.Priority, &dsr.SLADeadline, &dsr.SubmittedAt, &dsr.SubmittedVia,
		&dsr.AssignedTo, &dsr.AssignedAt, &dsr.Resolution, &dsr.ResolvedAt, &dsr.ResolvedBy,
		&dsr.DataExportedAt, &dsr.ExportURL, &evidence, &dsr.CreatedAt, &dsr.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDSRNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		dsr.Evidence = json.RawMessage(evidence.String)
	}

	return &dsr, nil
}

func (s *Service) fulfillDSRRequest(ctx context.Context, params FulfillDSRParams) (*DSRRequest, error) {
	query := `
		UPDATE dsr_request
		SET status = 'fulfilled', resolution = $1, resolved_at = NOW(), resolved_by = $2,
			data_exported_at = CASE WHEN $3 IS NOT NULL THEN NOW() ELSE data_exported_at END,
			export_url = COALESCE($3, export_url),
			updated_at = NOW()
		WHERE id = $4
		RETURNING id, request_type, status, customer_id, customer_name, customer_email,
			description, priority, sla_deadline, submitted_at, submitted_via,
			assigned_to, assigned_at, resolution, resolved_at, resolved_by,
			data_exported_at, export_url, evidence, created_at, updated_at
	`

	var dsr DSRRequest
	var evidence sql.NullString
	err := s.db.QueryRowContext(ctx, query, params.Resolution, params.ResolvedBy, params.ExportURL, params.DSRID).Scan(
		&dsr.ID, &dsr.RequestType, &dsr.Status, &dsr.CustomerID, &dsr.CustomerName, &dsr.CustomerEmail,
		&dsr.Description, &dsr.Priority, &dsr.SLADeadline, &dsr.SubmittedAt, &dsr.SubmittedVia,
		&dsr.AssignedTo, &dsr.AssignedAt, &dsr.Resolution, &dsr.ResolvedAt, &dsr.ResolvedBy,
		&dsr.DataExportedAt, &dsr.ExportURL, &evidence, &dsr.CreatedAt, &dsr.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDSRNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		dsr.Evidence = json.RawMessage(evidence.String)
	}

	return &dsr, nil
}

func (s *Service) getNDPRDashboardStats(ctx context.Context) (*NDPRDashboardStats, error) {
	stats := &NDPRDashboardStats{
		Timestamp: time.Now(),
	}

	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM dsr_request WHERE status IN ('pending', 'in_progress')").Scan(&stats.PendingDSRCount)
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM dsr_request WHERE status IN ('pending', 'in_progress') AND sla_deadline < NOW()").Scan(&stats.OverdueDSRCount)

	var totalConsents, grantedConsents int64
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM consent_record").Scan(&totalConsents)
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM consent_record WHERE granted = true").Scan(&grantedConsents)
	if totalConsents > 0 {
		stats.ConsentRatePercent = float64(grantedConsents) / float64(totalConsents) * 100
	}

	oneYearAgo := time.Now().AddDate(0, -12, 0)
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM data_breach WHERE incident_date >= $1", oneYearAgo).Scan(&stats.DataBreachCount)

	return stats, nil
}

func (s *Service) listConsents(ctx context.Context, customerID string) ([]ConsentRecord, error) {
	query := `
		SELECT id, customer_id, consent_type, granted, granted_at, revoked_at,
			version, policy_uri, policy_content_sha256, ip_address, user_agent, consent_form, created_at, updated_at
		FROM consent_record
		WHERE customer_id = $1
		ORDER BY created_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var consents []ConsentRecord
	for rows.Next() {
		var c ConsentRecord
		var consentForm sql.NullString
		var policyURI, policySHA sql.NullString
		err := rows.Scan(
			&c.ID, &c.CustomerID, &c.ConsentType, &c.Granted, &c.GrantedAt, &c.RevokedAt,
			&c.Version, &policyURI, &policySHA, &c.IPAddress, &c.UserAgent, &consentForm, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if consentForm.Valid {
			c.ConsentForm = json.RawMessage(consentForm.String)
		}
		if policyURI.Valid {
			v := policyURI.String
			c.PolicyURI = &v
		}
		if policySHA.Valid {
			v := policySHA.String
			c.PolicyContentSHA256 = &v
		}
		consents = append(consents, c)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return consents, nil
}

func (s *Service) updateConsent(ctx context.Context, customerID string, consentType string, params UpdateConsentParams, ipAddress *string) (*ConsentRecord, error) {
	id := idgen.New()

	var grantedAt, revokedAt *time.Time
	if params.Granted {
		now := time.Now()
		grantedAt = &now
	} else {
		now := time.Now()
		revokedAt = &now
	}

	version := params.Version
	if version == "" {
		version = "1.0"
	}

	var policyURI, policySHA any
	if params.PolicyURI != "" {
		policyURI = params.PolicyURI
	} else {
		policyURI = nil
	}
	if params.PolicyContentSHA256 != "" {
		policySHA = params.PolicyContentSHA256
	} else {
		policySHA = nil
	}

	query := `
		INSERT INTO consent_record (
			id, customer_id, consent_type, granted, granted_at, revoked_at,
			version, policy_uri, policy_content_sha256, ip_address, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW(), NOW()
		)
		ON CONFLICT (customer_id, consent_type) DO UPDATE SET
			granted = EXCLUDED.granted,
			granted_at = EXCLUDED.granted_at,
			revoked_at = EXCLUDED.revoked_at,
			version = EXCLUDED.version,
			policy_uri = COALESCE(EXCLUDED.policy_uri, consent_record.policy_uri),
			policy_content_sha256 = COALESCE(EXCLUDED.policy_content_sha256, consent_record.policy_content_sha256),
			ip_address = EXCLUDED.ip_address,
			updated_at = NOW()
		RETURNING id, customer_id, consent_type, granted, granted_at, revoked_at,
			version, policy_uri, policy_content_sha256, ip_address, user_agent, consent_form, created_at, updated_at
	`

	var consent ConsentRecord
	var consentForm sql.NullString
	var polURI, polSH sql.NullString
	err := s.db.QueryRowContext(ctx, query, id, customerID, consentType, params.Granted, grantedAt, revokedAt,
		version, policyURI, policySHA, ipAddress).Scan(
		&consent.ID, &consent.CustomerID, &consent.ConsentType, &consent.Granted, &consent.GrantedAt, &consent.RevokedAt,
		&consent.Version, &polURI, &polSH, &consent.IPAddress, &consent.UserAgent, &consentForm, &consent.CreatedAt, &consent.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if consentForm.Valid {
		consent.ConsentForm = json.RawMessage(consentForm.String)
	}
	if polURI.Valid {
		v := polURI.String
		consent.PolicyURI = &v
	}
	if polSH.Valid {
		v := polSH.String
		consent.PolicyContentSHA256 = &v
	}

	return &consent, nil
}

func (s *Service) createDataBreach(ctx context.Context, params CreateDataBreachParams) (*DataBreach, error) {
	id := idgen.New()

	query := `
		INSERT INTO data_breach (
			id, incident_date, discovery_date, detection_method, severity,
			affected_records, affected_customers, data_types, description,
			root_cause, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, 'investigating', NOW(), NOW()
		)
		RETURNING id, incident_date, discovery_date, detection_method, severity, status,
			affected_records, affected_customers, data_types, description,
			root_cause, remediation, reported_to_ndpc, reported_to_customers,
			resolution_notes, evidence, created_at, updated_at
	`

	breach := &DataBreach{
		ID:                id,
		IncidentDate:      params.IncidentDate,
		DiscoveryDate:     params.DiscoveryDate,
		DetectionMethod:   params.DetectionMethod,
		Severity:          params.Severity,
		AffectedRecords:   params.AffectedRecords,
		AffectedCustomers: params.AffectedCustomers,
		DataTypes:         params.DataTypes,
		Description:       params.Description,
		RootCause:         params.RootCause,
		Status:            "investigating",
	}

	var dataTypes interface{} = params.DataTypes
	var evidence sql.NullString

	err := s.db.QueryRowContext(ctx, query,
		id, params.IncidentDate, params.DiscoveryDate, params.DetectionMethod, params.Severity,
		params.AffectedRecords, params.AffectedCustomers, dataTypes, params.Description,
		params.RootCause,
	).Scan(
		&breach.ID, &breach.IncidentDate, &breach.DiscoveryDate, &breach.DetectionMethod, &breach.Severity, &breach.Status,
		&breach.AffectedRecords, &breach.AffectedCustomers, &breach.DataTypes, &breach.Description,
		&breach.RootCause, &breach.Remediation, &breach.ReportedToNDPC, &breach.ReportedToCustomers,
		&breach.ResolutionNotes, &evidence, &breach.CreatedAt, &breach.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if evidence.Valid {
		breach.Evidence = json.RawMessage(evidence.String)
	}

	return breach, nil
}

func (s *Service) getDataBreach(ctx context.Context, id string) (*DataBreach, error) {
	query := `
		SELECT id, incident_date, discovery_date, detection_method, severity, status,
			affected_records, affected_customers, data_types, description,
			root_cause, remediation, reported_to_ndpc, reported_to_customers,
			resolution_notes, evidence, created_at, updated_at
		FROM data_breach
		WHERE id = $1
	`

	var breach DataBreach
	var evidence sql.NullString

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&breach.ID, &breach.IncidentDate, &breach.DiscoveryDate, &breach.DetectionMethod, &breach.Severity, &breach.Status,
		&breach.AffectedRecords, &breach.AffectedCustomers, &breach.DataTypes, &breach.Description,
		&breach.RootCause, &breach.Remediation, &breach.ReportedToNDPC, &breach.ReportedToCustomers,
		&breach.ResolutionNotes, &evidence, &breach.CreatedAt, &breach.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDataBreachNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		breach.Evidence = json.RawMessage(evidence.String)
	}

	return &breach, nil
}

func (s *Service) listDataBreaches(ctx context.Context, page, perPage int) ([]DataBreach, int64, error) {
	var total int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM data_breach").Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, incident_date, discovery_date, detection_method, severity, status,
			affected_records, affected_customers, data_types, description,
			root_cause, remediation, reported_to_ndpc, reported_to_customers,
			resolution_notes, evidence, created_at, updated_at
		FROM data_breach
		ORDER BY incident_date DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := s.db.QueryContext(ctx, query, perPage, (page-1)*perPage)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var breaches []DataBreach
	for rows.Next() {
		var breach DataBreach
		var evidence sql.NullString

		err := rows.Scan(
			&breach.ID, &breach.IncidentDate, &breach.DiscoveryDate, &breach.DetectionMethod, &breach.Severity, &breach.Status,
			&breach.AffectedRecords, &breach.AffectedCustomers, &breach.DataTypes, &breach.Description,
			&breach.RootCause, &breach.Remediation, &breach.ReportedToNDPC, &breach.ReportedToCustomers,
			&breach.ResolutionNotes, &evidence, &breach.CreatedAt, &breach.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		if evidence.Valid {
			breach.Evidence = json.RawMessage(evidence.String)
		}
		breaches = append(breaches, breach)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return breaches, total, nil
}

func (s *Service) reportBreachToNDPC(ctx context.Context, breachID string) (*DataBreach, error) {
	query := `
		UPDATE data_breach
		SET reported_to_ndpc = NOW(), updated_at = NOW()
		WHERE id = $1
		RETURNING id, incident_date, discovery_date, detection_method, severity, status,
			affected_records, affected_customers, data_types, description,
			root_cause, remediation, reported_to_ndpc, reported_to_customers,
			resolution_notes, evidence, created_at, updated_at
	`

	var breach DataBreach
	var evidence sql.NullString

	err := s.db.QueryRowContext(ctx, query, breachID).Scan(
		&breach.ID, &breach.IncidentDate, &breach.DiscoveryDate, &breach.DetectionMethod, &breach.Severity, &breach.Status,
		&breach.AffectedRecords, &breach.AffectedCustomers, &breach.DataTypes, &breach.Description,
		&breach.RootCause, &breach.Remediation, &breach.ReportedToNDPC, &breach.ReportedToCustomers,
		&breach.ResolutionNotes, &evidence, &breach.CreatedAt, &breach.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDataBreachNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		breach.Evidence = json.RawMessage(evidence.String)
	}

	return &breach, nil
}

func (s *Service) reportBreachToCustomers(ctx context.Context, breachID string) (*DataBreach, error) {
	query := `
		UPDATE data_breach
		SET reported_to_customers = NOW(), updated_at = NOW()
		WHERE id = $1
		RETURNING id, incident_date, discovery_date, detection_method, severity, status,
			affected_records, affected_customers, data_types, description,
			root_cause, remediation, reported_to_ndpc, reported_to_customers,
			resolution_notes, evidence, created_at, updated_at
	`

	var breach DataBreach
	var evidence sql.NullString

	err := s.db.QueryRowContext(ctx, query, breachID).Scan(
		&breach.ID, &breach.IncidentDate, &breach.DiscoveryDate, &breach.DetectionMethod, &breach.Severity, &breach.Status,
		&breach.AffectedRecords, &breach.AffectedCustomers, &breach.DataTypes, &breach.Description,
		&breach.RootCause, &breach.Remediation, &breach.ReportedToNDPC, &breach.ReportedToCustomers,
		&breach.ResolutionNotes, &evidence, &breach.CreatedAt, &breach.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDataBreachNotFound
		}
		return nil, err
	}
	if evidence.Valid {
		breach.Evidence = json.RawMessage(evidence.String)
	}

	return &breach, nil
}
