# Msgly Go SDK

Msgly Go SDK is an official Go client for interacting with the Msgly API. It provides a simple and thread-safe way to authenticate and send messages (Single, OTP) using Go 1.18+.

## Features
- Fully supported standard library approach (no third-party dependencies required).
- Context support for all methods.
- Thread-safe token refresh mechanism with auto-renew capabilities before expiry.
- Easily configurable `BaseURL` and custom `http.Client`.

## Installation

You can install the SDK using the standard `go get` command:

```bash
go get github.com/msgly/sdk-go
```

## Usage Example

```go
package main

import (
	"context"
	"fmt"
	"log"

	msgly "github.com/msgly/sdk-go"
)

func main() {
	client := msgly.New(msgly.Config{
		BaseURL:      "https://api.msgly.id",
		ClientID:     "your-client-id",
		ClientSecret: "your-client-secret",
	})

	ctx := context.Background()
	
	// Example 1: Sending an OTP
	resp, err := client.Message.SendOTP(ctx, msgly.SendOTPRequest{
		XID:  "otp_001",
		To:   "6281234567890",
		Code: "123456",
	})
	
	if err != nil {
		log.Fatalf("Failed to send OTP: %v", err)
	}

	fmt.Printf("Message ID: %s, Status: %s\n", resp.Messages.ID, resp.Messages.Status)

	// Example 2: Fetching Templates
	templates, err := client.Template.List(ctx, msgly.TemplateListParams{Page: 1, PerPage: 10})
	if err != nil {
		log.Fatalf("Failed to fetch templates: %v", err)
	}
	fmt.Printf("Fetched %d templates\n", len(templates.Data.Data))

	if len(templates.Data.Data) > 0 {
		template, err := client.Template.GetByID(ctx, templates.Data.Data[0].ID)
		if err != nil {
			log.Fatalf("Failed to fetch template by ID: %v", err)
		}
		fmt.Printf("Template Name: %s\n", template.Data.Name)
	}
}
```

## How to Publish to pkg.go.dev

To make this package available on `pkg.go.dev`, follow these steps:

1. **Commit and Push to GitHub**:
   Ensure your code is pushed to the `github.com/msgly/sdk-go` repository.
   ```bash
   git init
   git add .
   git commit -m "Initial release of msgly sdk-go"
   git branch -M main
   git remote add origin https://github.com/msgly/sdk-go.git
   git push -u origin main
   ```

2. **Create a Git Tag (Semantic Versioning)**:
   Create a new release tag like `v1.0.0` and push it to GitHub.
   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

3. **Fetch the Package via GOPROXY**:
   To index your package on `pkg.go.dev`, you can fetch it using the `GOPROXY` protocol or request it via `go list`.
   ```bash
   GOPROXY=https://proxy.golang.org GO111MODULE=on go list -m github.com/msgly/sdk-go@v1.0.0
   ```
   
Alternatively, you can just visit `https://pkg.go.dev/github.com/msgly/sdk-go` in your browser. The site will automatically fetch and index the latest version.
