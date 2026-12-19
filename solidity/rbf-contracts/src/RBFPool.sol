// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract RBFPool is ERC20, Ownable, ReentrancyGuard {
    using SafeERC20 for IERC20;

    enum PoolState { Funding, Active, Completed, Failed, Defaulted }

    IERC20 public immutable paymentToken; // USDC
    address public immutable startup;
    address public immutable platformFeeRecipient;
    address public immutable defaultPool;
    
    uint256 public immutable fundingGoal;
    uint256 public immutable deadline;
    uint256 public immutable repaymentCap;
    
    // Taxas em Basis Points (base 10000 = 100%)
    uint256 public immutable platformOriginationFeeBps; // Ex: 400 = 4%
    uint256 public immutable defaultFundFeeBps;         // Ex: 300 = 3%
    uint256 public immutable platformServicingFeeBps;   // Ex: 100 = 1% sobre royalties

    PoolState public state;
    uint256 public totalFunded;
    uint256 public totalRepaid;
    uint256 public netStartupAllocation; // Total captado menos taxas iniciais
    uint256 public unlockedFunds;
    uint256 public claimedStartupFunds;

    // Distribuição Pro-Rata O(1)
    uint256 private constant MULTIPLIER = 1e18;
    uint256 public accRevenuePerShare;
    
    mapping(address => uint256) public rewardDebt;
    mapping(address => uint256) public pendingRewards;

    event Funded(address indexed investor, uint256 amount);
    event TrancheUnlocked(uint256 amount);
    event StartupWithdrawn(uint256 amount);
    event RoyaltyDeposited(uint256 grossAmount, uint256 netRoyalty, uint256 feeDeducted);
    event RoyaltyClaimed(address indexed investor, uint256 amount);
    event FinalSettlementClaimed(address indexed investor, uint256 tokensBurned, uint256 finalPayout);
    event RefundClaimed(address indexed investor, uint256 amount);
    event PoolActivated(uint256 netStartupFunds, uint256 platformFee, uint256 defaultFundFee);
    event PoolCompleted();
    event PoolDeclaredDefault();

    constructor(
        string memory _tokenName,
        string memory _tokenSymbol,
        address _paymentToken,
        address _startup,
        address _platformAdmin,
        address _platformFeeRecipient,
        address _defaultPool,
        uint256 _fundingGoal,
        uint256 _duration,
        uint256 _capMultiplierBps,
        uint256 _platformOriginationFeeBps,
        uint256 _defaultFundFeeBps,
        uint256 _platformServicingFeeBps
    ) ERC20(_tokenName, _tokenSymbol) Ownable(_platformAdmin) {
        require(_startup != address(0) && _platformFeeRecipient != address(0) && _defaultPool != address(0), "Invalid address");
        require(_fundingGoal > 0, "Invalid funding goal");
        require(_platformOriginationFeeBps + _defaultFundFeeBps < 10000, "Initial fees exceed 100%");

        paymentToken = IERC20(_paymentToken);
        startup = _startup;
        platformFeeRecipient = _platformFeeRecipient;
        defaultPool = _defaultPool;

        fundingGoal = _fundingGoal;
        deadline = block.timestamp + _duration;
        repaymentCap = (_fundingGoal * _capMultiplierBps) / 10000;

        platformOriginationFeeBps = _platformOriginationFeeBps;
        defaultFundFeeBps = _defaultFundFeeBps;
        platformServicingFeeBps = _platformServicingFeeBps;

        state = PoolState.Funding;
    }

    /// @notice Retorna o número de decimais do token, que é 6 para USDC
    function decimals() public pure override returns (uint8) {
        return 6;
    }

    // --- Fase de Aporte (Investidor) ---
    function invest(uint256 amount) external nonReentrant {
        require(state == PoolState.Funding, "Pool not in funding");
        require(block.timestamp < deadline, "Deadline passed");
        require(totalFunded + amount <= fundingGoal, "Exceeds funding goal");
        require(amount > 0, "Amount must be > 0 ");

        totalFunded += amount;

        // Pull USDC from investor
        paymentToken.safeTransferFrom(msg.sender, address(this), amount);
        
        // Mint yield-bearing ERC-20 tokens 1:1 to investor
        _mint(msg.sender, amount);

        emit Funded(msg.sender, amount);

        // Ao atingir a meta, desconta as taxas e ativa a pool
        if (totalFunded == fundingGoal) {
            _activatePool();
        }
    }

    function _activatePool() internal {
        state = PoolState.Active;

        uint256 platformFee = (fundingGoal * platformOriginationFeeBps) / 10000;
        uint256 defaultFee = (fundingGoal * defaultFundFeeBps) / 10000;
        netStartupAllocation = fundingGoal - platformFee - defaultFee;

        // Transfere a taxa da plataforma (sua receita)
        if (platformFee > 0) {
            paymentToken.safeTransfer(platformFeeRecipient, platformFee);
        }

        // Alimenta o Fundo Garantidor
        if (defaultFee > 0) {
            paymentToken.safeTransfer(defaultPool, defaultFee);
        }

        emit PoolActivated(netStartupAllocation, platformFee, defaultFee);
    }

    // --- Liberação de Tranches para a Startup ---
    function unlockTranche(uint256 amount) external onlyOwner {
        require(state == PoolState.Active, "Pool not active");
        require(unlockedFunds + amount <= netStartupAllocation, "Exceeds net startup allocation");

        unlockedFunds += amount;
        emit TrancheUnlocked(amount);
    }

    function withdrawUnlockedFunds() external nonReentrant {
        require(msg.sender == startup, "Only startup");
        uint256 available = unlockedFunds - claimedStartupFunds;
        require(available > 0, "No funds to withdraw");

        claimedStartupFunds += available;
        paymentToken.safeTransfer(startup, available);
        emit StartupWithdrawn(available);
    }

    // --- Fase de Distribuição Mensal de Receita com Servicing Fee ---
    function depositRoyalty(uint256 amount) external nonReentrant {
        require(state == PoolState.Active, "Pool not active");
        require(amount > 0, "Amount must be > 0");

        if (totalRepaid + amount >= repaymentCap) {
            amount = repaymentCap - totalRepaid;
            state = PoolState.Completed;
            emit PoolCompleted();
        }

        totalRepaid += amount;

        // Deduz a taxa de administração da plataforma sobre o royalty
        uint256 servicingFee = (amount * platformServicingFeeBps) / 10000;
        uint256 netRoyalty = amount - servicingFee;

        // Atualiza a distribuição pro-rata para os investidores
        accRevenuePerShare += (netRoyalty * MULTIPLIER) / totalFunded;

        // Puxa o total da startup
        paymentToken.safeTransferFrom(msg.sender, address(this), amount);

        // Repassa a taxa de servicing para sua carteira
        if (servicingFee > 0) {
            paymentToken.safeTransfer(platformFeeRecipient, servicingFee);
        }

        emit RoyaltyDeposited(amount, netRoyalty, servicingFee);
    }

    // --- Claim Pro-Rata dos Investidores ---
    function claimRoyalty() external nonReentrant {
        _settleReward(msg.sender);

        uint256 pending = pendingRewards[msg.sender];
        require(pending > 0, "No pending royalty");

        pendingRewards[msg.sender] = 0;
        paymentToken.safeTransfer(msg.sender, pending);
        emit RoyaltyClaimed(msg.sender, pending);
    }

    // --- Final Claim & Token Burn (Post-Completion) ---
    /**
     * @notice Allows token holders to claim any remaining payouts and destroy their dead tokens once the pool is completed.
     */
    function claimFinalAndBurn() external nonReentrant {
        require(state == PoolState.Completed, "Pool not completed");

        _settleReward(msg.sender);

        uint256 pending = pendingRewards[msg.sender];
        uint256 tokensToBurn = balanceOf(msg.sender);

        require(pending > 0 || tokensToBurn > 0, "Nothing to settle or burn");

        // 1. Burn the holder's tokens
        if (tokensToBurn > 0) {
            _burn(msg.sender, tokensToBurn);
        }

        // 2. Transfer final USDC earnings
        if (pending > 0) {
            pendingRewards[msg.sender] = 0;
            paymentToken.safeTransfer(msg.sender, pending);
        }

        emit FinalSettlementClaimed(msg.sender, tokensToBurn, pending);
    }

    // --- Core Transfer Hook (ERC-20 Overhaul) ---
    /**
     * 
     * @dev Overrides OpenZeppelin's ERC20 _update hook (called on mint, burn, and transfer). 
     * Locks in accumulated rewards before balances change and updates debt baselines.
     */

    function _update(address from, address to, uint256 value) internal override {
        // 1. Settle rewards for the sender prior to balance deduction
        if (from != address(0)) {
            _settleReward(from);
        }

        // 2. Settle rewards for the recipient prior to balance addition
        if (to != address(0)) {
            _settleReward(to);
        }

        // 3. Execute the actual balance 
        super._update(from, to, value);

        // 4. Update the rewardDebt baseline based on the NEW balances
        if (from != address(0)) {
            _resetDebt(from);
        }
        if (to != address(0)) {
            _resetDebt(to);
        }

    }

    function _resetDebt(address account) internal {
        rewardDebt[account] = (balanceOf(account) * accRevenuePerShare) / MULTIPLIER;
    }

    function _settleReward(address account) internal {
        if (balanceOf(account) > 0) {
            uint256 accumulated = (balanceOf(account) * accRevenuePerShare) / MULTIPLIER;
            if (accumulated > rewardDebt[account]) {
                pendingRewards[account] += (accumulated - rewardDebt[account]);
            }
        }
        rewardDebt[account] = (balanceOf(account) * accRevenuePerShare) / MULTIPLIER;
    }

    // --- Calculation View Function ---
    function getPendingRoyalty(address account) external view returns (uint256) {
        uint256 currentAccumulated = (balanceOf(account) * accRevenuePerShare) / MULTIPLIER;
        uint256 newReward = currentAccumulated > rewardDebt[account] ? currentAccumulated - rewardDebt[account] : 0;
        return pendingRewards[account] + newReward;
    }

    // --- Reembolso se a captação falhar ---
    function claimRefund() external nonReentrant {
        if (state == PoolState.Funding && block.timestamp >= deadline && totalFunded < fundingGoal) {
            state = PoolState.Failed;
        }
        require(state == PoolState.Failed, "Refund not available");

        uint256 amount = balanceOf(msg.sender);
        require(amount > 0, "No contribution");

        _burn(msg.sender, amount);
        paymentToken.safeTransfer(msg.sender, amount);
        emit RefundClaimed(msg.sender, amount);
    }

    // Declaração de Default pelo Admin caso a startup abandone
    function declareDefault() external onlyOwner {
        require(state == PoolState.Active, "Can only default active pool");
        state = PoolState.Defaulted;
        emit PoolDeclaredDefault();
    }
}