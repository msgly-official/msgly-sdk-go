package msgly

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// MessageService handles communication with the message related methods of the Msgly API.
type MessageService struct {
	client *Client
}

// SendOTP sends an OTP message.
func (s *MessageService) SendOTP(ctx context.Context, req SendOTPRequest) (*MessageResponse, error) {
	apiReq := MessageRequest{
		XID:      req.XID,
		To:       req.To,
		Type:     "otp",
		Code:     req.Code,
		Template: req.Template,
	}
	if req.Code != "" && req.Template == nil {
		apiReq.Variables = &MessageVariables{Code: req.Code}
	}
	return s.send(ctx, apiReq)
}

// SendSingle sends a single message.
func (s *MessageService) SendSingle(ctx context.Context, req SendSingleRequest) (*MessageResponse, error) {
	apiReq := MessageRequest{
		XID:     req.XID,
		To:      req.To,
		Type:    "single",
		Message: req.Message,
	}
	return s.send(ctx, apiReq)
}

// SendNotification sends a WhatsApp notification message (supports direct message or template).
func (s *MessageService) SendNotification(ctx context.Context, req SendNotificationRequest) (*MessageResponse, error) {
	apiReq := MessageRequest{
		XID:      req.XID,
		To:       req.To,
		Type:     "notification",
		Message:  req.Message,
		Template: req.Template,
	}
	return s.send(ctx, apiReq)
}

// SendReminder sends a WhatsApp reminder message (supports direct message or template, and optional scheduling).
func (s *MessageService) SendReminder(ctx context.Context, req SendReminderRequest) (*MessageResponse, error) {
	apiReq := MessageRequest{
		XID:         req.XID,
		To:          req.To,
		Type:        "reminder",
		Message:     req.Message,
		Template:    req.Template,
		ScheduledAt: req.ScheduledAt,
	}
	return s.send(ctx, apiReq)
}

func (s *MessageService) send(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.client.baseURL+"/api/v1/message", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	token, err := s.client.tokenManager.GetToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to obtain token: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := s.client.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	var msgResp MessageResponse
	if err := json.NewDecoder(resp.Body).Decode(&msgResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &msgResp, nil
}
