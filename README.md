# Confidential RBF

Privacy-preserving Revenue-Based Financing (RBF) protocol built with **Zama FHE (fhEVM)** and **ERC-7984 (`cUSDCMock`)** on **BNB Smart Chain (BSC) Testnet** (Chain ID `97`).

> Initialized from `web3-startups-accelerator` for the **BNB Chain Privacy Hackathon (HackQuest) — Zama Confidential Onchain Finance Track**.

---

## Why Public ERC-20 Breaks B2B Revenue Financing

In a traditional public ERC-20 RBF pool (`RBFPool.sol`), every capital commitment (`invest`), daily revenue sweep (`depositRoyalty`), and investor payout (`claimRoyalty`) settles in plaintext on-chain:

1. **Daily Cash-Flow Leakage:** When an oracle or borrower calls `depositRoyalty(grossRevenue)` on-chain, anyone watching a block explorer can reverse-engineer a startup's exact daily/monthly gross revenue (`amount / revenueShareBps`), customer seasonality, and burn runway.
2. **Investor & Cap Table Exposure:** Every lender's principal allocation, 1.30x return cap, and claimed yield are permanently public, exposing LP ticket sizes and fund strategy to competitors.
3. **Control-Flow Side Channels:** Naive conditional branches (`if (amount > remaining)`) on amounts leak threshold crossings even if storage is obfuscated.

### How Zama FHE Solves It on BSC Testnet (`97`)

`ConfidentialRBFPool` replaces plaintext ERC-20 transfers and storage with **Zama Protocol (`@fhevm/solidity`)** and **OpenZeppelin Confidential Contracts (`ERC7984`)**:

- **Encrypted Balances & Arithmetic (`euint64`):** Deposits (`invest`), gross revenue inflows (`depositRevenue`), servicing/origination fees, pro-rata yield credits, and claims (`claimYield`) are computed homomorphically on encrypted `euint64` handles (with `euint128` intermediates in `_mulDivBps` and pro-rata distribution to prevent `uint64` overflow).
- **Confidential Settlement (`cUSDCMock` / `IERC7984`):** Funds move exclusively via `cUSDC.confidentialTransferFrom` and `cUSDC.confidentialTransfer` after transient ACL grants (`FHE.allowTransient`), never exposing transfer amounts in logs or state.
- **Branchless Cap & Goal Clamping (`FHE.select`):**
  - `invest()` clamps `desiredDeposit` against `remainingGoal = max(0, fundingGoal - _totalEncryptedPrincipal)` using `FHE.ge`, `FHE.gt`, and `FHE.select`, so excess capital is never pulled and no branch reveals whether the pool cap was hit.
  - `depositRevenue()` clamps each investor's pro-rata share against `remainingCap = max(0, capAmount - (claimedYield + claimableYield))` via `FHE.select` and refunds unallocated excess/dust to `msg.sender`.
  - `claimYield()` always transfers `pos.claimableYield` (even when encrypted `0`), preventing transaction success/failure from leaking whether yield had accrued.
- **Amount-Free Events:** `Invested`, `PoolActivated`, `RevenueDeposited`, `YieldClaimed`, and `PoolCompleted` intentionally emit no numeric amounts.

> **Accounting Trade-off:** `fundingGoal` is stored as a plaintext `uint64` because `@fhevm/solidity`'s `FHE.div(a, b)` requires a plaintext divisor `b`. This enables synchronous, branchless pro-rata division (`netRoyalty * pos.principal / fundingGoal`) without async Gateway decryption callbacks.

---

## Encrypted vs. Public State

