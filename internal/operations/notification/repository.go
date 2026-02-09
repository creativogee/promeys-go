package notification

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

// create inserts a new notification into the database.
func (s *Service) create(ctx context.Context, params CreateParams) (*Notification, error) {
	id := idgen.New()

	// Set defaults
	priority := params.Priority
	if priority == "" {
		priority = PriorityNormal
	}
	contentType := params.ContentType
	if contentType == "" {
		contentType = ContentTypePlain
	}

	query := `
		INSERT INTO notification (
			id, template_id, recipient_id, recipient_type, recipient_email,
			channel, priority, country, subject, content, content_type,
			status, scheduled_at, expires_at, metadata
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11,
			'pending', $12, $13, COALESCE($14, '{}'::jsonb)
		)
		RETURNING id, template_id, recipient_id, recipient_type, recipient_email,
			channel, priority, country, subject, content, content_type,
			status, scheduled_at, sent_at, delivered_at, expires_at,
			failed_reason, metadata, created_at, updated_at
	`

	var n Notification
	var recipientType sql.NullString

	err := s.db.QueryRowContext(ctx, query,
		id,
		params.TemplateID,
		params.RecipientID,
		params.RecipientType,
		params.RecipientEmail,
		params.Channel,
		priority,
		params.Country,
		params.Subject,
		params.Content,
		contentType,
		params.ScheduledAt,
		params.ExpiresAt,
		params.Metadata,
	).Scan(
		&n.ID,
		&n.TemplateID,
		&n.RecipientID,
		&recipientType,
		&n.RecipientEmail,
		&n.Channel,
		&n.Priority,
		&n.Country,
		&n.Subject,
		&n.Content,
		&n.ContentType,
		&n.Status,
		&n.ScheduledAt,
		&n.SentAt,
		&n.DeliveredAt,
		&n.ExpiresAt,
		&n.FailedReason,
		&n.Metadata,
		&n.CreatedAt,
		&n.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if recipientType.Valid {
		rt := RecipientType(recipientType.String)
		n.RecipientType = &rt
	}

	return &n, nil
}

// get retrieves a notification by ID with optional template.
func (s *Service) get(ctx context.Context, id string) (*Notification, error) {
	query := `
		SELECT n.id, n.template_id, n.recipient_id, n.recipient_type, n.recipient_email,
			n.channel, n.priority, n.country, n.subject, n.content, n.content_type,
			n.status, n.scheduled_at, n.sent_at, n.delivered_at, n.expires_at,
			n.failed_reason, n.metadata, n.created_at, n.updated_at,
			t.id, t.template_name, t.template_type, t.country, t.subject, t.body_template
		FROM notification n
		LEFT JOIN notification_template t ON n.template_id = t.id
		WHERE n.id = $1
	`

	var n Notification
	var recipientType sql.NullString
	var tID, tName, tType, tCountry, tSubject, tBody sql.NullString

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&n.ID,
		&n.TemplateID,
		&n.RecipientID,
		&recipientType,
		&n.RecipientEmail,
		&n.Channel,
		&n.Priority,
		&n.Country,
		&n.Subject,
		&n.Content,
		&n.ContentType,
		&n.Status,
		&n.ScheduledAt,
		&n.SentAt,
		&n.DeliveredAt,
		&n.ExpiresAt,
		&n.FailedReason,
		&n.Metadata,
		&n.CreatedAt,
		&n.UpdatedAt,
		&tID,
		&tName,
		&tType,
		&tCountry,
		&tSubject,
		&tBody,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotificationNotFound
		}
		return nil, err
	}

	if recipientType.Valid {
		rt := RecipientType(recipientType.String)
		n.RecipientType = &rt
	}

	// Attach template if present
	if tID.Valid {
		n.Template = &Template{
			ID:           tID.String,
			TemplateName: tName.String,
			TemplateType: TemplateType(tType.String),
			Country:      tCountry.String,
			BodyTemplate: tBody.String,
		}
		if tSubject.Valid {
			n.Template.Subject = &tSubject.String
		}
	}

	return &n, nil
}

