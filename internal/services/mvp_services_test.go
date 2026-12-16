package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"

	"github.com/1kulture/1kulture-backend/internal/config"
	"github.com/1kulture/1kulture-backend/internal/models"
	"github.com/1kulture/1kulture-backend/internal/payments"
	repoInterfaces "github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/1kulture/1kulture-backend/internal/responses"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
)

// ==================== IN-MEMORY STATEFUL MOCK REPOSITORIES ====================

type memEventRepo struct {
	repoInterfaces.EventRepository
	events     map[uuid.UUID]*models.Event
	lastFilter *repoInterfaces.EventListFilter
}

func newMemEventRepo() *memEventRepo {
	return &memEventRepo{events: make(map[uuid.UUID]*models.Event)}
}
func (r *memEventRepo) FindByID(_ context.Context, id uuid.UUID) (*models.Event, error) {
	return r.events[id], nil
}
func (r *memEventRepo) FindWithRelations(_ context.Context, id uuid.UUID) (*models.Event, error) {
	return r.events[id], nil
}
func (r *memEventRepo) List(_ context.Context, filter repoInterfaces.EventListFilter) ([]models.Event, int64, error) {
	f := filter
	r.lastFilter = &f
	var out []models.Event
	for _, ev := range r.events {
		if filter.OrganizerID != nil && ev.OrganizerID != *filter.OrganizerID {
			continue
		}
		if filter.PublicOnly && ev.Visibility != models.EventVisibilityPublic {
			continue
		}
		if filter.Status != "" && string(ev.Status) != filter.Status {
			continue
		} else if !filter.IncludeAllStatuses && filter.Status == "" && ev.Status != models.EventStatusPublished {
			continue
		}
		out = append(out, *ev)
	}
	return out, int64(len(out)), nil
}

type memTicketTypeRepo struct {
	repoInterfaces.TicketTypeRepository
	tts map[uuid.UUID]*models.TicketType
}

func newMemTicketTypeRepo() *memTicketTypeRepo {
	return &memTicketTypeRepo{tts: make(map[uuid.UUID]*models.TicketType)}
}
func (r *memTicketTypeRepo) Create(_ context.Context, tt *models.TicketType) error {
	if tt.ID == uuid.Nil {
		tt.ID = uuid.New()
	}
	cp := *tt
	r.tts[tt.ID] = &cp
	return nil
}
func (r *memTicketTypeRepo) FindByID(_ context.Context, id uuid.UUID) (*models.TicketType, error) {
	return r.tts[id], nil
}
func (r *memTicketTypeRepo) FindByEvent(_ context.Context, eventID uuid.UUID, includeHidden bool) ([]models.TicketType, error) {
	var out []models.TicketType
	for _, tt := range r.tts {
		if tt.EventID != eventID {
			continue
		}
		if !includeHidden && tt.IsHidden {
			continue
		}
		out = append(out, *tt)
	}
	return out, nil
}
func (r *memTicketTypeRepo) ReserveQuantity(_ context.Context, id uuid.UUID, qty int) error {
	tt := r.tts[id]
	if tt == nil || tt.Remaining() < qty {
		return context.DeadlineExceeded
	}
	tt.QuantityReserved += qty
	return nil
}
func (r *memTicketTypeRepo) ReleaseReservation(_ context.Context, id uuid.UUID, qty int) error {
	if tt := r.tts[id]; tt != nil {
		tt.QuantityReserved -= qty
		if tt.QuantityReserved < 0 {
			tt.QuantityReserved = 0
		}
	}
	return nil
}
func (r *memTicketTypeRepo) CommitReservation(_ context.Context, id uuid.UUID, qty int) error {
	if tt := r.tts[id]; tt != nil {
		tt.QuantityReserved -= qty
		if tt.QuantityReserved < 0 {
			tt.QuantityReserved = 0
		}
		tt.QuantitySold += qty
	}
	return nil
}

type memOrderRepo struct {
	repoInterfaces.OrderRepository
	orders map[uuid.UUID]*models.Order
	items  *memOrderItemRepo
	tkts   *memTicketRepo
}

func newMemOrderRepo(items *memOrderItemRepo, tkts *memTicketRepo) *memOrderRepo {
	return &memOrderRepo{
		orders: make(map[uuid.UUID]*models.Order),
		items:  items,
		tkts:   tkts,
	}
}
func (r *memOrderRepo) Create(_ context.Context, o *models.Order) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	cp := *o
	r.orders[o.ID] = &cp
	return nil
}
func (r *memOrderRepo) FindByID(_ context.Context, id uuid.UUID) (*models.Order, error) {
	return r.orders[id], nil
}
func (r *memOrderRepo) FindByReference(_ context.Context, ref string) (*models.Order, error) {
	for _, o := range r.orders {
		if o.Reference == ref {
			return o, nil
		}
	}
	return nil, nil
}
func (r *memOrderRepo) FindByIdempotencyKey(_ context.Context, key string) (*models.Order, error) {
	for _, o := range r.orders {
		if o.IdempotencyKey == key {
			return o, nil
		}
	}
	return nil, nil
}
func (r *memOrderRepo) FindByUserAndIdempotencyKey(_ context.Context, userID uuid.UUID, key string) (*models.Order, error) {
	if key == "" {
		return nil, nil
	}
	for _, o := range r.orders {
		if o.UserID == userID && o.IdempotencyKey == key {
			return o, nil
		}
	}
	return nil, nil
}
func (r *memOrderRepo) FindWithItems(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	o := r.orders[id]
	if o == nil {
		return nil, nil
	}
	cp := *o
	if r.items != nil {
		cp.Items, _ = r.items.FindByOrder(ctx, id)
	}
	if r.tkts != nil {
		cp.Tickets, _ = r.tkts.FindByOrder(ctx, id)
	}
	return &cp, nil
}
func (r *memOrderRepo) Update(_ context.Context, o *models.Order) error {
	cp := *o
	r.orders[o.ID] = &cp
	return nil
}
func (r *memOrderRepo) ListByOrganizer(_ context.Context, _ uuid.UUID, _ int) ([]models.Order, error) {
	var out []models.Order
	for _, o := range r.orders {
		out = append(out, *o)
	}
	return out, nil
}
func (r *memOrderRepo) GetOrganizerStats(_ context.Context, _ uuid.UUID) (*repoInterfaces.OrganizerOrderStats, error) {
	return &repoInterfaces.OrganizerOrderStats{TotalOrders: 2, PaidOrders: 1, TicketsSold: 3, GrossRevenueMinor: 500000, PlatformFeeMinor: 25000, NetRevenueMinor: 475000}, nil
}

