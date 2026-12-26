package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/1kulture/1kulture-backend/internal/models"
	repoInterfaces "github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/1kulture/1kulture-backend/internal/responses"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/idgen"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
)

type engagementService struct {
	inquiryRepo     repoInterfaces.EventInquiryRepository
	reportRepo      repoInterfaces.EventReportRepository
	supportRepo     repoInterfaces.SupportTicketRepository
	eventRepo       repoInterfaces.EventRepository
	coOrgRepo       repoInterfaces.EventCoOrganizerRepository
	orderRepo       repoInterfaces.OrderRepository
	ticketRepo      repoInterfaces.TicketRepository
	userRepo        repoInterfaces.UserRepository
	ledgerSvc       serviceInterfaces.LedgerService
	notificationSvc serviceInterfaces.NotificationService
	auditLogRepo    repoInterfaces.AuditLogRepository
}

func NewEngagementService(
	inquiryRepo repoInterfaces.EventInquiryRepository,
	reportRepo repoInterfaces.EventReportRepository,
	supportRepo repoInterfaces.SupportTicketRepository,
	eventRepo repoInterfaces.EventRepository,
	coOrgRepo repoInterfaces.EventCoOrganizerRepository,
	orderRepo repoInterfaces.OrderRepository,
	ticketRepo repoInterfaces.TicketRepository,
	userRepo repoInterfaces.UserRepository,
	ledgerSvc serviceInterfaces.LedgerService,
	notificationSvc serviceInterfaces.NotificationService,
	auditLogRepo repoInterfaces.AuditLogRepository,
) serviceInterfaces.EngagementService {
	return &engagementService{
		inquiryRepo:     inquiryRepo,
		reportRepo:      reportRepo,
		supportRepo:     supportRepo,
		eventRepo:       eventRepo,
		coOrgRepo:       coOrgRepo,
		orderRepo:       orderRepo,
		ticketRepo:      ticketRepo,
		userRepo:        userRepo,
		ledgerSvc:       ledgerSvc,
		notificationSvc: notificationSvc,
		auditLogRepo:    auditLogRepo,
	}
}

func (s *engagementService) canManageEvent(ctx context.Context, event *models.Event, actorID uuid.UUID) bool {
	if event.OrganizerID == actorID {
		return true
	}
	if s.coOrgRepo != nil {
		isCo, _ := s.coOrgRepo.IsCoOrganizer(ctx, event.ID, actorID)
		return isCo
	}
	return false
}

func (s *engagementService) SubmitInquiry(ctx context.Context, userID, eventID uuid.UUID, req *requests.EventInquiryRequest) (*responses.EventInquiryResponse, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, fmt.Errorf("event not found")
	}

	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(req.Email)
	phone := strings.TrimSpace(req.Phone)
	if (name == "" || email == "" || phone == "") && s.userRepo != nil {
		if u, err := s.userRepo.FindByID(ctx, userID); err == nil && u != nil {
			if name == "" {
				name = strings.TrimSpace(u.GetFullName())
			}
			if email == "" {
				email = strings.TrimSpace(u.Email)
			}
			if phone == "" {
				phone = strings.TrimSpace(u.PhoneNumber)
			}
		}
	}
	if email == "" {
		return nil, fmt.Errorf("email is required to submit an inquiry")
	}
	if name == "" {
		name = "Guest"
	}

	inq := &models.EventInquiry{
		EventID: eventID,
		UserID:  userID,
		Name:    name,
		Email:   email,
		Phone:   phone,
		Subject: strings.TrimSpace(req.Subject),
		Message: strings.TrimSpace(req.Message),
		Status:  "open",
	}
	if err := s.inquiryRepo.Create(ctx, inq); err != nil {
		return nil, err
	}
	if s.notificationSvc != nil {
		_ = s.notificationSvc.Emit(
			ctx, event.OrganizerID, models.NotificationEventInquiry,
			"New event inquiry",
			fmt.Sprintf("%s sent an inquiry about %s.", name, event.Title),
			"event_inquiry", inq.ID,
			map[string]interface{}{"event_id": eventID.String(), "inquiry_id": inq.ID.String()},
		)
	}
	return toInquiryResponse(inq), nil
}

func (s *engagementService) ListEventInquiries(ctx context.Context, actorID, eventID uuid.UUID, page, perPage int) ([]responses.EventInquiryResponse, int64, error) {
	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, 0, err
	}
	if event == nil {
		return nil, 0, fmt.Errorf("event not found")
	}
	if !s.canManageEvent(ctx, event, actorID) {
		return nil, 0, fmt.Errorf("forbidden")
	}
	list, total, err := s.inquiryRepo.FindByEvent(ctx, eventID, page, perPage)
	if err != nil {
		return nil, 0, err
	}
	out := make([]responses.EventInquiryResponse, 0, len(list))
	for i := range list {
		out = append(out, *toInquiryResponse(&list[i]))
	}
	return out, total, nil
}

