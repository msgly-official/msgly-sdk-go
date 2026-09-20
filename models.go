package msgly

import "time"

// AuthResponse represents the response from the OAuth token endpoint.
type AuthResponse struct {
	Success bool `json:"success"`
	Data    struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	} `json:"data"`
}

// MessageTemplate represents the template structure for a message.
type MessageTemplate struct {
	TemplateID string   `json:"template_id"`
	Params     []string `json:"params"`
}

// MessageVariables represents the variables used in a message.
type MessageVariables struct {
	Code string `json:"code"`
}

// MessageRequest represents the payload for sending a message.
type MessageRequest struct {
	XID         string            `json:"xid"`
	To          string            `json:"to"`
	Type        string            `json:"type"`
	Message     string            `json:"message,omitempty"`
	Template    *MessageTemplate  `json:"template,omitempty"`
	Code        string            `json:"code,omitempty"`
	Variables   *MessageVariables `json:"variables,omitempty"`
	ScheduledAt *time.Time        `json:"scheduled_at,omitempty"`
}

type TemplatePayload = MessageTemplate

// SendOTPRequest represents the request to send an OTP message.
type SendOTPRequest struct {
	XID      string
	To       string
	Code     string
	Template *MessageTemplate
}

// SendSingleRequest represents the request to send a single SMS/message.
type SendSingleRequest struct {
	XID     string
	To      string
	Message string
}

// SendNotificationRequest represents the request to send a notification message (hybrid: direct text or template).
type SendNotificationRequest struct {
	XID      string
	To       string
	Message  string           // Direct free text
	Template *MessageTemplate // Or template with parameters
}

// SendReminderRequest represents the request to send a reminder message (hybrid: direct text or template, with optional scheduling).
type SendReminderRequest struct {
	XID         string
	To          string
	Message     string           // Direct free text
	Template    *MessageTemplate // Or template with parameters
	ScheduledAt *time.Time       // Optional scheduled send time (RFC3339)
}

// MessageResponse represents the response from the send message endpoint.
type MessageResponse struct {
	Messages struct {
		ID        string    `json:"id"`
		XID       string    `json:"xid"`
		Status    string    `json:"status"`
		Timestamp time.Time `json:"timestamp"`
	} `json:"messages"`
}

// Template represents a message template.
type Template struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Content    string     `json:"content"`
	Footer     string     `json:"footer"`
	IsActive   bool       `json:"is_active"`
	UsageCount int        `json:"usage_count"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// TemplateListParams represents query parameters for listing templates.
type TemplateListParams struct {
	Search  string
	Page    int
	PerPage int
}

// TemplateListResponse represents the response from the list templates endpoint.
type TemplateListResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Data    []Template `json:"data"`
		Total   int        `json:"total"`
		Page    int        `json:"page"`
		PerPage int        `json:"per_page"`
	} `json:"data"`
}

// TemplateResponse represents the response from the get template by ID endpoint.
type TemplateResponse struct {
	Success bool     `json:"success"`
	Data    Template `json:"data"`
}
