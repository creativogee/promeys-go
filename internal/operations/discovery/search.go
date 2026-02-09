package discovery

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/pgvector/pgvector-go"
	"github.com/promeys/promeys-go/internal/operations"
)

func (s *Service) searchBusinesses(
	ctx context.Context,
	query string,
	location *string,
	category *string,
	embedding []float32,
	limit, offset int,
) ([]operations.DiscoverySearchResult, int64, error) {
	var vec interface{}
	if len(embedding) > 0 {
		v := pgvector.NewVector(embedding)
		vec = v
	}

	var cat sql.NullString
	if category != nil && *category != "" {
		cat.String = *category
		cat.Valid = true
	}

	var loc sql.NullString
	if location != nil && *location != "" {
		loc.String = *location
		loc.Valid = true
	}

	q := `
		SELECT
			business_id, business_name, business_category, business_description,
			business_address, business_location, business_tags,
			bm25_rank, semantic_rank, trigram_rank, rrf_score, total_count
		FROM search_businesses($1, $2, $3, $4, $5, $6)
	`

	rows, err := s.db.QueryContext(ctx, q, query, vec, loc, cat, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []operations.DiscoverySearchResult
	var total int64

	for rows.Next() {
		var (
			r              operations.DiscoverySearchResult
			cat            sql.NullString
			desc, addr     sql.NullString
			locOut         sql.NullString
			tagsRaw        sql.NullString
			bm25, sem, tri sql.NullInt64
			totalCount     int64
		)
		if err := rows.Scan(
			&r.BusinessID,
			&r.Name,
			&cat,
			&desc,
			&addr,
			&locOut,
			&tagsRaw,
			&bm25,
			&sem,
			&tri,
			&r.RRFScore,
			&totalCount,
		); err != nil {
			return nil, 0, err
		}
		if cat.Valid {
			r.Category = cat.String
		}
		if desc.Valid {
			r.Description = desc.String
		}
		if addr.Valid {
			r.Address = addr.String
		}
		if locOut.Valid {
			r.Location = locOut.String
		}
		r.Tags = parsePGArray(tagsRaw.String)
		if bm25.Valid {
			v := bm25.Int64
			r.BM25Rank = &v
		}
		if sem.Valid {
			v := sem.Int64
			r.SemanticRank = &v
		}
		if tri.Valid {
			v := tri.Int64
			r.TrigramRank = &v
		}
		total = totalCount
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return out, total, nil
}

// parsePGArray parses a PostgreSQL text array like {tag1,tag2} into a Go string slice.
func parsePGArray(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" || s == "{}" {
		return nil
	}
	s = strings.TrimPrefix(s, "{")
	s = strings.TrimSuffix(s, "}")
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (s *Service) getCustomerLocationContext(ctx context.Context, customerID string) (location string, country string, err error) {
	q := `SELECT coalesce(location, ''), coalesce(country, '') FROM customer WHERE id = $1`
	var loc, c sql.NullString
	if err := s.db.QueryRowContext(ctx, q, customerID).Scan(&loc, &c); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", nil
		}
		return "", "", fmt.Errorf("get customer location: %w", err)
	}
	if loc.Valid {
		location = strings.TrimSpace(loc.String)
	}
	if c.Valid {
		country = strings.TrimSpace(c.String)
	}
	return location, country, nil
}

func (s *Service) getBusinessLocationContext(ctx context.Context, businessID string) (location string, err error) {
	q := `SELECT coalesce(location, '') FROM business WHERE id = $1`
	var loc sql.NullString
	if err := s.db.QueryRowContext(ctx, q, businessID).Scan(&loc); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("get business location: %w", err)
	}
	if loc.Valid {
		location = strings.TrimSpace(loc.String)
	}
	return location, nil
}
