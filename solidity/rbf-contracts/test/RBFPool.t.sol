// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "forge-std/Test.sol";
import "src/RBFPool.sol";
import "src/DefaultPool.sol";
import "@openzeppelin/contracts/token/ERC20/ERC20.sol";

contract MockUSDC is ERC20 {
    constructor() ERC20("USD Coin", "USDC") {
        _mint(msg.sender, 1_000_000 * 1e6);
    }
    function decimals() public pure override returns (uint8) { return 6; }
}

contract RBFPoolTest is Test {
    RBFPool public pool;
    DefaultPool public defaultPool;
    MockUSDC public usdc;

    address public admin = address(1);
    address public platformFeeRecipient = address(2);
    address public startup = address(3);
    address public investorA = address(4);
    address public investorB = address(5);

    uint256 public fundingGoal = 100_000 * 1e6; // $100k
    uint256 public duration = 30 days;
    uint256 public capMultiplierBps = 13000;    // 1.30x -> $130k cap total
    
    uint256 public platformOriginationFeeBps = 400; // 4%
    uint256 public defaultFundFeeBps = 300;         // 3%
    uint256 public platformServicingFeeBps = 100;   // 1%

    function setUp() public {
        usdc = new MockUSDC();

        vm.prank(admin);
        defaultPool = new DefaultPool(address(usdc), admin);

        vm.prank(admin);
        pool = new RBFPool(
            "",
            "",
            address(usdc),
            startup,
            admin,
            platformFeeRecipient,
            address(defaultPool),
            fundingGoal,
            duration,
            capMultiplierBps,
            platformOriginationFeeBps,
            defaultFundFeeBps,
            platformServicingFeeBps
        );

        // Distribuir saldos de teste
        usdc.transfer(investorA, 60_000 * 1e6);
        usdc.transfer(investorB, 40_000 * 1e6);
        usdc.transfer(startup, 200_000 * 1e6);

        // Aprovações
        vm.prank(investorA);
        usdc.approve(address(pool), type(uint256).max);

        vm.prank(investorB);
        usdc.approve(address(pool), type(uint256).max);

        vm.prank(startup);
        usdc.approve(address(pool), type(uint256).max);
    }

    function test_FullLifecycle_ReachingCapAndCompletion() public {
        // 1. Aportes
        vm.prank(investorA);
        pool.invest(60_000 * 1e6);
        vm.prank(investorB);
        pool.invest(40_000 * 1e6);

        assertEq(uint(pool.state()), uint(RBFPool.PoolState.Active));

        // 2. Desbloqueio e saque de tranches (Líquido: $93k)
        vm.prank(admin);
        pool.unlockTranche(93_000 * 1e6);

        vm.prank(startup);
        pool.withdrawUnlockedFunds();
        assertEq(usdc.balanceOf(startup), (200_000 + 93_000) * 1e6);

        // 3. Pagamentos parciais até bater o Repayment Cap ($130k bruto)
        // Mês 1: $100k
        vm.prank(startup);
        pool.depositRoyalty(100_000 * 1e6);

        // Mês 2: Tenta pagar $40k, mas o contrato absorve apenas $30k para bater o teto de $130k
        vm.prank(startup);
        pool.depositRoyalty(40_000 * 1e6);

        assertEq(pool.totalRepaid(), 130_000 * 1e6);
        assertEq(uint(pool.state()), uint(RBFPool.PoolState.Completed));

        // 4. Claims dos Investidores sobre o total líquido ($130k - 1% fee = $128,700)
        // Investidor A (60%): 60% de 128.700 = $77,220
        vm.prank(investorA);
        pool.claimRoyalty();
        assertEq(usdc.balanceOf(investorA), 77_220 * 1e6);

        // Investidor B (40%): 40% de 128.700 = $51,480
        vm.prank(investorB);
        pool.claimRoyalty();
        assertEq(usdc.balanceOf(investorB), 51_480 * 1e6);
    }

    function test_RefundWhenDeadlineExpiresWithoutReachingGoal() public {
        // Apenas o Investidor A aporta $60k de $100k
        vm.prank(investorA);
        pool.invest(60_000 * 1e6);

        // Avança o tempo além dos 30 dias (warp do Foundry)
        vm.warp(block.timestamp + 31 days);

        // Investidor A solicita reembolso
        vm.prank(investorA);
        pool.claimRefund();

        assertEq(usdc.balanceOf(investorA), 60_000 * 1e6);
        assertEq(uint(pool.state()), uint(RBFPool.PoolState.Failed));
    }
}