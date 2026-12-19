package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/joho/godotenv"

	"github.com/your-org/rbf-engine/internal/chain"
	"github.com/your-org/rbf-engine/internal/server"
	"github.com/your-org/rbf-engine/internal/store"
	"github.com/your-org/rbf-engine/pkg/contracts"
)

func main() {
	_ = godotenv.Load()

	rpcURL := os.Getenv("RPC_URL")
	privateKey := os.Getenv("PRIVATE_KEY")
	webhookSecret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	httpPort := os.Getenv("PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	if rpcURL == "" || privateKey == "" || webhookSecret == "" {
		log.Fatal("Missing required environment variables: RPC_URL, PRIVATE_KEY, STRIPE_WEBHOOK_SECRET")
	}

	// 1. Initialize Blockchain Client
	chainClient, err := chain.NewEngineChainClient(rpcURL, privateKey)
	if err != nil {
		log.Fatalf("Failed to initialize EVM client: %v", err)
	}
	log.Printf("Oracle initialized on Chain ID %s using address %s", chainClient.ChainID.String(), chainClient.From.Hex())

	// 2. Initialize In-Memory Store
	appStore := store.NewMemoryStore()

	// Example: Register an active pool for local testing
	demoPoolHex := os.Getenv("DEMO_POOL_ADDRESS")
	if demoPoolHex == "" {
		demoPoolHex = os.Getenv("DEFAULT_POOL_ADDRESS")
	}
	demoPoolAddr := common.HexToAddress(demoPoolHex)
	if demoPoolAddr != (common.Address{}) {
		appStore.RegisterPool(&store.PoolMetadata{
			PoolAddress:       demoPoolAddr,
			StripeCustomerID:  "cus_test123",
			RoyaltyShareBps:   500,                                  // 5% royalty
			LastSettledAt:     time.Now().Add(-31 * 24 * time.Hour), // Set as elapsed for immediate check
			PendingGrossCents: 0,
		})
		log.Printf("Registered target pool %s for customer cus_test123", demoPoolAddr.Hex())
	} else {
		log.Println("[Warning] No DEMO_POOL_ADDRESS or DEFAULT_POOL_ADDRESS configured in .env")
	}

	// 3. Launch Stripe Webhook Server
	webhookHandler := server.NewWebhookServer(webhookSecret, appStore)
	http.HandleFunc("/webhooks/stripe", webhookHandler.HandleStripeWebhook)

	srv := &http.Server{Addr: ":" + httpPort}
	go func() {
		log.Printf("Starting Stripe Webhook HTTP listener on :%s/webhooks/stripe", httpPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failure: %v", err)
		}
	}()

	// 4. Start Background Oracle Cycle Loop
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Allow overriding tick interval and cycle duration for fast local testing
	tickSec := 30
	if envTick := os.Getenv("ORACLE_TICK_SECONDS"); envTick != "" {
		if s, err := strconv.Atoi(envTick); err == nil && s > 0 {
			tickSec = s
		}
	}
	cycleDuration := 30 * 24 * time.Hour
	if envCycle := os.Getenv("ORACLE_CYCLE_SECONDS"); envCycle != "" {
		if s, err := strconv.Atoi(envCycle); err == nil && s > 0 {
			cycleDuration = time.Duration(s) * time.Second
		}
	}
	log.Printf("[Oracle] Checking cycle every %ds (Cycle duration threshold: %v)", tickSec, cycleDuration)

	ticker := time.NewTicker(time.Duration(tickSec) * time.Second)
	defer ticker.Stop()

	go runOracleLoop(ctx, ticker, cycleDuration, appStore, chainClient)

	// 5. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down Oracle daemon...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("Oracle stopped cleanly")
}

