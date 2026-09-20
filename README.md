# Msgly Go SDK

Msgly Go SDK is an official Go client for interacting with the [Msgly API](https://msgly.id). It provides a simple and thread-safe way to authenticate and send WhatsApp messages (Single, OTP, Templates) using Go 1.18+.

## Features
- 🚀 **Standard Library Approach**: Minimal dependencies, pure Go.
- ⚡ **Context Support**: Full `context.Context` support for all API calls.
- 🔑 **Auto-Refresh OAuth**: Thread-safe token refresh mechanism before expiry.
- 🔄 **OTP Rotation & Manual Mode**: Support for both auto-rotating templates and manual template selection.

## Installation

```bash
go get github.com/msgly-official/msgly-sdk-go
```

## Usage Examples

```go
package main

import (
	"context"
	"fmt"
	"log"

	msgly "github.com/msgly-official/msgly-sdk-go"
)

func main() {
	client := msgly.New(msgly.Config{
		BaseURL:      "https://api.msgly.id",
		ClientID:     "YOUR_CLIENT_ID",
		ClientSecret: "YOUR_CLIENT_SECRET",
	})

	ctx := context.Background()

	// ============================================================
	// 1. Send OTP (Mode 1: OTP Rotation Aktif)
	// Cukup kirim XID, To, dan Code. Server otomatis merotasi template.
	// ============================================================
	resp, err := client.Message.SendOTP(ctx, msgly.SendOTPRequest{
		XID:  "otp_001",
		To:   "6281234567890",
		Code: "123456",
	})
	if err != nil {
		log.Printf("Failed to send OTP (Rotation): %v", err)
	} else {
		fmt.Printf("OTP Sent! ID: %s, Status: %s\n", resp.Messages.ID, resp.Messages.Status)
	}

	// ============================================================
	// 2. Send OTP (Mode 2: Manual Template Selection)
	// Jika OTP Rotation nonaktif, sertakan Template & Params.
	// ============================================================
	respManual, err := client.Message.SendOTP(ctx, msgly.SendOTPRequest{
		XID: "otp_manual_001",
		To:  "6281234567890",
		Template: &msgly.TemplatePayload{
			TemplateID: "c8f7a1b2-3c4d-5e6f-7a8b-9c0d1e2f3a4b",
			Params:     []string{"123456"},
		},
	})
	if err != nil {
		log.Printf("Failed to send OTP (Manual): %v", err)
	} else {
		fmt.Printf("Manual OTP Sent! ID: %s\n", respManual.Messages.ID)
	}

	// ============================================================
	// 3. Send Notification (WhatsApp Notification)
	// Mendukung teks langsung atau template berparameter.
	// ============================================================
	notifResp, err := client.Message.SendNotification(ctx, msgly.SendNotificationRequest{
		XID:     "notif_001",
		To:      "6281234567890",
		Message: "Halo Budi, pesanan #INV-1029 Anda telah berhasil diproses.",
	})
	if err != nil {
		log.Printf("Failed to send Notification: %v", err)
	} else {
		fmt.Printf("Notification Sent! ID: %s\n", notifResp.Messages.ID)
	}

	// ============================================================
	// 4. Send Reminder (WhatsApp Reminder - Scheduled / Immediate)
	// Jadwalkan dengan ScheduledAt (opsional) atau kirim langsung.
	// ============================================================
	sendAt := time.Now().Add(24 * time.Hour)
	reminderResp, err := client.Message.SendReminder(ctx, msgly.SendReminderRequest{
		XID:         "reminder_001",
		To:          "6281234567890",
		Message:     "Pengingat: Jadwal konsultasi Anda besok pukul 10:00 WIB.",
		ScheduledAt: &sendAt,
	})
	if err != nil {
		log.Printf("Failed to send Reminder: %v", err)
	} else {
		fmt.Printf("Reminder Queued/Scheduled! ID: %s\n", reminderResp.Messages.ID)
	}

	// ============================================================
	// 5. Manage Templates (List & Get Detail)
	// ============================================================
	templates, err := client.Template.List(ctx, msgly.TemplateListParams{Page: 1, PerPage: 10})
	if err != nil {
		log.Fatalf("Failed to fetch templates: %v", err)
	}
	fmt.Printf("Total templates: %d\n", templates.Data.Total)

	if len(templates.Data.Data) > 0 {
		template, err := client.Template.GetByID(ctx, templates.Data.Data[0].ID)
		if err != nil {
			log.Fatalf("Failed to fetch template detail: %v", err)
		}
		fmt.Printf("Template Name: %s\n", template.Data.Name)
	}
}
```

## License

ISC
