# Zama FHE Confidential RBF Migration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Migrate `confidential-rbf` from public ERC-20 accounting to Zama Protocol (fhEVM) confidential computing on BNB Smart Chain Testnet (Chain ID `97`) across smart contracts, the Go revenue oracle, and the React/Wagmi frontend.

**Architecture:** `ConfidentialRBFPool` keeps `fundingGoal` and `REPAYMENT_MULTIPLIER_BPS` (`13000`) public while encrypting all investor principals, 1.30x caps, claimed/claimable yields, and daily revenue inflows as `euint64` handles on `cUSDCMock` (`ERC7984`), using branchless `FHE.select` arithmetic and strict `FHE.allowThis`/`FHE.allow` ACL hygiene. The Go oracle delegates ciphertext + ZK `inputProof` generation to a local Node/TS `@zama-fhe/relayer-sdk` sidecar, and the React frontend encrypts inputs and decrypts user balances via EIP-712 signatures.

**Tech Stack:** Solidity (`0.8.27`/`0.8.28`), Foundry, `@fhevm/solidity`, `@openzeppelin/confidential-contracts` (`ERC7984`), Go (`go-ethereum`), Node/TypeScript (`@zama-fhe/relayer-sdk`), React + Vite + Wagmi + Viem.

**Spec:** [2026-12-19-zama-fhe-migration-design.md](file:///wsl.localhost/Debian/home/danzo/projects/confidential-rbf/docs/superpowers/specs/2026-12-19-zama-fhe-migration-design.md)

## Global Constraints
- Target Network: BNB Smart Chain (BSC) Testnet (Chain ID `97`).
- Settlement Asset: Zama pre-deployed `USDCMock` wrapped into `cUSDCMock` (`ERC7984` Confidential Fungible Token).
- No plaintext decryption (`FHE.decrypt`) or `if`/`require` branching on encrypted values (`ebool`/`euint64`).
- Every state mutation that overwrites an `euint64` handle must immediately call `FHE.allowThis(newHandle)` and `FHE.allow(newHandle, authorizedAddress)`.
- No plaintext investment, revenue, or payout amounts in Solidity events or unencrypted oracle logs.
- `FHE.div(a, b)` only accepts a plaintext divisor `b`; `fundingGoal` is public (`uint64`) to enable pro-rata division.

## Review Focus
- **Overfunding in `invest()`:** Depositing more than `fundingGoal - _totalEncryptedPrincipal` must branchlessly clamp to `remainingGoal` without reverting or pulling excess `cUSDCMock`.
- **Cap overflow in `depositRevenue()`:** Revenue that exceeds an investor's `remainingCap` (`capAmount - claimedYield - claimableYield`) must clamp to `remainingCap` via `FHE.select`.
- **ACL isolation:** An unauthorized address (another investor, startup, or third party) attempting to read/decrypt an investor's `principal`, `capAmount`, `claimableYield`, or `claimedYield` must not have `FHE.allow` permission.
- **Unauthorized `depositRevenue()` caller:** Calling `depositRevenue()` from an address other than `startup` or `oracle` must revert.
- **Zero/post-completion `claimYield()`:** Calling `claimYield()` with zero `claimableYield` or after `Completed` must safely transfer `0` (or revert only on invalid state, never corrupt handles/ACLs).

---

### Task 1: FHEVM Foundry Setup & `ConfidentialRBFPool.sol`

**Files:**
- Modify: `solidity/rbf-contracts/foundry.toml`
- Create: `solidity/rbf-contracts/package.json`
- Create: `solidity/rbf-contracts/remappings.txt`
- Create: `solidity/rbf-contracts/src/ConfidentialRBFPool.sol`
- Test: `solidity/rbf-contracts/test/ConfidentialRBFPool.t.sol`

**Interfaces:**
- Consumes: `@fhevm/solidity/lib/FHE.sol`, `@fhevm/solidity/config/ZamaConfig.sol` (`ZamaBscConfig` / network config), `@openzeppelin/confidential-contracts/token/ERC7984/IERC7984.sol`
- Produces:
  - `ConfidentialRBFPool` constructor `(address _cUSDC, address _startup, address _oracle, address _platformAdmin, address _platformFeeRecipient, uint64 _fundingGoal, uint64 _revenueShareBps, uint64 _platformOriginationFeeBps, uint64 _platformServicingFeeBps)`
  - `invest(externalEuint64 encryptedAmount, bytes calldata inputProof) external`
  - `activatePool() external`
  - `depositRevenue(externalEuint64 encryptedRevenue, bytes calldata inputProof) external`
  - `claimYield() external`
  - `completePool() external`
  - `getMyPosition(address investor) external view returns (euint64 principal, euint64 capAmount, euint64 claimableYield, euint64 claimedYield)`
  - `getPoolTotals() external view returns (euint64 totalPrincipal, euint64 totalRepaid)`

- [ ] **Step 1: Install `@fhevm/solidity` and `@openzeppelin/confidential-contracts` in `solidity/rbf-contracts/`**

Run:
```bash
cd solidity/rbf-contracts
npm init -y && npm install @fhevm/solidity @openzeppelin/confidential-contracts
```
Update `remappings.txt` with `@fhevm/solidity/=node_modules/@fhevm/solidity/`, `@openzeppelin/confidential-contracts/=node_modules/@openzeppelin/confidential-contracts/`, `@openzeppelin/contracts/=lib/openzeppelin-contracts/contracts/`, `forge-std/=lib/forge-std/src/`.

- [ ] **Step 2: Write the failing test suite `solidity/rbf-contracts/test/ConfidentialRBFPool.t.sol`**

Include tests covering:
- `test_InvestAndClamping`: Two investors deposit (`invest`) including an overfunding attempt that clamps branchlessly to `remainingGoal`.
- `test_ActivatePoolAndOriginationFee`: `activatePool()` transfers `platformOriginationFeeBps` to `platformFeeRecipient` and `netStartupAllocation` to `startup`.
- `test_DepositRevenueAndCapClamping`: `depositRevenue()` computes `poolShare` from gross revenue, deducts `servicingFee`, distributes pro-rata across investors, and clamps at `1.30x` `capAmount` via `FHE.select`.
- `test_ClaimYieldAndZeroClaim`: Investor calls `claimYield()`, receives `cUSDCMock`, `claimableYield` resets to `0`, and a second `claimYield()` safely transfers `0`.
- `test_AclIsolationAndUnauthorizedDeposit`: Non-`startup`/`oracle` calling `depositRevenue()` reverts; third-party address lacks `FHE.allow` on investor handles while `startup`/`owner` can read `_totalEncryptedPrincipal` and `_totalEncryptedRepaid`.

- [ ] **Step 3: Run tests to verify they fail**

Run: `forge test --match-contract ConfidentialRBFPoolTest -vv`
Expected: FAIL because `ConfidentialRBFPool.sol` does not exist yet.

- [ ] **Step 4: Implement `ConfidentialRBFPool.sol`**

Implement `ConfidentialRBFPool` inheriting `ZamaBscConfig` (or active `@fhevm/solidity` BSC Testnet config), `Ownable`, and `ReentrancyGuard`. Use `FHE.fromExternal`, `FHE.allowTransient(..., address(cUSDC))`, `FHE.select` for branchless clamping, and refresh `FHE.allowThis` + `FHE.allow` on every modified `euint64` handle. Emit non-amount events (`Invested(address indexed investor)`, `PoolActivated()`, `RevenueDeposited(address indexed caller)`, `YieldClaimed(address indexed investor)`, `PoolCompleted()`).

- [ ] **Step 5: Run tests to verify they pass**

Run: `forge test --match-contract ConfidentialRBFPoolTest -vv`
Expected: PASS (all 5 test cases green).

- [ ] **Step 6: Commit**

```bash
git add solidity/rbf-contracts/
git commit -m "feat(contracts): add ConfidentialRBFPool with Zama FHE accounting and ACL tests"
```

---

### Task 2: `ConfidentialRBFPoolFactory.sol` & BSC Testnet Deploy Script

**Files:**
- Create: `solidity/rbf-contracts/src/ConfidentialRBFPoolFactory.sol`
- Create: `solidity/rbf-contracts/script/DeployConfidentialFactory.s.sol`
- Test: `solidity/rbf-contracts/test/ConfidentialRBFPoolFactory.t.sol`

**Interfaces:**
- Consumes: `ConfidentialRBFPool` constructor from Task 1
- Produces:
  - `ConfidentialRBFPoolFactory.createPool(address _startup, address _oracle, uint64 _fundingGoal, uint64 _revenueShareBps, uint64 _platformOriginationFeeBps, uint64 _platformServicingFeeBps) external returns (address poolAddress)`
  - `allPools() / totalPools() / startupPools(address)`

- [ ] **Step 1: Write failing test `solidity/rbf-contracts/test/ConfidentialRBFPoolFactory.t.sol`**

Assert `createPool(...)` deploys a `ConfidentialRBFPool` pointing to `cUSDCMock`, records it in `allPools` and `startupPools[startup]`, and emits `PoolCreated(poolAddress, startup, fundingGoal, revenueShareBps)`.

- [ ] **Step 2: Run test to verify it fails**

Run: `forge test --match-contract ConfidentialRBFPoolFactoryTest -vv`
Expected: FAIL.

- [ ] **Step 3: Implement `ConfidentialRBFPoolFactory.sol` and `DeployConfidentialFactory.s.sol`**

`DeployConfidentialFactory.s.sol` reads `CUSDC_MOCK_ADDRESS`, `PLATFORM_FEE_RECIPIENT`, and `PRIVATE_KEY` from env for BSC Testnet (`97`).

- [ ] **Step 4: Run tests to verify they pass**

Run: `forge test --match-contract ConfidentialRBFPoolFactoryTest -vv`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add solidity/rbf-contracts/src/ConfidentialRBFPoolFactory.sol solidity/rbf-contracts/script/DeployConfidentialFactory.s.sol solidity/rbf-contracts/test/ConfidentialRBFPoolFactory.t.sol
git commit -m "feat(contracts): add ConfidentialRBFPoolFactory and BSC Testnet deploy script"
```

---

### Task 3: Node/TS FHE Encryption Sidecar (`engine/fhe-sidecar/`)

**Files:**
- Create: `engine/fhe-sidecar/package.json`
- Create: `engine/fhe-sidecar/tsconfig.json`
- Create: `engine/fhe-sidecar/src/index.ts`

**Interfaces:**
- Produces: HTTP `POST http://127.0.0.1:8081/encrypt` accepting `{ contractAddress: string, userAddress: string, amount: string }` and returning `{ handle: string, inputProof: string }`; `GET /health` returning `{ ok: true }`.

- [ ] **Step 1: Initialize `engine/fhe-sidecar/` with `@zama-fhe/relayer-sdk` and `express` (or `hono`)**

Configure TypeScript build and `start` script on port `8081` (configurable via `SIDECAR_PORT`).

- [ ] **Step 2: Implement `POST /encrypt` and `GET /health` in `engine/fhe-sidecar/src/index.ts`**

Initialize `@zama-fhe/relayer-sdk` for BSC Testnet (`chainId: 97`), create encrypted input (`instance.createEncryptedInput(contractAddress, userAddress).add64(BigInt(amount)).encrypt()`), and return hex-encoded `handle` (`bytes32`) and `inputProof` (`bytes`).

- [ ] **Step 3: Verify build and health endpoint**

Run: `cd engine/fhe-sidecar && npm run build`
Expected: Clean TypeScript compilation with exit code 0.

- [ ] **Step 4: Commit**

```bash
git add engine/fhe-sidecar/
git commit -m "feat(engine): add Node/TS @zama-fhe/relayer-sdk encryption sidecar"
```

---

### Task 4: Go Revenue Oracle BSC Testnet & Sidecar Integration (`engine/`)

**Files:**
- Create: `engine/internal/chain/fhe_sidecar.go`
- Create: `engine/pkg/contracts/confidential_rbf_pool.go` (abigen or minimal ABI binding for `depositRevenue(bytes32,bytes)`)
- Modify: `engine/cmd/oracle/main.go`
- Create: `engine/.env.example`

**Interfaces:**
- Consumes: `POST http://127.0.0.1:8081/encrypt` from Task 3; `ConfidentialRBFPool.depositRevenue(bytes32,bytes)` ABI from Task 1.
- Produces: Go oracle daemon configured for BSC Testnet (`CHAIN_ID=97`) that encrypts gross Stripe revenue via the sidecar and broadcasts `depositRevenue`.

- [ ] **Step 1: Write failing Go unit test `engine/internal/chain/fhe_sidecar_test.go`**

Use `httptest.NewServer` mocking `POST /encrypt` to assert `EncryptUint64(ctx, poolAddr, oracleAddr, grossAmount)` parses `{ handle, inputProof }` into `[32]byte` and `[]byte`.

- [ ] **Step 2: Run Go test to verify it fails**

Run: `cd engine && go test ./internal/chain/...`
Expected: FAIL.

- [ ] **Step 3: Implement `fhe_sidecar.go`, ABI binding, and update `engine/cmd/oracle/main.go`**

Remove plaintext amount logging in `oracle/main.go`, call `EncryptUint64` with gross Stripe revenue (6-decimal units), and submit `depositRevenue(handle, inputProof)` to `ConfidentialRBFPool`. Add `engine/.env.example` with `RPC_URL` (BSC Testnet), `SIDECAR_URL`, `CUSDC_MOCK_ADDRESS`, `DEMO_POOL_ADDRESS`.

- [ ] **Step 4: Run Go tests and build**

Run: `cd engine && go test ./... && go build ./cmd/oracle`
Expected: PASS and clean binary build.

- [ ] **Step 5: Commit**

```bash
git add engine/
git commit -m "feat(engine): integrate BSC Testnet and FHE sidecar encryption in Go oracle"
```

---

### Task 5: Frontend BSC Testnet & Zama Relayer SDK Integration (`frontend/`)

**Files:**
- Modify: `frontend/package.json` (add `@zama-fhe/relayer-sdk`)
- Modify: `frontend/src/config/wagmi.ts` (switch to `bscTestnet`, Chain ID `97`)
- Modify: `frontend/src/config/contracts.ts` (add `ConfidentialRBFPool` & `cUSDCMock` / `USDCMock` ABIs and addresses)
- Create: `frontend/src/hooks/useFhevm.ts` (instance init, `encryptUint64`, EIP-712 `decryptHandles`)
- Modify: `frontend/src/components/InvestorView.tsx` (1-click `USDCMock` → `cUSDCMock` wrap helper, encrypted `invest`, EIP-712 decrypt button + `••••••` masked display)
- Modify: `frontend/src/components/StartupView.tsx` (encrypted `depositRevenue`, EIP-712 decrypt for pool totals)

**Interfaces:**
- Consumes: `ConfidentialRBFPool` ABI from Task 1, `ConfidentialRBFPoolFactory` ABI from Task 2.
- Produces: `useFhevm()` hook and BSC Testnet UI for wrapping, investing, revenue deposit, and EIP-712 balance decryption.

- [ ] **Step 1: Install `@zama-fhe/relayer-sdk` and update `wagmi.ts` for BSC Testnet (`97`)**

- [ ] **Step 2: Implement `frontend/src/hooks/useFhevm.ts` and update `contracts.ts`**

Expose `isReady`, `encryptAmount(contractAddress, userAddress, amount)`, and `decryptUserHandles(contractAddress, handles[])` using EIP-712 signature via Wagmi `signTypedDataAsync`.

- [ ] **Step 3: Update `InvestorView.tsx` and `StartupView.tsx`**

Add the 1-click `USDCMock` faucet/wrap helper, wire encrypted `invest()` and `depositRevenue()`, and display `••••••` (with handle tooltip) until the user clicks "Decrypt My Balances" and signs the EIP-712 request.

- [ ] **Step 4: Run TypeScript & Vite production build**

Run: `cd frontend && npm run build`
Expected: `tsc -b && vite build` succeeds with 0 errors.

- [ ] **Step 5: Commit**

```bash
git add frontend/
git commit -m "feat(frontend): integrate BSC Testnet, Zama relayer-sdk encryption, and EIP-712 decryption"
```

---

### Task 6: Architecture & ACL Matrix Documentation (`README.md`)

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Update `README.md` with Hackathon Architecture & ACL Matrix**

Include:
- Why public ERC-20 breaks B2B Revenue-Based Financing.
- Encrypted vs. Public State table (`fundingGoal`, `REPAYMENT_MULTIPLIER_BPS` public vs. `principal`, `capAmount`, `claimableYield`, `claimedYield`, `_totalEncryptedPrincipal`, `_totalEncryptedRepaid` encrypted).
- ACL Permission Matrix table (Investor vs. Startup/Borrower vs. Platform Admin/Auditor).
- Local setup & BSC Testnet deployment instructions for contracts, `fhe-sidecar` + Go oracle, and frontend.

- [ ] **Step 2: Commit**

```bash
git add README.md
git commit -m "docs: document Confidential RBF architecture, encrypted state, and ACL matrix"
```
