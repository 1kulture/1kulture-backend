package services

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/1kulture/1kulture-backend/internal/models"
	repoInterfaces "github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	"github.com/1kulture/1kulture-backend/internal/requests"
)

type stubCategoryRepo struct {
	repoInterfaces.EventCategoryRepository
	cats []models.EventCategory
}

func (s *stubCategoryRepo) ListActive(ctx context.Context) ([]models.EventCategory, error) {
	return s.cats, nil
}

func (s *stubCategoryRepo) FindBySlugs(ctx context.Context, slugs []string) ([]models.EventCategory, error) {
	want := make(map[string]bool, len(slugs))
	for _, sl := range slugs {
		want[sl] = true
	}
	var out []models.EventCategory
	for _, c := range s.cats {
		if want[c.Slug] {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *stubCategoryRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.EventCategory, error) {
	for i := range s.cats {
		if s.cats[i].ID == id {
			return &s.cats[i], nil
		}
	}
	return nil, nil
}

type stubUserInterestRepo struct {
	repoInterfaces.UserInterestRepository
	byUser map[uuid.UUID][]uuid.UUID
	cats   map[uuid.UUID]models.EventCategory
}

func (s *stubUserInterestRepo) ReplaceForUser(ctx context.Context, userID uuid.UUID, categoryIDs []uuid.UUID) error {
	s.byUser[userID] = append([]uuid.UUID(nil), categoryIDs...)
	return nil
}

func (s *stubUserInterestRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.UserInterest, error) {
	ids := s.byUser[userID]
	out := make([]models.UserInterest, 0, len(ids))
	for _, id := range ids {
		out = append(out, models.UserInterest{
			UserID:     userID,
			CategoryID: id,
			Category:   s.cats[id],
		})
	}
	return out, nil
}

func TestInterestService_UpdateMyInterestsDeduplicatesAndValidates(t *testing.T) {
	foodID := uuid.New()
	techID := uuid.New()
	food := models.EventCategory{BaseModel: models.BaseModel{ID: foodID}, Slug: "food-drinks", Name: "Food & Drinks"}
	tech := models.EventCategory{BaseModel: models.BaseModel{ID: techID}, Slug: "tech-events", Name: "Tech Events"}

	svc := NewInterestService(
		&stubCategoryRepo{cats: []models.EventCategory{food, tech}},
		&stubUserInterestRepo{
			byUser: make(map[uuid.UUID][]uuid.UUID),
			cats:   map[uuid.UUID]models.EventCategory{foodID: food, techID: tech},
		},
		&stubAuditLogRepo{},
	)

	userID := uuid.New()
	res, err := svc.UpdateMyInterests(context.Background(), userID, &requests.UpdateInterestsRequest{
		CategorySlugs: []string{"food-drinks", " food-drinks ", "tech-events"},
	})
	if err != nil {
		t.Fatalf("expected deduplicated slugs to succeed, got %v", err)
	}
	if res.Count != 2 {
		t.Fatalf("expected 2 unique interests saved, got %d", res.Count)
	}

	// Repeated save of same slug also succeeds.
	res, err = svc.UpdateMyInterests(context.Background(), userID, &requests.UpdateInterestsRequest{
		CategorySlugs: []string{"food-drinks"},
	})
	if err != nil {
		t.Fatalf("expected repeat update to succeed, got %v", err)
	}
	if res.Count != 1 {
		t.Fatalf("expected 1 interest saved, got %d", res.Count)
	}

	// Clear interests with empty slice.
	res, err = svc.UpdateMyInterests(context.Background(), userID, &requests.UpdateInterestsRequest{
		CategorySlugs: []string{},
	})
	if err != nil || res.Count != 0 {
		t.Fatalf("expected empty array to clear interests cleanly, got res=%v err=%v", res, err)
	}

	// Unknown slug produces actionable error.
	if _, err := svc.UpdateMyInterests(context.Background(), userID, &requests.UpdateInterestsRequest{
		CategorySlugs: []string{"unknown-slug"},
	}); err == nil {
		t.Fatalf("expected unknown category error")
	}
	_ = time.Second
}
