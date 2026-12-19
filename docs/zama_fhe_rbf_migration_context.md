# Migration Context: RBF Tokenization Protocol $\rightarrow$ Zama FHE on BNB Smart Chain Testnet

## 1. Objective & Hackathon Target
* **Event:** BNB Chain Privacy Hackathon (HackQuest) — **Zama Confidential Onchain Finance Track**
* **Deadline:** January 15, 2027, 23:59 UTC (20:59 BRT)
* **Target Network:** BNB Smart Chain (BSC) Testnet (Chain ID: `97`)
* **Core Goal:** Migrate the existing public Revenue-Based Financing (`RBFPool`) protocol from public ERC-20 accounting (Base) to **Zama Protocol (fhEVM)** confidential computing on BSC Testnet.
* **Privacy Thesis:** In traditional on-chain RBF, daily merchant revenue deposits (`distributeRevenue`), individual investor principal commitments, and investor payout shares are publicly visible on block explorers. Competitors can scrape a startup's exact daily cash flow, and investors lose financial privacy. Using Zama FHE (`euint64`), all balances, revenue inflows, repayment caps, and yield distributions remain encrypted end-to-end on-chain while preserving deterministic smart contract enforcement.

---

## 2. Architecture Shift Overview

| Component | Legacy Implementation (Public Base) | Target Implementation (Zama FHE on BSC Testnet) |
| :--- | :--- | :--- |
| **Settlement Asset** | Standard public ERC-20 (`USDC`) | Zama Pre-deployed BSC Testnet **`USDCMock`** (public) wrapped into **`cUSDCMock`** (ERC-7984 Confidential Fungible Token) |
| **State Variables** | `uint256` plaintext balances, caps, and payouts | `euint64` encrypted handles for principal, 1.30x cap, remaining owed, and claimable yield |
| **External Inputs** | Plaintext `uint256 amount` | `externalEuint64 encryptedAmount` + `bytes inputProof` verified via `FHE.fromExternal(...)` |
| **Control Flow** | `require(...)` and `if/else` branching on amounts | Branchless encrypted arithmetic using `FHE.le`, `FHE.sub`, `FHE.min`, and `FHE.select(ebool, trueVal, falseVal)` |
| **Read / Visibility** | Public getter functions returning plaintext numbers | Programmable Access Control List (`FHE.allowThis`, `FHE.allow`) + client-side EIP-712 re-encryption via Zama Relayer/Gateway SDK |
| **Off-Chain Oracle (Go)** | Submits plaintext revenue amounts from Stripe webhook | Wraps `USDCMock` $\rightarrow$ `cUSDCMock` and submits encrypted revenue inflows + ZK input proof |

---

## 3. Smart Contract Migration Specifications (Foundry / Solidity)

### 3.1 Dependencies & Imports
* Install `@fhevm/solidity` (Zama Protocol Solidity library) and OpenZeppelin Confidential Contracts (`ERC7984` / `ConfidentialFungibleToken` interfaces) in the Foundry workspace.
* Configure `remappings.txt` for `@fhevm/solidity/` and `@openzeppelin/confidential-contracts/`.
* Inherit Zama's BSC Testnet network configuration contract (e.g., `ZamaConfig` / `SepoliaZamaFHEVMConfig` equivalent for BSC Testnet) so coprocessor and KMS addresses resolve automatically.

### 3.2 Encrypted Storage Layout (`ConfidentialRBFPool.sol`)
Replace plaintext mappings with encrypted `euint64` handles:
* `euint64 private _totalEncryptedPrincipal;`
* `euint64 private _totalEncryptedRepaid;`
* `uint64 public immutable REPAYMENT_MULTIPLIER_BPS = 13000;` (1.30x cap multiplier can remain public protocol parameter while principal/cap amounts stay encrypted)
* `struct InvestorPosition { euint64 principal; euint64 capAmount; euint64 claimedYield; bool exists; }`
* `mapping(address => InvestorPosition) private _positions;`

### 3.3 Core Function Transformation Rules
1. **`invest(externalEuint64 encryptedAmount, bytes calldata inputProof)`**
   * Convert external ciphertext: `euint64 amount = FHE.fromExternal(encryptedAmount, inputProof);`
   * Transfer confidential `cUSDCMock` from `msg.sender` to pool using `confidentialTransferFrom(msg.sender, address(this), amount)` (ensure `FHE.allowTransient(amount, address(cUSDC))` is granted beforehand).
   * Compute investor cap: `euint64 newCap = FHE.div(FHE.mul(amount, REPAYMENT_MULTIPLIER_BPS), 10000);`
   * Update state with `FHE.add` and refresh ACL permissions (`FHE.allowThis(...)` and `FHE.allow(..., msg.sender)`).
