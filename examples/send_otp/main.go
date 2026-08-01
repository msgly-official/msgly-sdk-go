package main

import (
	"context"
	"fmt"
	"log"
	"os"

	msgly "github.com/msgly/sdk-go"
)

func main() {
	client := msgly.New(msgly.Config{
		BaseURL:      os.Getenv("MSGLY_BASE_URL"),
		ClientID:     os.Getenv("MSGLY_CLIENT_ID"),
		ClientSecret: os.Getenv("MSGLY_CLIENT_SECRET"),
	})

	ctx := context.Background()

	// ============================================================
	// CARA 1 — OTP ROTATION AKTIF (diatur oleh admin)
	// ============================================================
	// Jika admin mengaktifkan fitur OTP rotation untuk akun kamu,
	// kamu TIDAK perlu menyertakan TemplateID.
	// Server akan otomatis memilih template secara acak dari
	// daftar template yang sudah dipilihkan admin.
	//
	// Cukup kirim: XID, To, dan Code.
	// ============================================================
	fmt.Println("Mengirim OTP (rotation aktif)...")
	resp, err := client.Message.SendOTP(ctx, msgly.SendOTPRequest{
		XID:  "otp_rotation_001", // ID unik per pengiriman (buat sendiri, harus unik)
		To:   "6281234567890",    // Nomor tujuan format internasional
		Code: "123456",           // Kode OTP yang akan disubstitusi ke template
	})
	if err != nil {
		log.Printf("[Rotation] Error: %v\n", err)
	} else {
		fmt.Printf("[Rotation] Berhasil! ID: %s, Status: %s\n", resp.Messages.ID, resp.Messages.Status)
	}

	fmt.Println()

	// ============================================================
	// CARA 2 — OTP MANUAL (rotation TIDAK aktif)
	// ============================================================
	// Jika fitur OTP rotation TIDAK aktif, kamu harus menentukan
	// TemplateID secara eksplisit.
	//
	// Langkah:
	//   1. Ambil daftar template via client.Template.List()
	//   2. Pilih TemplateID yang sesuai
	//   3. Kirim OTP dengan menyertakan Template + Params
	//
	// Format Params mengikuti placeholder di template:
	//   {{1}} → Params[0], {{2}} → Params[1], dst.
	// ============================================================
	fmt.Println("Mengirim OTP (manual template)...")

	// (Opsional) Fetch template terlebih dahulu untuk mendapatkan TemplateID
	// templates, err := client.Template.List(ctx, msgly.TemplateListParams{Page: 1, PerPage: 10})
	// if err != nil { log.Fatal(err) }
	// templateID := templates.Data.Data[0].ID

	templateID := "uuid-template-id-kamu" // Ganti dengan template_id yang valid

	resp, err = client.Message.SendOTP(ctx, msgly.SendOTPRequest{
		XID: "otp_manual_001", // ID unik per pengiriman
		To:  "6281234567890",  // Nomor tujuan format internasional
		Template: &msgly.TemplatePayload{
			TemplateID: templateID,
			Params:     []string{"123456"}, // {{1}} akan diganti dengan '123456'
		},
	})
	if err != nil {
		log.Printf("[Manual] Error: %v\n", err)
	} else {
		fmt.Printf("[Manual] Berhasil! ID: %s, Status: %s\n", resp.Messages.ID, resp.Messages.Status)
	}
}