func runOracleLoop(
	ctx context.Context,
	ticker *time.Ticker,
	cycleDuration time.Duration,
	s *store.MemoryStore,
	c *chain.EngineChainClient,
) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pools := s.ListPools()
			for _, p := range pools {
				// Check if billing window has elapsed
				if time.Since(p.LastSettledAt) < cycleDuration {
					continue
				}

				grossCents, royaltyBps, ok := s.ResetCycle(p.PoolAddress)
				if !ok || grossCents <= 0 {
					continue
				}

				// Calculate royalty amount in USD cents
				// e.g. $10,000 revenue (1,000,000 cents) * 500 Bps / 10000 = $500 (50,000 cents)
				royaltyCents := (grossCents * int64(royaltyBps)) / 10000
				if royaltyCents <= 0 {
					continue
				}

				// Convert USD cents to USDC 6 decimals:
				// $1.00 = 100 cents = 1,000,000 atomic units
				// 1 cent = 10,000 atomic units
				usdcAmount := new(big.Int).Mul(big.NewInt(royaltyCents), big.NewInt(10000))

				log.Printf("[Oracle] Settling 30-day cycle for pool %s: Gross Revenue: $%0.2f | Royalty to push: %s USDC atomic units",
					p.PoolAddress.Hex(),
					float64(grossCents)/100.0,
					usdcAmount.String(),
				)

				if err := executeDepositRoyalty(ctx, c, p.PoolAddress, usdcAmount); err != nil {
					log.Printf("[Oracle] Failed depositRoyalty tx on pool %s: %v", p.PoolAddress.Hex(), err)
					// In production: re-queue or rollback pending balance
				}
			}
		}
	}
}

func executeDepositRoyalty(
	ctx context.Context,
	c *chain.EngineChainClient,
	poolAddr common.Address,
	amount *big.Int,
) error {
	pool, err := contracts.NewRBFPool(poolAddr, c.Client)
	if err != nil {
		return err
	}

	// Verify the pool is active before submitting transaction
	poolState, err := pool.State(nil)
	if err != nil {
		return err
	}
	if poolState != 1 { // PoolState.Active
		log.Printf("[Oracle] Skipping pool %s: not in Active state (state: %d)", poolAddr.Hex(), poolState)
		return nil
	}

	// Ensure Oracle has approved the payment token for this pool
	paymentTokenAddr, err := pool.PaymentToken(nil)
	if err != nil {
		return fmt.Errorf("failed to fetch payment token for pool %s: %w", poolAddr.Hex(), err)
	}

	tokenContract, err := contracts.NewRBFPool(paymentTokenAddr, c.Client)
	if err != nil {
		return fmt.Errorf("failed to bind payment token %s: %w", paymentTokenAddr.Hex(), err)
	}

	allowance, err := tokenContract.Allowance(nil, c.From, poolAddr)
	if err != nil {
		return fmt.Errorf("failed to read allowance for pool %s: %w", poolAddr.Hex(), err)
	}

	if allowance.Cmp(amount) < 0 {
		log.Printf("[Oracle] Approving payment token for pool %s (current allowance: %s, needed: %s)...", poolAddr.Hex(), allowance.String(), amount.String())
		approveAuth, err := c.GetTransactor(ctx)
		if err != nil {
			return err
		}
		maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
		txApprove, err := tokenContract.Approve(approveAuth, poolAddr, maxUint256)
		if err != nil {
			return fmt.Errorf("failed to approve payment token for pool %s: %w", poolAddr.Hex(), err)
		}
		log.Printf("[Oracle] Approved payment token (tx: %s). Waiting for confirmation...", txApprove.Hash().Hex())
		if _, err = bind.WaitMined(ctx, c.Client, txApprove); err != nil {
			return fmt.Errorf("failed waiting for approve tx: %w", err)
		}
	}

	auth, err := c.GetTransactor(ctx)
	if err != nil {
		return err
	}

	tx, err := pool.DepositRoyalty(auth, amount)
	if err != nil {
		return err
	}

	log.Printf("[Oracle] Submitted depositRoyalty tx: %s", tx.Hash().Hex())
	return nil
}
