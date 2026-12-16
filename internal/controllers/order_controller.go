package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type OrderController struct {
	service serviceInterfaces.OrderService
}

func NewOrderController(s serviceInterfaces.OrderService) *OrderController {
	return &OrderController{service: s}
}

// CreateOrder godoc
// @Summary [Step 2] Create ticket order (Checkout)
// @Description Screen: Bookings / Checkout. Reserves selected ticket quantities atomically and applies any promo code. Paid orders (total_minor > 0) start in status='pending' with an expiration hold; free orders (total_minor == 0) auto-confirm and issue tickets immediately. Next: for paid orders call POST /orders/{id}/pay; for free orders go straight to GET /tickets/me.
// @Tags 04 · Ticket Checkout & Payment
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.CreateOrderRequest true "Order items & optional buyer contact details (defaults to user profile)"
// @Success 201 {object} responses.OrderResponse "Order created"
// @Failure 400 {object} responses.ErrorResponse "Out of stock, limit exceeded, or invalid promo code"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized (sign in or sign up before checkout)"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 422 {object} responses.ErrorResponse "Field-level validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /orders [post]
func (c *OrderController) Create(ctx *gin.Context) {
	var req requests.CreateOrderRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.CreateOrder(ctx.Request.Context(), userID, &req)
	if err != nil {
		logger.WithRequest(ctx).Error("CreateOrder: ", err)
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Order created", res)
}

// InitializePayment godoc
// @Summary [Step 3] Initialize Paystack payment session
// @Description Screen: Payment Method Selection (Card / Bank Transfer / USSD). Generates Paystack authorization_url and access_code for a pending order. Next: redirect or open Paystack checkout, then call POST /orders/{id}/verify on return.
// @Tags 04 · Ticket Checkout & Payment
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID (UUID)"
// @Param request body requests.InitializePaymentRequest false "Optional callback redirect URL"
// @Success 200 {object} responses.InitializePaymentResponse "Payment initialized"
// @Failure 400 {object} responses.ErrorResponse "Order expired, already paid, or invalid state"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Order not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /orders/{id}/pay [post]
func (c *OrderController) InitializePayment(ctx *gin.Context) {
	orderID, ok := parseUUIDParam(ctx, "id", "order")
	if !ok {
		return
	}
	var req requests.InitializePaymentRequest
	if !bindOptionalAndValidate(ctx, &req) {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.InitializePayment(ctx.Request.Context(), userID, orderID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Payment initialized", res)
}

// VerifyOrderPayment godoc
// @Summary [Step 4] Verify payment & confirm order
// @Description Screen: Processing... -> Order Confirmed. Verifies payment status with Paystack, commits stock, credits organizer escrow ledger, and issues tickets idempotently. Next: show confirmation screen and navigate to GET /tickets/me.
// @Tags 04 · Ticket Checkout & Payment
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID (UUID)"
// @Success 200 {object} responses.OrderResponse "Payment verified and tickets issued"
// @Failure 400 {object} responses.ErrorResponse "Payment not completed yet"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Order not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /orders/{id}/verify [post]
func (c *OrderController) VerifyPayment(ctx *gin.Context) {
	orderID, ok := parseUUIDParam(ctx, "id", "order")
	if !ok {
		return
	}
	viewerID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.VerifyPayment(ctx.Request.Context(), viewerID, orderID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Payment verified", res)
}

// CancelOrder godoc
// @Summary [Step 5] Cancel unpaid pending order
// @Description Screen: Bookings / Order Details (Cancel unpaid booking). Cancels a pending order and releases reserved inventory back to stock. Paid orders must use POST /orders/{id}/refunds.
// @Tags 04 · Ticket Checkout & Payment
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID (UUID)"
// @Success 200 {object} responses.OrderResponse "Order cancelled"
// @Failure 400 {object} responses.ErrorResponse "Paid or already closed order cannot be cancelled here"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Order not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /orders/{id}/cancel [post]
func (c *OrderController) Cancel(ctx *gin.Context) {
	orderID, ok := parseUUIDParam(ctx, "id", "order")
	if !ok {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.CancelOrder(ctx.Request.Context(), actorID, orderID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Order cancelled", res)
}

// GetOrder godoc
// @Summary [Step 6] Get order details & issued tickets
// @Description Screen: Order Details / Order Confirmed. Returns full pricing breakdown, items, and issued tickets.
// @Tags 04 · Ticket Checkout & Payment
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID (UUID)"
// @Success 200 {object} responses.OrderResponse "Order details"
// @Failure 400 {object} responses.ErrorResponse "Invalid order ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Order not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /orders/{id} [get]
func (c *OrderController) Get(ctx *gin.Context) {
	orderID, ok := parseUUIDParam(ctx, "id", "order")
	if !ok {
		return
	}
	viewerID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.GetOrder(ctx.Request.Context(), viewerID, orderID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Order retrieved", res)
}

// ListMyOrders godoc
// @Summary [Step 7] List my orders
// @Description Screen: Order History / Profile Orders. Paginated orders placed by the current user.
// @Tags 04 · Ticket Checkout & Payment
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page (1-100)" default(20)
// @Success 200 {array} responses.OrderResponse "Orders"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /orders/me [get]
func (c *OrderController) ListMine(ctx *gin.Context) {
	page, perPage := parsePagination(ctx, 20)
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	list, total, err := c.service.ListMyOrders(ctx.Request.Context(), userID, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Orders retrieved", list, page, perPage, total)
}

// ListEventOrders godoc
// @Summary [Step 1] List orders for an event
// @Description Screen: Host > Orders. Returns paginated buyer orders and totals for an event (organizer/co-organizer only). Next: inspect attendees via GET /events/{id}/tickets or decide refunds via POST /refunds/{id}/decide.
// @Tags 09 · Host Orders & Guest List
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page (1-100)" default(20)
// @Success 200 {array} responses.OrderResponse "Event orders"
// @Failure 400 {object} responses.ErrorResponse "Invalid event ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/orders [get]
func (c *OrderController) ListEventOrders(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	page, perPage := parsePagination(ctx, 20)
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	list, total, err := c.service.ListEventOrders(ctx.Request.Context(), actorID, eventID, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Orders retrieved", list, page, perPage, total)
}

// PaystackWebhook godoc
// @Summary [Webhook] Paystack asynchronous payment webhook
// @Description Server-to-server callback from Paystack verifying HMAC signature and fulfilling orders idempotently. Frontend should call POST /orders/{id}/verify instead of calling this directly.
// @Tags 04 · Ticket Checkout & Payment
// @Accept json
// @Produce json
// @Param X-Paystack-Signature header string true "Paystack HMAC SHA-512 signature"
// @Success 200 {object} responses.Response "Webhook processed"
// @Failure 400 {object} responses.ErrorResponse "Invalid signature or payload"
// @Router /webhooks/paystack [post]
func (c *OrderController) PaystackWebhook(ctx *gin.Context) {
	body, err := ctx.GetRawData()
	if err != nil {
		response.BadRequest(ctx, "Failed to read body", nil)
		return
	}
	sig := ctx.GetHeader("X-Paystack-Signature")
	if err := c.service.HandleWebhook(ctx.Request.Context(), "paystack", body, sig); err != nil {
		logger.WithRequest(ctx).Error("Webhook error: ", err)
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Webhook processed", nil)
}