| State / Parameter | Visibility | Type | Purpose & Notes |
| --- | --- | --- | --- |
| `fundingGoal` | **Public** | `uint64` (immutable) | Target raise (6 decimals); plaintext divisor for `FHE.div` pro-rata yield math. |
| `REPAYMENT_MULTIPLIER_BPS` | **Public** | `uint64` (`13000`) | Fixed 1.30x investor repayment cap multiplier (`13000 / 10000`). |
| `revenueShareBps` | **Public** | `uint64` (immutable) | Share of gross revenue pulled by the pool on `depositRevenue` (e.g., `500` = 5%). |
| `platformOriginationFeeBps` | **Public** | `uint64` (immutable) | One-time fee deducted from `_totalEncryptedPrincipal` at `activatePool()`. |
| `platformServicingFeeBps` | **Public** | `uint64` (immutable) | Fee deducted from `pulledShare` on each `depositRevenue()` call. |
| `state` | **Public** | `PoolState` (`Funding`, `Active`, `Completed`) | Lifecycle state governing `invest`, `activatePool`, `depositRevenue`, and `completePool`. |
| `cUSDC` | **Public** | `IERC7984` (immutable) | Confidential wrapped USDC token (`cUSDCMock`) on BSC Testnet. |
| `_totalEncryptedPrincipal` | **Encrypted** | `euint64` | Total `cUSDCMock` committed by all investors; updated on `invest()`. |
| `_totalEncryptedRepaid` | **Encrypted** | `euint64` | Cumulative net royalty credited across investors; updated on `depositRevenue()`. |
| `pos.principal` | **Encrypted** | `euint64` | Individual investor's committed principal in `InvestorPosition`. |
| `pos.capAmount` | **Encrypted** | `euint64` | Individual investor's 1.30x repayment cap (`pos.principal * 13000 / 10000`). |
| `pos.claimableYield` | **Encrypted** | `euint64` | Unclaimed accrued yield ready for `claimYield()`. |
| `pos.claimedYield` | **Encrypted** | `euint64` | Cumulative yield already claimed by the investor. |

---

## ACL Permission Matrix

Every state update that produces a new `euint64` handle immediately refreshes `FHE.allowThis(newHandle)` and grants `FHE.allow(newHandle, account)` only to authorized participants. The frontend masks locked or unauthorized handles as `••••••` (with a `0x...` handle tooltip) and reveals plaintext values only after an **EIP-712 user decryption** signature verified by Zama's KMS/ACL.

| Role | `pos.principal`, `pos.capAmount`, `pos.claimableYield`, `pos.claimedYield` (Own) | Other Investors' Positions | `_totalEncryptedPrincipal` & `_totalEncryptedRepaid` (`getPoolTotals()`) | EIP-712 User Decryption Outcome |
| --- | --- | --- | --- | --- |
| **Investor** | `FHE.allow` on every update (`invest`, `depositRevenue`, `claimYield`) | No ACL access | No ACL access | Decrypts **only their own** position & `cUSDCMock` balance; other positions and pool totals remain `••••••`. |
| **Startup (Borrower)** | Only if also an investor (own position only) | No ACL access | `FHE.allow` via `_allowPoolTotals` (on init, `invest`, `depositRevenue`) | Decrypts aggregate `_totalEncryptedPrincipal` and `_totalEncryptedRepaid`; individual LP tickets remain `••••••`. |
| **Platform Admin / Auditor (`owner`)** | Only if also an investor (own position only) | No ACL access | `FHE.allow` via `_allowPoolTotals` (plus `_transferOwnership` backfill) | Decrypts aggregate pool totals to verify funding fill before `activatePool()` and cap completion before `completePool()`. |
| **Third-Party Observer** | No ACL access | No ACL access | No ACL access | Sees only opaque `bytes32` handles on-chain and `••••••` in the UI; KMS/ACL rejects EIP-712 decryption requests. |

> **Transient Token ACLs:** Before calling `cUSDC.confidentialTransferFrom(...)` or `cUSDC.confidentialTransfer(...)`, `ConfidentialRBFPool` grants `FHE.allowTransient(amountHandle, address(cUSDC))` for that transaction only, and `cUSDCMock` maintains persistent per-account ACLs on encrypted token balances.

---

## Repository Structure

