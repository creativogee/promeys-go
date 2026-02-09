package inquiry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	idgen "github.com/promeys/promeys-go/internal/platform/id"
	"github.com/promeys/promeys-go/internal/platform/postgres"
	"github.com/shopspring/decimal"
)

func (s *Service) insertWithTx(ctx context.Context, tx *postgres.Tx, params CreateParams, expiresAt *time.Time, phone, email *string) (*Inquiry, error) {
	id := idgen.New()
	currency := params.Currency
	if currency == "" {
		currency = "NGN"
	}
	var amt interface{}
	if params.Amount != nil {
		amt = params.Amount.String()
	}
	q := `
		INSERT INTO inquiry (
			id, requester_id, requester_type, target_business_id, title, description,
			amount, currency, status, requester_phone, requester_email, metadata, expires_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'pending',$9,$10,$11,$12)
		RETURNING id, requester_id, requester_type, target_business_id, title, description,
			amount, currency, status, requester_phone, requester_email, metadata, expires_at, created_at, updated_at
	`
	var in Inquiry
	var desc sql.NullString
	var amtOut sql.NullString
	var phoneOut, emailOut sql.NullString
	var meta []byte
	var exp sql.NullTime

	err := tx.QueryRowContext(ctx, q,
		id, params.RequesterID, string(params.RequesterType), params.TargetBusinessID,
		params.Title, params.Description, amt, currency, phone, email, params.Metadata, expiresAt,
	).Scan(
		&in.ID, &in.RequesterID, &in.RequesterType, &in.TargetBusinessID,
		&in.Title, &desc, &amtOut, &in.Currency, &in.Status, &phoneOut, &emailOut, &meta, &exp,
		&in.CreatedAt, &in.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if desc.Valid {
		d := desc.String
		in.Description = &d
	}
	if amtOut.Valid {
		d, err := decimal.NewFromString(amtOut.String)
		if err == nil {
			in.Amount = &d
		}
	}
	if phoneOut.Valid {
		p := phoneOut.String
		in.RequesterPhone = &p
	}
	if emailOut.Valid {
		e := emailOut.String
		in.RequesterEmail = &e
	}
	in.Metadata = meta
	if exp.Valid {
		t := exp.Time
		in.ExpiresAt = &t
	}
	return &in, nil
}

func (s *Service) getByID(ctx context.Context, id string) (*Inquiry, error) {
	q := `
		SELECT id, requester_id, requester_type, target_business_id, title, description,
			amount, currency, status, requester_phone, requester_email, metadata, expires_at, created_at, updated_at
		FROM inquiry WHERE id = $1
	`
	return scanInquiry(s.db.QueryRowContext(ctx, q, id))
}

func scanInquiry(row *sql.Row) (*Inquiry, error) {
	var in Inquiry
	var desc sql.NullString
	var amt sql.NullString
	var phone, email sql.NullString
	var meta []byte
	var exp sql.NullTime
	err := row.Scan(
		&in.ID, &in.RequesterID, &in.RequesterType, &in.TargetBusinessID,
		&in.Title, &desc, &amt, &in.Currency, &in.Status, &phone, &email, &meta, &exp,
		&in.CreatedAt, &in.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if desc.Valid {
		d := desc.String
		in.Description = &d
	}
	if amt.Valid {
		d, err := decimal.NewFromString(amt.String)
		if err == nil {
			in.Amount = &d
		}
	}
	if phone.Valid {
		p := phone.String
		in.RequesterPhone = &p
	}
	if email.Valid {
		e := email.String
		in.RequesterEmail = &e
	}
	in.Metadata = meta
	if exp.Valid {
		t := exp.Time
		in.ExpiresAt = &t
	}
	return &in, nil
}

func (s *Service) list(ctx context.Context, userID string, userType RequesterType, filter Filter) ([]Inquiry, int64, error) {
	var conds []string
	var args []any
	n := 1

	switch filter.Role {
	case RoleTarget:
		conds = append(conds, fmt.Sprintf("target_business_id = $%d", n))
		args = append(args, userID)
		n++
	case RoleRequester:
		conds = append(conds, fmt.Sprintf("requester_id = $%d AND requester_type = $%d", n, n+1))
		args = append(args, userID, string(userType))
		n += 2
	default:
		return nil, 0, fmt.Errorf("invalid list role")
	}

	if filter.Status != nil {
		conds = append(conds, fmt.Sprintf("status = $%d", n))
		args = append(args, string(*filter.Status))
		n++
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	countQ := "SELECT COUNT(*) FROM inquiry " + where
	var total int64
	if err := s.db.QueryRowContext(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	q := fmt.Sprintf(`
		SELECT id, requester_id, requester_type, target_business_id, title, description,
			amount, currency, status, requester_phone, requester_email, metadata, expires_at, created_at, updated_at
		FROM inquiry %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, n, n+1)
	args = append(args, filter.Limit(), filter.Offset())

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []Inquiry
	for rows.Next() {
		var in Inquiry
		var desc sql.NullString
		var amt sql.NullString
		var phone, email sql.NullString
		var meta []byte
		var exp sql.NullTime
		if err := rows.Scan(
			&in.ID, &in.RequesterID, &in.RequesterType, &in.TargetBusinessID,
			&in.Title, &desc, &amt, &in.Currency, &in.Status, &phone, &email, &meta, &exp,
			&in.CreatedAt, &in.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		if desc.Valid {
			d := desc.String
			in.Description = &d
		}
		if amt.Valid {
			d, err := decimal.NewFromString(amt.String)
			if err == nil {
				in.Amount = &d
			}
		}
		if phone.Valid {
			p := phone.String
			in.RequesterPhone = &p
		}
		if email.Valid {
			e := email.String
			in.RequesterEmail = &e
		}
		in.Metadata = meta
		if exp.Valid {
			t := exp.Time
			in.ExpiresAt = &t
		}
		out = append(out, in)
	}
	return out, total, rows.Err()
}

func (s *Service) updateStatus(ctx context.Context, id string, status Status) error {
	q := `UPDATE inquiry SET status = $2, updated_at = NOW() WHERE id = $1 AND status IN ('pending','viewed')`
	res, err := s.db.ExecContext(ctx, q, id, string(status))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrAlreadyTerminal
	}
	return nil
}

func (s *Service) setViewedIfPending(ctx context.Context, id string) error {
	q := `
		UPDATE inquiry SET status = 'viewed', updated_at = NOW()
		WHERE id = $1 AND status = 'pending'
	`
	_, err := s.db.ExecContext(ctx, q, id)
	return err
}

func (s *Service) validateTargetBusiness(ctx context.Context, businessID string) error {
	var st string
	err := s.db.QueryRowContext(ctx, `SELECT status FROM business WHERE id = $1`, businessID).Scan(&st)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTargetNotFound
		}
		return err
	}
	if st != "active" {
		return ErrTargetNotActive
	}
	return nil
}

func (s *Service) expireStale(ctx context.Context, now time.Time) (int64, error) {
	q := `
		UPDATE inquiry
		SET status = 'expired', updated_at = NOW()
		WHERE status IN ('pending', 'viewed')
		  AND expires_at IS NOT NULL
		  AND expires_at < $1
	`
	res, err := s.db.ExecContext(ctx, q, now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
