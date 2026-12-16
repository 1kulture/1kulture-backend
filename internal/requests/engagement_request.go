package requests

type EventInquiryRequest struct {
	Name    string `json:"name" validate:"omitempty,min=2,max=200"`
	Email   string `json:"email" validate:"omitempty,email,max=255"`
	Phone   string `json:"phone" validate:"omitempty,min=10,max=30"`
	Subject string `json:"subject" validate:"required,min=3,max=255"`
	Message string `json:"message" validate:"required,min=10,max=2000"`
}

type EventReportRequest struct {
	TicketID *string `json:"ticket_id,omitempty" validate:"omitempty,uuid"`
	Reason   string  `json:"reason" validate:"required,oneof=scam_or_fraud cancelled_without_refund misleading_info inappropriate_content safety_concern other"`
	Details  string  `json:"details" validate:"required,min=10,max=2000"`
}

type SupportTicketCreateRequest struct {
	Category string  `json:"category" validate:"required,oneof=ticketing payment refund account event other"`
	Subject  string  `json:"subject" validate:"required,min=3,max=255"`
	Message  string  `json:"message" validate:"required,min=10,max=3000"`
	OrderID  *string `json:"order_id,omitempty" validate:"omitempty,uuid"`
	EventID  *string `json:"event_id,omitempty" validate:"omitempty,uuid"`
}
