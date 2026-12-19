// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "forge-std/Test.sol";
import "src/DefaultPool.sol";
import "@openzeppelin/contracts/token/ERC20/ERC20.sol";

contract MockUSDC is ERC20 {
    constructor() ERC20("USD Coin", "USDC") {
        _mint(msg.sender, 1_000_000 * 1e6);
    }
    function decimals() public pure override returns (uint8) { return 6; }
}

contract DefaultPoolTest is Test {
    DefaultPool public defaultPool;
    MockUSDC public usdc;

    address public admin = address(1);
    address public victimInvestor = address(2);
    address public attacker = address(3);
    address public mockPool = address(4);

    function setUp() public {
        usdc = new MockUSDC();

        vm.prank(admin);
        defaultPool = new DefaultPool(address(usdc), admin);

        // Alimenta o fundo com saldo inicial de $10,000 USDC
        usdc.transfer(address(defaultPool), 10_000 * 1e6);
    }

    function test_TotalReserve() public view {
        assertEq(defaultPool.totalReserve(), 10_000 * 1e6);
    }

    function test_CompensateLoss_Success() public {
        uint256 compAmount = 2_500 * 1e6;

        vm.prank(admin);
        defaultPool.compensateLoss(mockPool, victimInvestor, compAmount);

        assertEq(usdc.balanceOf(victimInvestor), compAmount);
        assertEq(defaultPool.totalReserve(), 7_500 * 1e6);
    }

    function test_RevertWhen_NonOwnerCompensates() public {
        vm.prank(attacker);
        vm.expectRevert();
        defaultPool.compensateLoss(mockPool, attacker, 1_000 * 1e6);
    }

    function test_RevertWhen_CompensateExceedsReserve() public {
        vm.prank(admin);
        vm.expectRevert("Insufficient protection reserve");
        defaultPool.compensateLoss(mockPool, victimInvestor, 20_000 * 1e6);
    }
}