type memOrderItemRepo struct {
	repoInterfaces.OrderItemRepository
	byOrder map[uuid.UUID][]models.OrderItem
}

func newMemOrderItemRepo() *memOrderItemRepo {
	return &memOrderItemRepo{byOrder: make(map[uuid.UUID][]models.OrderItem)}
}
func (r *memOrderItemRepo) CreateMany(_ context.Context, items []models.OrderItem) error {
	for i := range items {
		if items[i].ID == uuid.Nil {
			items[i].ID = uuid.New()
		}
		r.byOrder[items[i].OrderID] = append(r.byOrder[items[i].OrderID], items[i])
	}
	return nil
}
func (r *memOrderItemRepo) FindByOrder(_ context.Context, orderID uuid.UUID) ([]models.OrderItem, error) {
	return r.byOrder[orderID], nil
}

type memTicketRepo struct {
	repoInterfaces.TicketRepository
	tickets    map[uuid.UUID]*models.Ticket
	lastFilter *repoInterfaces.TicketFilter
}

func newMemTicketRepo() *memTicketRepo {
	return &memTicketRepo{tickets: make(map[uuid.UUID]*models.Ticket)}
}
func (r *memTicketRepo) CreateMany(_ context.Context, list []models.Ticket) error {
	for i := range list {
		if list[i].ID == uuid.Nil {
			list[i].ID = uuid.New()
		}
		cp := list[i]
		r.tickets[cp.ID] = &cp
	}
	return nil
}
func (r *memTicketRepo) FindByID(_ context.Context, id uuid.UUID) (*models.Ticket, error) {
	return r.tickets[id], nil
}
func (r *memTicketRepo) FindByCode(_ context.Context, code string) (*models.Ticket, error) {
	for _, t := range r.tickets {
		if t.Code == code || t.QRPayload == code {
			return t, nil
		}
	}
	return nil, nil
}
func (r *memTicketRepo) FindByOrder(_ context.Context, orderID uuid.UUID) ([]models.Ticket, error) {
	var out []models.Ticket
	for _, t := range r.tickets {
		if t.OrderID == orderID {
			out = append(out, *t)
		}
	}
	return out, nil
}
func (r *memTicketRepo) FindByUser(_ context.Context, userID uuid.UUID, _, _ int) ([]models.Ticket, int64, error) {
	var out []models.Ticket
	for _, t := range r.tickets {
		if t.UserID == userID {
			out = append(out, *t)
		}
	}
	return out, int64(len(out)), nil
}
func (r *memTicketRepo) FindByUserFiltered(ctx context.Context, userID uuid.UUID, filter repoInterfaces.TicketFilter, p, pp int) ([]models.Ticket, int64, error) {
	f := filter
	r.lastFilter = &f
	return r.FindByUser(ctx, userID, p, pp)
}
func (r *memTicketRepo) Update(_ context.Context, t *models.Ticket) error {
	cp := *t
	r.tickets[t.ID] = &cp
	return nil
}
func (r *memTicketRepo) UpdateMany(_ context.Context, list []models.Ticket) error {
	for i := range list {
		cp := list[i]
		r.tickets[cp.ID] = &cp
	}
	return nil
}
func (r *memTicketRepo) CountByEvent(_ context.Context, eventID uuid.UUID) (int64, error) {
	var c int64
	for _, t := range r.tickets {
		if t.EventID == eventID {
			c++
		}
	}
	return c, nil
}
func (r *memTicketRepo) CountUsedByEvent(_ context.Context, eventID uuid.UUID) (int64, error) {
	var c int64
	for _, t := range r.tickets {
		if t.EventID == eventID && t.Status == models.TicketStatusUsed {
			c++
		}
	}
	return c, nil
}

type memPromoRepo struct {
	repoInterfaces.PromoCodeRepository
	promos      map[string]*models.PromoCode
	redemptions map[uuid.UUID]int64
}

func newMemPromoRepo() *memPromoRepo {
	return &memPromoRepo{
		promos:      make(map[string]*models.PromoCode),
		redemptions: make(map[uuid.UUID]int64),
	}
}
func (r *memPromoRepo) Create(_ context.Context, pc *models.PromoCode) error {
	if pc.ID == uuid.Nil {
		pc.ID = uuid.New()
	}
	cp := *pc
	r.promos[pc.Code] = &cp
	return nil
}
func (r *memPromoRepo) FindByCode(_ context.Context, code string) (*models.PromoCode, error) {
	return r.promos[code], nil
}
func (r *memPromoRepo) IncrementUsage(_ context.Context, id uuid.UUID, delta int) error {
	for _, pc := range r.promos {
		if pc.ID == id {
			pc.UsageCount += delta
			if pc.UsageCount < 0 {
				pc.UsageCount = 0
			}
		}
	}
	return nil
}
func (r *memPromoRepo) CountUserRedemptions(_ context.Context, promoID, _ uuid.UUID) (int64, error) {
	return r.redemptions[promoID], nil
}

type memRedemptionRepo struct {
	repoInterfaces.PromoCodeRedemptionRepository
}

func (r *memRedemptionRepo) Create(_ context.Context, _ *models.PromoCodeRedemption) error {
	return nil
}

type memTxnRepo struct {
	repoInterfaces.PaymentTransactionRepository
	txns []*models.PaymentTransaction
}

