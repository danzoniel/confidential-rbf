# Design Spec: Confidential RBF Migration to Zama FHE (BSC Testnet)

**Date:** 2026-12-19  
**Project:** `confidential-rbf` (migrated from `web3-startups-accelerator`)  
**Target:** BNB Chain Privacy Hackathon (HackQuest) — Zama Confidential Onchain Finance Track (Deadline: Jan 15, 2027)  
**Target Network:** BNB Smart Chain (BSC) Testnet (Chain ID `97`)

---

## 1. Intent & Why

In the legacy `RBFPool` implementation (public ERC-20 on Base/Anvil), every merchant revenue deposit (`depositRoyalty`), investor principal commitment (`invest`), and investor payout (`claimRoyalty`) is visible in plaintext on block explorers. Competitors can scrape a startup's exact daily cash flow, and investors lose financial privacy.

Migrating to **Zama Protocol (fhEVM)** on BSC Testnet keeps investor principals, 1.30x repayment caps, claimed/claimable yields, and daily revenue inflows encrypted end-to-end as `euint64` handles on-chain, while preserving deterministic smart contract enforcement.

---

## 2. Goals, Non-Goals, and Anti-Goals

### Goals
- **Smart Contracts (`solidity/rbf-contracts/`):** Implement `ConfidentialRBFPool.sol` and `ConfidentialRBFPoolFactory.sol` using `@fhevm/solidity` and OpenZeppelin Confidential Contracts (`ERC7984` / `cUSDCMock`), configured for BSC Testnet (`97`).
- **Foundry Test Suite:** Unit and integration tests covering encrypted `invest`, `depositRevenue`, branchless cap clamping via `FHE.select`, and ACL isolation (unauthorized addresses cannot decrypt investor balances).
- **Frontend (`frontend/`):** Connect Wagmi/Viem to BSC Testnet (`97`), integrate `@zama-fhe/relayer-sdk` for client-side `externalEuint64` + `inputProof` encryption, implement EIP-712 user decryption for personal balances (`principal`, `capAmount`, `claimedYield`, `claimableYield`), mask third-party values (`••••••` / `0x...` handles), and provide a 1-click `USDCMock` → `cUSDCMock` wrapper/faucet helper.
- **Go Revenue Oracle (`engine/`):** Target BSC Testnet (`97`) and integrate a lightweight Node/TS `@zama-fhe/relayer-sdk` sidecar (`engine/fhe-sidecar/`) called over localhost HTTP so daily Stripe revenue webhooks are wrapped into `cUSDCMock` and submitted as `(externalEuint64, inputProof)` to `depositRevenue`.
- **Documentation (`README.md`):** Document encrypted vs. public state, the ACL permission matrix (Borrower vs. Investor vs. Platform/Auditor), and why public ERC-20 breaks B2B revenue financing.

### Non-Goals
- Secondary-market transferable ERC-20 pool tokens (positions are non-transferable per-investor structs in `ConfidentialRBFPool`, avoiding encrypted token-transfer reward-debt complexity).
- Full asynchronous Gateway decryption for `totalFunded` on every state read (Option B).
- Mainnet deployment or production Stripe KYC.

### Anti-Goals
- **No plaintext decryption in control flow:** Never use `FHE.decrypt(...)` or `if`/`require` branching on encrypted amounts or `ebool`.
- **No stale ACLs:** Every state mutation that produces a new `euint64` handle must immediately call `FHE.allowThis(newHandle)` and `FHE.allow(newHandle, userAddress)`.
- **No plaintext amount leakage:** Events for `invest`, `depositRevenue`, and `claimYield` must not emit plaintext amounts.

---

## 3. Constraints

- **FHE Division:** `@fhevm/solidity`'s `FHE.div(a, b)` requires a **plaintext** divisor `b`. It cannot divide by an encrypted `totalFunded`.
- **64-bit Arithmetic:** Storage handles use `euint64` (6-decimal `cUSDCMock` fits up to $\approx 1.84 \times 10^{13}$ whole tokens). Intermediate `mul` operations before `FHE.div` must avoid `uint64` overflow.
- **BSC Testnet Pre-deployments:** Contracts must use Zama's BSC Testnet network config (`ZamaConfig` / coprocessor / KMS addresses) and `USDCMock` / `cUSDCMock` addresses.
- **Go SDK Gap:** Zama's `relayer-sdk` is TypeScript/JS; Go `go-ethereum` cannot generate FHE ciphertexts + ZK `inputProof` natively.