// list retrieves a paginated list of notifications.
func (s *Service) list(ctx context.Context, filter Filter) ([]Notification, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.RecipientID != nil {
		conditions = append(conditions, fmt.Sprintf("recipient_id = $%d", argIdx))
		args = append(args, *filter.RecipientID)
		argIdx++
	}

	if filter.RecipientType != nil {
		conditions = append(conditions, fmt.Sprintf("recipient_type = $%d", argIdx))
		args = append(args, *filter.RecipientType)
		argIdx++
	}

	if filter.Channel != nil {
		conditions = append(conditions, fmt.Sprintf("channel = $%d", argIdx))
		args = append(args, *filter.Channel)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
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
	countQuery := "SELECT COUNT(*) FROM notification " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, template_id, recipient_id, recipient_type, recipient_email,
			channel, priority, country, subject, content, content_type,
			status, scheduled_at, sent_at, delivered_at, expires_at,
			failed_reason, metadata, created_at, updated_at
		FROM notification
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

	var notifications []Notification
	for rows.Next() {
		var n Notification
		var recipientType sql.NullString

		if err := rows.Scan(
			&n.ID,
			&n.TemplateID,
			&n.RecipientID,
			&recipientType,
			&n.RecipientEmail,
			&n.Channel,
			&n.Priority,
			&n.Country,
			&n.Subject,
			&n.Content,
			&n.ContentType,
			&n.Status,
			&n.ScheduledAt,
			&n.SentAt,
			&n.DeliveredAt,
			&n.ExpiresAt,
			&n.FailedReason,
			&n.Metadata,
			&n.CreatedAt,
			&n.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}

		if recipientType.Valid {
			rt := RecipientType(recipientType.String)
			n.RecipientType = &rt
		}

		notifications = append(notifications, n)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}

// update updates a notification's status.
func (s *Service) update(ctx context.Context, id string, params UpdateParams) (*Notification, error) {
	var query string
	var args []any

	if params.Status == StatusDelivered {
		// Auto-set delivered_at when status becomes "delivered"
		now := time.Now()
		query = `
			UPDATE notification
			SET status = $2, delivered_at = $3, updated_at = NOW()
			WHERE id = $1
			RETURNING id, template_id, recipient_id, recipient_type, recipient_email,
				channel, priority, country, subject, content, content_type,
				status, scheduled_at, sent_at, delivered_at, expires_at,
				failed_reason, metadata, created_at, updated_at
		`
		args = []any{id, params.Status, now}
	} else {
		query = `
			UPDATE notification
			SET status = $2, updated_at = NOW()
			WHERE id = $1
			RETURNING id, template_id, recipient_id, recipient_type, recipient_email,
				channel, priority, country, subject, content, content_type,
				status, scheduled_at, sent_at, delivered_at, expires_at,
				failed_reason, metadata, created_at, updated_at
		`
		args = []any{id, params.Status}
	}

	var n Notification
	var recipientType sql.NullString

	err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&n.ID,
		&n.TemplateID,
		&n.RecipientID,
		&recipientType,
		&n.RecipientEmail,
		&n.Channel,
		&n.Priority,
		&n.Country,
		&n.Subject,
		&n.Content,
		&n.ContentType,
		&n.Status,
		&n.ScheduledAt,
		&n.SentAt,
		&n.DeliveredAt,
		&n.ExpiresAt,
		&n.FailedReason,
		&n.Metadata,
		&n.CreatedAt,
		&n.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotificationNotFound
		}
		return nil, err
	}

	if recipientType.Valid {
		rt := RecipientType(recipientType.String)
		n.RecipientType = &rt
	}

	return &n, nil
}

// getTemplate retrieves a template by ID.
func (s *Service) getTemplate(ctx context.Context, id string) (*Template, error) {
	query := `
		SELECT id, template_name, template_type, country, subject,
			body_template, variables, is_active, created_by, created_at, updated_at
		FROM notification_template
		WHERE id = $1
	`

	var t Template
	var variables []byte
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&t.ID,
		&t.TemplateName,
		&t.TemplateType,
		&t.Country,
		&t.Subject,
		&t.BodyTemplate,
		&variables,
		&t.IsActive,
		&t.CreatedBy,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTemplateNotFound
		}
		return nil, err
	}
	t.Variables = json.RawMessage(variables)

	return &t, nil
}

