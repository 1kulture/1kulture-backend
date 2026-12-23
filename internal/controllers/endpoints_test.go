package controllers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/1kulture/1kulture-backend/internal/controllers"
	"github.com/1kulture/1kulture-backend/internal/middleware"
	"github.com/1kulture/1kulture-backend/internal/models"
	repoInterfaces "github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/1kulture/1kulture-backend/internal/responses"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/jwt"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
)

// ==================== MOCK SERVICES ====================

type stubAuthSvc struct {
	signUpFn      func(context.Context, *requests.SignUpRequest) (*responses.AuthResponse, error)
	signInFn      func(context.Context, *requests.SignInRequest) (*responses.AuthResponse, error)
	logoutFn      func(context.Context, *requests.LogoutRequest) error
	refreshFn     func(context.Context, *requests.RefreshTokenRequest) (*responses.TokenResponse, error)
	verifyEmailFn func(context.Context, *requests.VerifyEmailRequest) error
	resendFn      func(context.Context, *requests.ResendVerificationRequest) error
	forgotFn      func(context.Context, *requests.ForgotPasswordRequest) error
	verifyResetFn func(context.Context, *requests.VerifyPasswordResetOTPRequest) error
	resetPassFn   func(context.Context, *requests.ResetPasswordRequest) error
	changePassFn  func(context.Context, string, *requests.ChangePasswordRequest) error
}

func (s *stubAuthSvc) SignUp(ctx context.Context, r *requests.SignUpRequest) (*responses.AuthResponse, error) {
	if s.signUpFn != nil {
		return s.signUpFn(ctx, r)
	}
	return &responses.AuthResponse{}, nil
}
func (s *stubAuthSvc) SignIn(ctx context.Context, r *requests.SignInRequest) (*responses.AuthResponse, error) {
	if s.signInFn != nil {
		return s.signInFn(ctx, r)
	}
	return &responses.AuthResponse{}, nil
}
func (s *stubAuthSvc) VerifyEmail(ctx context.Context, r *requests.VerifyEmailRequest) error {
	if s.verifyEmailFn != nil {
		return s.verifyEmailFn(ctx, r)
	}
	return nil
}
func (s *stubAuthSvc) ResendVerification(ctx context.Context, r *requests.ResendVerificationRequest) error {
	if s.resendFn != nil {
		return s.resendFn(ctx, r)
	}
	return nil
}
func (s *stubAuthSvc) RefreshToken(ctx context.Context, r *requests.RefreshTokenRequest) (*responses.TokenResponse, error) {
	if s.refreshFn != nil {
		return s.refreshFn(ctx, r)
	}
	return &responses.TokenResponse{}, nil
}
func (s *stubAuthSvc) Logout(ctx context.Context, r *requests.LogoutRequest) error {
	if s.logoutFn != nil {
		return s.logoutFn(ctx, r)
	}
	return nil
}
func (s *stubAuthSvc) ForgotPassword(ctx context.Context, r *requests.ForgotPasswordRequest) error {
	if s.forgotFn != nil {
		return s.forgotFn(ctx, r)
	}
	return nil
}
func (s *stubAuthSvc) VerifyPasswordResetOTP(ctx context.Context, r *requests.VerifyPasswordResetOTPRequest) error {
	if s.verifyResetFn != nil {
		return s.verifyResetFn(ctx, r)
	}
	return nil
}
func (s *stubAuthSvc) ResetPassword(ctx context.Context, r *requests.ResetPasswordRequest) error {
	if s.resetPassFn != nil {
		return s.resetPassFn(ctx, r)
	}
	return nil
}
func (s *stubAuthSvc) ChangePassword(ctx context.Context, uid string, r *requests.ChangePasswordRequest) error {
	if s.changePassFn != nil {
		return s.changePassFn(ctx, uid, r)
	}
	return nil
}

type stubUserSvc struct {
	submitKYCFn func(context.Context, uuid.UUID, *requests.KYCRequest) (*responses.KYCResponse, error)
}

func (s *stubUserSvc) GetProfile(context.Context, uuid.UUID) (*responses.UserResponse, error) {
	return &responses.UserResponse{}, nil
}
func (s *stubUserSvc) UpdateProfile(context.Context, uuid.UUID, *requests.UpdateProfileRequest) (*responses.UserResponse, error) {
	return &responses.UserResponse{}, nil
}
func (s *stubUserSvc) UpdateRole(context.Context, uuid.UUID, *requests.UpdateRoleRequest) error {
	return nil
}
func (s *stubUserSvc) SubmitKYC(ctx context.Context, uid uuid.UUID, r *requests.KYCRequest) (*responses.KYCResponse, error) {
	if s.submitKYCFn != nil {
		return s.submitKYCFn(ctx, uid, r)
	}
	return &responses.KYCResponse{}, nil
}
func (s *stubUserSvc) GetKYCStatus(context.Context, uuid.UUID) (*responses.KYCResponse, error) {
	return &responses.KYCResponse{}, nil
}

type stubWaitlistSvc struct{}

func (s *stubWaitlistSvc) AddToWaitlist(context.Context, *requests.WaitlistRequest) error {
	return nil
}

type stubSettingSvc struct{}

func (s *stubSettingSvc) Create(context.Context, uuid.UUID, *requests.CreateSettingRequest) (*responses.SettingResponse, error) {
	return &responses.SettingResponse{}, nil
}
func (s *stubSettingSvc) GetByKey(context.Context, string) (*responses.SettingResponse, error) {
	return &responses.SettingResponse{}, nil
}
func (s *stubSettingSvc) List(context.Context, string) ([]responses.SettingResponse, error) {
	return []responses.SettingResponse{}, nil
}
func (s *stubSettingSvc) ListPublic(context.Context) (*responses.PublicSettingsResponse, error) {
	return &responses.PublicSettingsResponse{}, nil
}
func (s *stubSettingSvc) Update(context.Context, uuid.UUID, *requests.UpdateSettingRequest) (*responses.SettingResponse, error) {
	return &responses.SettingResponse{}, nil
}
func (s *stubSettingSvc) BulkUpdate(context.Context, uuid.UUID, *requests.BulkUpdateSettingsRequest) ([]responses.SettingResponse, error) {
	return []responses.SettingResponse{}, nil
}
func (s *stubSettingSvc) Delete(context.Context, string) error             { return nil }
func (s *stubSettingSvc) GetInt(context.Context, string, int) int          { return 3 }
func (s *stubSettingSvc) GetString(context.Context, string, string) string { return "" }
func (s *stubSettingSvc) GetBool(context.Context, string, bool) bool       { return true }

type stubCurrencySvc struct{}

func (s *stubCurrencySvc) Create(context.Context, uuid.UUID, *requests.CreateCurrencyRequest) (*responses.CurrencyResponse, error) {
	return &responses.CurrencyResponse{}, nil
}
func (s *stubCurrencySvc) GetByCode(context.Context, string) (*responses.CurrencyResponse, error) {
	return &responses.CurrencyResponse{}, nil
}
func (s *stubCurrencySvc) List(context.Context, bool) ([]responses.CurrencyResponse, error) {
	return []responses.CurrencyResponse{}, nil
}
func (s *stubCurrencySvc) Update(context.Context, string, *requests.UpdateCurrencyRequest) (*responses.CurrencyResponse, error) {
	return &responses.CurrencyResponse{}, nil
}
func (s *stubCurrencySvc) SetDefault(context.Context, string) error { return nil }
func (s *stubCurrencySvc) RequestCurrency(context.Context, uuid.UUID, *requests.RequestCurrencyRequest) (*responses.CurrencyRequestResponse, error) {
	return &responses.CurrencyRequestResponse{}, nil
}
func (s *stubCurrencySvc) ListMyRequests(context.Context, uuid.UUID, int, int) ([]responses.CurrencyRequestResponse, int64, error) {
	return []responses.CurrencyRequestResponse{}, 0, nil
}
func (s *stubCurrencySvc) ListRequests(context.Context, string, int, int) ([]responses.CurrencyRequestResponse, int64, error) {
	return []responses.CurrencyRequestResponse{}, 0, nil
}
func (s *stubCurrencySvc) ReviewRequest(context.Context, uuid.UUID, uuid.UUID, *requests.ReviewCurrencyRequestRequest) (*responses.CurrencyRequestResponse, error) {
	return &responses.CurrencyRequestResponse{}, nil
}

type stubCommissionSvc struct{}

func (s *stubCommissionSvc) CreateTier(context.Context, *requests.CreateCommissionTierRequest) (*responses.CommissionTierResponse, error) {
	return &responses.CommissionTierResponse{}, nil
}
func (s *stubCommissionSvc) ListTiers(context.Context, bool) ([]responses.CommissionTierResponse, error) {
	return []responses.CommissionTierResponse{}, nil
}
func (s *stubCommissionSvc) UpdateTier(context.Context, uuid.UUID, *requests.UpdateCommissionTierRequest) (*responses.CommissionTierResponse, error) {
	return &responses.CommissionTierResponse{}, nil
}
func (s *stubCommissionSvc) DeleteTier(context.Context, uuid.UUID) error { return nil }
func (s *stubCommissionSvc) SetOverride(context.Context, uuid.UUID, *requests.SetOrganizerCommissionOverrideRequest) (*responses.OrganizerCommissionOverrideResponse, error) {
	return &responses.OrganizerCommissionOverrideResponse{}, nil
}
func (s *stubCommissionSvc) GetOverride(context.Context, uuid.UUID) (*responses.OrganizerCommissionOverrideResponse, error) {
	return &responses.OrganizerCommissionOverrideResponse{}, nil
}
func (s *stubCommissionSvc) DeleteOverride(context.Context, uuid.UUID) error { return nil }
func (s *stubCommissionSvc) ResolveRateBps(context.Context, uuid.UUID) (int, error) {
	return 500, nil
}

type stubEventSvc struct {
	listFn func(context.Context, repoInterfaces.EventListFilter, *uuid.UUID) ([]responses.EventSummaryResponse, int64, error)
}