---

## 4. Approaches Considered

### Smart Contract Accounting
- **Option A (Selected) — Public `fundingGoal`, Encrypted Investor Positions & Revenue:**
  - `fundingGoal` and `REPAYMENT_MULTIPLIER_BPS` (`13000`) are public pool parameters.
  - Individual investor `principal`, `capAmount`, `claimedYield`, `claimableYield`, `_totalEncryptedPrincipal`, `_totalEncryptedRepaid`, and `depositRevenue` inflows are encrypted `euint64` handles.
  - **Pro-rata math:** Because `fundingGoal` is plaintext, each investor's share of a revenue deposit is computed branchlessly without encrypted division: `FHE.div(FHE.mul(netRevenue, pos.principal), fundingGoal)`.
  - **Trade-off:** The pool's overall target (`fundingGoal`) is public, while all individual commitments, daily revenue inflows, and payouts remain confidential.
- **Option B (Rejected) — Fully Encrypted `totalFunded` via Async Gateway Decryption:**
  - Adds multi-transaction async callback state machines and timeout edge cases without meaningful privacy gain over Option A.

### Go Oracle Encryption
- **Node/TS Encryption Sidecar (Selected):** A minimal Express/HTTP service in `engine/fhe-sidecar/` using `@zama-fhe/relayer-sdk` called by `engine/cmd/oracle` on `localhost`. Reuses the exact same SDK as the frontend.
- **Raw HTTP Relayer in Go (Rejected):** Fragile to maintain against Zama SDK proof-generation updates.

---

## 5. Architecture & Component Design

