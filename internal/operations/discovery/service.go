package discovery

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/promeys/promeys-go/internal/operations"
	"github.com/promeys/promeys-go/internal/platform/embedding"
	"github.com/promeys/promeys-go/internal/platform/postgres"
)

// Service provides discovery functionality.
type Service struct {
	db     *postgres.DB
	logger *zap.Logger
	embed  embedding.Provider
}

// NewService creates a new discovery service. embed may be nil (uses noop provider).
func NewService(db *postgres.DB, logger *zap.Logger, embed embedding.Provider) *Service {
	if embed == nil {
		embed = embedding.NewNoop()
	}
	return &Service{
		db:     db,
		logger: logger,
		embed:  embed,
	}
}

// Search runs hybrid business search (BM25 + optional semantic + trigram).
func (s *Service) Search(ctx context.Context, userID, userType string, params operations.DiscoverySearchParams) (*operations.DiscoverySearchResponse, error) {
	q := strings.TrimSpace(params.Query)
	loc := strings.TrimSpace(params.Location)
	cat := strings.TrimSpace(params.Category)

	if q == "" {
		return nil, ErrEmptyQuery
	}

	cleaned, _ := stripNearMePhrases(q)
	if cleaned == "" {
		cleaned = q
	}
	if loc == "" && hasNearMePhrase(q) && userID != "" {
		switch userType {
		case "customer":
			l, country, err := s.getCustomerLocationContext(ctx, userID)
			if err == nil && l != "" {
				loc = l
			} else if err == nil && country != "" {
				loc = country
			}
		case "business":
			l, err := s.getBusinessLocationContext(ctx, userID)
			if err == nil && l != "" {
				loc = l
			}
		}
		cleaned, _ = stripNearMePhrases(q)
		if cleaned == "" {
			cleaned = q
		}
	}

	page := params.Page
	if page <= 0 {
		page = 1
	}
	perPage := params.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	offset := (page - 1) * perPage

	var embedVec []float32
	if s.embed.Enabled() {
		embedText := strings.TrimSpace(cleaned + " " + loc)
		if embedText != "" {
			v, err := s.embed.Embed(ctx, embedText)
			if err != nil {
				return nil, fmt.Errorf("embed query: %w", err)
			}
			embedVec = v
		}
	}

	var catPtr *string
	if cat != "" {
		catPtr = &cat
	}
	var locPtr *string
	if loc != "" {
		locPtr = &loc
	}

	results, total, err := s.searchBusinesses(ctx, cleaned, locPtr, catPtr, embedVec, perPage, offset)
	if err != nil {
		return nil, fmt.Errorf("search businesses: %w", err)
	}

	return &operations.DiscoverySearchResponse{
		Results: results,
		Total:   total,
		Page:    page,
		PerPage: perPage,
	}, nil
}

var nearMePhrases = []string{
	"in my area",
	"near me",
	"around me",
	"close to me",
	"close by",
	"in my neighbourhood",
	"in my neighborhood",
}