2. **`depositRevenue(externalEuint64 encryptedRevenue, bytes calldata inputProof)`** *(Called by Go Oracle / Merchant Treasury)*
   * Convert external ciphertext via `FHE.fromExternal`.
   * Pull `cUSDCMock` from merchant treasury into the pool.
   * Keep revenue split percentage (e.g., 10% of gross revenue) encrypted or compute `euint64 poolShare = FHE.div(FHE.mul(revenue, revenueShareBps), 10000);`.
   * Update `_totalEncryptedRepaid` and distribute pro-rata shares or update encrypted accumulator without ever decrypting on-chain.
3. **Branchless Cap Enforcement (`FHE.select`)**
   * **CRITICAL:** Never use `require(FHE.decrypt(...))` or `if` statements on `ebool`.
   * Compute remaining cap owed: `euint64 remainingCap = FHE.sub(pos.capAmount, pos.claimedYield);`
   * Check if allocation exceeds remaining cap: `ebool exceedsCap = FHE.gt(allocation, remainingCap);`
   * Clamp payout branchlessly: `euint64 actualPayout = FHE.select(exceedsCap, remainingCap, allocation);`
4. **ACL Permission Hygiene**
   * Every time an `euint64` storage variable is overwritten with a new ciphertext handle (e.g., `pos.principal = FHE.add(pos.principal, amount)`), the old ACL permissions do **not** carry over.
   * Always call `FHE.allowThis(newHandle)` and `FHE.allow(newHandle, userAddress)` immediately after every state mutation.

---

## 4. Off-Chain & Frontend Agent Tasks

### 4.1 Frontend (TypeScript / React / Wagmi / Viem)
* Integrate Zama's TypeScript Relayer/FHEVM SDK initialized for **BSC Testnet**.
* **Encryption Flow:** Before calling `invest()`, create an encrypted input buffer (`instance.createEncryptedInput(poolAddress, userAddress)`), add `uint64` deposit amount, generate `{ handles, inputProof }`, and pass them to the contract call.
* **Decryption Flow:** Implement EIP-712 user decryption signature flow so connected investors can decrypt their personal `principal`, `capAmount`, and `claimedYield` handles locally in the browser, while displaying `0x...` ciphertext handles or masked values (`••••••`) for third-party observers.
* **UX Helper:** Add a 1-click faucet/wrapper helper in the UI to wrap `USDCMock` $\rightarrow$ `cUSDCMock` on BSC Testnet so judges can test the full flow immediately.

### 4.2 Go Revenue Oracle (`oracle-daemon`)
* Update RPC target from Base Sepolia to **BSC Testnet**.
* Integrate Zama's encryption payload format (either via a lightweight Node/TS sidecar microservice using `@zama-fhe/relayer-sdk` called by the Go daemon, or direct HTTP relayer encryption endpoint) so the Go oracle encrypts daily Stripe revenue webhooks into `(externalEuint64, inputProof)` before broadcasting `depositRevenue`.

---

## 5. Mandatory Hackathon Deliverables Checklist (Due Jan 15, 2027)
- [ ] **Live BSC Testnet Contracts:** Deployed and verified `ConfidentialRBFPool` interacting with Zama's BSC Testnet protocol and `cUSDCMock` / `USDCMock`.
- [ ] **Foundry Test Suite:** Unit and integration tests simulating encrypted `invest`, `depositRevenue`, cap clamping via `FHE.select`, and ACL isolation (verifying unauthorized addresses cannot decrypt investor balances).
- [ ] **Hosted Frontend URL:** Publicly accessible web app connected to BSC Testnet with working client-side FHE encryption and EIP-712 balance decryption.
- [ ] **Architecture Documentation (`README.md`):** Clear explanation of encrypted vs. public state, ACL permission matrix (Borrower vs. Investor vs. Auditor), and why public ERC-20 breaks B2B revenue financing.
- [ ] **3-Minute Video Demo:** End-to-end walkthrough showing encrypted investment, encrypted revenue deposit, BscScan verification (proving amounts are hidden on-chain), and investor decryption.
- [ ] **Public X (Twitter) Post:** Thread tagging `@zama` and `@BNBCHAIN` with `#ZamaDeveloperProgram` linked in the HackQuest submission form.