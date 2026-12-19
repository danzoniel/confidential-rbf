// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Test} from "forge-std/Test.sol";
import {ConfidentialRBFPoolFactory} from "../src/ConfidentialRBFPoolFactory.sol";
import {ConfidentialRBFPool} from "../src/ConfidentialRBFPool.sol";
import {DeployConfidentialFactoryScript} from "../script/DeployConfidentialFactory.s.sol";
import {MockACL, MockFHEVMExecutor, MockCUSDC} from "./ConfidentialRBFPool.t.sol";

contract ConfidentialRBFPoolFactoryTest is Test {
    address private constant LOCAL_ACL = 0x50157CFfD6bBFA2DECe204a89ec419c23ef5755D;
    address private constant LOCAL_COPROCESSOR = 0xe3a9105a3a932253A70F126eb1E3b589C643dD24;

    uint64 private constant FUNDING_GOAL = 100_000e6;
    uint64 private constant REVENUE_SHARE_BPS = 1000;
    uint64 private constant ORIGINATION_FEE_BPS = 400;
    uint64 private constant SERVICING_FEE_BPS = 100;

    MockACL private acl;
    MockFHEVMExecutor private executor;
    MockCUSDC private cUSDC;
    ConfidentialRBFPoolFactory private factory;

    address private admin = makeAddr("admin");
    address private platformFeeRecipient = makeAddr("platformFeeRecipient");
    address private newFeeRecipient = makeAddr("newFeeRecipient");
    address private startup = makeAddr("startup");
    address private otherStartup = makeAddr("otherStartup");
    address private oracle = makeAddr("oracle");
    address private stranger = makeAddr("stranger");

    event PoolCreated(
        address indexed poolAddress,
        address indexed startup,
        uint64 fundingGoal,
        uint64 revenueShareBps
    );

    function setUp() public {
        vm.chainId(31337);

        MockACL tempAcl = new MockACL(LOCAL_COPROCESSOR);
        vm.etch(LOCAL_ACL, address(tempAcl).code);
        acl = MockACL(LOCAL_ACL);

        MockFHEVMExecutor tempExec = new MockFHEVMExecutor(acl);
        vm.etch(LOCAL_COPROCESSOR, address(tempExec).code);
        executor = MockFHEVMExecutor(LOCAL_COPROCESSOR);
        executor.setACL(acl);

        cUSDC = new MockCUSDC();

        vm.prank(admin);
        factory = new ConfidentialRBFPoolFactory(address(cUSDC), platformFeeRecipient);
        acl.cleanTransientStorage();
    }

    function test_Constructor_RevertsOnZeroAddress() public {
        vm.expectRevert("Invalid cUSDC");
        new ConfidentialRBFPoolFactory(address(0), platformFeeRecipient);

        vm.expectRevert("Invalid fee recipient");
        new ConfidentialRBFPoolFactory(address(cUSDC), address(0));
    }

    function test_CreatePool_DeploysRecordsAndEmitsEvent() public {
        address expectedPoolAddress = vm.computeCreateAddress(address(factory), 1);

        vm.expectEmit(true, true, false, true, address(factory));
        emit PoolCreated(expectedPoolAddress, startup, FUNDING_GOAL, REVENUE_SHARE_BPS);

        vm.prank(admin);
        address poolAddr = factory.createPool(
            startup,
            oracle,
            FUNDING_GOAL,
            REVENUE_SHARE_BPS,
            ORIGINATION_FEE_BPS,
            SERVICING_FEE_BPS
        );
        acl.cleanTransientStorage();

        assertEq(poolAddr, expectedPoolAddress, "predicted pool address");
        assertEq(factory.totalPools(), 1, "totalPools incremented");
        assertEq(factory.allPools(0), poolAddr, "allPools[0]");
        assertEq(factory.startupPools(startup, 0), poolAddr, "startupPools[startup][0]");

        address[] memory startupList = factory.getStartupPools(startup);
        assertEq(startupList.length, 1, "startup pool list length");
        assertEq(startupList[0], poolAddr, "startup pool list entry");

        ConfidentialRBFPool pool = ConfidentialRBFPool(poolAddr);
        assertEq(address(pool.cUSDC()), address(cUSDC), "pool cUSDC");
        assertEq(pool.owner(), factory.owner(), "pool owner matches factory owner");
        assertEq(pool.startup(), startup, "pool startup");
        assertEq(pool.oracle(), oracle, "pool oracle");
        assertEq(pool.platformFeeRecipient(), platformFeeRecipient, "pool fee recipient");
        assertEq(pool.fundingGoal(), FUNDING_GOAL, "pool fundingGoal");
        assertEq(pool.revenueShareBps(), REVENUE_SHARE_BPS, "pool revenueShareBps");
        assertEq(pool.platformOriginationFeeBps(), ORIGINATION_FEE_BPS, "pool originationFeeBps");
        assertEq(pool.platformServicingFeeBps(), SERVICING_FEE_BPS, "pool servicingFeeBps");
    }

    function test_CreatePool_MultiplePoolsAndNonOwnerCaller() public {
        vm.prank(startup);
        address pool1 = factory.createPool(
            startup,
            oracle,
            FUNDING_GOAL,
            REVENUE_SHARE_BPS,
            ORIGINATION_FEE_BPS,
            SERVICING_FEE_BPS
        );
        acl.cleanTransientStorage();

        vm.prank(admin);
        address pool2 = factory.createPool(
            startup,
            oracle,
            FUNDING_GOAL * 2,
            1500,
            ORIGINATION_FEE_BPS,
            SERVICING_FEE_BPS
        );
        acl.cleanTransientStorage();

        vm.prank(admin);
        address pool3 = factory.createPool(
            otherStartup,
            oracle,
            FUNDING_GOAL,
            REVENUE_SHARE_BPS,
            ORIGINATION_FEE_BPS,
            SERVICING_FEE_BPS
        );
        acl.cleanTransientStorage();

        assertEq(ConfidentialRBFPool(pool1).owner(), admin, "non-owner caller pool still owned by factory owner");
        assertEq(factory.totalPools(), 3, "totalPools");
        assertEq(factory.allPools(0), pool1);
        assertEq(factory.allPools(1), pool2);
        assertEq(factory.allPools(2), pool3);

        address[] memory startupList = factory.getStartupPools(startup);
        assertEq(startupList.length, 2);
        assertEq(startupList[0], pool1);
        assertEq(startupList[1], pool2);

        address[] memory otherList = factory.getStartupPools(otherStartup);
        assertEq(otherList.length, 1);
        assertEq(otherList[0], pool3);
    }

    function test_SetPlatformFeeRecipient_UpdatesAndValidates() public {
        vm.prank(stranger);
        vm.expectRevert();
        factory.setPlatformFeeRecipient(newFeeRecipient);

        vm.prank(admin);
        vm.expectRevert("Invalid address");
        factory.setPlatformFeeRecipient(address(0));

        vm.prank(admin);
        factory.setPlatformFeeRecipient(newFeeRecipient);
        assertEq(factory.platformFeeRecipient(), newFeeRecipient, "updated fee recipient");

        vm.prank(admin);
        address poolAddr = factory.createPool(
            startup,
            oracle,
            FUNDING_GOAL,
            REVENUE_SHARE_BPS,
            ORIGINATION_FEE_BPS,
            SERVICING_FEE_BPS
        );
        acl.cleanTransientStorage();

        assertEq(ConfidentialRBFPool(poolAddr).platformFeeRecipient(), newFeeRecipient, "new pool uses new recipient");
    }

    function test_DeployConfidentialFactoryScript() public {
        uint256 deployerPrivateKey = 0xA11CE;
        address deployer = vm.addr(deployerPrivateKey);

        vm.setEnv("PRIVATE_KEY", vm.toString(deployerPrivateKey));
        vm.setEnv("CUSDC_MOCK_ADDRESS", vm.toString(address(cUSDC)));
        vm.setEnv("PLATFORM_FEE_RECIPIENT", vm.toString(platformFeeRecipient));

        DeployConfidentialFactoryScript deployScript = new DeployConfidentialFactoryScript();
        ConfidentialRBFPoolFactory deployed = deployScript.run();

        assertEq(deployed.cUSDC(), address(cUSDC), "deployed cUSDC");
        assertEq(deployed.platformFeeRecipient(), platformFeeRecipient, "deployed fee recipient");
        assertEq(deployed.owner(), deployer, "deployed owner");

        uint256 fallbackKey = 0xB0B;
        address fallbackDeployer = vm.addr(fallbackKey);

        vm.setEnv("PRIVATE_KEY", vm.toString(fallbackKey));
        vm.setEnv("CUSDC_MOCK_ADDRESS", vm.toString(address(cUSDC)));
        vm.setEnv("PLATFORM_FEE_RECIPIENT", "");

        ConfidentialRBFPoolFactory fallbackDeployed = deployScript.run();

        assertEq(fallbackDeployed.cUSDC(), address(cUSDC), "fallback deployed cUSDC");
        assertEq(
            fallbackDeployed.platformFeeRecipient(),
            fallbackDeployer,
            "fallback fee recipient is deployer"
        );
        assertEq(fallbackDeployed.owner(), fallbackDeployer, "fallback deployed owner");
    }
}
