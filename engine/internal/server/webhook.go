package server

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/webhook"
	"github.com/your-org/rbf-engine/internal/store"
)

type WebhookServer struct {
	endpointSecret string
	store          *store.MemoryStore
}

func NewWebhookServer(endpointSecret string, store *store.MemoryStore) *WebhookServer {
	return &WebhookServer{
		endpointSecret: endpointSecret,
		store:          store,
	}
}

func (ws *WebhookServer) HandleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Stripe-Signature")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	const MaxBodyBytes = int64(65536)
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Cannot read body", http.StatusBadRequest)
		return
	}

	sigHeader := r.Header.Get("Stripe-Signature")
	event, err := webhook.ConstructEventWithOptions(
		body,
		sigHeader,
		ws.endpointSecret,
		webhook.ConstructEventOptions{
			IgnoreAPIVersionMismatch: true,
		},
	)
	if err != nil {
		log.Printf("[Webhook] Signature verification error: %v", err)
		http.Error(w, "Bad signature", http.StatusBadRequest)
		return
	}

	switch event.Type {
	case "invoice.payment_succeeded":
		var invoice stripe.Invoice
		if err := json.Unmarshal(event.Data.Raw, &invoice); err != nil {
			log.Printf("[Webhook] Error parsing invoice JSON: %v", err)
			http.Error(w, "Parse error", http.StatusBadRequest)
			return
		}

		amountPaidCents := invoice.AmountPaid

		// 1. Check if invoice metadata specifies a pool address directly
		if invoice.Metadata != nil {
			for _, key := range []string{"pool_address", "poolAddress", "pool", "target_pool"} {
				if poolHex, ok := invoice.Metadata[key]; ok && common.IsHexAddress(poolHex) {
					poolAddr := common.HexToAddress(poolHex)
					ws.store.AddRevenueForPool(poolAddr, amountPaidCents)
					log.Printf("[Webhook] Recorded $%0.2f directly for pool %s (via metadata '%s')", float64(amountPaidCents)/100.0, poolAddr.Hex(), key)
					w.WriteHeader(http.StatusOK)
					return
				}
			}
		}

		// 2. Check if Customer ID is a hex address or mapped customer
		if invoice.Customer != nil {
			custID := invoice.Customer.ID
			if common.IsHexAddress(custID) {
				poolAddr := common.HexToAddress(custID)
				ws.store.AddRevenueForPool(poolAddr, amountPaidCents)
				log.Printf("[Webhook] Recorded $%0.2f for pool %s (via customer hex address)", float64(amountPaidCents)/100.0, poolAddr.Hex())
				w.WriteHeader(http.StatusOK)
				return
			}

			ok := ws.store.AddRevenue(custID, amountPaidCents)
			if ok {
				log.Printf("[Webhook] Recorded $%0.2f for Stripe Customer %s", float64(amountPaidCents)/100.0, custID)
			} else {
				log.Printf("[Webhook] Unrecognized Stripe Customer %s (no pool registered)", custID)
			}
		}

	default:
		// Acknowledge receipt for unhandled events
	}

	w.WriteHeader(http.StatusOK)
}