func (r *memTxnRepo) Create(_ context.Context, t *models.PaymentTransaction) error {
	r.txns = append(r.txns, t)
	return nil
}
func (r *memTxnRepo) FindByOrder(_ context.Context, orderID uuid.UUID) ([]models.PaymentTransaction, error) {
	var out []models.PaymentTransaction
	for _, t := range r.txns {
		if t.OrderID == orderID {
			out = append(out, *t)
		}
	}
	return out, nil
}
func (r *memTxnRepo) Update(_ context.Context, _ *models.PaymentTransaction) error { return nil }

type memCoOrgRepo struct {
	repoInterfaces.EventCoOrganizerRepository
}

func (r *memCoOrgRepo) IsCoOrganizer(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

type memStaffRepo struct {
	repoInterfaces.EventStaffRepository
	staff map[uuid.UUID]bool
}

func (r *memStaffRepo) IsStaff(_ context.Context, _ uuid.UUID, uid uuid.UUID) (bool, error) {
	return r.staff[uid], nil
}

type memUserRepo struct {
	repoInterfaces.UserRepository
	users map[uuid.UUID]*models.User
}

func (r *memUserRepo) FindByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	return r.users[id], nil
}
func (r *memUserRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	for _, u := range r.users {
		if strings.EqualFold(u.Email, email) {
			return u, nil
		}
	}
	return nil, nil
}

type memFollowerRepo struct {
	repoInterfaces.EventFollowerRepository
	saved map[uuid.UUID][]models.Event
}

func (r *memFollowerRepo) IsFollowing(_ context.Context, eid, uid uuid.UUID) (bool, error) {
	for _, ev := range r.saved[uid] {
		if ev.ID == eid {
			return true, nil
		}
	}
	return false, nil
}
func (r *memFollowerRepo) FindByUser(_ context.Context, uid uuid.UUID, _, _ int) ([]models.EventFollower, int64, error) {
	evs := r.saved[uid]
	out := make([]models.EventFollower, 0, len(evs))
	for _, ev := range evs {
		out = append(out, models.EventFollower{EventID: ev.ID, UserID: uid, Event: ev})
	}
	return out, int64(len(out)), nil
}

type memCommissionSvc struct {
	serviceInterfaces.CommissionService
}

func (m *memCommissionSvc) ResolveRateBps(context.Context, uuid.UUID) (int, error) { return 500, nil }

type memSettingSvc struct {
	serviceInterfaces.SettingService
}

func (m *memSettingSvc) GetInt(_ context.Context, _ string, def int) int    { return def }
func (m *memSettingSvc) GetBool(_ context.Context, _ string, def bool) bool { return def }

type memLedgerSvc struct {
	serviceInterfaces.LedgerService
	available int64
	held      int64
	paidOut   int64
	payouts   []string
	refunds   int
	paidCalls int
}

func (m *memLedgerSvc) RecordOrderPaid(_ context.Context, o *models.Order) error {
	m.paidCalls++
	m.held += o.OrganizerNetMinor
	return nil
}
func (m *memLedgerSvc) RecordRefund(_ context.Context, _ *models.Order, _ *models.Refund) error {
	m.refunds++
	return nil
}
func (m *memLedgerSvc) RecordPayout(_ context.Context, _ uuid.UUID, amount int64, _, ref string) error {
	m.available -= amount
	m.paidOut += amount
	m.payouts = append(m.payouts, ref)
	return nil
}
func (m *memLedgerSvc) GetBalance(_ context.Context, ownerID uuid.UUID, currency string) (*responses.BalanceResponse, error) {
	return &responses.BalanceResponse{
		OwnerID:        ownerID,
		Currency:       currency,
		HeldMinor:      m.held,
		AvailableMinor: m.available,
		PaidOutMinor:   m.paidOut,
	}, nil
}

type memPaymentProvider struct {
	verifyStatus string
	verifyAmount int64
	webhookRef   string
	refundCalls  int
}

func (p *memPaymentProvider) Name() string { return "paystack" }
func (p *memPaymentProvider) Initialize(_ context.Context, req payments.InitializeRequest) (*payments.InitializeResult, error) {
	return &payments.InitializeResult{
		AuthorizationURL: "https://checkout.paystack.com/" + req.Reference,
		AccessCode:       "ACC_" + req.Reference,
		Reference:        req.Reference,
	}, nil
}
func (p *memPaymentProvider) Verify(_ context.Context, ref string) (*payments.VerifyResult, error) {
	return &payments.VerifyResult{
		Status:      p.verifyStatus,
		AmountMinor: p.verifyAmount,
		Currency:    "NGN",
		Reference:   ref,
		ProviderRef: "PS_" + ref,
		PaidAt:      time.Now().Unix(),
	}, nil
}
func (p *memPaymentProvider) Refund(_ context.Context, req payments.RefundRequest) (*payments.RefundResult, error) {
	p.refundCalls++
	return &payments.RefundResult{Status: "processed", ProviderRef: "PR_" + req.RefundReference, AmountMinor: req.AmountMinor}, nil
}
func (p *memPaymentProvider) ParseWebhook(_ []byte, _ string) (*payments.WebhookEvent, error) {
	return &payments.WebhookEvent{EventType: "charge.success", Reference: p.webhookRef, Status: "success"}, nil
}

type memCheckInRepo struct {
	repoInterfaces.CheckInRepository
	byTicket map[uuid.UUID]*models.CheckIn
}

func (r *memCheckInRepo) Create(_ context.Context, ci *models.CheckIn) error {
	if ci.ID == uuid.Nil {
		ci.ID = uuid.New()
	}
	r.byTicket[ci.TicketID] = ci
	return nil
}
func (r *memCheckInRepo) FindByTicket(_ context.Context, tid uuid.UUID) (*models.CheckIn, error) {
	return r.byTicket[tid], nil
}

type memRefundRepo struct {
	repoInterfaces.RefundRepository
	refunds map[uuid.UUID]*models.Refund
}

