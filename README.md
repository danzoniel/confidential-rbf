# Confidential RBF

Privacy-preserving Revenue-Based Financing (RBF) protocol built with **Zama FHE (fhEVM)** on **BNB Smart Chain (BSC) Testnet** (Chain ID `97`).

> Initialized from `web3-startups-accelerator` as the base monorepo for the **BNB Chain Privacy Hackathon (HackQuest) — Zama Confidential Onchain Finance Track**.

## Repository Structure

- `solidity/rbf-contracts/` — Foundry smart contracts (`RBFPool`, `RBFPoolFactory`, `DefaultPool`, migrating to `ConfidentialRBFPool` with `@fhevm/solidity` and `ERC7984` `cUSDCMock`)
- `engine/` — Go revenue oracle daemon (`cmd/oracle`, `cmd/simulate_webhook`, `cmd/underwriter`)
- `frontend/` — React + TypeScript + Vite + Wagmi/Viem web application
- `docs/zama_fhe_rbf_migration_context.md` — Zama FHE migration specification and hackathon deliverables checklist