// getTemplateByName retrieves a template by name, type, and country.
func (s *Service) getTemplateByName(ctx context.Context, name string, templateType TemplateType, country string) (*Template, error) {
	query := `
		SELECT id, template_name, template_type, country, subject,
			body_template, variables, is_active, created_by, created_at, updated_at
		FROM notification_template
		WHERE template_name = $1 AND template_type = $2 AND country = $3 AND is_active = true
	`

	var t Template
	var variables []byte
	err := s.db.QueryRowContext(ctx, query, name, templateType, country).Scan(
		&t.ID,
		&t.TemplateName,
		&t.TemplateType,
		&t.Country,
		&t.Subject,
		&t.BodyTemplate,
		&variables,
		&t.IsActive,
		&t.CreatedBy,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTemplateNotFound
		}
		return nil, err
	}
	t.Variables = json.RawMessage(variables)

	return &t, nil
}

// listTemplates retrieves a paginated list of templates.
func (s *Service) listTemplates(ctx context.Context, filter TemplateFilter) ([]Template, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.TemplateName != nil {
		conditions = append(conditions, fmt.Sprintf("template_name ILIKE $%d", argIdx))
		args = append(args, "%"+*filter.TemplateName+"%")
		argIdx++
	}

	if filter.TemplateType != nil {
		conditions = append(conditions, fmt.Sprintf("template_type = $%d", argIdx))
		args = append(args, *filter.TemplateType)
		argIdx++
	}

	if filter.Country != nil {
		conditions = append(conditions, fmt.Sprintf("country = $%d", argIdx))
		args = append(args, *filter.Country)
		argIdx++
	}

	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *filter.IsActive)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM notification_template " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, template_name, template_type, country, subject,
			body_template, variables, is_active, created_by, created_at, updated_at
		FROM notification_template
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

	var templates []Template
	for rows.Next() {
		var t Template
		var variables []byte
		if err := rows.Scan(
			&t.ID,
			&t.TemplateName,
			&t.TemplateType,
			&t.Country,
			&t.Subject,
			&t.BodyTemplate,
			&variables,
			&t.IsActive,
			&t.CreatedBy,
			&t.CreatedAt,
			&t.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		t.Variables = json.RawMessage(variables)
		templates = append(templates, t)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return templates, total, nil
}

// stream retrieves notifications newer than the given cursor for SSE streaming.
// Uses cursor-based pagination (created_at, id) for consistent ordering.
func (s *Service) stream(ctx context.Context, filter StreamFilter) ([]Notification, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.RecipientID != nil {
		conditions = append(conditions, fmt.Sprintf("recipient_id = $%d", argIdx))
		args = append(args, *filter.RecipientID)
		argIdx++
	}

	if filter.RecipientType != nil {
		conditions = append(conditions, fmt.Sprintf("recipient_type = $%d", argIdx))
		args = append(args, *filter.RecipientType)
		argIdx++
	}

	if filter.Channel != nil {
		conditions = append(conditions, fmt.Sprintf("channel = $%d", argIdx))
		args = append(args, *filter.Channel)
		argIdx++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}

	// Cursor-based pagination for consistent ordering
	// Fetch rows where created_at > cursor_time OR (created_at = cursor_time AND id > cursor_id)
	if filter.Since != nil && filter.SinceID != nil {
		conditions = append(conditions, fmt.Sprintf(
			"(created_at > $%d OR (created_at = $%d AND id > $%d))",
			argIdx, argIdx, argIdx+1,
		))
		args = append(args, *filter.Since, *filter.SinceID)
		argIdx += 2
	} else if filter.Since != nil {
		// Only timestamp provided
		conditions = append(conditions, fmt.Sprintf("created_at > $%d", argIdx))
		args = append(args, *filter.Since)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Enforce max limit
	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 100
	}

	query := fmt.Sprintf(`
		SELECT id, template_id, recipient_id, recipient_type, recipient_email,
			channel, priority, country, subject, content, content_type,
			status, scheduled_at, sent_at, delivered_at, expires_at,
			failed_reason, metadata, created_at, updated_at
		FROM notification
		%s
		ORDER BY created_at ASC, id ASC
		LIMIT $%d
	`, whereClause, argIdx)

	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []Notification
	for rows.Next() {
		var n Notification
		var recipientType sql.NullString

		if err := rows.Scan(
			&n.ID,
			&n.TemplateID,
			&n.RecipientID,
			&recipientType,
			&n.RecipientEmail,
			&n.Channel,
			&n.Priority,
			&n.Country,
			&n.Subject,
			&n.Content,
			&n.ContentType,
			&n.Status,
			&n.ScheduledAt,
			&n.SentAt,
			&n.DeliveredAt,
			&n.ExpiresAt,
			&n.FailedReason,
			&n.Metadata,
			&n.CreatedAt,
			&n.UpdatedAt,
		); err != nil {
			return nil, err
		}

		if recipientType.Valid {
			rt := RecipientType(recipientType.String)
			n.RecipientType = &rt
		}

		notifications = append(notifications, n)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return notifications, nil
}

// =====================================================
// Push Token Repository Methods
// =====================================================

func (s *Service) registerPushToken(ctx context.Context, params RegisterPushTokenParams) (*PushToken, error) {
	id := idgen.New()

	query := `
		INSERT INTO push_token (
			id, recipient_id, recipient_type, device_id, platform, provider, token,
			app_version, device_model, is_active, last_seen_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, TRUE, NOW())
		ON CONFLICT (recipient_id, recipient_type, device_id, provider)
		DO UPDATE SET
			token = EXCLUDED.token,
			platform = EXCLUDED.platform,
			app_version = EXCLUDED.app_version,
			device_model = EXCLUDED.device_model,
			is_active = TRUE,
			last_seen_at = NOW(),
			updated_at = NOW()
		RETURNING id, recipient_id, recipient_type, device_id, platform, provider, token,
			app_version, device_model, is_active, last_seen_at, created_at, updated_at
	`

	var t PushToken
	var appVer, deviceModel sql.NullString
	var lastSeen sql.NullTime

	err := s.db.QueryRowContext(ctx, query,
		id, params.RecipientID, string(params.RecipientType), params.DeviceID,
		string(params.Platform), string(params.Provider), params.Token,
		params.AppVersion, params.DeviceModel,
	).Scan(
		&t.ID, &t.RecipientID, &t.RecipientType, &t.DeviceID, &t.Platform, &t.Provider, &t.Token,
		&appVer, &deviceModel, &t.IsActive, &lastSeen, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if appVer.Valid {
		t.AppVersion = &appVer.String
	}
	if deviceModel.Valid {
		t.DeviceModel = &deviceModel.String
	}
	if lastSeen.Valid {
		t.LastSeenAt = &lastSeen.Time
	}

	return &t, nil
}

func (s *Service) unregisterPushToken(ctx context.Context, params UnregisterPushTokenParams) error {
	query := `
		UPDATE push_token
		SET is_active = FALSE, updated_at = NOW()
		WHERE recipient_id = $1 AND recipient_type = $2 AND device_id = $3 AND provider = $4
	`
	_, err := s.db.ExecContext(ctx, query, params.RecipientID, params.RecipientType, params.DeviceID, params.Provider)
	return err
}

func (s *Service) getPushTokenByID(ctx context.Context, id string) (*PushToken, error) {
	query := `
		SELECT id, recipient_id, recipient_type, device_id, platform, provider, token,
			app_version, device_model, is_active, last_seen_at, created_at, updated_at
		FROM push_token WHERE id = $1
	`

	var t PushToken
	var appVer, deviceModel sql.NullString
	var lastSeen sql.NullTime

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&t.ID, &t.RecipientID, &t.RecipientType, &t.DeviceID, &t.Platform, &t.Provider, &t.Token,
		&appVer, &deviceModel, &t.IsActive, &lastSeen, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPushTokenNotFound
		}
		return nil, err
	}

	if appVer.Valid {
		t.AppVersion = &appVer.String
	}
	if deviceModel.Valid {
		t.DeviceModel = &deviceModel.String
	}
	if lastSeen.Valid {
		t.LastSeenAt = &lastSeen.Time
	}

	return &t, nil
}

func (s *Service) listPushTokens(ctx context.Context, filter PushTokenFilter) ([]PushToken, int64, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if filter.RecipientID != nil {
		conditions = append(conditions, fmt.Sprintf("recipient_id = $%d", argIdx))
		args = append(args, *filter.RecipientID)
		argIdx++
	}

	if filter.RecipientType != nil {
		conditions = append(conditions, fmt.Sprintf("recipient_type = $%d", argIdx))
		args = append(args, *filter.RecipientType)
		argIdx++
	}

	if filter.Provider != nil {
		conditions = append(conditions, fmt.Sprintf("provider = $%d", argIdx))
		args = append(args, *filter.Provider)
		argIdx++
	}

	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *filter.IsActive)
		argIdx++
	} else {
		// Default to only active tokens
		conditions = append(conditions, "is_active = TRUE")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM push_token " + whereClause
	var total int64
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	query := fmt.Sprintf(`
		SELECT id, recipient_id, recipient_type, device_id, platform, provider, token,
			app_version, device_model, is_active, last_seen_at, created_at, updated_at
		FROM push_token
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

	var tokens []PushToken
	for rows.Next() {
		var t PushToken
		var appVer, deviceModel sql.NullString
		var lastSeen sql.NullTime

		if err := rows.Scan(
			&t.ID, &t.RecipientID, &t.RecipientType, &t.DeviceID, &t.Platform, &t.Provider, &t.Token,
			&appVer, &deviceModel, &t.IsActive, &lastSeen, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}

		if appVer.Valid {
			t.AppVersion = &appVer.String
		}
		if deviceModel.Valid {
			t.DeviceModel = &deviceModel.String
		}
		if lastSeen.Valid {
			t.LastSeenAt = &lastSeen.Time
		}

		tokens = append(tokens, t)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return tokens, total, nil
}

// getActiveTokensForRecipient returns all active push tokens for a recipient.
func (s *Service) getActiveTokensForRecipient(ctx context.Context, recipientID string, recipientType RecipientType) ([]PushToken, error) {
	query := `
		SELECT id, recipient_id, recipient_type, device_id, platform, provider, token,
			app_version, device_model, is_active, last_seen_at, created_at, updated_at
		FROM push_token
		WHERE recipient_id = $1 AND recipient_type = $2 AND is_active = TRUE
		ORDER BY last_seen_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, recipientID, string(recipientType))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []PushToken
	for rows.Next() {
		var t PushToken
		var appVer, deviceModel sql.NullString
		var lastSeen sql.NullTime

		if err := rows.Scan(
			&t.ID, &t.RecipientID, &t.RecipientType, &t.DeviceID, &t.Platform, &t.Provider, &t.Token,
			&appVer, &deviceModel, &t.IsActive, &lastSeen, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}

		if appVer.Valid {
			t.AppVersion = &appVer.String
		}
		if deviceModel.Valid {
			t.DeviceModel = &deviceModel.String
		}
		if lastSeen.Valid {
			t.LastSeenAt = &lastSeen.Time
		}

		tokens = append(tokens, t)
	}

	return tokens, rows.Err()
}

// deactivateInvalidToken marks a token as inactive (used when provider reports invalid token).
func (s *Service) deactivateInvalidToken(ctx context.Context, tokenID string) error {
	query := `
		UPDATE push_token
		SET is_active = FALSE, updated_at = NOW()
		WHERE id = $1
	`
	_, err := s.db.ExecContext(ctx, query, tokenID)
	return err
}