func (r *memRefundRepo) Create(_ context.Context, rf *models.Refund) error {
	if rf.ID == uuid.Nil {
		rf.ID = uuid.New()
	}
	cp := *rf
	r.refunds[rf.ID] = &cp
	return nil
}
func (r *memRefundRepo) FindByID(_ context.Context, id uuid.UUID) (*models.Refund, error) {
	return r.refunds[id], nil
}
func (r *memRefundRepo) FindByOrder(_ context.Context, orderID uuid.UUID) ([]models.Refund, error) {
	var out []models.Refund
	for _, rf := range r.refunds {
		if rf.OrderID == orderID {
			out = append(out, *rf)
		}
	}
	return out, nil
}
func (r *memRefundRepo) Update(_ context.Context, rf *models.Refund) error {
	cp := *rf
	r.refunds[rf.ID] = &cp
	return nil
}

type memTransferRepo struct {
	repoInterfaces.TicketTransferRepository
	byID    map[uuid.UUID]*models.TicketTransfer
	byToken map[string]*models.TicketTransfer
}

func (r *memTransferRepo) Create(_ context.Context, tr *models.TicketTransfer) error {
	if tr.ID == uuid.Nil {
		tr.ID = uuid.New()
	}
	cp := *tr
	r.byID[tr.ID] = &cp
	r.byToken[tr.Token] = &cp
	return nil
}
func (r *memTransferRepo) FindByToken(_ context.Context, tok string) (*models.TicketTransfer, error) {
	return r.byToken[tok], nil
}
func (r *memTransferRepo) FindByTicket(_ context.Context, tid uuid.UUID) ([]models.TicketTransfer, error) {
	var out []models.TicketTransfer
	for _, tr := range r.byID {
		if tr.TicketID == tid {
			out = append(out, *tr)
		}
	}
	return out, nil
}
func (r *memTransferRepo) Update(_ context.Context, tr *models.TicketTransfer) error {
	cp := *tr
	r.byID[tr.ID] = &cp
	r.byToken[tr.Token] = &cp
	return nil
}

type memBankRepo struct {
	repoInterfaces.BankAccountRepository
	accounts map[uuid.UUID]*models.OrganizerBankAccount
}

func (r *memBankRepo) Create(_ context.Context, b *models.OrganizerBankAccount) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	cp := *b
	r.accounts[b.ID] = &cp
	return nil
}
func (r *memBankRepo) FindByID(_ context.Context, id uuid.UUID) (*models.OrganizerBankAccount, error) {
	return r.accounts[id], nil
}
func (r *memBankRepo) FindByUser(_ context.Context, uid uuid.UUID) ([]models.OrganizerBankAccount, error) {
	var out []models.OrganizerBankAccount
	for _, a := range r.accounts {
		if a.UserID == uid {
			out = append(out, *a)
		}
	}
	return out, nil
}
func (r *memBankRepo) ClearDefaultForUser(_ context.Context, uid uuid.UUID) error {
	for _, a := range r.accounts {
		if a.UserID == uid {
			a.IsDefault = false
		}
	}
	return nil
}
func (r *memBankRepo) Delete(_ context.Context, id uuid.UUID) error {
	delete(r.accounts, id)
	return nil
}

type memPinRepo struct {
	repoInterfaces.WalletPinRepository
	pins map[uuid.UUID]*models.WalletPin
}

func (r *memPinRepo) FindByUser(_ context.Context, uid uuid.UUID) (*models.WalletPin, error) {
	return r.pins[uid], nil
}
func (r *memPinRepo) Upsert(_ context.Context, p *models.WalletPin) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	cp := *p
	r.pins[p.UserID] = &cp
	return nil
}

type memWithdrawalRepo struct {
	repoInterfaces.WithdrawalRepository
	items map[uuid.UUID]*models.WithdrawalRequest
}

func (r *memWithdrawalRepo) Create(_ context.Context, w *models.WithdrawalRequest) error {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	cp := *w
	r.items[w.ID] = &cp
	return nil
}
func (r *memWithdrawalRepo) FindByID(_ context.Context, id uuid.UUID) (*models.WithdrawalRequest, error) {
	return r.items[id], nil
}
func (r *memWithdrawalRepo) FindByUser(_ context.Context, uid uuid.UUID, _, _ int) ([]models.WithdrawalRequest, int64, error) {
	var out []models.WithdrawalRequest
	for _, w := range r.items {
		if w.UserID == uid {
			out = append(out, *w)
		}
	}
	return out, int64(len(out)), nil
}

type memEngagementRepos struct {
	inquiries []*models.EventInquiry
	reports   []*models.EventReport
	supports  map[uuid.UUID]*models.SupportTicket
}

func (r *memEngagementRepos) CreateInquiry(_ context.Context, i *models.EventInquiry) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	r.inquiries = append(r.inquiries, i)
	return nil
}
func (r *memEngagementRepos) CreateReport(_ context.Context, rp *models.EventReport) error {
	if rp.ID == uuid.Nil {
		rp.ID = uuid.New()
	}
	r.reports = append(r.reports, rp)
	return nil
}

type memInqRepo struct{ store *memEngagementRepos }

func (m *memInqRepo) Create(ctx context.Context, i *models.EventInquiry) error {
	return m.store.CreateInquiry(ctx, i)
}
func (m *memInqRepo) FindByEvent(_ context.Context, eid uuid.UUID, _, _ int) ([]models.EventInquiry, int64, error) {
	var out []models.EventInquiry
	for _, i := range m.store.inquiries {
		if i.EventID == eid {
			out = append(out, *i)
		}
	}
	return out, int64(len(out)), nil
}

type memRepRepo struct{ store *memEngagementRepos }

func (m *memRepRepo) Create(ctx context.Context, rp *models.EventReport) error {
	return m.store.CreateReport(ctx, rp)
}
func (m *memRepRepo) FindByEvent(context.Context, uuid.UUID, int, int) ([]models.EventReport, int64, error) {
	return nil, 0, nil
}

type memSupRepo struct{ store *memEngagementRepos }

