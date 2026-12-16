package repositories

import (
	"context"
	"fmt"

	"github.com/1kulture/1kulture-backend/internal/models"
	"github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type eventInquiryRepository struct{ db *gorm.DB }

func NewEventInquiryRepository(db *gorm.DB) interfaces.EventInquiryRepository {
	return &eventInquiryRepository{db: db}
}

func (r *eventInquiryRepository) Create(ctx context.Context, inq *models.EventInquiry) error {
	if err := r.db.WithContext(ctx).Create(inq).Error; err != nil {
		return fmt.Errorf("failed to create event inquiry: %w", err)
	}
	return nil
}

func (r *eventInquiryRepository) FindByEvent(ctx context.Context, eventID uuid.UUID, page, perPage int) ([]models.EventInquiry, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	var list []models.EventInquiry
	var total int64
	q := r.db.WithContext(ctx).Model(&models.EventInquiry{}).Where("event_id = ?", eventID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count event inquiries: %w", err)
	}
	offset := (page - 1) * perPage
	if err := q.Order("created_at desc").Limit(perPage).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list event inquiries: %w", err)
	}
	return list, total, nil
}

type eventReportRepository struct{ db *gorm.DB }

func NewEventReportRepository(db *gorm.DB) interfaces.EventReportRepository {
	return &eventReportRepository{db: db}
}

func (r *eventReportRepository) Create(ctx context.Context, report *models.EventReport) error {
	if err := r.db.WithContext(ctx).Create(report).Error; err != nil {
		return fmt.Errorf("failed to create event report: %w", err)
	}
	return nil
}

func (r *eventReportRepository) FindByEvent(ctx context.Context, eventID uuid.UUID, page, perPage int) ([]models.EventReport, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	var list []models.EventReport
	var total int64
	q := r.db.WithContext(ctx).Model(&models.EventReport{}).Where("event_id = ?", eventID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count event reports: %w", err)
	}
	offset := (page - 1) * perPage
	if err := q.Order("created_at desc").Limit(perPage).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list event reports: %w", err)
	}
	return list, total, nil
}

type supportTicketRepository struct{ db *gorm.DB }

func NewSupportTicketRepository(db *gorm.DB) interfaces.SupportTicketRepository {
	return &supportTicketRepository{db: db}
}

func (r *supportTicketRepository) Create(ctx context.Context, ticket *models.SupportTicket) error {
	if err := r.db.WithContext(ctx).Create(ticket).Error; err != nil {
		return fmt.Errorf("failed to create support ticket: %w", err)
	}
	return nil
}

func (r *supportTicketRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.SupportTicket, error) {
	var t models.SupportTicket
	if err := r.db.WithContext(ctx).First(&t, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find support ticket: %w", err)
	}
	return &t, nil
}

func (r *supportTicketRepository) FindByUser(ctx context.Context, userID uuid.UUID, page, perPage int) ([]models.SupportTicket, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	var list []models.SupportTicket
	var total int64
	q := r.db.WithContext(ctx).Model(&models.SupportTicket{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count support tickets: %w", err)
	}
	offset := (page - 1) * perPage
	if err := q.Order("created_at desc").Limit(perPage).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list support tickets: %w", err)
	}
	return list, total, nil
}