func (s *engagementService) ReportEvent(ctx context.Context, userID, eventID uuid.UUID, req *requests.EventReportRequest) (*responses.EventReportResponse, error) {
	var ticketPtr *uuid.UUID
	var ticket *models.Ticket
	if req.TicketID != nil && strings.TrimSpace(*req.TicketID) != "" {
		tid, err := uuid.Parse(strings.TrimSpace(*req.TicketID))
		if err != nil {
			return nil, fmt.Errorf("invalid ticket_id")
		}
		if s.ticketRepo != nil {
			t, err := s.ticketRepo.FindByID(ctx, tid)
			if err != nil {
				return nil, err
			}
			if t == nil {
				return nil, fmt.Errorf("ticket not found")
			}
			if t.UserID != userID {
				return nil, fmt.Errorf("forbidden")
			}
			ticket = t
		}
		ticketPtr = &tid
	}

	event, err := s.eventRepo.FindByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event == nil {
		// Allow ticket holders to report a soft-deleted event; flag mismatched event/ticket IDs clearly.
		if ticket != nil {
			if ticket.EventID != eventID {
				return nil, fmt.Errorf("event %s not found; ticket %s belongs to event %s", eventID, ticket.ID, ticket.EventID)
			}
		} else {
			return nil, fmt.Errorf("event not found")
		}
	} else if ticket != nil && ticket.EventID != eventID {
		return nil, fmt.Errorf("ticket does not belong to this event (expected event %s)", ticket.EventID)
	}

	report := &models.EventReport{
		EventID:    eventID,
		ReporterID: userID,
		TicketID:   ticketPtr,
		Reason:     strings.TrimSpace(req.Reason),
		Details:    strings.TrimSpace(req.Details),
		Status:     "pending",
	}
	if err := s.reportRepo.Create(ctx, report); err != nil {
		return nil, err
	}
	if s.notificationSvc != nil {
		eventTitle := "the event"
		if event != nil && event.Title != "" {
			eventTitle = event.Title
		}
		_ = s.notificationSvc.Emit(
			ctx, userID, models.NotificationEventReport,
			"Event report received",
			fmt.Sprintf("We received your report for %s. Our team will review it.", eventTitle),
			"event_report", report.ID,
			map[string]interface{}{"event_id": eventID.String(), "report_id": report.ID.String()},
		)
	}
	s.audit(ctx, &userID, "EVENT_REPORTED", "event_report", report.ID.String())
	return toReportResponse(report), nil
}

func (s *engagementService) CreateSupportTicket(ctx context.Context, userID uuid.UUID, req *requests.SupportTicketCreateRequest) (*responses.SupportTicketResponse, error) {
	var orderPtr, eventPtr *uuid.UUID
	if req.OrderID != nil && strings.TrimSpace(*req.OrderID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(*req.OrderID))
		if err != nil {
			return nil, fmt.Errorf("invalid order_id")
		}
		orderPtr = &id
	}
	if req.EventID != nil && strings.TrimSpace(*req.EventID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(*req.EventID))
		if err != nil {
			return nil, fmt.Errorf("invalid event_id")
		}
		eventPtr = &id
	}

	ticket := &models.SupportTicket{
		UserID:    userID,
		Reference: idgen.SupportReference(),
		Category:  strings.TrimSpace(req.Category),
		Subject:   strings.TrimSpace(req.Subject),
		Message:   strings.TrimSpace(req.Message),
		OrderID:   orderPtr,
		EventID:   eventPtr,
		Status:    "open",
	}
	if err := s.supportRepo.Create(ctx, ticket); err != nil {
		return nil, err
	}
	if s.notificationSvc != nil {
		_ = s.notificationSvc.Emit(
			ctx, userID, models.NotificationSupportCreated,
			"Support ticket opened",
			fmt.Sprintf("Your support request %s has been received.", ticket.Reference),
			"support_ticket", ticket.ID,
			map[string]interface{}{"support_ticket_id": ticket.ID.String(), "reference": ticket.Reference},
		)
	}
	s.audit(ctx, &userID, "SUPPORT_TICKET_CREATED", "support_ticket", ticket.ID.String())
	return toSupportTicketResponse(ticket), nil
}

func (s *engagementService) ListMySupportTickets(ctx context.Context, userID uuid.UUID, page, perPage int) ([]responses.SupportTicketResponse, int64, error) {
	list, total, err := s.supportRepo.FindByUser(ctx, userID, page, perPage)
	if err != nil {
		return nil, 0, err
	}
	out := make([]responses.SupportTicketResponse, 0, len(list))
	for i := range list {
		out = append(out, *toSupportTicketResponse(&list[i]))
	}
	return out, total, nil
}

