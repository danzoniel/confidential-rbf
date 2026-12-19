// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {FHE, ebool, euint64, euint128, externalEuint64} from "@fhevm/solidity/lib/FHE.sol";
import {ZamaBscConfig} from "@fhevm/solidity/config/ZamaConfig.sol";
import {IERC7984} from "@openzeppelin/confidential-contracts/interfaces/IERC7984.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

/**
 * @title ConfidentialRBFPool
 * @notice Revenue-Based Financing pool powered by Zama fhEVM and ERC-7984 (cUSDCMock)
 *         for BNB Smart Chain (BSC) Testnet (Chain ID 97).
 * @dev    `fundingGoal` and fee/share BPS parameters are public to allow plaintext divisors
 *         in `FHE.div`, while investor principals, 1.30x caps, yields, revenue inflows,
 *         and pool totals remain encrypted as `euint64` handles.
 */
contract ConfidentialRBFPool is ZamaBscConfig, Ownable, ReentrancyGuard {
    enum PoolState {
        Funding,
        Active,
        Completed
    }

    struct InvestorPosition {
        euint64 principal;
        euint64 capAmount;
        euint64 claimableYield;
        euint64 claimedYield;
        bool exists;
    }

    uint64 public constant REPAYMENT_MULTIPLIER_BPS = 13000; // 1.30x cap
    uint64 public constant BPS_DENOMINATOR = 10000;
    uint256 public constant MAX_INVESTORS = 100;

    IERC7984 public immutable cUSDC;
    address public immutable startup;
    address public immutable oracle;
    address public immutable platformFeeRecipient;

    uint64 public immutable fundingGoal;
    uint64 public immutable revenueShareBps;
    uint64 public immutable platformOriginationFeeBps;
    uint64 public immutable platformServicingFeeBps;

    PoolState public state;

    euint64 private _totalEncryptedPrincipal;
    euint64 private _totalEncryptedRepaid;

    mapping(address => InvestorPosition) private _positions;
    address[] private _investors;

    // Events intentionally omit all investment, revenue, and payout amounts.
    event Invested(address indexed investor);
    event PoolActivated();
    event RevenueDeposited(address indexed depositor);
    event YieldClaimed(address indexed investor);
    event PoolCompleted();

    constructor(
        address _cUSDC,
        address _startup,
        address _oracle,
        address _platformAdmin,
        address _platformFeeRecipient,
        uint64 _fundingGoal,
        uint64 _revenueShareBps,
        uint64 _platformOriginationFeeBps,
        uint64 _platformServicingFeeBps
    ) Ownable(_platformAdmin) {
        require(_cUSDC != address(0), "Invalid cUSDC");
        require(_startup != address(0), "Invalid startup");
        require(_oracle != address(0), "Invalid oracle");
        require(_platformFeeRecipient != address(0), "Invalid fee recipient");
        require(_fundingGoal > 0, "Invalid funding goal");
        require(_revenueShareBps > 0 && _revenueShareBps <= BPS_DENOMINATOR, "Invalid revenue share");
        require(_platformOriginationFeeBps < BPS_DENOMINATOR, "Invalid origination fee");
        require(_platformServicingFeeBps < BPS_DENOMINATOR, "Invalid servicing fee");

        cUSDC = IERC7984(_cUSDC);
        startup = _startup;
        oracle = _oracle;
        platformFeeRecipient = _platformFeeRecipient;

        fundingGoal = _fundingGoal;
        revenueShareBps = _revenueShareBps;
        platformOriginationFeeBps = _platformOriginationFeeBps;
        platformServicingFeeBps = _platformServicingFeeBps;

        state = PoolState.Funding;

        _totalEncryptedPrincipal = FHE.asEuint64(0);
        _allowPoolTotals(_totalEncryptedPrincipal);

        _totalEncryptedRepaid = FHE.asEuint64(0);
        _allowPoolTotals(_totalEncryptedRepaid);
    }

    /**
     * @notice Invest an encrypted amount of cUSDC into the pool while in `Funding` state.
     * @dev    Branchlessly clamps deposit to `fundingGoal - _totalEncryptedPrincipal` so
     *         excess funds are never pulled from the investor.
     */
    function invest(externalEuint64 encryptedAmount, bytes calldata inputProof) external nonReentrant {
        require(state == PoolState.Funding, "Pool not in funding");

        euint64 amount = FHE.fromExternal(encryptedAmount, inputProof);
        euint64 goalEnc = FHE.asEuint64(fundingGoal);

        // Compute remainingGoal = max(0, fundingGoal - _totalEncryptedPrincipal) branchlessly.
        ebool goalReached = FHE.ge(_totalEncryptedPrincipal, goalEnc);
        euint64 remainingGoal = FHE.select(goalReached, FHE.asEuint64(0), FHE.sub(goalEnc, _totalEncryptedPrincipal));
        euint64 desiredDeposit = FHE.select(FHE.gt(amount, remainingGoal), remainingGoal, amount);

        // Use the actual transferred amount returned by ERC-7984 (0 if caller balance is insufficient).
        FHE.allowTransient(desiredDeposit, address(cUSDC));
        euint64 actualDeposit = cUSDC.confidentialTransferFrom(msg.sender, address(this), desiredDeposit);

        InvestorPosition storage pos = _positions[msg.sender];
        if (!pos.exists) {
            require(_investors.length < MAX_INVESTORS, "Max investors reached");
            pos.exists = true;
            pos.principal = FHE.asEuint64(0);
            pos.capAmount = FHE.asEuint64(0);
            euint64 zeroClaimable = FHE.asEuint64(0);
            euint64 zeroClaimed = FHE.asEuint64(0);
            pos.claimableYield = zeroClaimable;
            pos.claimedYield = zeroClaimed;
            _allowInvestorHandle(zeroClaimable, msg.sender);
            _allowInvestorHandle(zeroClaimed, msg.sender);
            _investors.push(msg.sender);
        }

        euint64 newPrincipal = FHE.add(pos.principal, actualDeposit);
        pos.principal = newPrincipal;
        _allowInvestorHandle(newPrincipal, msg.sender);

        // Overflow-safe 1.30x cap using euint128 intermediate.
        euint64 newCap = _mulDivBps(newPrincipal, REPAYMENT_MULTIPLIER_BPS);
        pos.capAmount = newCap;
        _allowInvestorHandle(newCap, msg.sender);

        euint64 newTotalPrincipal = FHE.add(_totalEncryptedPrincipal, actualDeposit);
        _totalEncryptedPrincipal = newTotalPrincipal;
        _allowPoolTotals(newTotalPrincipal);

        emit Invested(msg.sender);
    }

    /**
     * @notice Transitions `Funding` -> `Active`, sends the origination fee to
     *         `platformFeeRecipient`, and transfers the net allocation to `startup`.
     */
    function activatePool() external onlyOwner nonReentrant {
        require(state == PoolState.Funding, "Pool not in funding");
        state = PoolState.Active;

        euint64 totalPrincipal = _totalEncryptedPrincipal;
        euint64 originationFee = FHE.asEuint64(0);

        if (platformOriginationFeeBps > 0) {
            originationFee = _mulDivBps(totalPrincipal, platformOriginationFeeBps);
            FHE.allowTransient(originationFee, address(cUSDC));
            cUSDC.confidentialTransfer(platformFeeRecipient, originationFee);
        }

        euint64 netStartupAllocation = FHE.sub(totalPrincipal, originationFee);
        FHE.allowTransient(netStartupAllocation, address(cUSDC));
        cUSDC.confidentialTransfer(startup, netStartupAllocation);

        emit PoolActivated();
    }

    /**
     * @notice Deposits encrypted gross merchant revenue, pulls only the revenue-share slice,
     *         deducts the servicing fee, and distributes `netRoyalty` pro-rata across investors
     *         clamped branchlessly by each investor's remaining repayment cap.
     * @dev    Any unallocated `netRoyalty` above investors' remaining caps (plus integer
     *         division dust) is refunded to `msg.sender` so funds are never trapped.
     */
    function depositRevenue(externalEuint64 encryptedRevenue, bytes calldata inputProof) external nonReentrant {
        require(state == PoolState.Active, "Pool not active");
        require(msg.sender == startup || msg.sender == oracle, "Unauthorized depositor");

        euint64 grossRevenue = FHE.fromExternal(encryptedRevenue, inputProof);
        euint64 poolShare = _mulDivBps(grossRevenue, revenueShareBps);

        FHE.allowTransient(poolShare, address(cUSDC));
        euint64 pulledShare = cUSDC.confidentialTransferFrom(msg.sender, address(this), poolShare);

        euint64 servicingFee = FHE.asEuint64(0);
        if (platformServicingFeeBps > 0) {
            servicingFee = _mulDivBps(pulledShare, platformServicingFeeBps);
            FHE.allowTransient(servicingFee, address(cUSDC));
            cUSDC.confidentialTransfer(platformFeeRecipient, servicingFee);
        }

        euint64 netRoyalty = FHE.sub(pulledShare, servicingFee);
        euint128 netRoyaltyWide = FHE.asEuint128(netRoyalty);
        uint128 goalWide = uint128(fundingGoal);

        euint64 distributedThisRound = FHE.asEuint64(0);
        uint256 numInvestors = _investors.length;

        for (uint256 i = 0; i < numInvestors; i++) {
            address investor = _investors[i];
            InvestorPosition storage pos = _positions[investor];

            // Overflow-safe pro-rata share: netRoyalty * pos.principal / fundingGoal.
            euint64 proRataShare = FHE.asEuint64(
                FHE.div(FHE.mul(netRoyaltyWide, FHE.asEuint128(pos.principal)), goalWide)
            );

            // Remaining cap: max(0, capAmount - (claimedYield + claimableYield)).
            euint64 totalCredited = FHE.add(pos.claimedYield, pos.claimableYield);
            ebool capReached = FHE.ge(totalCredited, pos.capAmount);
            euint64 remainingCap = FHE.select(capReached, FHE.asEuint64(0), FHE.sub(pos.capAmount, totalCredited));

            euint64 actualCredit = FHE.select(FHE.gt(proRataShare, remainingCap), remainingCap, proRataShare);

            euint64 newClaimable = FHE.add(pos.claimableYield, actualCredit);
            pos.claimableYield = newClaimable;
            _allowInvestorHandle(newClaimable, investor);

            distributedThisRound = FHE.add(distributedThisRound, actualCredit);
        }

        euint64 newTotalRepaid = FHE.add(_totalEncryptedRepaid, distributedThisRound);
        _totalEncryptedRepaid = newTotalRepaid;
        _allowPoolTotals(newTotalRepaid);

        // Return unallocated excess (above caps or division dust) to depositor.
        euint64 excess = FHE.sub(netRoyalty, distributedThisRound);
        FHE.allowTransient(excess, address(cUSDC));
        cUSDC.confidentialTransfer(msg.sender, excess);

        emit RevenueDeposited(msg.sender);
    }

    /**
     * @notice Claims the caller's accrued encrypted yield.
     * @dev    Zero-yield claims succeed branchlessly by transferring encrypted 0 so
     *         transaction outcome never leaks whether yield was pending.
     */
    function claimYield() external nonReentrant {
        InvestorPosition storage pos = _positions[msg.sender];
        require(pos.exists, "No position");

        euint64 amountToClaim = pos.claimableYield;

        euint64 zeroClaimable = FHE.asEuint64(0);
        pos.claimableYield = zeroClaimable;
        _allowInvestorHandle(zeroClaimable, msg.sender);

        euint64 newClaimed = FHE.add(pos.claimedYield, amountToClaim);
        pos.claimedYield = newClaimed;
        _allowInvestorHandle(newClaimed, msg.sender);

        FHE.allowTransient(amountToClaim, address(cUSDC));
        cUSDC.confidentialTransfer(msg.sender, amountToClaim);

        emit YieldClaimed(msg.sender);
    }

    /**
     * @notice Transitions `Active` -> `Completed` once the admin verifies off-chain
     *         that total repayment caps have been satisfied.
     */
    function completePool() external onlyOwner {
        require(state == PoolState.Active, "Pool not active");
        state = PoolState.Completed;
        emit PoolCompleted();
    }

    /**
     * @notice Returns encrypted position handles for `investor`.
     * @dev    Handles are opaque ciphertexts; only `investor` and this contract hold ACL rights.
     */
    function getMyPosition(
        address investor
    )
        external
        view
        returns (euint64 principal, euint64 capAmount, euint64 claimableYield, euint64 claimedYield)
    {
        InvestorPosition storage pos = _positions[investor];
        return (pos.principal, pos.capAmount, pos.claimableYield, pos.claimedYield);
    }

    /**
     * @notice Returns encrypted pool total handles.
     * @dev    Only `startup`, `owner()`, and this contract hold ACL rights on these handles.
     */
    function getPoolTotals() external view returns (euint64 totalPrincipal, euint64 totalRepaid) {
        return (_totalEncryptedPrincipal, _totalEncryptedRepaid);
    }

    function _transferOwnership(address newOwner) internal override {
        super._transferOwnership(newOwner);
        if (FHE.isInitialized(_totalEncryptedPrincipal)) {
            FHE.allow(_totalEncryptedPrincipal, newOwner);
        }
        if (FHE.isInitialized(_totalEncryptedRepaid)) {
            FHE.allow(_totalEncryptedRepaid, newOwner);
        }
    }

    function _mulDivBps(euint64 value, uint64 bps) private returns (euint64) {
        euint128 product = FHE.mul(FHE.asEuint128(value), uint128(bps));
        return FHE.asEuint64(FHE.div(product, uint128(BPS_DENOMINATOR)));
    }

    function _allowInvestorHandle(euint64 handle, address investor) private {
        FHE.allowThis(handle);
        FHE.allow(handle, investor);
    }

    function _allowPoolTotals(euint64 handle) private {
        FHE.allowThis(handle);
        FHE.allow(handle, startup);
        FHE.allow(handle, owner());
    }
}