func (m *memSupRepo) Create(_ context.Context, s *models.SupportTicket) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	cp := *s
	m.store.supports[s.ID] = &cp
	return nil
}
func (m *memSupRepo) FindByID(_ context.Context, id uuid.UUID) (*models.SupportTicket, error) {
	return m.store.supports[id], nil
}
func (m *memSupRepo) FindByUser(_ context.Context, uid uuid.UUID, _, _ int) ([]models.SupportTicket, int64, error) {
	var out []models.SupportTicket
	for _, s := range m.store.supports {
		if s.UserID == uid {
			out = append(out, *s)
		}
	}
	return out, int64(len(out)), nil
}

// ==================== CORE BUSINESS FLOW TESTS ====================

func TestOrderService_FreeAndPaidCheckoutVerifyCancelAndGuards(t *testing.T) {
	ctx := context.Background()
	orgID := uuid.New()
	buyerID := uuid.New()
	otherBuyerID := uuid.New()
	eventID := uuid.New()
	freeTTID := uuid.New()
	paidTTID := uuid.New()

	evRepo := newMemEventRepo()
	evRepo.events[eventID] = &models.Event{
		BaseModel:   models.BaseModel{ID: eventID},
		OrganizerID: orgID,
		Title:       "Calabar Music Night",
		Currency:    "NGN",
		Status:      models.EventStatusPublished,
		Visibility:  models.EventVisibilityPublic,
		StartAt:     time.Now().Add(24 * time.Hour),
		EndAt:       time.Now().Add(48 * time.Hour),
	}

	ttRepo := newMemTicketTypeRepo()
	ttRepo.tts[freeTTID] = &models.TicketType{
		BaseModel:     models.BaseModel{ID: freeTTID},
		EventID:       eventID,
		Name:          "Free RSVP",
		PriceMinor:    0,
		Currency:      "NGN",
		QuantityTotal: 50,
		PerUserLimit:  2,
		IsActive:      true,
	}
	ttRepo.tts[paidTTID] = &models.TicketType{
		BaseModel:     models.BaseModel{ID: paidTTID},
		EventID:       eventID,
		Name:          "VIP Table",
		PriceMinor:    500000,
		Currency:      "NGN",
		QuantityTotal: 10,
		IsActive:      true,
	}

	itemRepo := newMemOrderItemRepo()
	tktRepo := newMemTicketRepo()
	ordRepo := newMemOrderRepo(itemRepo, tktRepo)
	promoRepo := newMemPromoRepo()
	userRepo := &memUserRepo{users: map[uuid.UUID]*models.User{
		buyerID: {BaseModel: models.BaseModel{ID: buyerID}, FirstName: "Ada", LastName: "Lovelace", Email: "ada@example.com", PhoneNumber: "+2348011112222"},
	}}
	ledgerSvc := &memLedgerSvc{}
	provider := &memPaymentProvider{verifyStatus: "success", verifyAmount: 1000000}

	svc := NewOrderService(
		ordRepo, itemRepo, tktRepo, ttRepo, evRepo, &memCoOrgRepo{}, userRepo,
		promoRepo, &memRedemptionRepo{}, &memTxnRepo{}, &memCommissionSvc{}, ledgerSvc, &memSettingSvc{},
		provider, &stubAuditLogRepo{}, &config.Config{Payments: config.PaymentsConfig{OrderHoldMinutes: 15}},
	)

	// 1. Free ticket auto-confirms & issues tickets immediately
	freeOrd, err := svc.CreateOrder(ctx, buyerID, &requests.CreateOrderRequest{
		EventID: eventID.String(),
		Items:   []requests.OrderItemInput{{TicketTypeID: freeTTID.String(), Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("free CreateOrder failed: %v", err)
	}
	if freeOrd.Status != string(models.OrderStatusPaid) || len(freeOrd.Tickets) != 2 {
		t.Fatalf("expected free order auto-paid with 2 tickets, got status=%s tickets=%d", freeOrd.Status, len(freeOrd.Tickets))
	}
	if ttRepo.tts[freeTTID].QuantitySold != 2 || ttRepo.tts[freeTTID].QuantityReserved != 0 {
		t.Fatalf("expected 2 sold / 0 reserved on free tier, got sold=%d reserved=%d", ttRepo.tts[freeTTID].QuantitySold, ttRepo.tts[freeTTID].QuantityReserved)
	}

	// 2. Duplicate ticket_type_id cannot bypass PerUserLimit (=2 already reached)
	_, err = svc.CreateOrder(ctx, buyerID, &requests.CreateOrderRequest{
		EventID: eventID.String(),
		Items:   []requests.OrderItemInput{{TicketTypeID: freeTTID.String(), Quantity: 1}, {TicketTypeID: freeTTID.String(), Quantity: 1}},
	})
	if err == nil || !strings.Contains(err.Error(), "purchase limit") {
		t.Fatalf("expected PerUserLimit rejection on duplicate lines, got: %v", err)
	}

	// 3. Paid order uses buyer profile email fallback + VerifyPayment confirms idempotently
	paidOrd, err := svc.CreateOrder(ctx, buyerID, &requests.CreateOrderRequest{
		EventID:        eventID.String(),
		Items:          []requests.OrderItemInput{{TicketTypeID: paidTTID.String(), Quantity: 2}},
		IdempotencyKey: "key-1",
	})
	if err != nil {
		t.Fatalf("paid CreateOrder failed: %v", err)
	}
	if paidOrd.Status != string(models.OrderStatusPending) {
		t.Fatalf("expected paid order pending, got %s", paidOrd.Status)
	}

	// Cross-user same idempotency_key does NOT return buyerID's order
	paidOther, err := svc.CreateOrder(ctx, otherBuyerID, &requests.CreateOrderRequest{
		EventID:        eventID.String(),
		Items:          []requests.OrderItemInput{{TicketTypeID: paidTTID.String(), Quantity: 1}},
		IdempotencyKey: "key-1",
		BuyerEmail:     "other@example.com",
	})
	if err != nil || paidOther.ID == paidOrd.ID {
		t.Fatalf("expected scoped idempotency per user, got err=%v sameID=%v", err, paidOther != nil && paidOther.ID == paidOrd.ID)
	}

	// Cancel unpaid order releases stock cleanly
	cancelled, err := svc.CancelOrder(ctx, otherBuyerID, paidOther.ID)
	if err != nil || cancelled.Status != string(models.OrderStatusCancelled) {
		t.Fatalf("expected CancelOrder success, got err=%v status=%v", err, cancelled)
	}

	// Initialize payment (succeeds because buyerEmail fell back to user profile)
	initRes, err := svc.InitializePayment(ctx, buyerID, paidOrd.ID, &requests.InitializePaymentRequest{})
	if err != nil || initRes.AuthorizationURL == "" {
		t.Fatalf("InitializePayment failed: %v", err)
	}

	// VerifyPayment fulfills order + issues tickets + credits escrow
	verified, err := svc.VerifyPayment(ctx, buyerID, paidOrd.ID)
	if err != nil || verified.Status != string(models.OrderStatusPaid) || len(verified.Tickets) != 2 {
		t.Fatalf("VerifyPayment failed: err=%v order=%+v", err, verified)
	}
	if ledgerSvc.paidCalls != 1 {
		t.Fatalf("expected 1 ledger credit call, got %d", ledgerSvc.paidCalls)
	}

	// Duplicate webhook after VerifyPayment is a clean idempotent no-op
	provider.webhookRef = verified.Reference
	if err := svc.HandleWebhook(ctx, "paystack", []byte(`{}`), "sig"); err != nil {
		t.Fatalf("expected idempotent webhook no-op, got err=%v", err)
	}
	if ledgerSvc.paidCalls != 1 {
		t.Fatalf("duplicate webhook must not double-credit ledger, got %d", ledgerSvc.paidCalls)
	}
}

func TestTicketTypePromoEventAndTicketServices(t *testing.T) {
	ctx := context.Background()
	orgID := uuid.New()
	guestID := uuid.New()
	evID := uuid.New()

	evRepo := newMemEventRepo()
	evRepo.events[evID] = &models.Event{
		BaseModel:   models.BaseModel{ID: evID},
		OrganizerID: orgID,
		Title:       "Lagos Live",
		Currency:    "NGN",
		Status:      models.EventStatusPublished,
		Visibility:  models.EventVisibilityPublic,
		StartAt:     time.Now().Add(24 * time.Hour),
		EndAt:       time.Now().Add(30 * time.Hour),
	}
	ttRepo := newMemTicketTypeRepo()
	ttSvc := NewTicketTypeService(ttRepo, evRepo, &memCoOrgRepo{}, &stubAuditLogRepo{})

	// Free ticket type works; invalid sales window rejected
	zero := int64(0)
	sStart := time.Now().Add(2 * time.Hour)
	sEndBad := time.Now().Add(1 * time.Hour)
	_, err := ttSvc.Create(ctx, orgID, evID, &requests.TicketTypeCreateRequest{
		Name: "Invalid Dates", PriceMinor: &zero, QuantityTotal: 10, SalesStartAt: &sStart, SalesEndAt: &sEndBad,
	})
	if err == nil || !strings.Contains(err.Error(), "sales_end_at") {
		t.Fatalf("expected sales window error, got %v", err)
	}

	createdTT, err := ttSvc.Create(ctx, orgID, evID, &requests.TicketTypeCreateRequest{
		Name: "Free Community", PriceMinor: &zero, QuantityTotal: 100, IsHidden: false,
	})
	if err != nil || createdTT.PriceMinor != 0 {
		t.Fatalf("expected free tier created, got err=%v res=%+v", err, createdTT)
	}

	// Promo percentage > 10000 bps rejected; guest Validate works with uuid.Nil
	promoRepo := newMemPromoRepo()
	promoSvc := NewPromoCodeService(promoRepo, &memRedemptionRepo{}, evRepo, &memCoOrgRepo{}, &stubAuditLogRepo{})
	_, err = promoSvc.Create(ctx, orgID, evID, &requests.PromoCodeCreateRequest{
		Code: "TOOBIG", Type: "percentage", ValueMinor: 15000,
	})
	if err == nil || !strings.Contains(err.Error(), "10000") {
		t.Fatalf("expected percentage cap rejection, got %v", err)
	}

	_, err = promoSvc.Create(ctx, orgID, evID, &requests.PromoCodeCreateRequest{
		Code:                    "vip20",
		Type:                    "percentage",
		ValueMinor:              2000,
		PerUserLimit:            1,
		ApplicableTicketTypeIDs: []string{createdTT.ID.String()},
	})
	if err != nil {
		t.Fatalf("expected promo creation to pass: %v", err)
	}

	sub := int64(10000)
	valRes, err := promoSvc.Validate(ctx, uuid.Nil, &requests.ValidatePromoRequest{
		EventID:       evID.String(),
		PromoCode:     "VIP20",
		SubtotalMinor: &sub,
		TicketTypeIDs: []string{createdTT.ID.String()},
	})
	if err != nil || valRes.DiscountMinor != 2000 || valRes.NewSubtotalMinor != 8000 {
		t.Fatalf("expected 2000 discount for guest preview, got err=%v res=%+v", err, valRes)
	}

	// Inapplicable ticket type rejected cleanly
	_, err = promoSvc.Validate(ctx, uuid.Nil, &requests.ValidatePromoRequest{
		EventID:       evID.String(),
		PromoCode:     "VIP20",
		SubtotalMinor: &sub,
		TicketTypeIDs: []string{uuid.New().String()},
	})
	if err == nil || !strings.Contains(err.Error(), "not applicable") {
		t.Fatalf("expected not applicable promo error, got %v", err)
	}

	// EventService List enriches pricing + Saved events works
	folRepo := &memFollowerRepo{saved: map[uuid.UUID][]models.Event{guestID: {*evRepo.events[evID]}}}
	evSvc := NewEventService(evRepo, nil, &memCoOrgRepo{}, nil, folRepo, nil, nil, nil, ttRepo, &memSettingSvc{}, &stubAuditLogRepo{})
	list, _, err := evSvc.List(ctx, repoInterfaces.EventListFilter{}, &guestID)
	if err != nil || len(list) != 1 || !list[0].HasFreeTickets || !list[0].IsFollowing {
		t.Fatalf("expected enriched event summary with free ticket + is_following, got err=%v list=%+v", err, list)
	}

	saved, _, err := evSvc.ListSavedEvents(ctx, guestID, 1, 20)
	if err != nil || len(saved) != 1 || saved[0].ID != evID {
		t.Fatalf("expected 1 saved event, got err=%v list=%+v", err, saved)
	}

	// TicketService passes timeframe filter cleanly
	tktRepo := newMemTicketRepo()
	tktRepo.tickets[uuid.New()] = &models.Ticket{
		BaseModel: models.BaseModel{ID: uuid.New()}, UserID: guestID, EventID: evID, Code: "TKT_1", Status: models.TicketStatusValid,
		TicketType: models.TicketType{BaseModel: models.BaseModel{ID: createdTT.ID}, Name: "Free Community"},
		Event:      *evRepo.events[evID],
	}
	tktSvc := NewTicketService(tktRepo, evRepo, &memCoOrgRepo{})
	myTkts, _, err := tktSvc.ListMyTickets(ctx, guestID, repoInterfaces.TicketFilter{Timeframe: "upcoming"}, 1, 20)
	if err != nil || len(myTkts) != 1 || myTkts[0].Event == nil || myTkts[0].TicketTypeName != "Free Community" {
		t.Fatalf("expected enriched ticket with event & tier name, got err=%v list=%+v", err, myTkts)
	}
	if tktRepo.lastFilter == nil || tktRepo.lastFilter.Timeframe != "upcoming" {
		t.Fatalf("expected upcoming timeframe passed to repo, got %+v", tktRepo.lastFilter)
	}
	_ = datatypes.JSON(nil)
}

func TestCheckInRefundTransferWalletAndEngagementServices(t *testing.T) {
	ctx := context.Background()
	orgID := uuid.New()
	staffID := uuid.New()
	buyerID := uuid.New()
	recipID := uuid.New()
	evID := uuid.New()
	ordID := uuid.New()
	tktID := uuid.New()

	evRepo := newMemEventRepo()
	evRepo.events[evID] = &models.Event{
		BaseModel:        models.BaseModel{ID: evID},
		OrganizerID:      orgID,
		Title:            "Accra Roast",
		Currency:         "NGN",
		Status:           models.EventStatusPublished,
		StartAt:          time.Now().Add(240 * time.Hour),
		EndAt:            time.Now().Add(244 * time.Hour),
		RefundPolicyDays: 3,
	}

	tktRepo := newMemTicketRepo()
	tktRepo.tickets[tktID] = &models.Ticket{
		BaseModel:  models.BaseModel{ID: tktID},
		OrderID:    ordID,
		EventID:    evID,
		UserID:     buyerID,
		Code:       "TKT_PASS123456",
		QRPayload:  "TKT_PASS123456",
		HolderName: "Buyer One",
		Status:     models.TicketStatusValid,
	}

	// 1. CheckIn: staff scans once, second scan is idempotent
	ciSvc := NewCheckInService(&memCheckInRepo{byTicket: map[uuid.UUID]*models.CheckIn{}}, tktRepo, evRepo, &memCoOrgRepo{}, &memStaffRepo{staff: map[uuid.UUID]bool{staffID: true}}, &stubAuditLogRepo{})
	ci1, err := ciSvc.ScanByQR(ctx, staffID, evID, &requests.CheckInRequest{QRPayload: "TKT_PASS123456"}, "127.0.0.1")
	if err != nil || ci1.AlreadyScanned {
		t.Fatalf("expected fresh check-in, got err=%v res=%+v", err, ci1)
	}
	ci2, err := ciSvc.ScanByQR(ctx, staffID, evID, &requests.CheckInRequest{QRPayload: "TKT_PASS123456"}, "127.0.0.1")
	if err != nil || !ci2.AlreadyScanned {
		t.Fatalf("expected idempotent second check-in, got err=%v res=%+v", err, ci2)
	}

	// Reset ticket to valid for transfer + refund flow tests
	tktRepo.tickets[tktID].Status = models.TicketStatusValid
	userRepo := &memUserRepo{users: map[uuid.UUID]*models.User{
		buyerID: {BaseModel: models.BaseModel{ID: buyerID}, Email: "buyer@example.com", FirstName: "Buyer", LastName: "One"},
		recipID: {BaseModel: models.BaseModel{ID: recipID}, Email: "friend@example.com", FirstName: "Friend", LastName: "Two"},
	}}
	trRepo := &memTransferRepo{byID: map[uuid.UUID]*models.TicketTransfer{}, byToken: map[string]*models.TicketTransfer{}}
	trSvc := NewTicketTransferService(trRepo, tktRepo, userRepo, &memSettingSvc{}, &stubAuditLogRepo{})
	tr, err := trSvc.InitiateTransfer(ctx, buyerID, tktID, &requests.InitiateTransferRequest{ToEmail: "friend@example.com"})
	if err != nil || tr == nil {
		t.Fatalf("InitiateTransfer failed: %v", err)
	}
	savedTr := trRepo.byID[tr.ID]
	if savedTr == nil || savedTr.Token == "" {
		t.Fatalf("expected persisted transfer token, got %+v", savedTr)
	}
	accepted, err := trSvc.AcceptTransfer(ctx, recipID, &requests.AcceptTransferRequest{Token: savedTr.Token})
	if err != nil || accepted.UserID != recipID {
		t.Fatalf("AcceptTransfer failed: err=%v ticket=%+v", err, accepted)
	}

	// Refund flow
	paidAt := time.Now().Add(-1 * time.Hour)
	itemRepo := newMemOrderItemRepo()
	ttID := uuid.New()
	oiID := uuid.New()
	tktRepo.tickets[tktID].UserID = buyerID
	tktRepo.tickets[tktID].TicketTypeID = ttID
	tktRepo.tickets[tktID].OrderItemID = oiID
	tktRepo.tickets[tktID].Status = models.TicketStatusValid
	_ = itemRepo.CreateMany(ctx, []models.OrderItem{{BaseModel: models.BaseModel{ID: oiID}, OrderID: ordID, TicketTypeID: ttID, UnitPriceMinor: 100000, Quantity: 1}})
	ordRepo := newMemOrderRepo(itemRepo, tktRepo)
	ordRepo.orders[ordID] = &models.Order{
		BaseModel:        models.BaseModel{ID: ordID},
		UserID:           buyerID,
		EventID:          evID,
		Status:           models.OrderStatusPaid,
		Currency:         "NGN",
		TotalMinor:       100000,
		PaidAt:           &paidAt,
		PaymentReference: "PAY_1",
		EscrowStatus:     models.EscrowStatusHeld,
	}
	provider := &memPaymentProvider{verifyStatus: "success"}
	ledger := &memLedgerSvc{available: 200000, held: 100000}
	rfSvc := NewRefundService(&memRefundRepo{refunds: map[uuid.UUID]*models.Refund{}}, ordRepo, tktRepo, evRepo, &memCoOrgRepo{}, ledger, provider, &stubAuditLogRepo{})
	rf, err := rfSvc.RequestRefund(ctx, buyerID, ordID, &requests.RefundRequestPayload{TicketIDs: []string{tktID.String()}, Reason: "Cannot attend anymore"})
	if err != nil {
		t.Fatalf("RequestRefund failed: %v", err)
	}
	decided, err := rfSvc.DecideRefund(ctx, orgID, rf.ID, &requests.RefundDecisionRequest{Status: "approved"})
	if err != nil || decided.Status != "processed" || provider.refundCalls != 1 || ledger.refunds != 1 {
		t.Fatalf("DecideRefund failed: err=%v decided=%+v providerCalls=%d ledgerRefunds=%d", err, decided, provider.refundCalls, ledger.refunds)
	}

	// WalletService: bank account + PIN set/change + insufficient balance + valid withdrawal
	wSvc := NewWalletService(
		&memBankRepo{accounts: map[uuid.UUID]*models.OrganizerBankAccount{}},
		&memPinRepo{pins: map[uuid.UUID]*models.WalletPin{}},
		&memWithdrawalRepo{items: map[uuid.UUID]*models.WithdrawalRequest{}},
		ledger,
		&stubAuditLogRepo{},
	)
	bank, err := wSvc.AddBankAccount(ctx, orgID, &requests.BankAccountCreateRequest{
		BankName: "GTBank", BankCode: "058", AccountNumber: "0123456789", AccountName: "Calabar Live",
	})
	if err != nil || !bank.IsDefault || bank.AccountNumberMask != "******6789" {
		t.Fatalf("AddBankAccount failed: err=%v bank=%+v", err, bank)
	}
	if err := wSvc.SetPin(ctx, orgID, &requests.WalletPinSetRequest{NewPin: "1234", ConfirmPin: "1234"}); err != nil {
		t.Fatalf("SetPin failed: %v", err)
	}
	if err := wSvc.SetPin(ctx, orgID, &requests.WalletPinSetRequest{CurrentPin: "9999", NewPin: "4321", ConfirmPin: "4321"}); err == nil {
		t.Fatal("expected wrong current_pin error when updating PIN")
	}
	// Withdraw too much (> available 200000)
	if _, err := wSvc.Withdraw(ctx, orgID, &requests.WithdrawRequest{BankAccountID: bank.ID.String(), AmountMinor: 500000, Pin: "1234"}); err == nil || !strings.Contains(err.Error(), "insufficient available balance") {
		t.Fatalf("expected insufficient balance error, got: %v", err)
	}
	// Valid withdrawal
	wRes, err := wSvc.Withdraw(ctx, orgID, &requests.WithdrawRequest{BankAccountID: bank.ID.String(), AmountMinor: 150000, Pin: "1234"})
	if err != nil || wRes.Status != "completed" || ledger.available != 50000 || len(ledger.payouts) != 1 {
		t.Fatalf("Withdraw failed: err=%v wRes=%+v available=%d", err, wRes, ledger.available)
	}

	// EngagementService: dashboard + inquiry + report + support
	engStore := &memEngagementRepos{supports: map[uuid.UUID]*models.SupportTicket{}}
	engSvc := NewEngagementService(&memInqRepo{engStore}, &memRepRepo{engStore}, &memSupRepo{engStore}, evRepo, &memCoOrgRepo{}, ordRepo, tktRepo, userRepo, ledger, &stubAuditLogRepo{})
	dash, err := engSvc.GetHostDashboard(ctx, orgID, "NGN")
	if err != nil || dash.TotalEvents != 1 || dash.AvailableBalanceMinor != 50000 {
		t.Fatalf("GetHostDashboard failed: err=%v dash=%+v", err, dash)
	}
	inq, err := engSvc.SubmitInquiry(ctx, buyerID, evID, &requests.EventInquiryRequest{Subject: "Wheelchair access", Message: "Do you have ramp access near the front stage?"})
	if err != nil || inq.Email != "buyer@example.com" {
		t.Fatalf("SubmitInquiry failed: err=%v inq=%+v", err, inq)
	}
	if _, err := engSvc.ReportEvent(ctx, buyerID, evID, &requests.EventReportRequest{Reason: "safety_concern", Details: "Overcrowding concern at main entrance gate"}); err != nil {
		t.Fatalf("ReportEvent failed: %v", err)
	}
	sup, err := engSvc.CreateSupportTicket(ctx, buyerID, &requests.SupportTicketCreateRequest{Category: "payment", Subject: "Receipt copy", Message: "Please send PDF invoice for order"})
	if err != nil || !strings.HasPrefix(sup.Reference, "SUP_") {
		t.Fatalf("CreateSupportTicket failed: err=%v sup=%+v", err, sup)
	}
}