func (s *engagementService) GetSupportTicket(ctx context.Context, viewerID, ticketID uuid.UUID) (*responses.SupportTicketResponse, error) {
	t, err := s.supportRepo.FindByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, fmt.Errorf("support ticket not found")
	}
	if t.UserID != viewerID {
		return nil, fmt.Errorf("forbidden")
	}
	return toSupportTicketResponse(t), nil
}

func (s *engagementService) GetHostDashboard(ctx context.Context, actorID uuid.UUID, currency string) (*responses.HostDashboardResponse, error) {
	if currency == "" {
		currency = "NGN"
	}
	currency = strings.ToUpper(strings.TrimSpace(currency))

	events, totalEvents, err := s.eventRepo.List(ctx, repoInterfaces.EventListFilter{
		OrganizerID:        &actorID,
		IncludeAllStatuses: true,
		Page:               1,
		PerPage:            100,
	})
	if err != nil {
		return nil, err
	}
	var publishedCount, draftCount int64
	for _, ev := range events {
		switch ev.Status {
		case models.EventStatusPublished:
			publishedCount++
		case models.EventStatusDraft:
			draftCount++
		}
	}

	stats, err := s.orderRepo.GetOrganizerStats(ctx, actorID)
	if err != nil {
		return nil, err
	}
	recentOrders, err := s.orderRepo.ListByOrganizer(ctx, actorID, 5)
	if err != nil {
		return nil, err
	}
	bal, err := s.ledgerSvc.GetBalance(ctx, actorID, currency)
	if err != nil {
		return nil, err
	}

	orderResponses := make([]responses.OrderResponse, 0, len(recentOrders))
	dummyOrderSvc := &orderService{}
	for i := range recentOrders {
		orderResponses = append(orderResponses, *dummyOrderSvc.toOrderResponse(&recentOrders[i]))
	}

	return &responses.HostDashboardResponse{
		TotalEvents:           totalEvents,
		PublishedEvents:       publishedCount,
		DraftEvents:           draftCount,
		TotalOrders:           stats.TotalOrders,
		PaidOrders:            stats.PaidOrders,
		TotalTicketsSold:      stats.TicketsSold,
		GrossRevenueMinor:     stats.GrossRevenueMinor,
		PlatformFeeMinor:      stats.PlatformFeeMinor,
		NetRevenueMinor:       stats.NetRevenueMinor,
		EscrowHeldMinor:       bal.HeldMinor,
		AvailableBalanceMinor: bal.AvailableMinor,
		PaidOutMinor:          bal.PaidOutMinor,
		Currency:              currency,
		RecentOrders:          orderResponses,
	}, nil
}

func (s *engagementService) audit(ctx context.Context, actorID *uuid.UUID, action, resource, resourceID string) {
	if s.auditLogRepo == nil {
		return
	}
	log := &models.AuditLog{
		UserID:     actorID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		IPAddress:  getContextString(ctx, "ip_address"),
		UserAgent:  getContextString(ctx, "user_agent"),
		Status:     "success",
	}
	if err := s.auditLogRepo.Create(ctx, log); err != nil {
		logger.Error("Failed to write audit log: ", err)
	}
}

func toInquiryResponse(m *models.EventInquiry) *responses.EventInquiryResponse {
	return &responses.EventInquiryResponse{
		ID:             m.ID,
		EventID:        m.EventID,
		UserID:         m.UserID,
		Name:           m.Name,
		Email:          m.Email,
		Phone:          m.Phone,
		Subject:        m.Subject,
		Message:        m.Message,
		Status:         m.Status,
		OrganizerReply: m.OrganizerReply,
		RepliedAt:      m.RepliedAt,
		CreatedAt:      m.CreatedAt,
	}
}

func toReportResponse(m *models.EventReport) *responses.EventReportResponse {
	return &responses.EventReportResponse{
		ID:         m.ID,
		EventID:    m.EventID,
		ReporterID: m.ReporterID,
		TicketID:   m.TicketID,
		Reason:     m.Reason,
		Details:    m.Details,
		Status:     m.Status,
		CreatedAt:  m.CreatedAt,
	}
}

func toSupportTicketResponse(m *models.SupportTicket) *responses.SupportTicketResponse {
	return &responses.SupportTicketResponse{
		ID:        m.ID,
		UserID:    m.UserID,
		Reference: m.Reference,
		Category:  m.Category,
		Subject:   m.Subject,
		Message:   m.Message,
		OrderID:   m.OrderID,
		EventID:   m.EventID,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}
