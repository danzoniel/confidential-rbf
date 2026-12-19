package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/big"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/joho/godotenv"

	"github.com/your-org/rbf-engine/internal/chain"
	"github.com/your-org/rbf-engine/internal/server"
	"github.com/your-org/rbf-engine/internal/store"
	"github.com/your-org/rbf-engine/pkg/contracts"
)

const (
	defaultSidecarURL = "http://127.0.0.1:8081"
	usdcPerCent       = uint64(10000)
	erc7984MinimalABI = `[
		{"type":"function","name":"isOperator","inputs":[{"name":"holder","type":"address"},{"name":"spender","type":"address"}],"outputs":[{"name":"","type":"bool"}],"stateMutability":"view"},
		{"type":"function","name":"setOperator","inputs":[{"name":"operator","type":"address"},{"name":"until","type":"uint48"}],"outputs":[],"stateMutability":"nonpayable"}
	]`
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
	sidecarURL := os.Getenv("SIDECAR_URL")
	if sidecarURL == "" {
		sidecarURL = defaultSidecarURL
	}

	if rpcURL == "" || privateKey == "" || webhookSecret == "" {
		log.Fatal("Missing required environment variables: RPC_URL, PRIVATE_KEY, STRIPE_WEBHOOK_SECRET")
	}

	// 1. Initialize Blockchain Client & FHE Encryption Sidecar Client
	chainClient, err := chain.NewEngineChainClient(rpcURL, privateKey)
	if err != nil {
		log.Fatalf("Failed to initialize EVM client: %v", err)
	}
	log.Printf("Oracle initialized on Chain ID %s using address %s", chainClient.ChainID.String(), chainClient.From.Hex())

	sidecarClient := chain.NewSidecarClient(sidecarURL)
	log.Printf("FHE encryption sidecar configured at %s", sidecarURL)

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
			RoyaltyShareBps:   500,                                  // 5% royalty (computed on-chain)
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

	go runOracleLoop(ctx, ticker, cycleDuration, appStore, chainClient, sidecarClient)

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
	sidecar *chain.SidecarClient,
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

				grossCents, _, ok := s.ResetCycle(p.PoolAddress)
				if !ok || grossCents <= 0 {
					continue
				}

				grossUSDCAmount, err := centsToUSDCAtomic(grossCents)
				if err != nil {
					log.Printf("[Oracle] Skipping cycle for pool %s: %v", p.PoolAddress.Hex(), err)
					continue
				}

				log.Printf("[Oracle] Settling cycle for pool %s via encrypted depositRevenue", p.PoolAddress.Hex())

				if err := executeDepositRevenue(ctx, c, sidecar, p.PoolAddress, grossUSDCAmount); err != nil {
					log.Printf("[Oracle] Failed depositRevenue tx on pool %s: %v", p.PoolAddress.Hex(), err)
					// In production: re-queue or rollback pending balance
				}
			}
		}
	}
}

func centsToUSDCAtomic(cents int64) (uint64, error) {
	if cents <= 0 {
		return 0, fmt.Errorf("non-positive cents amount")
	}
	u := uint64(cents)
	if u > math.MaxUint64/usdcPerCent {
		return 0, fmt.Errorf("revenue amount overflows uint64")
	}
	return u * usdcPerCent, nil
}

func executeDepositRevenue(
	ctx context.Context,
	c *chain.EngineChainClient,
	sidecar *chain.SidecarClient,
	poolAddr common.Address,
	grossUSDCAmount uint64,
) error {
	pool, err := contracts.NewConfidentialRBFPool(poolAddr, c.Client)
	if err != nil {
		return err
	}

	// Verify the pool is active before encrypting or submitting transaction
	poolState, err := pool.State(&bind.CallOpts{Context: ctx})
	if err != nil {
		return err
	}
	if poolState != 1 { // PoolState.Active
		log.Printf("[Oracle] Skipping pool %s: not in Active state (state: %d)", poolAddr.Hex(), poolState)
		return nil
	}

	if err := ensureCUSDCApproval(ctx, c, pool, poolAddr); err != nil {
		return err
	}

	handle, inputProof, err := sidecar.EncryptUint64(ctx, poolAddr, c.From, grossUSDCAmount)
	if err != nil {
		return fmt.Errorf("failed to encrypt revenue via sidecar: %w", err)
	}

	auth, err := c.GetTransactor(ctx)
	if err != nil {
		return err
	}

	tx, err := pool.DepositRevenue(auth, handle, inputProof)
	if err != nil {
		return err
	}

	log.Printf("[Oracle] Submitted encrypted depositRevenue tx on pool %s (tx: %s, handle: 0x%x)", poolAddr.Hex(), tx.Hash().Hex(), handle)
	return nil
}

func ensureCUSDCApproval(
	ctx context.Context,
	c *chain.EngineChainClient,
	pool *contracts.ConfidentialRBFPool,
	poolAddr common.Address,
) error {
	cUSDCAddr, err := pool.CUSDC(&bind.CallOpts{Context: ctx})
	if err != nil {
		return fmt.Errorf("failed to fetch cUSDC address for pool %s: %w", poolAddr.Hex(), err)
	}
	if cUSDCAddr == (common.Address{}) {
		return fmt.Errorf("pool %s returned zero cUSDC address", poolAddr.Hex())
	}

	parsedABI, err := abi.JSON(strings.NewReader(erc7984MinimalABI))
	if err != nil {
		return fmt.Errorf("failed to parse ERC-7984 minimal ABI: %w", err)
	}

	cUSDC := bind.NewBoundContract(cUSDCAddr, parsedABI, c.Client, c.Client, c.Client)
	var out []interface{}
	if err := cUSDC.Call(&bind.CallOpts{Context: ctx}, &out, "isOperator", c.From, poolAddr); err != nil {
		return fmt.Errorf("failed to check cUSDC operator status for pool %s: %w", poolAddr.Hex(), err)
	}
	if len(out) == 0 {
		return fmt.Errorf("empty response checking cUSDC operator status for pool %s", poolAddr.Hex())
	}

	isOp := *abi.ConvertType(out[0], new(bool)).(*bool)
	if isOp {
		return nil
	}

	log.Printf("[Oracle] Authorizing pool %s as cUSDC operator...", poolAddr.Hex())
	approveAuth, err := c.GetTransactor(ctx)
	if err != nil {
		return err
	}
	maxUint48 := new(big.Int).SetUint64((1 << 48) - 1)
	txApprove, err := cUSDC.Transact(approveAuth, "setOperator", poolAddr, maxUint48)
	if err != nil {
		return fmt.Errorf("failed to set cUSDC operator for pool %s: %w", poolAddr.Hex(), err)
	}
	log.Printf("[Oracle] Submitted cUSDC setOperator tx (tx: %s). Waiting for confirmation...", txApprove.Hash().Hex())
	receipt, err := bind.WaitMined(ctx, c.Client, txApprove)
	if err != nil {
		return fmt.Errorf("failed waiting for setOperator tx: %w", err)
	}
	if receipt == nil || receipt.Status != types.ReceiptStatusSuccessful {
		return fmt.Errorf("setOperator tx %s reverted on-chain", txApprove.Hash().Hex())
	}
	return nil
}