func (s *stubEventSvc) Create(context.Context, uuid.UUID, *requests.EventCreateRequest) (*responses.EventResponse, error) {
	return &responses.EventResponse{}, nil
}
func (s *stubEventSvc) GetByID(context.Context, uuid.UUID, *uuid.UUID) (*responses.EventResponse, error) {
	return &responses.EventResponse{}, nil
}
func (s *stubEventSvc) GetBySlug(context.Context, string, *uuid.UUID) (*responses.EventResponse, error) {
	return &responses.EventResponse{}, nil
}
func (s *stubEventSvc) Update(context.Context, uuid.UUID, uuid.UUID, *requests.EventUpdateRequest) (*responses.EventResponse, error) {
	return &responses.EventResponse{}, nil
}
func (s *stubEventSvc) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (s *stubEventSvc) List(ctx context.Context, f repoInterfaces.EventListFilter, v *uuid.UUID) ([]responses.EventSummaryResponse, int64, error) {
	if s.listFn != nil {
		return s.listFn(ctx, f, v)
	}
	return []responses.EventSummaryResponse{}, 0, nil
}
func (s *stubEventSvc) ListMyEvents(context.Context, uuid.UUID, string, int, int) ([]responses.EventSummaryResponse, int64, error) {
	return []responses.EventSummaryResponse{}, 0, nil
}
func (s *stubEventSvc) ListSavedEvents(context.Context, uuid.UUID, int, int) ([]responses.EventSummaryResponse, int64, error) {
	return []responses.EventSummaryResponse{}, 0, nil
}
func (s *stubEventSvc) Publish(context.Context, uuid.UUID, uuid.UUID) (*responses.EventResponse, error) {
	return &responses.EventResponse{}, nil
}
func (s *stubEventSvc) Unpublish(context.Context, uuid.UUID, uuid.UUID) (*responses.EventResponse, error) {
	return &responses.EventResponse{}, nil
}
func (s *stubEventSvc) Cancel(context.Context, uuid.UUID, uuid.UUID, *requests.EventCancelRequest) (*responses.EventResponse, error) {
	return &responses.EventResponse{}, nil
}
func (s *stubEventSvc) Postpone(context.Context, uuid.UUID, uuid.UUID, *requests.EventPostponeRequest) (*responses.EventResponse, error) {
	return &responses.EventResponse{}, nil
}
func (s *stubEventSvc) AddOccurrence(context.Context, uuid.UUID, uuid.UUID, *requests.OccurrenceCreateRequest) (*responses.EventOccurrenceResponse, error) {
	return &responses.EventOccurrenceResponse{}, nil
}
func (s *stubEventSvc) UpdateOccurrence(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *requests.OccurrenceUpdateRequest) (*responses.EventOccurrenceResponse, error) {
	return &responses.EventOccurrenceResponse{}, nil
}
func (s *stubEventSvc) DeleteOccurrence(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}
func (s *stubEventSvc) ListOccurrences(context.Context, uuid.UUID) ([]responses.EventOccurrenceResponse, error) {
	return []responses.EventOccurrenceResponse{}, nil
}
func (s *stubEventSvc) AddCoOrganizer(context.Context, uuid.UUID, uuid.UUID, *requests.CoOrganizerAddRequest) (*responses.EventCoOrganizerResponse, error) {
	return &responses.EventCoOrganizerResponse{}, nil
}
func (s *stubEventSvc) RemoveCoOrganizer(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}
func (s *stubEventSvc) ListCoOrganizers(context.Context, uuid.UUID) ([]responses.EventCoOrganizerResponse, error) {
	return []responses.EventCoOrganizerResponse{}, nil
}
func (s *stubEventSvc) AddStaff(context.Context, uuid.UUID, uuid.UUID, *requests.StaffAddRequest) (*responses.EventStaffResponse, error) {
	return &responses.EventStaffResponse{}, nil
}
func (s *stubEventSvc) RemoveStaff(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}
func (s *stubEventSvc) ListStaff(context.Context, uuid.UUID) ([]responses.EventStaffResponse, error) {
	return []responses.EventStaffResponse{}, nil
}
func (s *stubEventSvc) FollowEvent(context.Context, uuid.UUID, uuid.UUID) error   { return nil }
func (s *stubEventSvc) UnfollowEvent(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (s *stubEventSvc) ListEventFollowers(context.Context, uuid.UUID, uuid.UUID, int, int) ([]responses.EventFollowerResponse, int64, error) {
	return []responses.EventFollowerResponse{}, 0, nil
}
func (s *stubEventSvc) FollowOrganizer(context.Context, uuid.UUID, uuid.UUID) error   { return nil }
func (s *stubEventSvc) UnfollowOrganizer(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (s *stubEventSvc) RecordShare(context.Context, uuid.UUID, *uuid.UUID, *requests.ShareRequest, string, string) (*responses.EventShareResponse, error) {
	return &responses.EventShareResponse{}, nil
}

type stubTicketTypeSvc struct {
	createFn func(context.Context, uuid.UUID, uuid.UUID, *requests.TicketTypeCreateRequest) (*responses.TicketTypeResponse, error)
}

func (s *stubTicketTypeSvc) Create(ctx context.Context, actorID, eventID uuid.UUID, r *requests.TicketTypeCreateRequest) (*responses.TicketTypeResponse, error) {
	if s.createFn != nil {
		return s.createFn(ctx, actorID, eventID, r)
	}
	return &responses.TicketTypeResponse{}, nil
}
func (s *stubTicketTypeSvc) List(context.Context, uuid.UUID, *uuid.UUID) ([]responses.TicketTypeResponse, error) {
	return []responses.TicketTypeResponse{}, nil
}
func (s *stubTicketTypeSvc) Update(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *requests.TicketTypeUpdateRequest) (*responses.TicketTypeResponse, error) {
	return &responses.TicketTypeResponse{}, nil
}
func (s *stubTicketTypeSvc) Delete(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}

type stubOrderSvc struct {
	listEventFn func(context.Context, uuid.UUID, uuid.UUID, int, int) ([]responses.OrderResponse, int64, error)
}

func (s *stubOrderSvc) CreateOrder(context.Context, uuid.UUID, *requests.CreateOrderRequest) (*responses.OrderResponse, error) {
	return &responses.OrderResponse{}, nil
}
func (s *stubOrderSvc) InitializePayment(context.Context, uuid.UUID, uuid.UUID, *requests.InitializePaymentRequest) (*responses.InitializePaymentResponse, error) {
	return &responses.InitializePaymentResponse{}, nil
}
func (s *stubOrderSvc) VerifyPayment(context.Context, uuid.UUID, uuid.UUID) (*responses.OrderResponse, error) {
	return &responses.OrderResponse{Status: "paid"}, nil
}
func (s *stubOrderSvc) CancelOrder(context.Context, uuid.UUID, uuid.UUID) (*responses.OrderResponse, error) {
	return &responses.OrderResponse{Status: "cancelled"}, nil
}
func (s *stubOrderSvc) HandleWebhook(context.Context, string, []byte, string) error { return nil }
func (s *stubOrderSvc) GetOrder(context.Context, uuid.UUID, uuid.UUID) (*responses.OrderResponse, error) {
	return &responses.OrderResponse{}, nil
}
func (s *stubOrderSvc) ListMyOrders(context.Context, uuid.UUID, int, int) ([]responses.OrderResponse, int64, error) {
	return []responses.OrderResponse{}, 0, nil
}
func (s *stubOrderSvc) ListEventOrders(ctx context.Context, a, e uuid.UUID, p, pp int) ([]responses.OrderResponse, int64, error) {
	if s.listEventFn != nil {
		return s.listEventFn(ctx, a, e, p, pp)
	}
	return []responses.OrderResponse{}, 0, nil
}
func (s *stubOrderSvc) ExpirePendingOrders(context.Context, int) (int, error) { return 0, nil }

type stubTicketSvc struct{}

func (s *stubTicketSvc) GetTicket(context.Context, uuid.UUID, uuid.UUID) (*responses.TicketWithQRResponse, error) {
	return &responses.TicketWithQRResponse{}, nil
}
func (s *stubTicketSvc) GetTicketByCode(context.Context, uuid.UUID, string) (*responses.TicketWithQRResponse, error) {
	return &responses.TicketWithQRResponse{}, nil
}
func (s *stubTicketSvc) ListMyTickets(context.Context, uuid.UUID, repoInterfaces.TicketFilter, int, int) ([]responses.TicketResponse, int64, error) {
	return []responses.TicketResponse{}, 0, nil
}
func (s *stubTicketSvc) ListEventTickets(context.Context, uuid.UUID, uuid.UUID, repoInterfaces.TicketFilter, int, int) ([]responses.TicketResponse, int64, error) {
	return []responses.TicketResponse{}, 0, nil
}

type stubPromoCodeSvc struct{}

func (s *stubPromoCodeSvc) Create(context.Context, uuid.UUID, uuid.UUID, *requests.PromoCodeCreateRequest) (*responses.PromoCodeResponse, error) {
	return &responses.PromoCodeResponse{}, nil
}
func (s *stubPromoCodeSvc) List(context.Context, uuid.UUID, uuid.UUID) ([]responses.PromoCodeResponse, error) {
	return []responses.PromoCodeResponse{}, nil
}
func (s *stubPromoCodeSvc) Update(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *requests.PromoCodeUpdateRequest) (*responses.PromoCodeResponse, error) {
	return &responses.PromoCodeResponse{}, nil
}
func (s *stubPromoCodeSvc) Delete(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error { return nil }
func (s *stubPromoCodeSvc) Validate(context.Context, uuid.UUID, *requests.ValidatePromoRequest) (*responses.PromoValidationResponse, error) {
	return &responses.PromoValidationResponse{Code: "SAVE10"}, nil
}

type stubRefundSvc struct{}

func (s *stubRefundSvc) RequestRefund(context.Context, uuid.UUID, uuid.UUID, *requests.RefundRequestPayload) (*responses.RefundResponse, error) {
	return &responses.RefundResponse{}, nil
}
func (s *stubRefundSvc) DecideRefund(context.Context, uuid.UUID, uuid.UUID, *requests.RefundDecisionRequest) (*responses.RefundResponse, error) {
	return &responses.RefundResponse{}, nil
}
func (s *stubRefundSvc) GetRefund(context.Context, uuid.UUID, uuid.UUID) (*responses.RefundResponse, error) {
	return &responses.RefundResponse{}, nil
}
func (s *stubRefundSvc) ListByOrder(context.Context, uuid.UUID, uuid.UUID) ([]responses.RefundResponse, error) {
	return []responses.RefundResponse{}, nil
}
func (s *stubRefundSvc) ListByStatus(context.Context, string, int, int) ([]responses.RefundResponse, int64, error) {
	return []responses.RefundResponse{}, 0, nil
}

type stubTicketTransferSvc struct{}

func (s *stubTicketTransferSvc) InitiateTransfer(context.Context, uuid.UUID, uuid.UUID, *requests.InitiateTransferRequest) (*responses.TicketTransferResponse, error) {
	return &responses.TicketTransferResponse{}, nil
}
func (s *stubTicketTransferSvc) AcceptTransfer(context.Context, uuid.UUID, *requests.AcceptTransferRequest) (*responses.TicketResponse, error) {
	return &responses.TicketResponse{}, nil
}
func (s *stubTicketTransferSvc) DeclineTransfer(context.Context, uuid.UUID, *requests.DeclineTransferRequest) (*responses.TicketTransferResponse, error) {
	return &responses.TicketTransferResponse{}, nil
}
func (s *stubTicketTransferSvc) CancelTransfer(context.Context, uuid.UUID, uuid.UUID) (*responses.TicketTransferResponse, error) {
	return &responses.TicketTransferResponse{}, nil
}
func (s *stubTicketTransferSvc) GetTransfer(context.Context, uuid.UUID, uuid.UUID) (*responses.TicketTransferResponse, error) {
	return &responses.TicketTransferResponse{}, nil
}
func (s *stubTicketTransferSvc) GetTransferByToken(context.Context, string) (*responses.TicketTransferResponse, error) {
	return &responses.TicketTransferResponse{}, nil
}
func (s *stubTicketTransferSvc) ListMyTransfers(context.Context, uuid.UUID, int, int) ([]responses.TicketTransferResponse, int64, error) {
	return []responses.TicketTransferResponse{}, 0, nil
}

type stubCheckInSvc struct{}

func (s *stubCheckInSvc) ScanByQR(context.Context, uuid.UUID, uuid.UUID, *requests.CheckInRequest, string) (*responses.CheckInResponse, error) {
	return &responses.CheckInResponse{}, nil
}
func (s *stubCheckInSvc) ManualCheckIn(context.Context, uuid.UUID, uuid.UUID, *requests.ManualCheckInRequest, string) (*responses.CheckInResponse, error) {
	return &responses.CheckInResponse{}, nil
}
func (s *stubCheckInSvc) ListCheckIns(context.Context, uuid.UUID, uuid.UUID, int, int) ([]responses.CheckInRecordResponse, int64, error) {
	return []responses.CheckInRecordResponse{}, 0, nil
}
func (s *stubCheckInSvc) Stats(context.Context, uuid.UUID, uuid.UUID) (*responses.CheckInStatsResponse, error) {
	return &responses.CheckInStatsResponse{}, nil
}

type stubLedgerSvc struct{}

func (s *stubLedgerSvc) RecordOrderPaid(context.Context, *models.Order) error { return nil }
func (s *stubLedgerSvc) ReleaseEscrow(context.Context, *models.Order) error   { return nil }
func (s *stubLedgerSvc) RecordRefund(context.Context, *models.Order, *models.Refund) error {
	return nil
}
func (s *stubLedgerSvc) RecordPayout(context.Context, uuid.UUID, int64, string, string) error {
	return nil
}
func (s *stubLedgerSvc) GetBalance(context.Context, uuid.UUID, string) (*responses.BalanceResponse, error) {
	return &responses.BalanceResponse{Currency: "NGN"}, nil
}
func (s *stubLedgerSvc) ListEntries(context.Context, uuid.UUID, int, int) ([]responses.LedgerEntryResponse, int64, error) {
	return []responses.LedgerEntryResponse{}, 0, nil
}

type stubBrandProfileSvc struct{}

func (s *stubBrandProfileSvc) CreateForUser(context.Context, uuid.UUID, *requests.CreateBrandProfileRequest) (*responses.BrandProfileResponse, error) {
	return &responses.BrandProfileResponse{}, nil
}
func (s *stubBrandProfileSvc) GetMine(context.Context, uuid.UUID) (*responses.BrandProfileResponse, error) {
	return &responses.BrandProfileResponse{}, nil
}
func (s *stubBrandProfileSvc) GetByID(context.Context, uuid.UUID) (*responses.BrandProfileResponse, error) {
	return &responses.BrandProfileResponse{}, nil
}
func (s *stubBrandProfileSvc) GetByUserID(context.Context, uuid.UUID) (*responses.BrandProfileResponse, error) {
	return &responses.BrandProfileResponse{}, nil
}
func (s *stubBrandProfileSvc) Update(context.Context, uuid.UUID, *requests.UpdateBrandProfileRequest) (*responses.BrandProfileResponse, error) {
	return &responses.BrandProfileResponse{}, nil
}
func (s *stubBrandProfileSvc) List(context.Context, string, string, int, int) ([]responses.BrandProfileResponse, int64, error) {
	return []responses.BrandProfileResponse{}, 0, nil
}

type stubBrandDiscoverySvc struct{}

func (s *stubBrandDiscoverySvc) DiscoverEvents(context.Context, uuid.UUID, serviceInterfaces.BrandDiscoveryFilter) ([]responses.EventSummaryResponse, int64, error) {
	return []responses.EventSummaryResponse{}, 0, nil
}
func (s *stubBrandDiscoverySvc) GetEventDetail(context.Context, uuid.UUID, uuid.UUID) (*responses.EventResponse, *responses.EventPartnershipConfigResponse, error) {
	return &responses.EventResponse{}, &responses.EventPartnershipConfigResponse{}, nil
}
func (s *stubBrandDiscoverySvc) Recommended(context.Context, uuid.UUID, int) ([]responses.EventSummaryResponse, error) {
	return []responses.EventSummaryResponse{}, nil
}
func (s *stubBrandDiscoverySvc) Dashboard(context.Context, uuid.UUID) (*responses.BrandDashboardResponse, error) {
	return &responses.BrandDashboardResponse{}, nil
}

type stubPartnershipConfigSvc struct{}

func (s *stubPartnershipConfigSvc) UpsertConfig(context.Context, uuid.UUID, uuid.UUID, *requests.EventPartnershipConfigRequest) (*responses.EventPartnershipConfigResponse, error) {
	return &responses.EventPartnershipConfigResponse{}, nil
}
func (s *stubPartnershipConfigSvc) GetConfig(context.Context, uuid.UUID, *uuid.UUID) (*responses.EventPartnershipConfigResponse, error) {
	return &responses.EventPartnershipConfigResponse{}, nil
}
func (s *stubPartnershipConfigSvc) AddOpportunity(context.Context, uuid.UUID, uuid.UUID, *requests.OpportunityCreateRequest) (*responses.OpportunityResponse, error) {
	return &responses.OpportunityResponse{}, nil
}
func (s *stubPartnershipConfigSvc) UpdateOpportunity(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *requests.OpportunityUpdateRequest) (*responses.OpportunityResponse, error) {
	return &responses.OpportunityResponse{}, nil
}
func (s *stubPartnershipConfigSvc) DeleteOpportunity(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}
func (s *stubPartnershipConfigSvc) ListOpportunities(context.Context, uuid.UUID, bool) ([]responses.OpportunityResponse, error) {
	return []responses.OpportunityResponse{}, nil
}

type stubPartnershipSvc struct{}

func (s *stubPartnershipSvc) CreateRequest(context.Context, uuid.UUID, uuid.UUID, *requests.PartnershipRequestCreate) (*responses.PartnershipRequestResponse, error) {
	return &responses.PartnershipRequestResponse{}, nil
}
func (s *stubPartnershipSvc) ListMyBrandRequests(context.Context, uuid.UUID, string, int, int) ([]responses.PartnershipRequestResponse, int64, error) {
	return []responses.PartnershipRequestResponse{}, 0, nil
}
func (s *stubPartnershipSvc) CancelRequest(context.Context, uuid.UUID, uuid.UUID, *requests.PartnershipDeclineRequest) (*responses.PartnershipRequestResponse, error) {
	return &responses.PartnershipRequestResponse{}, nil
}
func (s *stubPartnershipSvc) ListEventRequests(context.Context, uuid.UUID, uuid.UUID, string, int, int) ([]responses.PartnershipRequestResponse, int64, error) {
	return []responses.PartnershipRequestResponse{}, 0, nil
}
func (s *stubPartnershipSvc) DecideRequest(context.Context, uuid.UUID, uuid.UUID, bool, string) (*responses.PartnershipRequestResponse, error) {
	return &responses.PartnershipRequestResponse{}, nil
}
func (s *stubPartnershipSvc) MarkActivated(context.Context, uuid.UUID, uuid.UUID) (*responses.PartnershipRequestResponse, error) {
	return &responses.PartnershipRequestResponse{}, nil
}
func (s *stubPartnershipSvc) MarkCompleted(context.Context, uuid.UUID, uuid.UUID) (*responses.PartnershipRequestResponse, error) {
	return &responses.PartnershipRequestResponse{}, nil
}
func (s *stubPartnershipSvc) GetRequest(context.Context, uuid.UUID, uuid.UUID) (*responses.PartnershipRequestResponse, error) {
	return &responses.PartnershipRequestResponse{}, nil
}
func (s *stubPartnershipSvc) ListAll(context.Context, repoInterfaces.PartnershipRequestFilter, uuid.UUID) ([]responses.PartnershipRequestResponse, int64, error) {
	return []responses.PartnershipRequestResponse{}, 0, nil
}
func (s *stubPartnershipSvc) Dashboard(context.Context, uuid.UUID, *uuid.UUID) (*responses.PartnershipDashboardResponse, error) {
	return &responses.PartnershipDashboardResponse{}, nil
}

type stubPartnershipMetricSvc struct{}

func (s *stubPartnershipMetricSvc) Add(context.Context, uuid.UUID, uuid.UUID, *requests.PartnershipMetricRequest) (*responses.PartnershipMetricResponse, error) {
	return &responses.PartnershipMetricResponse{}, nil
}
func (s *stubPartnershipMetricSvc) List(context.Context, uuid.UUID, uuid.UUID) ([]responses.PartnershipMetricResponse, error) {
	return []responses.PartnershipMetricResponse{}, nil
}
func (s *stubPartnershipMetricSvc) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type stubAffiliateCodeSvc struct{}

func (s *stubAffiliateCodeSvc) Create(context.Context, uuid.UUID, uuid.UUID, *requests.CreateAffiliateCodeRequest) (*responses.AffiliateCodeResponse, error) {
	return &responses.AffiliateCodeResponse{}, nil
}
func (s *stubAffiliateCodeSvc) List(context.Context, uuid.UUID, uuid.UUID) ([]responses.AffiliateCodeResponse, error) {
	return []responses.AffiliateCodeResponse{}, nil
}

type stubNotificationSvc struct{}

func (s *stubNotificationSvc) Emit(context.Context, uuid.UUID, models.NotificationType, string, string, string, uuid.UUID, map[string]interface{}) error {
	return nil
}
func (s *stubNotificationSvc) List(context.Context, uuid.UUID, bool, int, int) ([]responses.NotificationResponse, int64, error) {
	return []responses.NotificationResponse{}, 0, nil
}
func (s *stubNotificationSvc) CountUnread(context.Context, uuid.UUID) (int64, error) { return 0, nil }
func (s *stubNotificationSvc) MarkRead(context.Context, uuid.UUID, uuid.UUID) error  { return nil }
func (s *stubNotificationSvc) MarkAllRead(context.Context, uuid.UUID) error          { return nil }
func (s *stubNotificationSvc) Delete(context.Context, uuid.UUID, uuid.UUID) error    { return nil }

type stubInterestSvc struct{}

func (s *stubInterestSvc) ListCategories(context.Context) ([]responses.EventCategoryResponse, error) {
	return []responses.EventCategoryResponse{}, nil
}
func (s *stubInterestSvc) GetMyInterests(context.Context, uuid.UUID) (*responses.UserInterestsResponse, error) {
	return &responses.UserInterestsResponse{}, nil
}
func (s *stubInterestSvc) UpdateMyInterests(context.Context, uuid.UUID, *requests.UpdateInterestsRequest) (*responses.UserInterestsResponse, error) {
	return &responses.UserInterestsResponse{}, nil
}
func (s *stubInterestSvc) GetInterestSlugs(context.Context, uuid.UUID) ([]string, error) {
	return []string{"concerts"}, nil
}

type stubEngagementSvc struct{}

func (s *stubEngagementSvc) SubmitInquiry(context.Context, uuid.UUID, uuid.UUID, *requests.EventInquiryRequest) (*responses.EventInquiryResponse, error) {
	return &responses.EventInquiryResponse{}, nil
}
func (s *stubEngagementSvc) ListEventInquiries(context.Context, uuid.UUID, uuid.UUID, int, int) ([]responses.EventInquiryResponse, int64, error) {
	return []responses.EventInquiryResponse{}, 0, nil
}
func (s *stubEngagementSvc) ReportEvent(context.Context, uuid.UUID, uuid.UUID, *requests.EventReportRequest) (*responses.EventReportResponse, error) {
	return &responses.EventReportResponse{}, nil
}
func (s *stubEngagementSvc) CreateSupportTicket(context.Context, uuid.UUID, *requests.SupportTicketCreateRequest) (*responses.SupportTicketResponse, error) {
	return &responses.SupportTicketResponse{}, nil
}
func (s *stubEngagementSvc) ListMySupportTickets(context.Context, uuid.UUID, int, int) ([]responses.SupportTicketResponse, int64, error) {
	return []responses.SupportTicketResponse{}, 0, nil
}
func (s *stubEngagementSvc) GetSupportTicket(context.Context, uuid.UUID, uuid.UUID) (*responses.SupportTicketResponse, error) {
	return &responses.SupportTicketResponse{}, nil
}
func (s *stubEngagementSvc) GetHostDashboard(context.Context, uuid.UUID, string) (*responses.HostDashboardResponse, error) {
	return &responses.HostDashboardResponse{Currency: "NGN"}, nil
}

type stubWalletSvc struct{}

func (s *stubWalletSvc) GetSummary(context.Context, uuid.UUID, string) (*responses.WalletSummaryResponse, error) {
	return &responses.WalletSummaryResponse{Currency: "NGN"}, nil
}
func (s *stubWalletSvc) AddBankAccount(context.Context, uuid.UUID, *requests.BankAccountCreateRequest) (*responses.BankAccountResponse, error) {
	return &responses.BankAccountResponse{}, nil
}
func (s *stubWalletSvc) ListBankAccounts(context.Context, uuid.UUID) ([]responses.BankAccountResponse, error) {
	return []responses.BankAccountResponse{}, nil
}
func (s *stubWalletSvc) DeleteBankAccount(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (s *stubWalletSvc) SetPin(context.Context, uuid.UUID, *requests.WalletPinSetRequest) error {
	return nil
}
func (s *stubWalletSvc) Withdraw(context.Context, uuid.UUID, *requests.WithdrawRequest) (*responses.WithdrawalResponse, error) {
	return &responses.WithdrawalResponse{Status: "completed"}, nil
}
func (s *stubWalletSvc) ListWithdrawals(context.Context, uuid.UUID, int, int) ([]responses.WithdrawalResponse, int64, error) {
	return []responses.WithdrawalResponse{}, 0, nil
}
func (s *stubWalletSvc) GetWithdrawal(context.Context, uuid.UUID, uuid.UUID) (*responses.WithdrawalResponse, error) {
	return &responses.WithdrawalResponse{}, nil
}

// ==================== TEST HARNESS ====================

type testHarness struct {
	router     *gin.Engine
	jwtMgr     *jwt.JWTManager
	userToken  string
	adminToken string
	sampleJWT  string
	authSvc    *stubAuthSvc
	userSvc    *stubUserSvc
	eventSvc   *stubEventSvc
	ttSvc      *stubTicketTypeSvc
	orderSvc   *stubOrderSvc
}

func newHarness(t *testing.T) *testHarness {
	t.Helper()
	gin.SetMode(gin.TestMode)
	logger.Init("test")

	jwtMgr := jwt.NewJWTManager("access-secret-key", "refresh-secret-key", "1kulture", "1kulture-users", time.Hour, 24*time.Hour)
	uPair, err := jwtMgr.GenerateTokens(uuid.New(), "guest@example.com", []string{"guest", "event_manager"})
	if err != nil {
		t.Fatalf("failed to generate user token: %v", err)
	}
	aPair, err := jwtMgr.GenerateTokens(uuid.New(), "admin@example.com", []string{"admin"})
	if err != nil {
		t.Fatalf("failed to generate admin token: %v", err)
	}

	h := &testHarness{
		jwtMgr:     jwtMgr,
		userToken:  uPair.AccessToken,
		adminToken: aPair.AccessToken,
		sampleJWT:  uPair.RefreshToken,
		authSvc:    &stubAuthSvc{},
		userSvc:    &stubUserSvc{},
		eventSvc:   &stubEventSvc{},
		ttSvc:      &stubTicketTypeSvc{},
		orderSvc:   &stubOrderSvc{},
	}

	authCtrl := controllers.NewAuthController(h.authSvc)
	userCtrl := controllers.NewUserController(h.userSvc)
	waitlistCtrl := controllers.NewWaitlistController(&stubWaitlistSvc{})
	settingCtrl := controllers.NewSettingController(&stubSettingSvc{})
	currencyCtrl := controllers.NewCurrencyController(&stubCurrencySvc{})
	commissionCtrl := controllers.NewCommissionController(&stubCommissionSvc{})
	eventCtrl := controllers.NewEventController(h.eventSvc, &stubInterestSvc{})
	ttCtrl := controllers.NewTicketTypeController(h.ttSvc)
	orderCtrl := controllers.NewOrderController(h.orderSvc)
	ticketCtrl := controllers.NewTicketController(&stubTicketSvc{})
	promoCtrl := controllers.NewPromoCodeController(&stubPromoCodeSvc{})
	refundCtrl := controllers.NewRefundController(&stubRefundSvc{})
	transferCtrl := controllers.NewTicketTransferController(&stubTicketTransferSvc{})
	checkinCtrl := controllers.NewCheckInController(&stubCheckInSvc{})
	ledgerCtrl := controllers.NewLedgerController(&stubLedgerSvc{})
	brandCtrl := controllers.NewBrandController(&stubBrandProfileSvc{})
	pConfigCtrl := controllers.NewPartnershipConfigController(&stubPartnershipConfigSvc{})
	partnershipCtrl := controllers.NewPartnershipController(&stubPartnershipSvc{})
	pMetricCtrl := controllers.NewPartnershipMetricController(&stubPartnershipMetricSvc{})
	affCtrl := controllers.NewAffiliateCodeController(&stubAffiliateCodeSvc{})
	notifCtrl := controllers.NewNotificationController(&stubNotificationSvc{})
	brandDiscCtrl := controllers.NewBrandDiscoveryController(&stubBrandDiscoverySvc{})
	interestCtrl := controllers.NewInterestController(&stubInterestSvc{})
	engagementCtrl := controllers.NewEngagementController(&stubEngagementSvc{})
	walletCtrl := controllers.NewWalletController(&stubWalletSvc{})

	r := gin.New()
	r.Use(middleware.RequestIDMiddleware())
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/signup", authCtrl.SignUp)
			auth.POST("/signin", authCtrl.SignIn)
			auth.POST("/verify-email", authCtrl.VerifyEmail)
			auth.POST("/verify-otp", authCtrl.VerifyOTP)
			auth.POST("/resend-verification", authCtrl.ResendVerification)
			auth.POST("/refresh-token", authCtrl.RefreshToken)
			auth.POST("/logout", authCtrl.Logout)
			auth.POST("/forgot-password", authCtrl.ForgotPassword)
			auth.POST("/verify-password-reset", authCtrl.VerifyPasswordResetOTP)
			auth.POST("/reset-password", authCtrl.ResetPassword)
		}
		v1.POST("/auth/change-password", middleware.AuthMiddleware(jwtMgr), authCtrl.ChangePassword)
		v1.POST("/waitlist", waitlistCtrl.AddToWaitlist)
		v1.GET("/settings/public", settingCtrl.PublicSettings)
		v1.GET("/currencies", currencyCtrl.ListEnabled)

		v1.GET("/events", middleware.OptionalAuthMiddleware(jwtMgr), eventCtrl.List)
		v1.GET("/events/saved", middleware.AuthMiddleware(jwtMgr), eventCtrl.ListSaved)
		v1.GET("/events/me", middleware.AuthMiddleware(jwtMgr), eventCtrl.ListMine)
		v1.GET("/events/slug/:slug", middleware.OptionalAuthMiddleware(jwtMgr), eventCtrl.GetBySlug)
		v1.GET("/events/:id", middleware.OptionalAuthMiddleware(jwtMgr), eventCtrl.GetByID)
		v1.POST("/events/:id/share", middleware.OptionalAuthMiddleware(jwtMgr), eventCtrl.RecordShare)
		v1.GET("/events/:id/occurrences", eventCtrl.ListOccurrences)
		v1.GET("/events/:id/co-organizers", eventCtrl.ListCoOrganizers)
		v1.GET("/events/:id/staff", eventCtrl.ListStaff)
		v1.POST("/webhooks/paystack", orderCtrl.PaystackWebhook)
		v1.GET("/events/:id/ticket-types", middleware.OptionalAuthMiddleware(jwtMgr), ttCtrl.List)
		v1.POST("/promo-codes/validate", middleware.OptionalAuthMiddleware(jwtMgr), promoCtrl.Validate)
		v1.GET("/ticket-transfers/token/:token", transferCtrl.GetByToken)
		v1.GET("/events/:id/partnership-config", pConfigCtrl.Get)
		v1.GET("/events/:id/partnership-opportunities", pConfigCtrl.ListOpportunities)
		v1.GET("/categories", interestCtrl.ListCategories)

		prot := v1.Group("")
		prot.Use(middleware.AuthMiddleware(jwtMgr))
		{
			u := prot.Group("/users")
			u.GET("/me", userCtrl.GetMe)
			u.PUT("/me", userCtrl.UpdateMe)
			u.GET("/profile", userCtrl.GetProfile)
			u.PUT("/profile", userCtrl.UpdateProfile)
			u.POST("/role", userCtrl.UpdateRole)
			u.POST("/kyc", userCtrl.SubmitKYC)
			u.GET("/kyc/status", userCtrl.GetKYCStatus)

			prot.POST("/currency-requests", currencyCtrl.RequestCurrency)
			prot.GET("/currency-requests/me", currencyCtrl.ListMyRequests)
			prot.POST("/organizers/:organizer_id/follow", eventCtrl.FollowOrganizer)
			prot.DELETE("/organizers/:organizer_id/follow", eventCtrl.UnfollowOrganizer)

			prot.POST("/events/:id/ticket-types", ttCtrl.Create)
			prot.PUT("/events/:id/ticket-types/:tt_id", ttCtrl.Update)
			prot.DELETE("/events/:id/ticket-types/:tt_id", ttCtrl.Delete)

			prot.POST("/orders", orderCtrl.Create)
			prot.POST("/orders/:id/pay", orderCtrl.InitializePayment)
			prot.POST("/orders/:id/verify", orderCtrl.VerifyPayment)
			prot.POST("/orders/:id/cancel", orderCtrl.Cancel)
			prot.GET("/orders/me", orderCtrl.ListMine)
			prot.GET("/orders/:id", orderCtrl.Get)
			prot.GET("/events/:id/orders", orderCtrl.ListEventOrders)

			prot.GET("/tickets/me", ticketCtrl.ListMine)
			prot.GET("/tickets/:id", ticketCtrl.Get)
			prot.GET("/tickets/code/:code", ticketCtrl.GetByCode)
			prot.GET("/events/:id/tickets", ticketCtrl.ListEventTickets)

			prot.POST("/events/:id/promo-codes", promoCtrl.Create)
			prot.GET("/events/:id/promo-codes", promoCtrl.List)
			prot.PUT("/events/:id/promo-codes/:promo_id", promoCtrl.Update)
			prot.DELETE("/events/:id/promo-codes/:promo_id", promoCtrl.Delete)

			prot.POST("/orders/:id/refunds", refundCtrl.Request)
			prot.GET("/orders/:id/refunds", refundCtrl.ListByOrder)
			prot.GET("/refunds/:id", refundCtrl.Get)
			prot.POST("/refunds/:id/decide", refundCtrl.Decide)

			prot.POST("/tickets/:id/transfer", transferCtrl.Initiate)
			prot.POST("/ticket-transfers/accept", transferCtrl.Accept)
			prot.POST("/ticket-transfers/decline", transferCtrl.Decline)
			prot.POST("/ticket-transfers/:id/cancel", transferCtrl.Cancel)
			prot.GET("/ticket-transfers/me", transferCtrl.ListMine)
			prot.GET("/ticket-transfers/:id", transferCtrl.Get)

			prot.POST("/events/:id/checkin/scan", checkinCtrl.ScanQR)
			prot.POST("/events/:id/checkin/manual", checkinCtrl.Manual)
			prot.GET("/events/:id/checkin", checkinCtrl.List)
			prot.GET("/events/:id/checkin/stats", checkinCtrl.Stats)

			prot.GET("/ledger/balance", ledgerCtrl.MyBalance)
			prot.GET("/ledger/entries", ledgerCtrl.ListMine)

			prot.GET("/host/dashboard", engagementCtrl.HostDashboard)
			prot.GET("/wallet", walletCtrl.GetSummary)
			prot.GET("/wallet/bank-accounts", walletCtrl.ListBankAccounts)
			prot.POST("/wallet/bank-accounts", walletCtrl.AddBankAccount)
			prot.DELETE("/wallet/bank-accounts/:id", walletCtrl.DeleteBankAccount)
			prot.POST("/wallet/pin", walletCtrl.SetPin)
			prot.POST("/wallet/withdraw", walletCtrl.Withdraw)
			prot.GET("/wallet/withdrawals", walletCtrl.ListWithdrawals)
			prot.GET("/wallet/withdrawals/:id", walletCtrl.GetWithdrawal)
			prot.POST("/support/tickets", engagementCtrl.CreateSupportTicket)
			prot.GET("/support/tickets/me", engagementCtrl.ListMySupportTickets)
			prot.GET("/support/tickets/:id", engagementCtrl.GetSupportTicket)

			prot.POST("/brands/profile", brandCtrl.Create)
			prot.GET("/brands/profile", brandCtrl.GetMine)
			prot.PUT("/brands/profile", brandCtrl.UpdateMine)
			prot.GET("/brands", brandCtrl.List)
			prot.GET("/brands/:id", brandCtrl.GetByID)
			prot.GET("/brands/discover", brandDiscCtrl.DiscoverEvents)
			prot.GET("/brands/recommended", brandDiscCtrl.Recommended)
			prot.GET("/brands/dashboard", brandDiscCtrl.Dashboard)
			prot.GET("/brands/events/:id", brandDiscCtrl.EventDetail)
			prot.POST("/events/:id/partnership-requests", partnershipCtrl.Create)
			prot.GET("/brands/partnerships", partnershipCtrl.ListMine)
			prot.POST("/partnerships/:id/cancel", partnershipCtrl.Cancel)
			prot.PUT("/events/:id/partnership-config", pConfigCtrl.Upsert)
			prot.POST("/events/:id/partnership-opportunities", pConfigCtrl.AddOpportunity)
			prot.PUT("/events/:id/partnership-opportunities/:opp_id", pConfigCtrl.UpdateOpportunity)
			prot.DELETE("/events/:id/partnership-opportunities/:opp_id", pConfigCtrl.DeleteOpportunity)
			prot.GET("/events/:id/partnership-requests", partnershipCtrl.ListEventRequests)
			prot.POST("/partnerships/:id/decide", partnershipCtrl.Decide)
			prot.POST("/partnerships/:id/activate", partnershipCtrl.Activate)
			prot.POST("/partnerships/:id/complete", partnershipCtrl.Complete)
			prot.GET("/partnerships/dashboard", partnershipCtrl.Dashboard)
			prot.GET("/partnerships/:id", partnershipCtrl.Get)
			prot.POST("/partnerships/:id/metrics", pMetricCtrl.Add)
			prot.GET("/partnerships/:id/metrics", pMetricCtrl.List)
			prot.DELETE("/partnership-metrics/:id", pMetricCtrl.Delete)
			prot.POST("/partnerships/:id/affiliate-codes", affCtrl.Create)
			prot.GET("/partnerships/:id/affiliate-codes", affCtrl.List)

			prot.GET("/notifications", notifCtrl.List)
			prot.GET("/notifications/unread-count", notifCtrl.CountUnread)
			prot.PUT("/notifications/read-all", notifCtrl.MarkAllRead)
			prot.PUT("/notifications/:id/read", notifCtrl.MarkRead)
			prot.DELETE("/notifications/:id", notifCtrl.Delete)

			prot.GET("/users/me/interests", interestCtrl.GetMine)
			prot.PUT("/users/me/interests", interestCtrl.UpdateMine)
		}

		evAuth := v1.Group("/events")
		evAuth.Use(middleware.AuthMiddleware(jwtMgr))
		{
			evAuth.POST("", eventCtrl.Create)
			evAuth.PUT("/:id", eventCtrl.Update)
			evAuth.DELETE("/:id", eventCtrl.Delete)
			evAuth.POST("/:id/publish", eventCtrl.Publish)
			evAuth.POST("/:id/unpublish", eventCtrl.Unpublish)
			evAuth.POST("/:id/cancel", eventCtrl.Cancel)
			evAuth.POST("/:id/postpone", eventCtrl.Postpone)
			evAuth.POST("/:id/occurrences", eventCtrl.AddOccurrence)
			evAuth.PUT("/:id/occurrences/:occ_id", eventCtrl.UpdateOccurrence)
			evAuth.DELETE("/:id/occurrences/:occ_id", eventCtrl.DeleteOccurrence)
			evAuth.POST("/:id/co-organizers", eventCtrl.AddCoOrganizer)
			evAuth.DELETE("/:id/co-organizers/:user_id", eventCtrl.RemoveCoOrganizer)
			evAuth.POST("/:id/staff", eventCtrl.AddStaff)
			evAuth.DELETE("/:id/staff/:user_id", eventCtrl.RemoveStaff)
			evAuth.POST("/:id/follow", eventCtrl.FollowEvent)
			evAuth.DELETE("/:id/follow", eventCtrl.UnfollowEvent)
			evAuth.GET("/:id/followers", eventCtrl.ListEventFollowers)
			evAuth.POST("/:id/inquiries", engagementCtrl.SubmitInquiry)
			evAuth.GET("/:id/inquiries", engagementCtrl.ListInquiries)
			evAuth.POST("/:id/report", engagementCtrl.ReportEvent)
		}

		adm := v1.Group("/admin")
		adm.Use(middleware.AuthMiddleware(jwtMgr))
		adm.Use(middleware.AdminMiddleware())
		{
			adm.POST("/settings", settingCtrl.Create)
			adm.GET("/settings", settingCtrl.List)
			adm.PUT("/settings", settingCtrl.Update)
			adm.PUT("/settings/bulk", settingCtrl.BulkUpdate)
			adm.GET("/settings/:key", settingCtrl.Get)
			adm.DELETE("/settings/:key", settingCtrl.Delete)
			adm.POST("/currencies", currencyCtrl.Create)
			adm.GET("/currencies", currencyCtrl.ListAdmin)
			adm.PUT("/currencies/:code", currencyCtrl.Update)
			adm.POST("/currencies/:code/default", currencyCtrl.SetDefault)
			adm.GET("/currency-requests", currencyCtrl.ListAllRequests)
			adm.POST("/currency-requests/:id/review", currencyCtrl.ReviewRequest)
			adm.POST("/commission/tiers", commissionCtrl.CreateTier)
			adm.GET("/commission/tiers", commissionCtrl.ListTiers)
			adm.PUT("/commission/tiers/:id", commissionCtrl.UpdateTier)
			adm.DELETE("/commission/tiers/:id", commissionCtrl.DeleteTier)
			adm.POST("/commission/overrides", commissionCtrl.SetOverride)
			adm.GET("/commission/overrides/:organizer_id", commissionCtrl.GetOverride)
			adm.DELETE("/commission/overrides/:organizer_id", commissionCtrl.DeleteOverride)
			adm.GET("/refunds", refundCtrl.ListAdmin)
			adm.GET("/ledger/:organizer_id/balance", ledgerCtrl.OrganizerBalance)
			adm.GET("/partnerships", partnershipCtrl.AdminList)
		}
	}

	h.router = r
	return h
}

func (h *testHarness) doReq(method, path, token, jsonBody string) *httptest.ResponseRecorder {
	var bodyReader *bytes.Reader
	if jsonBody != "" {
		bodyReader = bytes.NewReader([]byte(jsonBody))
	} else {
		bodyReader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, bodyReader)
	if jsonBody != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.router.ServeHTTP(rec, req)
	return rec
}

func TestAll160Endpoints_HappyPathsAndFullSwaggerCoverage(t *testing.T) {
	h := newHarness(t)
	uid := "550e8400-e29b-41d4-a716-446655440000"
	start := time.Now().Add(48 * time.Hour).UTC().Format(time.RFC3339)
	end := time.Now().Add(52 * time.Hour).UTC().Format(time.RFC3339)
	futFrom := time.Now().UTC().Format(time.RFC3339)
	futTo := time.Now().Add(72 * time.Hour).UTC().Format(time.RFC3339)

	type endpointCase struct {
		method   string
		path     string
		routeKey string // METHOD /api/v1/... matching swagger
		auth     string // "" | "user" | "admin"
		body     string
		wantCode int
	}

	cases := []endpointCase{
		// 01 · Auth & Onboarding
		{"POST", "/api/v1/auth/signup", "POST /api/v1/auth/signup", "", `{"email":"a@b.com","password":"Password1!","first_name":"Jane","last_name":"Doe","accept_terms":true}`, 201},
		{"POST", "/api/v1/auth/signin", "POST /api/v1/auth/signin", "", `{"email":"a@b.com","password":"Password1!"}`, 200},
		{"POST", "/api/v1/auth/verify-email", "POST /api/v1/auth/verify-email", "", `{"email":"a@b.com","code":"1234"}`, 200},
		{"POST", "/api/v1/auth/verify-otp", "POST /api/v1/auth/verify-otp", "", `{"email":"a@b.com","code":"1234","channel":"change_password"}`, 200},
		{"POST", "/api/v1/auth/resend-verification", "POST /api/v1/auth/resend-verification", "", `{"email":"a@b.com","channel":"password_reset"}`, 200},
		{"POST", "/api/v1/auth/refresh-token", "POST /api/v1/auth/refresh-token", "", `{"refresh_token":"` + h.sampleJWT + `"}`, 200},
		{"POST", "/api/v1/auth/logout", "POST /api/v1/auth/logout", "", `{"refresh_token":"` + h.sampleJWT + `"}`, 200},
		{"POST", "/api/v1/auth/forgot-password", "POST /api/v1/auth/forgot-password", "", `{"email":"a@b.com"}`, 200},
		{"POST", "/api/v1/auth/verify-password-reset", "POST /api/v1/auth/verify-password-reset", "", `{"email":"a@b.com","code":"1234"}`, 200},
		{"POST", "/api/v1/auth/reset-password", "POST /api/v1/auth/reset-password", "", `{"email":"a@b.com","code":"1234","new_password":"NewPassword1!"}`, 200},
		{"POST", "/api/v1/auth/change-password", "POST /api/v1/auth/change-password", "user", `{"current_password":"Password1!","new_password":"NewPassword1!"}`, 200},
		{"GET", "/api/v1/categories", "GET /api/v1/categories", "", "", 200},
		{"GET", "/api/v1/users/me/interests", "GET /api/v1/users/me/interests", "user", "", 200},
		{"PUT", "/api/v1/users/me/interests", "PUT /api/v1/users/me/interests", "user", `{"category_slugs":["concerts","tech"]}`, 200},

		// 02 · Discover & Filter + Public config
		{"GET", "/api/v1/settings/public", "GET /api/v1/settings/public", "", "", 200},
		{"GET", "/api/v1/currencies", "GET /api/v1/currencies", "", "", 200},
		{"POST", "/api/v1/waitlist", "POST /api/v1/waitlist", "", `{"email":"wait@b.com","category":"concerts"}`, 201},
		{"GET", "/api/v1/events?per_page=0&state=Cross%20River&price_type=free&event_type=online", "GET /api/v1/events", "", "", 200},

		// 03 · Event Details & Saved
		{"GET", "/api/v1/events/" + uid, "GET /api/v1/events/:id", "", "", 200},
		{"GET", "/api/v1/events/slug/lagos-tech-fest", "GET /api/v1/events/slug/:slug", "", "", 200},
		{"GET", "/api/v1/events/" + uid + "/occurrences", "GET /api/v1/events/:id/occurrences", "", "", 200},
		{"GET", "/api/v1/events/" + uid + "/ticket-types", "GET /api/v1/events/:id/ticket-types", "", "", 200},
		{"POST", "/api/v1/events/" + uid + "/follow", "POST /api/v1/events/:id/follow", "user", "", 200},
		{"DELETE", "/api/v1/events/" + uid + "/follow", "DELETE /api/v1/events/:id/follow", "user", "", 200},
		{"GET", "/api/v1/events/saved", "GET /api/v1/events/saved", "user", "", 200},
		{"POST", "/api/v1/organizers/" + uid + "/follow", "POST /api/v1/organizers/:organizer_id/follow", "user", "", 200},
		{"DELETE", "/api/v1/organizers/" + uid + "/follow", "DELETE /api/v1/organizers/:organizer_id/follow", "user", "", 200},
		{"POST", "/api/v1/events/" + uid + "/inquiries", "POST /api/v1/events/:id/inquiries", "user", `{"subject":"VIP Table Inquiry","message":"Do you have accessibility seating for 4 guests?"}`, 201},
		{"POST", "/api/v1/events/" + uid + "/share", "POST /api/v1/events/:id/share", "", `{"channel":"whatsapp"}`, 201},

		// 04 · Checkout & Payment
		{"POST", "/api/v1/promo-codes/validate", "POST /api/v1/promo-codes/validate", "", `{"event_id":"` + uid + `","promo_code":"save10","subtotal_minor":0}`, 200},
		{"POST", "/api/v1/orders", "POST /api/v1/orders", "user", `{"event_id":"` + uid + `","items":[{"ticket_type_id":"` + uid + `","quantity":2}]}`, 201},
		{"POST", "/api/v1/orders/" + uid + "/pay", "POST /api/v1/orders/:id/pay", "user", `{"callback_url":"https://kulturee.app/checkout/callback"}`, 200},
		{"POST", "/api/v1/orders/" + uid + "/verify", "POST /api/v1/orders/:id/verify", "user", "", 200},
		{"POST", "/api/v1/orders/" + uid + "/cancel", "POST /api/v1/orders/:id/cancel", "user", "", 200},
		{"GET", "/api/v1/orders/" + uid, "GET /api/v1/orders/:id", "user", "", 200},
		{"GET", "/api/v1/orders/me?per_page=0", "GET /api/v1/orders/me", "user", "", 200},
		{"POST", "/api/v1/webhooks/paystack", "POST /api/v1/webhooks/paystack", "", `{"event":"charge.success"}`, 200},

		// 05 · My Tickets, Transfers, Refunds & Support
		{"GET", "/api/v1/tickets/me?timeframe=upcoming&status=valid", "GET /api/v1/tickets/me", "user", "", 200},
		{"GET", "/api/v1/tickets/" + uid, "GET /api/v1/tickets/:id", "user", "", 200},
		{"GET", "/api/v1/tickets/code/TKT_ABC123", "GET /api/v1/tickets/code/:code", "user", "", 200},
		{"POST", "/api/v1/tickets/" + uid + "/transfer", "POST /api/v1/tickets/:id/transfer", "user", `{"to_email":"friend@example.com","message":"Enjoy the show"}`, 201},
		{"GET", "/api/v1/ticket-transfers/token/TOKEN_12345678901234567890", "GET /api/v1/ticket-transfers/token/:token", "", "", 200},
		{"POST", "/api/v1/ticket-transfers/accept", "POST /api/v1/ticket-transfers/accept", "user", `{"token":"TOKEN_12345678901234567890"}`, 200},
		{"POST", "/api/v1/ticket-transfers/decline", "POST /api/v1/ticket-transfers/decline", "user", `{"token":"TOKEN_12345678901234567890"}`, 200},
		{"POST", "/api/v1/ticket-transfers/" + uid + "/cancel", "POST /api/v1/ticket-transfers/:id/cancel", "user", "", 200},
		{"GET", "/api/v1/ticket-transfers/me", "GET /api/v1/ticket-transfers/me", "user", "", 200},
		{"GET", "/api/v1/ticket-transfers/" + uid, "GET /api/v1/ticket-transfers/:id", "user", "", 200},
		{"POST", "/api/v1/orders/" + uid + "/refunds", "POST /api/v1/orders/:id/refunds", "user", `{"ticket_ids":["` + uid + `"],"reason":"Cannot attend due to travel"}`, 201},
		{"GET", "/api/v1/orders/" + uid + "/refunds", "GET /api/v1/orders/:id/refunds", "user", "", 200},
		{"GET", "/api/v1/refunds/" + uid, "GET /api/v1/refunds/:id", "user", "", 200},
		{"POST", "/api/v1/events/" + uid + "/report", "POST /api/v1/events/:id/report", "user", `{"reason":"misleading_info","details":"Venue address on listing differs from official venue"}`, 201},
		{"POST", "/api/v1/support/tickets", "POST /api/v1/support/tickets", "user", `{"category":"ticketing","subject":"Ticket QR missing","message":"Please help resend confirmation pass"}`, 201},
		{"GET", "/api/v1/support/tickets/me", "GET /api/v1/support/tickets/me", "user", "", 200},
		{"GET", "/api/v1/support/tickets/" + uid, "GET /api/v1/support/tickets/:id", "user", "", 200},

		// 06 · Host Onboarding & Dashboard
		{"POST", "/api/v1/users/role", "POST /api/v1/users/role", "user", `{"role":"event_manager"}`, 200},
		{"POST", "/api/v1/users/kyc", "POST /api/v1/users/kyc", "user", `{"role_id":"` + uid + `","document_type":"national_id","document_number":"NIN123456","document_url":"https://cdn.kulturee.app/id.png","selfie_url":"https://cdn.kulturee.app/selfie.png","address_proof_url":"https://cdn.kulturee.app/addr.png"}`, 201},
		{"GET", "/api/v1/users/kyc/status", "GET /api/v1/users/kyc/status", "user", "", 200},
		{"GET", "/api/v1/host/dashboard", "GET /api/v1/host/dashboard", "user", "", 200},
		{"GET", "/api/v1/events/me", "GET /api/v1/events/me", "user", "", 200},
		{"POST", "/api/v1/currency-requests", "POST /api/v1/currency-requests", "user", `{"currency_code":"USD","reason":"We accept international diaspora attendees"}`, 201},
		{"GET", "/api/v1/currency-requests/me", "GET /api/v1/currency-requests/me", "user", "", 200},

		// 07 · Host Event Setup & Lifecycle
		{"POST", "/api/v1/events", "POST /api/v1/events", "user", `{"title":"Calabar Carnival Sound","category":"concerts","event_type":"in_person","timezone":"Africa/Lagos","start_at":"` + start + `","end_at":"` + end + `"}`, 201},
		{"PUT", "/api/v1/events/" + uid, "PUT /api/v1/events/:id", "user", `{"title":"Updated Event Title"}`, 200},
		{"DELETE", "/api/v1/events/" + uid, "DELETE /api/v1/events/:id", "user", "", 200},
		{"POST", "/api/v1/events/" + uid + "/publish", "POST /api/v1/events/:id/publish", "user", "", 200},
		{"POST", "/api/v1/events/" + uid + "/unpublish", "POST /api/v1/events/:id/unpublish", "user", "", 200},
		{"POST", "/api/v1/events/" + uid + "/cancel", "POST /api/v1/events/:id/cancel", "user", `{"reason":"Weather advisory forced rescheduling"}`, 200},
		{"POST", "/api/v1/events/" + uid + "/postpone", "POST /api/v1/events/:id/postpone", "user", `{"new_start_at":"` + start + `","new_end_at":"` + end + `","reason":"Moved to weekend slot"}`, 200},
		{"POST", "/api/v1/events/" + uid + "/occurrences", "POST /api/v1/events/:id/occurrences", "user", `{"session_name":"Day 1 Opening","start_at":"` + start + `","end_at":"` + end + `"}`, 201},
		{"PUT", "/api/v1/events/" + uid + "/occurrences/" + uid, "PUT /api/v1/events/:id/occurrences/:occ_id", "user", `{"session_name":"Day 1 Revised"}`, 200},
		{"DELETE", "/api/v1/events/" + uid + "/occurrences/" + uid, "DELETE /api/v1/events/:id/occurrences/:occ_id", "user", "", 200},
		{"POST", "/api/v1/events/" + uid + "/co-organizers", "POST /api/v1/events/:id/co-organizers", "user", `{"user_id":"` + uid + `","role":"co_host"}`, 201},
		{"GET", "/api/v1/events/" + uid + "/co-organizers", "GET /api/v1/events/:id/co-organizers", "", "", 200},
		{"DELETE", "/api/v1/events/" + uid + "/co-organizers/" + uid, "DELETE /api/v1/events/:id/co-organizers/:user_id", "user", "", 200},
		{"POST", "/api/v1/events/" + uid + "/staff", "POST /api/v1/events/:id/staff", "user", `{"user_id":"` + uid + `","role":"scanner"}`, 201},
		{"GET", "/api/v1/events/" + uid + "/staff", "GET /api/v1/events/:id/staff", "", "", 200},
		{"DELETE", "/api/v1/events/" + uid + "/staff/" + uid, "DELETE /api/v1/events/:id/staff/:user_id", "user", "", 200},

		// 08 · Host Ticket Tiers & Promo Codes
		{"POST", "/api/v1/events/" + uid + "/ticket-types", "POST /api/v1/events/:id/ticket-types", "user", `{"name":"Free RSVP","price_minor":0,"quantity_total":50}`, 201},
		{"PUT", "/api/v1/events/" + uid + "/ticket-types/" + uid, "PUT /api/v1/events/:id/ticket-types/:tt_id", "user", `{"name":"VIP Table","price_minor":250000}`, 200},
		{"DELETE", "/api/v1/events/" + uid + "/ticket-types/" + uid, "DELETE /api/v1/events/:id/ticket-types/:tt_id", "user", "", 200},
		{"POST", "/api/v1/events/" + uid + "/promo-codes", "POST /api/v1/events/:id/promo-codes", "user", `{"code":"early20","type":"percentage","value_minor":2000,"valid_from":"` + futFrom + `","valid_to":"` + futTo + `"}`, 201},
		{"GET", "/api/v1/events/" + uid + "/promo-codes", "GET /api/v1/events/:id/promo-codes", "user", "", 200},
		{"PUT", "/api/v1/events/" + uid + "/promo-codes/" + uid, "PUT /api/v1/events/:id/promo-codes/:promo_id", "user", `{"usage_limit":100}`, 200},
		{"DELETE", "/api/v1/events/" + uid + "/promo-codes/" + uid, "DELETE /api/v1/events/:id/promo-codes/:promo_id", "user", "", 200},

		// 09 · Host Orders, Refunds & Guest List
		{"GET", "/api/v1/events/" + uid + "/orders", "GET /api/v1/events/:id/orders", "user", "", 200},
		{"GET", "/api/v1/events/" + uid + "/tickets?status=valid&search=jane", "GET /api/v1/events/:id/tickets", "user", "", 200},
		{"POST", "/api/v1/refunds/" + uid + "/decide", "POST /api/v1/refunds/:id/decide", "user", `{"status":"approved","review_note":"Approved cleanly"}`, 200},
		{"GET", "/api/v1/events/" + uid + "/followers", "GET /api/v1/events/:id/followers", "user", "", 200},
		{"GET", "/api/v1/events/" + uid + "/inquiries", "GET /api/v1/events/:id/inquiries", "user", "", 200},

		// 10 · Host Gate Scanner & Check-In
		{"POST", "/api/v1/events/" + uid + "/checkin/scan", "POST /api/v1/events/:id/checkin/scan", "user", `{"qr_payload":"TKT_1234567890"}`, 200},
		{"POST", "/api/v1/events/" + uid + "/checkin/manual", "POST /api/v1/events/:id/checkin/manual", "user", `{"ticket_code":"TKT_123456"}`, 200},
		{"GET", "/api/v1/events/" + uid + "/checkin", "GET /api/v1/events/:id/checkin", "user", "", 200},
		{"GET", "/api/v1/events/" + uid + "/checkin/stats", "GET /api/v1/events/:id/checkin/stats", "user", "", 200},

		// 11 · Host Wallet & Payouts
		{"GET", "/api/v1/wallet", "GET /api/v1/wallet", "user", "", 200},
		{"GET", "/api/v1/ledger/balance", "GET /api/v1/ledger/balance", "user", "", 200},
		{"GET", "/api/v1/ledger/entries", "GET /api/v1/ledger/entries", "user", "", 200},
		{"POST", "/api/v1/wallet/bank-accounts", "POST /api/v1/wallet/bank-accounts", "user", `{"bank_name":"Access Bank","bank_code":"044","account_number":"0123456789","account_name":"Psalms Inyang"}`, 201},
		{"GET", "/api/v1/wallet/bank-accounts", "GET /api/v1/wallet/bank-accounts", "user", "", 200},
		{"DELETE", "/api/v1/wallet/bank-accounts/" + uid, "DELETE /api/v1/wallet/bank-accounts/:id", "user", "", 200},
		{"POST", "/api/v1/wallet/pin", "POST /api/v1/wallet/pin", "user", `{"new_pin":"1234","confirm_pin":"1234"}`, 200},
		{"POST", "/api/v1/wallet/withdraw", "POST /api/v1/wallet/withdraw", "user", `{"bank_account_id":"` + uid + `","amount_minor":50000,"pin":"1234"}`, 201},
		{"GET", "/api/v1/wallet/withdrawals", "GET /api/v1/wallet/withdrawals", "user", "", 200},
		{"GET", "/api/v1/wallet/withdrawals/" + uid, "GET /api/v1/wallet/withdrawals/:id", "user", "", 200},

		// 12 · Notifications & Profile
		{"GET", "/api/v1/notifications", "GET /api/v1/notifications", "user", "", 200},
		{"GET", "/api/v1/notifications/unread-count", "GET /api/v1/notifications/unread-count", "user", "", 200},
		{"PUT", "/api/v1/notifications/read-all", "PUT /api/v1/notifications/read-all", "user", "", 200},
		{"PUT", "/api/v1/notifications/" + uid + "/read", "PUT /api/v1/notifications/:id/read", "user", "", 200},
		{"DELETE", "/api/v1/notifications/" + uid, "DELETE /api/v1/notifications/:id", "user", "", 200},
		{"GET", "/api/v1/users/me", "GET /api/v1/users/me", "user", "", 200},
		{"PUT", "/api/v1/users/me", "PUT /api/v1/users/me", "user", `{"first_name":"Psalms","last_name":"Inyang"}`, 200},
		{"GET", "/api/v1/users/profile", "GET /api/v1/users/profile", "user", "", 200},
		{"PUT", "/api/v1/users/profile", "PUT /api/v1/users/profile", "user", `{"first_name":"Psalms","last_name":"Inyang"}`, 200},

		// 13 · Brand Partnerships & Affiliates
		{"POST", "/api/v1/brands/profile", "POST /api/v1/brands/profile", "user", `{"business_name":"Acme Brand","industry":"Music","location":"Lagos","contact_name":"Ada"}`, 201},
		{"GET", "/api/v1/brands/profile", "GET /api/v1/brands/profile", "user", "", 200},
		{"PUT", "/api/v1/brands/profile", "PUT /api/v1/brands/profile", "user", `{"business_name":"Acme Updated"}`, 200},
		{"GET", "/api/v1/brands", "GET /api/v1/brands", "user", "", 200},
		{"GET", "/api/v1/brands/" + uid, "GET /api/v1/brands/:id", "user", "", 200},
		{"GET", "/api/v1/brands/discover", "GET /api/v1/brands/discover", "user", "", 200},
		{"GET", "/api/v1/brands/recommended", "GET /api/v1/brands/recommended", "user", "", 200},
		{"GET", "/api/v1/brands/dashboard", "GET /api/v1/brands/dashboard", "user", "", 200},
		{"GET", "/api/v1/brands/events/" + uid, "GET /api/v1/brands/events/:id", "user", "", 200},
		{"GET", "/api/v1/events/" + uid + "/partnership-config", "GET /api/v1/events/:id/partnership-config", "", "", 200},
		{"GET", "/api/v1/events/" + uid + "/partnership-opportunities", "GET /api/v1/events/:id/partnership-opportunities", "", "", 200},
		{"PUT", "/api/v1/events/" + uid + "/partnership-config", "PUT /api/v1/events/:id/partnership-config", "user", `{"is_open":true}`, 200},
		{"POST", "/api/v1/events/" + uid + "/partnership-opportunities", "POST /api/v1/events/:id/partnership-opportunities", "user", `{"title":"Main Stage Sponsor","type":"cash_sponsorship","slots_total":2}`, 201},
		{"PUT", "/api/v1/events/" + uid + "/partnership-opportunities/" + uid, "PUT /api/v1/events/:id/partnership-opportunities/:opp_id", "user", `{"title":"Stage Sponsor v2"}`, 200},
		{"DELETE", "/api/v1/events/" + uid + "/partnership-opportunities/" + uid, "DELETE /api/v1/events/:id/partnership-opportunities/:opp_id", "user", "", 200},
		{"POST", "/api/v1/events/" + uid + "/partnership-requests", "POST /api/v1/events/:id/partnership-requests", "user", `{"requested_types":["cash_sponsorship"],"message":"We would love to sponsor your main stage"}`, 201},
		{"GET", "/api/v1/brands/partnerships", "GET /api/v1/brands/partnerships", "user", "", 200},
		{"POST", "/api/v1/partnerships/" + uid + "/cancel", "POST /api/v1/partnerships/:id/cancel", "user", `{"reason":"Scheduling conflict"}`, 200},
		{"GET", "/api/v1/events/" + uid + "/partnership-requests", "GET /api/v1/events/:id/partnership-requests", "user", "", 200},
		{"POST", "/api/v1/partnerships/" + uid + "/decide", "POST /api/v1/partnerships/:id/decide", "user", `{"reason":"Looks great"}`, 200},
		{"POST", "/api/v1/partnerships/" + uid + "/activate", "POST /api/v1/partnerships/:id/activate", "user", "", 200},
		{"POST", "/api/v1/partnerships/" + uid + "/complete", "POST /api/v1/partnerships/:id/complete", "user", "", 200},
		{"GET", "/api/v1/partnerships/dashboard", "GET /api/v1/partnerships/dashboard", "user", "", 200},
		{"GET", "/api/v1/partnerships/" + uid, "GET /api/v1/partnerships/:id", "user", "", 200},
		{"POST", "/api/v1/partnerships/" + uid + "/metrics", "POST /api/v1/partnerships/:id/metrics", "user", `{"key":"impressions","value":5000}`, 201},
		{"GET", "/api/v1/partnerships/" + uid + "/metrics", "GET /api/v1/partnerships/:id/metrics", "user", "", 200},
		{"DELETE", "/api/v1/partnership-metrics/" + uid, "DELETE /api/v1/partnership-metrics/:id", "user", "", 200},
		{"POST", "/api/v1/partnerships/" + uid + "/affiliate-codes", "POST /api/v1/partnerships/:id/affiliate-codes", "user", `{"code":"acmesp10","type":"percentage","value_minor":1000,"brand_commission_bps":300}`, 201},
		{"GET", "/api/v1/partnerships/" + uid + "/affiliate-codes", "GET /api/v1/partnerships/:id/affiliate-codes", "user", "", 200},

		// 14 · Admin Configuration
		{"POST", "/api/v1/admin/settings", "POST /api/v1/admin/settings", "admin", `{"key":"fee.mode","value":"tier","value_type":"string"}`, 201},
		{"GET", "/api/v1/admin/settings", "GET /api/v1/admin/settings", "admin", "", 200},
		{"PUT", "/api/v1/admin/settings", "PUT /api/v1/admin/settings", "admin", `{"key":"fee.mode","value":"fixed"}`, 200},
		{"PUT", "/api/v1/admin/settings/bulk", "PUT /api/v1/admin/settings/bulk", "admin", `{"settings":[{"key":"fee.mode","value":"fixed"}]}`, 200},
		{"GET", "/api/v1/admin/settings/fee.mode", "GET /api/v1/admin/settings/:key", "admin", "", 200},
		{"DELETE", "/api/v1/admin/settings/fee.mode", "DELETE /api/v1/admin/settings/:key", "admin", "", 200},
		{"POST", "/api/v1/admin/currencies", "POST /api/v1/admin/currencies", "admin", `{"code":"GHS","name":"Ghanaian Cedi","symbol":"₵"}`, 201},
		{"GET", "/api/v1/admin/currencies", "GET /api/v1/admin/currencies", "admin", "", 200},
		{"PUT", "/api/v1/admin/currencies/NGN", "PUT /api/v1/admin/currencies/:code", "admin", `{"name":"Nigerian Naira"}`, 200},
		{"POST", "/api/v1/admin/currencies/NGN/default", "POST /api/v1/admin/currencies/:code/default", "admin", "", 200},
		{"GET", "/api/v1/admin/currency-requests", "GET /api/v1/admin/currency-requests", "admin", "", 200},
		{"POST", "/api/v1/admin/currency-requests/" + uid + "/review", "POST /api/v1/admin/currency-requests/:id/review", "admin", `{"status":"approved"}`, 200},
		{"POST", "/api/v1/admin/commission/tiers", "POST /api/v1/admin/commission/tiers", "admin", `{"name":"Free Tier","min_revenue_minor":0,"rate_bps":0}`, 201},
		{"GET", "/api/v1/admin/commission/tiers", "GET /api/v1/admin/commission/tiers", "admin", "", 200},
		{"PUT", "/api/v1/admin/commission/tiers/" + uid, "PUT /api/v1/admin/commission/tiers/:id", "admin", `{"name":"Starter"}`, 200},
		{"DELETE", "/api/v1/admin/commission/tiers/" + uid, "DELETE /api/v1/admin/commission/tiers/:id", "admin", "", 200},
		{"POST", "/api/v1/admin/commission/overrides", "POST /api/v1/admin/commission/overrides", "admin", `{"organizer_id":"` + uid + `","rate_bps":0}`, 200},
		{"GET", "/api/v1/admin/commission/overrides/" + uid, "GET /api/v1/admin/commission/overrides/:organizer_id", "admin", "", 200},
		{"DELETE", "/api/v1/admin/commission/overrides/" + uid, "DELETE /api/v1/admin/commission/overrides/:organizer_id", "admin", "", 200},
		{"GET", "/api/v1/admin/refunds", "GET /api/v1/admin/refunds", "admin", "", 200},
		{"GET", "/api/v1/admin/ledger/" + uid + "/balance", "GET /api/v1/admin/ledger/:organizer_id/balance", "admin", "", 200},
		{"GET", "/api/v1/admin/partnerships", "GET /api/v1/admin/partnerships", "admin", "", 200},
	}

	testedRoutes := make(map[string]bool)
	for _, tc := range cases {
		tok := ""
		if tc.auth == "user" {
			tok = h.userToken
		} else if tc.auth == "admin" {
			tok = h.adminToken
		}
		rec := h.doReq(tc.method, tc.path, tok, tc.body)
		if rec.Code != tc.wantCode {
			t.Errorf("endpoint %s %s failed: got HTTP %d, want %d; body=%s", tc.method, tc.path, rec.Code, tc.wantCode, rec.Body.String())
		}
		testedRoutes[tc.routeKey] = true
	}

	// Ensure EVERY endpoint documented in docs/swagger.json was exercised
	rawSwagger, err := os.ReadFile("../../docs/swagger.json")
	if err != nil {
		t.Fatalf("read swagger.json: %v", err)
	}
	var spec struct {
		Paths map[string]map[string]interface{} `json:"paths"`
	}
	if err := json.Unmarshal(rawSwagger, &spec); err != nil {
		t.Fatalf("parse swagger.json: %v", err)
	}
	paramRe := regexp.MustCompile(`\{([^}]+)\}`)
	for path, methods := range spec.Paths {
		ginPath := "/api/v1" + paramRe.ReplaceAllString(path, `:$1`)
		for m := range methods {
			if m == "get" || m == "post" || m == "put" || m == "patch" || m == "delete" {
				key := strings.ToUpper(m) + " " + ginPath
				if !testedRoutes[key] {
					t.Errorf("endpoint %s in swagger.json was NOT covered by TestAll160Endpoints", key)
				}
			}
		}
	}
}

func TestMVPEndpoints_AuthValidationPaginationAndErrorSafety(t *testing.T) {
	h := newHarness(t)
	uid := "550e8400-e29b-41d4-a716-446655440000"

	// 1. Auth enforcement: protected routes return 401 when unauthenticated
	for _, ep := range []struct{ m, p string }{
		{"POST", "/api/v1/orders"},
		{"GET", "/api/v1/tickets/me"},
		{"GET", "/api/v1/events/saved"},
		{"GET", "/api/v1/events/me"},
		{"GET", "/api/v1/host/dashboard"},
		{"GET", "/api/v1/wallet"},
		{"POST", "/api/v1/wallet/withdraw"},
	} {
		rec := h.doReq(ep.m, ep.p, "", "")
		if rec.Code != 401 {
			t.Fatalf("%s %s without token expected 401, got %d", ep.m, ep.p, rec.Code)
		}
	}

	// 2. Admin routes reject non-admin user with 403
	recAdm := h.doReq("GET", "/api/v1/admin/settings", h.userToken, "")
	if recAdm.Code != 403 {
		t.Fatalf("admin route with non-admin user expected 403, got %d", recAdm.Code)
	}

	// 3. Pagination edge cases (?per_page=0 / invalid) must never panic
	for _, url := range []string{
		"/api/v1/events?per_page=0&page=-2",
		"/api/v1/events?per_page=abc&page=xyz",
		"/api/v1/orders/me?per_page=0",
		"/api/v1/tickets/me?per_page=0",
		"/api/v1/wallet/withdrawals?per_page=-1",
	} {
		rec := h.doReq("GET", url, h.userToken, "")
		if rec.Code != 200 {
			t.Fatalf("GET %s expected 200 safe pagination, got %d: %s", url, rec.Code, rec.Body.String())
		}
	}

	// 4. Filter enum validation errors give actionable messages
	badFilter := h.doReq("GET", "/api/v1/events?price_type=expensive", "", "")
	if badFilter.Code != 422 || !strings.Contains(badFilter.Body.String(), "free, paid") {
		t.Fatalf("expected 422 mentioning free, paid, got %d: %s", badFilter.Code, badFilter.Body.String())
	}
	badTicketFilter := h.doReq("GET", "/api/v1/tickets/me?timeframe=nextyear", h.userToken, "")
	if badTicketFilter.Code != 422 || !strings.Contains(badTicketFilter.Body.String(), "upcoming, past") {
		t.Fatalf("expected 422 mentioning upcoming, past, got %d: %s", badTicketFilter.Code, badTicketFilter.Body.String())
	}

	// 5. Malformed JSON & wrong field type return crisp 422 field errors (never Go internals)
	wrongType := h.doReq("POST", "/api/v1/events/"+uid+"/ticket-types", h.userToken, `{"name":"VIP","price_minor":"fifty","quantity_total":10}`)
	if wrongType.Code != 422 || !strings.Contains(wrongType.Body.String(), "whole number") {
		t.Fatalf("expected clear 422 type guidance, got %d: %s", wrongType.Code, wrongType.Body.String())
	}
	missingPrice := h.doReq("POST", "/api/v1/events/"+uid+"/ticket-types", h.userToken, `{"name":"Free Pass","quantity_total":10}`)
	if missingPrice.Code != 422 || !strings.Contains(missingPrice.Body.String(), "price_minor is required") {
		t.Fatalf("expected price_minor is required 422, got %d: %s", missingPrice.Code, missingPrice.Body.String())
	}
	badPayBody := h.doReq("POST", "/api/v1/orders/"+uid+"/pay", h.userToken, `{"callback_url":"not-a-valid-url"}`)
	if badPayBody.Code != 422 || !strings.Contains(badPayBody.Body.String(), "http://") {
		t.Fatalf("expected clear URL 422 on initialize payment, got %d: %s", badPayBody.Code, badPayBody.Body.String())
	}
	badChannel := h.doReq("POST", "/api/v1/auth/verify-otp", "", `{"email":"a@b.com","code":"1234","channel":"bad_reason"}`)
	if badChannel.Code != 422 || !strings.Contains(badChannel.Body.String(), "channel") {
		t.Fatalf("expected clear 422 for invalid OTP channel, got %d: %s", badChannel.Code, badChannel.Body.String())
	}

	// 6. Service domain errors map cleanly & DB errors never leak raw SQL details
	h.orderSvc.listEventFn = func(context.Context, uuid.UUID, uuid.UUID, int, int) ([]responses.OrderResponse, int64, error) {
		return nil, 0, errors.New("forbidden")
	}
	rec403 := h.doReq("GET", "/api/v1/events/"+uid+"/orders", h.userToken, "")
	if rec403.Code != 403 {
		t.Fatalf("expected 403 on forbidden order list, got %d", rec403.Code)
	}

	h.userSvc.submitKYCFn = func(context.Context, uuid.UUID, *requests.KYCRequest) (*responses.KYCResponse, error) {
		return nil, errors.New("KYC verification already pending for this role")
	}
	rec409 := h.doReq("POST", "/api/v1/users/kyc", h.userToken, `{"role_id":"`+uid+`","document_type":"national_id","document_number":"NIN123456","document_url":"https://cdn.kulturee.app/id.png","selfie_url":"https://cdn.kulturee.app/selfie.png","address_proof_url":"https://cdn.kulturee.app/addr.png"}`)
	if rec409.Code != 409 {
		t.Fatalf("expected 409 on duplicate KYC (previously 500!), got %d: %s", rec409.Code, rec409.Body.String())
	}

	h.eventSvc.listFn = func(context.Context, repoInterfaces.EventListFilter, *uuid.UUID) ([]responses.EventSummaryResponse, int64, error) {
		return nil, 0, errors.New("failed to query postgres: pq: password authentication failed")
	}
	rec500 := h.doReq("GET", "/api/v1/events", "", "")
	if rec500.Code != 500 || strings.Contains(rec500.Body.String(), "pq:") || strings.Contains(rec500.Body.String(), "postgres") {
		t.Fatalf("expected sanitized 500 without SQL leak, got %d: %s", rec500.Code, rec500.Body.String())
	}
}