- `solidity/rbf-contracts/` — Foundry contracts (`ConfidentialRBFPool.sol`, `ConfidentialRBFPoolFactory.sol`, legacy reference contracts), tests (`test/ConfidentialRBFPool*.t.sol`), and BSC Testnet deployment script (`script/DeployConfidentialFactory.s.sol`)
- `engine/fhe-sidecar/` — Node/TypeScript local HTTP service (`@zama-fhe/relayer-sdk/node`) exposing `POST /encrypt` and `GET /health` for the Go oracle
- `engine/` — Go revenue oracle daemon (`cmd/oracle`, `cmd/simulate_webhook`, `cmd/underwriter`)
- `frontend/` — React + TypeScript + Vite + Wagmi/Viem app configured for BSC Testnet (`97`) with `@zama-fhe/relayer-sdk/web`, EIP-712 user decryption, and a 1-click `USDCMock` → `cUSDCMock` wrapper
- `docs/zama_fhe_rbf_migration_context.md` — Zama FHE migration specification and hackathon deliverables checklist
- `docs/superpowers/specs/2026-12-19-zama-fhe-migration-design.md` — Architecture & migration design specification

---

## Local Setup & BSC Testnet Deployment

### 1. Smart Contracts (`solidity/rbf-contracts/`)

Install dependencies (`@fhevm/solidity` and `@openzeppelin/confidential-contracts`) and run the confidential pool & factory Foundry test suite:

```bash
cd solidity/rbf-contracts
npm install --legacy-peer-deps
forge test --match-contract ConfidentialRBF -vv
```

Deploy `ConfidentialRBFPoolFactory` to BSC Testnet (Chain ID `97`) using `DeployConfidentialFactoryScript`:

```bash
cd solidity/rbf-contracts
export PRIVATE_KEY=0x...
export CUSDC_MOCK_ADDRESS=0x...
# Optional: defaults to deployer address if omitted
export PLATFORM_FEE_RECIPIENT=0x...

forge script script/DeployConfidentialFactory.s.sol:DeployConfidentialFactoryScript \
  --rpc-url https://data-seed-prebsc-1-s1.binance.org:8545 \
  --broadcast
```

### 2. FHE Sidecar & Go Revenue Oracle (`engine/fhe-sidecar/` & `engine/`)

**Terminal 1 — Start the Node/TS FHE Encryption Sidecar** (listens on `http://127.0.0.1:8081` by default, targeting BSC Testnet `CHAIN_ID=97`):

```bash
cd engine/fhe-sidecar
npm install
npm run build
npm start
```

Optional sidecar environment variables: `SIDECAR_HOST`, `SIDECAR_PORT`, `CHAIN_ID`, `GATEWAY_CHAIN_ID`, `RPC_URL`, `RELAYER_URL`, `ACL_CONTRACT_ADDRESS`, `KMS_CONTRACT_ADDRESS`, `INPUT_VERIFIER_CONTRACT_ADDRESS`, `VERIFYING_CONTRACT_ADDRESS_DECRYPTION`, `VERIFYING_CONTRACT_ADDRESS_INPUT_VERIFICATION`.

**Terminal 2 — Configure, test, and run the Go Revenue Oracle:**

```bash
cd engine
cp .env.example .env
# Edit .env with RPC_URL, SIDECAR_URL, CUSDC_MOCK_ADDRESS, DEMO_POOL_ADDRESS, PRIVATE_KEY, STRIPE_WEBHOOK_SECRET, PORT
go test ./...
go run ./cmd/oracle
```

### 3. Frontend (`frontend/`)

Create `frontend/.env` with the BSC Testnet contract addresses and optional RPC/relayer overrides:

```env
VITE_BSC_TESTNET_RPC_URL=https://data-seed-prebsc-1-s1.binance.org:8545
VITE_RELAYER_URL=https://relayer.testnet.zama.org
VITE_FACTORY_ADDRESS=0x...
VITE_USDC_MOCK_ADDRESS=0x...
VITE_CUSDC_MOCK_ADDRESS=0x...
VITE_DEFAULT_POOL_ADDRESS=0x...
```

Build and run the development server:

```bash
cd frontend
npm install
npm run build
npm run dev
```
