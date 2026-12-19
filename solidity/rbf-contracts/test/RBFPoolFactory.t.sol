// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "forge-std/Test.sol";
import "src/RBFPoolFactory.sol";
import "src/RBFPool.sol";
import "src/DefaultPool.sol";
import "@openzeppelin/contracts/token/ERC20/ERC20.sol";

contract MockUSDC is ERC20 {
    constructor() ERC20("USD Coin", "USDC") {
        _mint(msg.sender, 1_000_000 * 1e6);
    }
    function decimals() public pure override returns (uint8) { return 6; }
}

contract RBFPoolFactoryTest is Test {
    RBFPoolFactory public factory;
    DefaultPool public defaultPool;
    MockUSDC public usdc;

    address public admin = address(1);
    address public platformFeeRecipient = address(2);
    address public startup = address(3);
    address public hacker = address(4);

    function setUp() public {
        usdc = new MockUSDC();

        vm.startPrank(admin);
        defaultPool = new DefaultPool(address(usdc), admin);
        factory = new RBFPoolFactory(
            address(usdc),
            platformFeeRecipient,
            address(defaultPool)
        );
        vm.stopPrank();
    }

    function test_CreatePool_Success() public {
        vm.prank(admin);
        address poolAddr = factory.createPool(
            "test coin",
            "test",
            startup,
            50_000 * 1e6, // $50k
            30 days,
            13000,        // 1.30x
            400,          // 4% origination
            300,          // 3% default fund
            100           // 1% servicing
        );

        assertEq(factory.totalPools(), 1);
        assertEq(factory.allPools(0), poolAddr);

        RBFPool pool = RBFPool(poolAddr);
        assertEq(address(pool.paymentToken()), address(usdc));
        assertEq(pool.startup(), startup);
        assertEq(pool.owner(), admin);
        assertEq(pool.platformFeeRecipient(), platformFeeRecipient);
        assertEq(pool.defaultPool(), address(defaultPool));
        assertEq(pool.fundingGoal(), 50_000 * 1e6);
    }

    function test_NonOwnerCanCreatePoolWithValidFees() public {
        vm.prank(startup);
        address poolAddr = factory.createPool(
            "startup coin",
            "STP",
            startup,
            50_000 * 1e6,
            30 days,
            13000,
            100, // 1%
            300, // 3%
            100  // 1%
        );

        assertEq(factory.totalPools(), 1);
        assertEq(factory.allPools(0), poolAddr);

        RBFPool pool = RBFPool(poolAddr);
        assertEq(pool.startup(), startup);
        assertEq(pool.owner(), admin);
    }

    function test_RevertWhen_NonOwnerSetsInsufficientFees() public {
        vm.prank(hacker);
        vm.expectRevert("Origination fee too low");
        factory.createPool("teste coin", "teste", startup, 50_000 * 1e6, 30 days, 13000, 50, 300, 100);
    }
}