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
    function decimals() public pure override returns (uint8) {
        return 6;
    }
}

contract RBFPoolFinalBurnTest is Test {
    RBFPool public pool;
    DefaultPool public defaultPool;
    MockUSDC public usdc;

    address public admin = address(0xAD);
    address public plataformFeeRecipient = address(0xFEE);
    address public startup = address(0x57A);
    address public investor = address(0x111);

    uint256 public fundingGoal = 100_000 * 1e6;
    uint256 public duration = 30 days;
    uint256 public capMultiplierBps = 13000; // $130,000 cap

    function setUp() public {
        usdc = new MockUSDC();

        vm.prank(admin);
        defaultPool = new DefaultPool(address(usdc), admin);

        vm.prank(admin);
        pool = new RBFPool(
            "RBF Token",
            "RBF",
            address(usdc),
            startup,
            admin,
            plataformFeeRecipient,
            address(defaultPool),
            fundingGoal,
            duration,
            capMultiplierBps,
            400,
            300,
            100
        );
        
        usdc.transfer(investor, 100_000 * 1e6);
        usdc.transfer(startup, 200_000 * 1e6);

        vm.prank(investor);
        usdc.approve(address(pool), type(uint256).max);

        vm.prank(startup);
        usdc.approve(address(pool), type(uint256).max);
    }

    function test_ClaimFinalAndBurn_Success() public {
        // 1. Investor funds 100% of the pool
        vm.prank(investor);
        pool.invest(100_000 *  1e6);

        vm.prank(investor);
        vm.expectRevert("Pool not completed");
        pool.claimFinalAndBurn();

        vm.prank(startup);
        pool.depositRoyalty(130_000 * 1e6);
        assertEq(uint(pool.state()), uint(RBFPool.PoolState.Completed));

        uint256 investorUsdcBefore = usdc.balanceOf(investor);

        vm.prank(investor);
        pool.claimFinalAndBurn();

        assertEq(pool.balanceOf(investor), 0);
        assertEq(pool.totalSupply(), 0);
        assertEq(usdc.balanceOf(investor), investorUsdcBefore + 128_700 * 1e6);
        assertEq(pool.getPendingRoyalty(investor), 0);
    }
}