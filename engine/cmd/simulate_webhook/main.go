package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	secret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if secret == "" {
		secret = "whsec_test_secret_for_local_testing"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	customerID := "cus_test123"
	amountCents := int64(2000000) // $20,000 revenue -> 5% royalty is $1,000 = 1,000,000,000 atomic USDC units

	if len(os.Args) > 1 {
		customerID = os.Args[1]
	}
	if len(os.Args) > 2 {
		if val, err := strconv.ParseInt(os.Args[2], 10, 64); err == nil {
			amountCents = val
		}
	}

	now := time.Now().Unix()
	payload := fmt.Sprintf(`{
  "id": "evt_test_%d",
  "object": "event",
  "api_version": "2024-04-10",
  "type": "invoice.payment_succeeded",
  "created": %d,
  "data": {
    "object": {
      "id": "in_test_%d",
      "object": "invoice",
      "amount_paid": %d,
      "currency": "usd",
      "customer": "%s",
      "status": "paid"
    }
  }
}`, now, now, now, amountCents, customerID)

	// Compute Stripe HMAC-SHA256 signature
	signedPayload := fmt.Sprintf("%d.%s", now, payload)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signedPayload))
	signature := hex.EncodeToString(mac.Sum(nil))

	sigHeader := fmt.Sprintf("t=%d,v1=%s", now, signature)
	url := fmt.Sprintf("http://localhost:%s/webhooks/stripe", port)

	log.Printf("Simulating Stripe Webhook: %s", url)
	log.Printf("Customer: %s | Revenue: $%0.2f", customerID, float64(amountCents)/100.0)

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(payload))
	if err != nil {
		log.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Stripe-Signature", sigHeader)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Failed to send webhook request to %s: %v (Is the Oracle daemon running?)", url, err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("Response Status: %s", resp.Status)
	if resp.StatusCode == http.StatusOK {
		log.Println("SUCCESS! Stripe webhook received and accepted by Oracle.")
	} else {
		log.Printf("Server responded with error: %s", string(body))
	}
}
