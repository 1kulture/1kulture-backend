package interfaces

import (
	"context"

	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/1kulture/1kulture-backend/internal/responses"
	"github.com/google/uuid"
)

type EngagementService interface {
	SubmitInquiry(ctx context.Context, userID, eventID uuid.UUID, req *requests.EventInquiryRequest) (*responses.EventInquiryResponse, error)
	ListEventInquiries(ctx context.Context, actorID, eventID uuid.UUID, page, perPage int) ([]responses.EventInquiryResponse, int64, error)
	ReportEvent(ctx context.Context, userID, eventID uuid.UUID, req *requests.EventReportRequest) (*responses.EventReportResponse, error)
	CreateSupportTicket(ctx context.Context, userID uuid.UUID, req *requests.SupportTicketCreateRequest) (*responses.SupportTicketResponse, error)
	ListMySupportTickets(ctx context.Context, userID uuid.UUID, page, perPage int) ([]responses.SupportTicketResponse, int64, error)
	GetSupportTicket(ctx context.Context, viewerID, ticketID uuid.UUID) (*responses.SupportTicketResponse, error)
	GetHostDashboard(ctx context.Context, actorID uuid.UUID, currency string) (*responses.HostDashboardResponse, error)
}
