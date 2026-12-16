package interfaces

import (
	"context"

	"github.com/1kulture/1kulture-backend/internal/models"
	"github.com/google/uuid"
)

type EventInquiryRepository interface {
	Create(ctx context.Context, inq *models.EventInquiry) error
	FindByEvent(ctx context.Context, eventID uuid.UUID, page, perPage int) ([]models.EventInquiry, int64, error)
}

type EventReportRepository interface {
	Create(ctx context.Context, report *models.EventReport) error
	FindByEvent(ctx context.Context, eventID uuid.UUID, page, perPage int) ([]models.EventReport, int64, error)
}

type SupportTicketRepository interface {
	Create(ctx context.Context, ticket *models.SupportTicket) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.SupportTicket, error)
	FindByUser(ctx context.Context, userID uuid.UUID, page, perPage int) ([]models.SupportTicket, int64, error)
}