### 5.1 Smart Contracts (`solidity/rbf-contracts/`)
- **Streamlined Lifecycle (`Funding` → `Active` → `Completed`):** Legacy `DefaultPool.sol`, milestone tranches (`unlockTranche`/`withdrawUnlockedFunds`), and `deadline` refunds are intentionally dropped for v1 to keep the FHE contract surface clean and auditable.
- **`ConfidentialRBFPool.sol`:**
  - Public parameters: `cUSDCMock` (`ERC7984`), `startup`, `oracle`, `platformFeeRecipient`, `fundingGoal` (`uint64`), `REPAYMENT_MULTIPLIER_BPS = 13000`, `revenueShareBps`, `platformOriginationFeeBps`, `platformServicingFeeBps`, `PoolState` (`Funding`, `Active`, `Completed`).
  - Encrypted state:
    - `euint64 private _totalEncryptedPrincipal;`
    - `euint64 private _totalEncryptedRepaid;`
    - `struct InvestorPosition { euint64 principal; euint64 capAmount; euint64 claimableYield; euint64 claimedYield; bool exists; }`
    - `mapping(address => InvestorPosition) private _positions;`
    - `address[] private _investors;` (for pro-rata distribution on `depositRevenue`, bounded per pool).
  - Core functions:
    - `invest(externalEuint64 encryptedAmount, bytes calldata inputProof)`: Converts via `FHE.fromExternal`, computes `remainingGoal = FHE.sub(FHE.asEuint64(fundingGoal), _totalEncryptedPrincipal)` and clamps `actualDeposit = FHE.select(FHE.gt(amount, remainingGoal), remainingGoal, amount)` branchlessly so excess is never pulled. Grants `FHE.allowTransient(actualDeposit, address(cUSDC))`, calls `cUSDC.confidentialTransferFrom(msg.sender, address(this), actualDeposit)`, updates `pos.principal`, `pos.capAmount = FHE.div(FHE.mul(pos.principal, REPAYMENT_MULTIPLIER_BPS), 10000)`, `_totalEncryptedPrincipal`, and refreshes ACLs.
    - `activatePool()` *(onlyOwner)*: Transitions `Funding` → `Active` (admin verifies `_totalEncryptedPrincipal` off-chain via `FHE.allow`—no async Gateway callback). Deducts `platformOriginationFeeBps` (encrypted `FHE.div(FHE.mul(_totalEncryptedPrincipal, platformOriginationFeeBps), 10000)`) to `platformFeeRecipient` and transfers the remaining `netStartupAllocation` in `cUSDCMock` directly to `startup`.
    - `depositRevenue(externalEuint64 encryptedRevenue, bytes calldata inputProof)` *(restricted to `startup` or `oracle`)*: Takes **gross** merchant revenue, computes `poolShare = FHE.div(FHE.mul(revenue, revenueShareBps), 10000)`, pulls only `poolShare` in `cUSDCMock` from `msg.sender`, computes `servicingFee = FHE.div(FHE.mul(poolShare, platformServicingFeeBps), 10000)` and `netRoyalty = FHE.sub(poolShare, servicingFee)`, transfers `servicingFee` to `platformFeeRecipient`, and distributes `netRoyalty` pro-rata across `_investors` (`FHE.div(FHE.mul(netRoyalty, pos.principal), fundingGoal)`), clamped branchlessly by `remainingCap = FHE.sub(pos.capAmount, FHE.add(pos.claimedYield, pos.claimableYield))` using `FHE.gt` + `FHE.select`. Refreshes all modified ACLs.
    - `claimYield()`: Transfers `pos.claimableYield` in `cUSDCMock` to `msg.sender`, updates `pos.claimedYield`, zeroes `pos.claimableYield`, and refreshes ACLs.
    - `completePool()` *(onlyOwner)*: Transitions `Active` → `Completed` once all investor caps are repaid.
    - View getters returning encrypted handles (`getMyPosition(address)`, `getPoolTotals()`), readable only by addresses granted `FHE.allow`.
  - **ACL Permission Matrix:**
    - **Investor (`msg.sender`):** `FHE.allow` on their own `principal`, `capAmount`, `claimableYield`, `claimedYield` (never on other investors' positions).
    - **Startup (Borrower):** `FHE.allow` on `_totalEncryptedPrincipal` and `_totalEncryptedRepaid` (never on individual investor positions).
    - **Platform Admin / Auditor (`owner`):** `FHE.allow` on `_totalEncryptedPrincipal` and `_totalEncryptedRepaid` (never on individual investor positions).
- **`ConfidentialRBFPoolFactory.sol`:** Deploys `ConfidentialRBFPool` instances pointing to BSC Testnet `cUSDCMock`.

### 5.2 Go Revenue Oracle & Sidecar (`engine/`)
- Update `engine/.env.example` and `engine/internal/chain/` for BSC Testnet (`RPC_URL`, `CHAIN_ID=97`).
- Add `engine/fhe-sidecar/` (Node/TypeScript) exposing `POST /encrypt` taking `{ contractAddress, userAddress, amount }` and returning `{ handle, inputProof }`.
- Update `engine/cmd/oracle/main.go` to:
  1. Ensure sufficient `cUSDCMock` balance (wrapping `USDCMock` → `cUSDCMock` if needed).
  2. Call `http://127.0.0.1:8081/encrypt` to get `(externalEuint64, inputProof)`.
  3. Broadcast `depositRevenue(handle, inputProof)` to `ConfidentialRBFPool` on BSC Testnet.

### 5.3 Frontend (`frontend/`)
- Configure `wagmi.ts` for **BSC Testnet (Chain ID `97`)**.
- Add a Zama FHE hook/service using `@zama-fhe/relayer-sdk` initialized for BSC Testnet.
- **1-Click `USDCMock` → `cUSDCMock` Wrapper:** Helper button in the UI to mint/faucet `USDCMock` and wrap into `cUSDCMock` for testing.
- **Investor & Startup Views:**
  - Encrypt `invest` and `depositRevenue` inputs client-side (`createEncryptedInput`).
  - Implement EIP-712 user decryption signature flow so the connected investor can decrypt `principal`, `capAmount`, `claimableYield`, and `claimedYield` locally, while showing `••••••` or `0x...` handles when locked or viewed by others.

---

## 6. Left to the Builder

- Verify and pin exact `@fhevm/solidity`, `@openzeppelin/confidential-contracts`, and `@zama-fhe/relayer-sdk` versions compatible with BSC Testnet (`97`).
- Look up Zama's current BSC Testnet pre-deployed contract addresses (`USDCMock`, `cUSDCMock`, KMS/ACL/Coprocessor config).
- Choose `euint64` vs. `euint128` intermediate cast for `FHE.mul(netRevenue, pos.principal)` before `FHE.div(..., fundingGoal)` based on the installed `@fhevm/solidity` overloads.
- Decide exact `remappings.txt` / `foundry.toml` compiler version (`0.8.24`–`0.8.28`) required by `@fhevm/solidity`.
