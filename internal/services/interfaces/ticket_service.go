package interfaces

import (
	"context"

	repoInterfaces "github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	"github.com/1kulture/1kulture-backend/internal/responses"
	"github.com/google/uuid"
)

type TicketService interface {
	GetTicket(ctx context.Context, viewerID, ticketID uuid.UUID) (*responses.TicketWithQRResponse, error)
	GetTicketByCode(ctx context.Context, viewerID uuid.UUID, code string) (*responses.TicketWithQRResponse, error)
	ListMyTickets(ctx context.Context, userID uuid.UUID, filter repoInterfaces.TicketFilter, page, perPage int) ([]responses.TicketResponse, int64, error)
	ListEventTickets(ctx context.Context, actorID, eventID uuid.UUID, filter repoInterfaces.TicketFilter, page, perPage int) ([]responses.TicketResponse, int64, error)
}
