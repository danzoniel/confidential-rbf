package stripe

import (
	"context"
	"math"
	"time"

	"github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/client"
)

type UnderwritingReport struct {
	CurrentMRR       float64
	GrossRevenue30d  float64
	MonthlyChurnRate float64
	SuggestedMaxCap  uint64
	Approved         bool
	RejectionReason  string
}

type MetricsCollector struct {
	sc *client.API
}

func NewMetricsCollector(apikey string) *MetricsCollector {
	return &MetricsCollector{
		sc: client.New(apikey, nil),
	}
}

func (m *MetricsCollector) AuditStartup(ctx context.Context) (*UnderwritingReport, error) {
	now := time.Now()
	thirtyDaysAgo := now.AddDate(0, 0, -30).Unix()

	subParams := &stripe.SubscriptionListParams{
		Status: stripe.String(string(stripe.SubscriptionStatusActive)),
	}
	subIter := m.sc.Subscriptions.List(subParams)

	var mrrCents int64
	var activeCount int

	for subIter.Next() {
		sub := subIter.Subscription()
		activeCount++
		for _, item := range sub.Items.Data {
			plan := item.Plan
			if plan == nil {
				continue
			}
			amount := plan.Amount * item.Quantity
			switch plan.Interval {
			case stripe.PlanIntervalMonth:
				mrrCents += amount / plan.IntervalCount
			case stripe.PlanIntervalYear:
				mrrCents += amount / (12 * plan.IntervalCount)
			case stripe.PlanIntervalWeek:
				mrrCents += (amount * 52) / (12 * plan.IntervalCount)
			}
		}

	}

	if err := subIter.Err(); err != nil {
		return nil, err
	}

	invoiceParams := &stripe.InvoiceListParams{
		CreatedRange: &stripe.RangeQueryParams{
			GreaterThanOrEqual: thirtyDaysAgo,
		},
		Status: stripe.String(string(stripe.InvoiceStatusPaid)),
	}
	invIter := m.sc.Invoices.List(invoiceParams)

	var grossRevenueCents int64
	for invIter.Next() {
		inv := invIter.Invoice()
		grossRevenueCents += inv.AmountPaid
	}
	if err := invIter.Err(); err != nil {
		return nil, err
	}

	canceledParams := &stripe.SubscriptionListParams{
		Status: stripe.String(string(stripe.SubscriptionStatusCanceled)),
		CurrentPeriodEndRange: &stripe.RangeQueryParams{
			GreaterThanOrEqual: thirtyDaysAgo,
		},
	}
	canceledIter := m.sc.Subscriptions.List(canceledParams)
	var canceledCount int
	for canceledIter.Next() {
		canceledCount++
	}

	totalBase := activeCount + canceledCount
	var churnRate float64
	if totalBase > 0 {
		churnRate = float64(canceledCount) / float64(totalBase)
	}

	currentMRR := float64(mrrCents) / 100.0
	gross30d := float64(grossRevenueCents) / 100.0

	report := &UnderwritingReport{
		CurrentMRR:       currentMRR,
		GrossRevenue30d:  gross30d,
		MonthlyChurnRate: churnRate,
	}

	if churnRate > 0.08 {
		report.Approved = false
		report.RejectionReason = "Monthly churn rate exceeds '8%' threshold"
		return report, nil
	}

	if currentMRR < 5000.0 {
		report.Approved = false
		report.RejectionReason = "MRR must be at least $5,000"
	}

	maxRaiseUSD := math.Min(currentMRR*3.0, 250000.0)
	report.Approved = true
	report.SuggestedMaxCap = uint64(maxRaiseUSD * 1e6)

	return report, nil

}
