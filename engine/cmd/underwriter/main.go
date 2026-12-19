package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/your-org/rbf-engine/internal/stripe"
)

func main() {
	_ = godotenv.Load()

	stripeKey := os.Getenv("STRIPE_RESTRICTED_KEY")
	if stripeKey == "" {
		log.Fatal("STRIPE_RESTRICTED_KEY environment variable is required")
	}

	collector := stripe.NewMetricsCollector(stripeKey)
	report, err := collector.AuditStartup(context.Background())
	if err != nil {
		log.Fatalf("Audit failed: %v", err)
	}

	fmt.Println("=== Underwriting Report ===")
	fmt.Printf("Normalized MRR:         $%.2f\n", report.CurrentMRR)
	fmt.Printf("30-Day Gross Invoiced:  $%.2f\n", report.GrossRevenue30d)
	fmt.Printf("Monthly Churn Rate:     %.2f%%\n", report.MonthlyChurnRate*100)
	fmt.Printf("Status:                 Approved: %t (Reason: %s)\n", report.Approved, report.RejectionReason)
	if report.Approved {
		fmt.Printf("Suggested Raise (USDC): %d (atomic units)\n", report.SuggestedMaxCap)
	}
}
