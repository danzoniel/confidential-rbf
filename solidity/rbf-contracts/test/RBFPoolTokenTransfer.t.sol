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

contract RBFPoolTokenTransferTest is Test {
    RBFPool public pool;
    DefaultPool public defaultPool;
    MockUSDC public usdc;

    address public admin = address(0xAD);
    address public plataformFeeRecipient = address(0xFEE);
    address public startup = address(0x57A);
    address public alice = address(0xA11CE);
    address public bob = address(0xB0B);

    uint256 public fundingGoal = 100_000 * 1e6; // $100K USDC
    uint256 public duration = 30 days;
    uint256 public capMultiplierBps = 13000; // 1.30x -> %130 cap

    uint256 public platformOriginationFeeBps = 400; // 4%
    uint256 public defaultFundFeeBps = 300; // 3%
    uint256 public plataformServicingFeeBps = 100; // 1%

    function setUp() public {
        usdc = new MockUSDC();

        vm.prank(admin);
        defaultPool = new DefaultPool(address(usdc), admin);

        vm.prank(admin);
        pool = new RBFPool(
            "Startup A RBF Token",
            "RBF-STA",
            address(usdc),
            startup,
            admin,
            plataformFeeRecipient,
            address(defaultPool),
            fundingGoal,
            duration,
            capMultiplierBps,
            platformOriginationFeeBps,
            defaultFundFeeBps,
            plataformServicingFeeBps
        );

        // Fund Alice and the Startup
        usdc.transfer(alice, 100_000 * 1e6);
        usdc.transfer(startup, 200_000 * 1e6);

        // Approvals
        vm.prank(alice);
        usdc.approve(address(pool), type(uint256).max);

        vm.prank(startup);
        usdc.approve(address(pool), type(uint256).max);

    }

    function test_TokenTransferMaintainsAccurateRewardAccounting() public {
        // --- 1. Alice funds the entire pool ($100k) ---
        vm.prank(alice);
        pool.invest(100_000 * 1e6);

        // Alice receives 100,000 RBF tokens
        assertEq(pool.balanceOf(alice), 100_000 * 1e6);

        // --- 2. Alice transfers 40,000 tokens to Bob ---
        vm.prank(alice);
        pool.transfer(bob, 40_000 * 1e6);

        assertEq(pool.balanceOf(alice), 60_000 * 1e6);
        assertEq(pool.balanceOf(bob), 40_000 * 1e6);

        // --- 3. Startup deposits $10,000 in royalties ---
        vm.prank(startup);
        pool.depositRoyalty(10_000 * 1e6);

        // Total repaid is $10k. Servicing fee is 1% ($100). Net royalty distributed is $9,900.
        // Bob holds 40% of the pool tokens, so Bob's share is 40% of $9,900 = $3,960.
        uint256 bobPending = pool.getPendingRoyalty(bob);
        assertEq(bobPending, 3_960 * 1e6);

        // Alice holds 60% of the pool tokens, so Alice's share is 60% of $9,900 = $5,940.
        uint256 alicePending = pool.getPendingRoyalty(alice);
        assertEq(alicePending, 5_940 * 1e6);

        // --- 4. Bob claims royalties ---
        uint256 bobUsdcBefore = usdc.balanceOf(bob);
        vm.prank(bob);
        pool.claimRoyalty();
        uint256 bobUsdcAfter = usdc.balanceOf(bob);

        assertEq(bobUsdcAfter - bobUsdcBefore, 3_960 * 1e6);
        assertEq(pool.getPendingRoyalty(bob), 0);
    }
}