func hasNearMePhrase(q string) bool {
	lower := strings.ToLower(q)
	for _, p := range nearMePhrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

// stripNearMePhrases removes proximity phrases and returns cleaned query; second return is non-empty when a phrase was removed (caller may still resolve location from profile).
func stripNearMePhrases(q string) (cleaned string, removedHint string) {
	lower := strings.ToLower(q)
	for _, p := range nearMePhrases {
		if strings.Contains(lower, p) {
			cleaned = strings.TrimSpace(strings.ReplaceAll(lower, p, ""))
			cleaned = strings.TrimSpace(strings.ReplaceAll(cleaned, "  ", " "))
			return cleaned, "near_me"
		}
	}
	return q, ""
}

// CreateFeatured creates a new featured business.
func (s *Service) CreateFeatured(ctx context.Context, params CreateFeaturedParams) (*FeaturedBusiness, error) {
	fb, err := s.createFeatured(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("create featured: %w", err)
	}

	s.logger.Info("featured business created",
		zap.String("id", fb.ID),
		zap.String("business_id", fb.BusinessID),
	)

	return fb, nil
}

// GetFeatured retrieves a featured business by ID.
func (s *Service) GetFeatured(ctx context.Context, id string) (*FeaturedBusiness, error) {
	fb, err := s.getFeatured(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get featured: %w", err)
	}
	return fb, nil
}

// ListFeatured retrieves a paginated list of featured businesses.
func (s *Service) ListFeatured(ctx context.Context, filter FeaturedFilter) ([]FeaturedBusiness, int64, error) {
	featured, total, err := s.listFeatured(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list featured: %w", err)
	}
	return featured, total, nil
}

// ListActiveFeatured retrieves active featured businesses.
func (s *Service) ListActiveFeatured(ctx context.Context) ([]FeaturedBusiness, error) {
	featured, err := s.listActiveFeatured(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active featured: %w", err)
	}
	return featured, nil
}

// DiscoverAtLocation returns businesses with an active polygon containing the given point (find_businesses_at_location).
func (s *Service) DiscoverAtLocation(ctx context.Context, latitude, longitude float64) ([]BusinessAtLocation, error) {
	rows, err := s.listBusinessesAtLocation(ctx, latitude, longitude)
	if err != nil {
		return nil, fmt.Errorf("discover at location: %w", err)
	}
	return rows, nil
}

// UpdateFeatured updates a featured business.
func (s *Service) UpdateFeatured(ctx context.Context, id string, params UpdateFeaturedParams) (*FeaturedBusiness, error) {
	fb, err := s.updateFeatured(ctx, id, params)
	if err != nil {
		return nil, fmt.Errorf("update featured: %w", err)
	}

	s.logger.Info("featured business updated",
		zap.String("id", fb.ID),
	)

	return fb, nil
}

// DeleteFeatured deletes a featured business.
func (s *Service) DeleteFeatured(ctx context.Context, id string) error {
	if err := s.deleteFeatured(ctx, id); err != nil {
		return fmt.Errorf("delete featured: %w", err)
	}

	s.logger.Info("featured business deleted",
		zap.String("id", id),
	)

	return nil
}

// LogPopularity logs a popularity event for a business.
func (s *Service) LogPopularity(ctx context.Context, params LogPopularityParams) error {
	if err := s.logPopularity(ctx, params); err != nil {
		return fmt.Errorf("log popularity: %w", err)
	}

	s.logger.Debug("popularity logged",
		zap.String("business_id", params.BusinessID),
		zap.String("source", string(params.Source)),
	)

	return nil
}

// LogPopularityAsync logs a popularity event asynchronously (fire-and-forget).
func (s *Service) LogPopularityAsync(ctx context.Context, params LogPopularityParams) {
	go func() {
		bgCtx := context.Background()
		if err := s.logPopularity(bgCtx, params); err != nil {
			s.logger.Error("failed to log popularity async",
				zap.String("business_id", params.BusinessID),
				zap.Error(err),
			)
		}
	}()
}

// GetBusinessPopularity gets the total popularity score for a business.
func (s *Service) GetBusinessPopularity(ctx context.Context, businessID string, from, to time.Time) (decimal.Decimal, error) {
	score, err := s.getBusinessPopularity(ctx, businessID, from, to)
	if err != nil {
		return decimal.Zero, fmt.Errorf("get business popularity: %w", err)
	}
	return score, nil
}

// GetTopBusinesses retrieves top businesses for a specific date.
func (s *Service) GetTopBusinesses(ctx context.Context, filter TopBusinessFilter) ([]TopBusiness, error) {
	businesses, err := s.getTopBusinesses(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("get top businesses: %w", err)
	}
	return businesses, nil
}

// CalculateTopBusinesses calculates and stores top business rankings.
func (s *Service) CalculateTopBusinesses(ctx context.Context, date time.Time, limit int) error {
	if err := s.calculateAndStoreTopBusinesses(ctx, date, limit); err != nil {
		return fmt.Errorf("calculate top businesses: %w", err)
	}

	s.logger.Info("top businesses calculated",
		zap.Time("date", date),
		zap.Int("limit", limit),
	)

	return nil
}

// GetBusinessRank retrieves the rank for a specific business on a date.
func (s *Service) GetBusinessRank(ctx context.Context, businessID string, date time.Time) (*TopBusiness, error) {
	tb, err := s.getBusinessRank(ctx, businessID, date)
	if err != nil {
		return nil, fmt.Errorf("get business rank: %w", err)
	}
	return tb, nil
}
