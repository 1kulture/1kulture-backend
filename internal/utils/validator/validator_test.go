package validator

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/gin-gonic/gin"
)

func TestStruct_AutoInitializesAndFormatsMessages(t *testing.T) {
	// Reset Validate to ensure lazy auto-initialization prevents nil dereference panics.
	Validate = nil

	req := requests.CreateOrderRequest{
		EventID: "not-a-uuid",
		Items:   []requests.OrderItemInput{},
	}
	errs := Struct(req)
	if len(errs) < 2 {
		t.Fatalf("expected validation errors, got %v", errs)
	}

	msg := errs.Error()
	if !strings.Contains(msg, "items must contain at least 1 item(s)") {
		t.Fatalf("expected slice-aware min message, got: %q", msg)
	}
	if !strings.Contains(msg, "event_id must be a valid UUID") {
		t.Fatalf("expected uuid guidance message, got: %q", msg)
	}
}

func TestStruct_NestedSliceFieldPathAndZeroPrices(t *testing.T) {
	// Nested item index clarity
	orderReq := requests.CreateOrderRequest{
		EventID: "550e8400-e29b-41d4-a716-446655440000",
		Items: []requests.OrderItemInput{
			{TicketTypeID: "550e8400-e29b-41d4-a716-446655440001", Quantity: 0},
		},
	}
	errs := Struct(orderReq)
	if len(errs) == 0 {
		t.Fatal("expected quantity validation error")
	}
	if errs[0].Field != "items[0].quantity" {
		t.Fatalf("expected field items[0].quantity, got %q", errs[0].Field)
	}

	// Free ticket type: price_minor = 0 MUST pass validation
	zero := int64(0)
	ttFree := requests.TicketTypeCreateRequest{
		Name:          "Free General Pass",
		PriceMinor:    &zero,
		QuantityTotal: 100,
	}
	if errs := Struct(ttFree); len(errs) != 0 {
		t.Fatalf("expected free ticket price_minor=0 to pass, got %v", errs)
	}

	// Omitted price_minor MUST still fail cleanly
	ttMissing := requests.TicketTypeCreateRequest{
		Name:          "Missing Price",
		QuantityTotal: 10,
	}
	if errs := Struct(ttMissing); len(errs) == 0 || errs[0].Field != "price_minor" {
		t.Fatalf("expected price_minor required error, got %v", errs)
	}

	// Promo validate with subtotal_minor = 0 MUST pass
	promoReq := requests.ValidatePromoRequest{
		EventID:       "550e8400-e29b-41d4-a716-446655440000",
		PromoCode:     "summer50",
		SubtotalMinor: &zero,
	}
	if errs := Struct(promoReq); len(errs) != 0 {
		t.Fatalf("expected subtotal_minor=0 to pass, got %v", errs)
	}

	// Pin confirm eqfield renders readable snake_case field name
	pinErrs := Struct(requests.WalletPinSetRequest{
		NewPin:     "1234",
		ConfirmPin: "9999",
	})
	if len(pinErrs) == 0 || !strings.Contains(pinErrs[0].Message, "new_pin") {
		t.Fatalf("expected readable eqfield message mentioning new_pin, got %v", pinErrs)
	}
}

func TestTranslateBindError(t *testing.T) {
	// Empty body EOF
	eofErrs := TranslateBindError(io.EOF)
	if len(eofErrs) != 1 || eofErrs[0].Tag != "required" {
		t.Fatalf("unexpected EOF bind translation: %v", eofErrs)
	}

	// JSON syntax error
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest("POST", "/", bytes.NewBufferString(`{"price_minor": }`))
	var tt requests.TicketTypeCreateRequest
	syntaxErr := ctx.ShouldBindJSON(&tt)
	syntaxTranslated := TranslateBindError(syntaxErr)
	if len(syntaxTranslated) != 1 || syntaxTranslated[0].Tag != "json" {
		t.Fatalf("unexpected JSON syntax translation: %v", syntaxTranslated)
	}

	// Unmarshal type error (string passed for integer)
	ctx2, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx2.Request = httptest.NewRequest("POST", "/", bytes.NewBufferString(`{"price_minor": "free"}`))
	typeErr := ctx2.ShouldBindJSON(&tt)
	typeTranslated := TranslateBindError(typeErr)
	if len(typeTranslated) != 1 || typeTranslated[0].Field != "price_minor" || !strings.Contains(typeTranslated[0].Message, "whole number") {
		t.Fatalf("unexpected type error translation: %v", typeTranslated)
	}

	// Time parse error
	_, timeErr := time.Parse(time.RFC3339, "2026-12-20")
	timeTranslated := TranslateBindError(timeErr)
	if len(timeTranslated) != 1 || timeTranslated[0].Tag != "datetime" || !strings.Contains(timeTranslated[0].Message, "RFC3339") {
		t.Fatalf("unexpected time error translation: %v", timeTranslated)
	}

	// Sanity check unused json import doesn't happen
	_ = json.SyntaxError{}
}
