// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Test, Vm} from "forge-std/Test.sol";
import {FHE, euint64, externalEuint64} from "@fhevm/solidity/lib/FHE.sol";
import {FheType} from "@fhevm/solidity/lib/FheType.sol";
import {ZamaBscConfig} from "@fhevm/solidity/config/ZamaConfig.sol";
import {ERC7984} from "@openzeppelin/confidential-contracts/token/ERC7984/ERC7984.sol";
import {ConfidentialRBFPool} from "../src/ConfidentialRBFPool.sol";

/// @notice Minimal ACL mock mirroring Zama's persistent + transient allowance rules.
contract MockACL {
    address public immutable coprocessor;

    mapping(bytes32 => mapping(address => bool)) private _persisted;
    mapping(bytes32 => mapping(address => bool)) private _transient;
    mapping(bytes32 => bool) private _publiclyDecryptable;

    // Keep track of transient keys so tests can simulate transaction boundaries.
    bytes32[] private _transientHandles;
    address[] private _transientAccounts;

    constructor(address _coprocessor) {
        coprocessor = _coprocessor;
    }

    function allow(bytes32 handle, address account) external {
        require(isAllowed(handle, msg.sender), "MockACL: sender not allowed");
        _persisted[handle][account] = true;
    }

    function allowTransient(bytes32 handle, address account) external {
        require(
            msg.sender == coprocessor || isAllowed(handle, msg.sender),
            "MockACL: sender not allowed for transient"
        );
        if (!_transient[handle][account]) {
            _transient[handle][account] = true;
            _transientHandles.push(handle);
            _transientAccounts.push(account);
        }
    }

    function cleanTransientStorage() external {
        uint256 len = _transientHandles.length;
        for (uint256 i = 0; i < len; i++) {
            _transient[_transientHandles[i]][_transientAccounts[i]] = false;
        }
        delete _transientHandles;
        delete _transientAccounts;
    }

    function isAllowed(bytes32 handle, address account) public view returns (bool) {
        return _persisted[handle][account] || _transient[handle][account];
    }

    function persistAllowed(bytes32 handle, address account) external view returns (bool) {
        return _persisted[handle][account];
    }

    function allowForDecryption(bytes32[] memory handlesList) external {
        for (uint256 i = 0; i < handlesList.length; i++) {
            require(isAllowed(handlesList[i], msg.sender), "MockACL: sender not allowed");
            _publiclyDecryptable[handlesList[i]] = true;
        }
    }

    function isAllowedForDecryption(bytes32 handle) external view returns (bool) {
        return _publiclyDecryptable[handle];
    }

    function isAccountDenied(address) external pure returns (bool) {
        return false;
    }
}

/// @notice Symbolic FHEVMExecutor mock enforcing ACL checks and integer bitwidth wrapping.
contract MockFHEVMExecutor {
    MockACL public acl;
    uint256 private _nonce;

    mapping(bytes32 => uint256) private _values;
    mapping(bytes32 => uint8) private _bits;
    mapping(bytes32 => FheType) private _types;
    mapping(bytes32 => bytes32) private _proofDigest;

    constructor(MockACL _acl) {
        acl = _acl;
    }

    function setACL(MockACL _acl) external {
        acl = _acl;
    }

    function createEncryptedInput(
        uint64 value,
        address user,
        address targetContract
    ) external returns (externalEuint64 handle, bytes memory proof) {
        bytes32 rawHandle = _nextHandle(value, 64, FheType.Uint64);
        proof = abi.encode(user, targetContract, rawHandle);
        _proofDigest[rawHandle] = keccak256(proof);
        handle = externalEuint64.wrap(rawHandle);
    }

    function decryptForTest(euint64 handle) external view returns (uint64) {
        return uint64(_values[euint64.unwrap(handle)]);
    }

    function decryptRawForTest(bytes32 handle) external view returns (uint256) {
        return _values[handle];
    }

    function verifyInput(
        bytes32 inputHandle,
        address callerAddress,
        bytes memory inputProof,
        FheType inputType
    ) external returns (bytes32 result) {
        require(_proofDigest[inputHandle] == keccak256(inputProof), "MockExecutor: invalid proof");
        (address proofUser, address proofContract, bytes32 proofHandle) = abi.decode(
            inputProof,
            (address, address, bytes32)
        );
        require(proofUser == callerAddress, "MockExecutor: proof user mismatch");
        require(proofContract == msg.sender, "MockExecutor: proof contract mismatch");
        require(proofHandle == inputHandle, "MockExecutor: proof handle mismatch");

        uint8 bits = _bitsForType(inputType);
        result = _nextHandle(_mask(_values[inputHandle], bits), bits, inputType);
        acl.allowTransient(result, msg.sender);
    }

    function checkHandleType(bytes32 handle, FheType expectedType) external view {
        if (handle != bytes32(0)) {
            require(_types[handle] == expectedType, "MockExecutor: handle type mismatch");
        }
    }

    function trivialEncrypt(uint256 ct, FheType toType) external returns (bytes32 result) {
        uint8 bits = _bitsForType(toType);
        result = _nextHandle(_mask(ct, bits), bits, toType);
        acl.allowTransient(result, msg.sender);
    }

    function cast(bytes32 ct, FheType toType) external returns (bytes32 result) {
        _requireAllowed(ct, msg.sender);
        uint8 bits = _bitsForType(toType);
        result = _nextHandle(_mask(_values[ct], bits), bits, toType);
        acl.allowTransient(result, msg.sender);
    }

    function fheAdd(bytes32 lhs, bytes32 rhs, bytes1 scalarByte) external returns (bytes32 result) {
        (uint256 a, uint256 b, uint8 bits, FheType t) = _loadOperands(lhs, rhs, scalarByte);
        unchecked {
            result = _nextHandle(_mask(a + b, bits), bits, t);
        }
        acl.allowTransient(result, msg.sender);
    }

    function fheSub(bytes32 lhs, bytes32 rhs, bytes1 scalarByte) external returns (bytes32 result) {
        (uint256 a, uint256 b, uint8 bits, FheType t) = _loadOperands(lhs, rhs, scalarByte);
        unchecked {
            result = _nextHandle(_mask(a - b, bits), bits, t);
        }
        acl.allowTransient(result, msg.sender);
    }

    function fheMul(bytes32 lhs, bytes32 rhs, bytes1 scalarByte) external returns (bytes32 result) {
        (uint256 a, uint256 b, uint8 bits, FheType t) = _loadOperands(lhs, rhs, scalarByte);
        unchecked {
            result = _nextHandle(_mask(a * b, bits), bits, t);
        }
        acl.allowTransient(result, msg.sender);
    }

    function fheDiv(bytes32 lhs, bytes32 rhs, bytes1 scalarByte) external returns (bytes32 result) {
        require(scalarByte == 0x01, "MockExecutor: only plaintext divisor");
        _requireAllowed(lhs, msg.sender);
        uint256 divisor = uint256(rhs);
        require(divisor != 0, "MockExecutor: division by zero");
        uint8 bits = _bits[lhs];
        result = _nextHandle(_mask(_values[lhs] / divisor, bits), bits, _types[lhs]);
        acl.allowTransient(result, msg.sender);
    }

    function fheEq(bytes32 lhs, bytes32 rhs, bytes1 scalarByte) external returns (bytes32 result) {
        (uint256 a, uint256 b,,) = _loadOperands(lhs, rhs, scalarByte);
        result = _nextHandle(a == b ? 1 : 0, 1, FheType.Bool);
        acl.allowTransient(result, msg.sender);
    }

    function fheNe(bytes32 lhs, bytes32 rhs, bytes1 scalarByte) external returns (bytes32 result) {
        (uint256 a, uint256 b,,) = _loadOperands(lhs, rhs, scalarByte);
        result = _nextHandle(a != b ? 1 : 0, 1, FheType.Bool);
        acl.allowTransient(result, msg.sender);
    }

    function fheGt(bytes32 lhs, bytes32 rhs, bytes1 scalarByte) external returns (bytes32 result) {
        (uint256 a, uint256 b,,) = _loadOperands(lhs, rhs, scalarByte);
        result = _nextHandle(a > b ? 1 : 0, 1, FheType.Bool);
        acl.allowTransient(result, msg.sender);
    }

    function fheGe(bytes32 lhs, bytes32 rhs, bytes1 scalarByte) external returns (bytes32 result) {
        (uint256 a, uint256 b,,) = _loadOperands(lhs, rhs, scalarByte);
        result = _nextHandle(a >= b ? 1 : 0, 1, FheType.Bool);
        acl.allowTransient(result, msg.sender);
    }

    function fheLt(bytes32 lhs, bytes32 rhs, bytes1 scalarByte) external returns (bytes32 result) {
        (uint256 a, uint256 b,,) = _loadOperands(lhs, rhs, scalarByte);
        result = _nextHandle(a < b ? 1 : 0, 1, FheType.Bool);
        acl.allowTransient(result, msg.sender);
    }

    function fheLe(bytes32 lhs, bytes32 rhs, bytes1 scalarByte) external returns (bytes32 result) {
        (uint256 a, uint256 b,,) = _loadOperands(lhs, rhs, scalarByte);
        result = _nextHandle(a <= b ? 1 : 0, 1, FheType.Bool);
        acl.allowTransient(result, msg.sender);
    }

    function fheIfThenElse(bytes32 control, bytes32 ifTrue, bytes32 ifFalse) external returns (bytes32 result) {
        _requireAllowed(control, msg.sender);
        _requireAllowed(ifTrue, msg.sender);
        _requireAllowed(ifFalse, msg.sender);
        uint8 bits = _bits[ifTrue] >= _bits[ifFalse] ? _bits[ifTrue] : _bits[ifFalse];
        FheType t = _bits[ifTrue] >= _bits[ifFalse] ? _types[ifTrue] : _types[ifFalse];
        uint256 selected = _values[control] != 0 ? _values[ifTrue] : _values[ifFalse];
        result = _nextHandle(_mask(selected, bits), bits, t);
        acl.allowTransient(result, msg.sender);
    }

    function _loadOperands(
        bytes32 lhs,
        bytes32 rhs,
        bytes1 scalarByte
    ) private view returns (uint256 a, uint256 b, uint8 bits, FheType t) {
        _requireAllowed(lhs, msg.sender);
        a = _values[lhs];
        bits = _bits[lhs];
        t = _types[lhs];
        if (scalarByte == 0x01) {
            b = uint256(rhs);
        } else {
            _requireAllowed(rhs, msg.sender);
            b = _values[rhs];
            if (_bits[rhs] > bits) {
                bits = _bits[rhs];
                t = _types[rhs];
            }
        }
    }

    function _requireAllowed(bytes32 handle, address caller) private view {
        require(acl.isAllowed(handle, caller), "MockExecutor: handle not allowed");
    }

    function _nextHandle(uint256 value, uint8 bits, FheType t) private returns (bytes32 handle) {
        _nonce++;
        handle = keccak256(abi.encodePacked("mock-fhe", _nonce, msg.sender, block.number));
        _values[handle] = value;
        _bits[handle] = bits;
        _types[handle] = t;
    }

    function _bitsForType(FheType t) private pure returns (uint8) {
        if (t == FheType.Bool) return 1;
        if (t == FheType.Uint8) return 8;
        if (t == FheType.Uint16) return 16;
        if (t == FheType.Uint32) return 32;
        if (t == FheType.Uint64) return 64;
        if (t == FheType.Uint128) return 128;
        if (t == FheType.Uint160) return 160;
        if (t == FheType.Uint256) return 255;
        return 64;
    }

    function _mask(uint256 value, uint8 bits) private pure returns (uint256) {
        if (bits >= 255) return value;
        return value & ((uint256(1) << bits) - 1);
    }
}

/// @notice Test ERC7984 confidential USDC using ZamaBscConfig and real OpenZeppelin ERC7984 logic.
contract MockCUSDC is ERC7984, ZamaBscConfig {
    constructor() ERC7984("Confidential USDC Mock", "cUSDC", "") {}

    function mint(address to, uint64 amount) external {
        euint64 encAmount = FHE.asEuint64(amount);
        _mint(to, encAmount);
    }
}

contract ConfidentialRBFPoolTest is Test {
    address private constant LOCAL_ACL = 0x50157CFfD6bBFA2DECe204a89ec419c23ef5755D;
    address private constant LOCAL_COPROCESSOR = 0xe3a9105a3a932253A70F126eb1E3b589C643dD24;

    uint64 private constant FUNDING_GOAL = 100_000e6;
    uint64 private constant REVENUE_SHARE_BPS = 1000; // 10%
    uint64 private constant ORIGINATION_FEE_BPS = 400; // 4%
    uint64 private constant SERVICING_FEE_BPS = 100; // 1%

    MockACL private acl;
    MockFHEVMExecutor private executor;
    MockCUSDC private cUSDC;
    ConfidentialRBFPool private pool;

    address private platformAdmin = makeAddr("platformAdmin");
    address private platformFeeRecipient = makeAddr("platformFeeRecipient");
    address private startup = makeAddr("startup");
    address private oracle = makeAddr("oracle");
    address private alice = makeAddr("alice");
    address private bob = makeAddr("bob");
    address private carol = makeAddr("carol");
    address private stranger = makeAddr("stranger");

    function setUp() public {
        // Ensure local chain ID 31337 for ZamaBscConfig local coprocessor mapping.
        vm.chainId(31337);

        // Deploy mocks temporarily, then etch their runtime bytecode at Zama's canonical local addresses.
        MockACL tempAcl = new MockACL(LOCAL_COPROCESSOR);
        vm.etch(LOCAL_ACL, address(tempAcl).code);
        acl = MockACL(LOCAL_ACL);

        // Set immutable coprocessor slot (storage slot? immutable is in bytecode, so LOCAL_COPROCESSOR matches!).
        MockFHEVMExecutor tempExec = new MockFHEVMExecutor(acl);
        vm.etch(LOCAL_COPROCESSOR, address(tempExec).code);
        executor = MockFHEVMExecutor(LOCAL_COPROCESSOR);
        executor.setACL(acl);

        cUSDC = new MockCUSDC();
        pool = new ConfidentialRBFPool(
            address(cUSDC),
            startup,
            oracle,
            platformAdmin,
            platformFeeRecipient,
            FUNDING_GOAL,
            REVENUE_SHARE_BPS,
            ORIGINATION_FEE_BPS,
            SERVICING_FEE_BPS
        );

        // Mint confidential USDC balances and approve pool as operator.
        cUSDC.mint(alice, 200_000e6);
        cUSDC.mint(bob, 200_000e6);
        cUSDC.mint(carol, 200_000e6);
        cUSDC.mint(startup, 500_000e6);
        cUSDC.mint(oracle, 500_000e6);

        uint48 expiry = type(uint48).max;
        vm.prank(alice);
        cUSDC.setOperator(address(pool), expiry);
        vm.prank(bob);
        cUSDC.setOperator(address(pool), expiry);
        vm.prank(carol);
        cUSDC.setOperator(address(pool), expiry);
        vm.prank(startup);
        cUSDC.setOperator(address(pool), expiry);
        vm.prank(oracle);
        cUSDC.setOperator(address(pool), expiry);

        acl.cleanTransientStorage();
    }

    function _invest(address investor, uint64 amount) internal {
        (externalEuint64 encAmount, bytes memory proof) = executor.createEncryptedInput(
            amount,
            investor,
            address(pool)
        );
        vm.prank(investor);
        pool.invest(encAmount, proof);
        acl.cleanTransientStorage();
    }

    function _depositRevenue(address depositor, uint64 grossRevenue) internal {
        (externalEuint64 encRevenue, bytes memory proof) = executor.createEncryptedInput(
            grossRevenue,
            depositor,
            address(pool)
        );
        vm.prank(depositor);
        pool.depositRevenue(encRevenue, proof);
        acl.cleanTransientStorage();
    }

    function _balanceOf(address account) internal view returns (uint64) {
        return executor.decryptForTest(cUSDC.confidentialBalanceOf(account));
    }

    function test_InvestAndClamping() public {
        _invest(alice, 60_000e6);

        (euint64 aPrincipal, euint64 aCap, euint64 aClaimable, euint64 aClaimed) = pool.getMyPosition(alice);
        assertEq(executor.decryptForTest(aPrincipal), 60_000e6, "alice principal");
        assertEq(executor.decryptForTest(aCap), 78_000e6, "alice 1.30x cap");
        assertEq(executor.decryptForTest(aClaimable), 0, "alice claimable");
        assertEq(executor.decryptForTest(aClaimed), 0, "alice claimed");
        assertEq(_balanceOf(alice), 140_000e6, "alice remaining cUSDC");

        // Bob tries to invest 60k when only 40k remains -> clamped branchlessly to 40k.
        _invest(bob, 60_000e6);

        (euint64 bPrincipal, euint64 bCap,,) = pool.getMyPosition(bob);
        assertEq(executor.decryptForTest(bPrincipal), 40_000e6, "bob clamped principal");
        assertEq(executor.decryptForTest(bCap), 52_000e6, "bob 1.30x cap");
        assertEq(_balanceOf(bob), 160_000e6, "bob keeps excess cUSDC");

        // Carol tries to invest 10k when goal is already full -> clamped to 0.
        _invest(carol, 10_000e6);

        (euint64 cPrincipal, euint64 cCap,,) = pool.getMyPosition(carol);
        assertEq(executor.decryptForTest(cPrincipal), 0, "carol clamped to 0");
        assertEq(executor.decryptForTest(cCap), 0, "carol cap 0");
        assertEq(_balanceOf(carol), 200_000e6, "carol untouched cUSDC");

        (euint64 totalPrincipal, euint64 totalRepaid) = pool.getPoolTotals();
        assertEq(executor.decryptForTest(totalPrincipal), 100_000e6, "total principal");
        assertEq(executor.decryptForTest(totalRepaid), 0, "total repaid");
        assertEq(_balanceOf(address(pool)), 100_000e6, "pool cUSDC balance");
    }

    function test_ActivatePoolAndOriginationFee() public {
        _invest(alice, 60_000e6);
        _invest(bob, 40_000e6);

        vm.prank(alice);
        vm.expectRevert();
        pool.activatePool();

        vm.prank(platformAdmin);
        pool.activatePool();
        acl.cleanTransientStorage();

        assertEq(uint256(pool.state()), uint256(ConfidentialRBFPool.PoolState.Active), "state active");
        assertEq(_balanceOf(platformFeeRecipient), 4_000e6, "4% origination fee");
        assertEq(_balanceOf(startup), 596_000e6, "startup got 96k net allocation");
        assertEq(_balanceOf(address(pool)), 0, "pool drained on activation");

        vm.prank(platformAdmin);
        vm.expectRevert("Pool not in funding");
        pool.activatePool();
    }

    function test_DepositRevenueAndCapClamping() public {
        _invest(alice, 60_000e6);
        _invest(bob, 40_000e6);

        vm.prank(platformAdmin);
        pool.activatePool();
        acl.cleanTransientStorage();

        // Round 1: Startup deposits gross revenue 1,000,000 USDC
        // poolShare = 100,000; servicingFee = 1,000; netRoyalty = 99,000
        // Alice (60%) = 59,400; Bob (40%) = 39,600
        uint64 startupBefore = _balanceOf(startup);
        _depositRevenue(startup, 1_000_000e6);

        assertEq(_balanceOf(startup), startupBefore - 100_000e6, "only poolShare pulled from startup");
        assertEq(_balanceOf(platformFeeRecipient), 5_000e6, "origination + servicing fee");

        (,, euint64 aClaimable1,) = pool.getMyPosition(alice);
        (,, euint64 bClaimable1,) = pool.getMyPosition(bob);
        assertEq(executor.decryptForTest(aClaimable1), 59_400e6, "alice round 1");
        assertEq(executor.decryptForTest(bClaimable1), 39_600e6, "bob round 1");

        (, euint64 totalRepaid1) = pool.getPoolTotals();
        assertEq(executor.decryptForTest(totalRepaid1), 99_000e6, "total repaid round 1");

        // Round 2: Oracle deposits gross revenue 500,000 USDC
        // poolShare = 50,000; servicingFee = 500; netRoyalty = 49,500
        // Alice remaining cap = 78,000 - 59,400 = 18,600 (pro-rata 29,700 clamped to 18,600)
        // Bob remaining cap = 52,000 - 39,600 = 12,400 (pro-rata 19,800 clamped to 12,400)
        // Excess refunded to oracle = 49,500 - 31,000 = 18,500
        uint64 oracleBefore = _balanceOf(oracle);
        _depositRevenue(oracle, 500_000e6);

        assertEq(_balanceOf(oracle), oracleBefore - 50_000e6 + 18_500e6, "oracle refunded excess above cap");
        assertEq(_balanceOf(platformFeeRecipient), 5_500e6, "cumulative fees");

        (,, euint64 aClaimable2,) = pool.getMyPosition(alice);
        (,, euint64 bClaimable2,) = pool.getMyPosition(bob);
        assertEq(executor.decryptForTest(aClaimable2), 78_000e6, "alice clamped at cap");
        assertEq(executor.decryptForTest(bClaimable2), 52_000e6, "bob clamped at cap");

        (, euint64 totalRepaid2) = pool.getPoolTotals();
        assertEq(executor.decryptForTest(totalRepaid2), 130_000e6, "total repaid capped at 130k");
        assertEq(_balanceOf(address(pool)), 130_000e6, "pool holds exact claimable total");

        // Round 3: Deposit after caps are full credits 0 and refunds netRoyalty.
        uint64 startupBeforeR3 = _balanceOf(startup);
        _depositRevenue(startup, 100_000e6);
        assertEq(_balanceOf(startup), startupBeforeR3 - 100e6, "only servicing fee not refunded");

        (,, euint64 aClaimable3,) = pool.getMyPosition(alice);
        (,, euint64 bClaimable3,) = pool.getMyPosition(bob);
        assertEq(executor.decryptForTest(aClaimable3), 78_000e6, "alice unchanged");
        assertEq(executor.decryptForTest(bClaimable3), 52_000e6, "bob unchanged");

        (, euint64 totalRepaid3) = pool.getPoolTotals();
        assertEq(executor.decryptForTest(totalRepaid3), 130_000e6, "total repaid unchanged");

        vm.prank(platformAdmin);
        pool.completePool();
        assertEq(uint256(pool.state()), uint256(ConfidentialRBFPool.PoolState.Completed), "state completed");
    }

    function test_ClaimYieldAndZeroClaim() public {
        _invest(alice, 60_000e6);
        _invest(bob, 40_000e6);

        vm.prank(platformAdmin);
        pool.activatePool();
        acl.cleanTransientStorage();

        _depositRevenue(startup, 1_000_000e6);

        uint64 aliceBefore = _balanceOf(alice);
        vm.prank(alice);
        pool.claimYield();
        acl.cleanTransientStorage();

        assertEq(_balanceOf(alice), aliceBefore + 59_400e6, "alice received yield");
        (,, euint64 aClaimable, euint64 aClaimed) = pool.getMyPosition(alice);
        assertEq(executor.decryptForTest(aClaimable), 0, "alice claimable zeroed");
        assertEq(executor.decryptForTest(aClaimed), 59_400e6, "alice claimed updated");

        // Second claim with 0 pending yield does not revert and transfers 0.
        vm.prank(alice);
        pool.claimYield();
        acl.cleanTransientStorage();

        assertEq(_balanceOf(alice), aliceBefore + 59_400e6, "zero claim unchanged balance");
        (,, euint64 aClaimableAfterZero, euint64 aClaimedAfterZero) = pool.getMyPosition(alice);
        assertEq(executor.decryptForTest(aClaimableAfterZero), 0, "claimable still 0");
        assertEq(executor.decryptForTest(aClaimedAfterZero), 59_400e6, "claimed still 59.4k");

        // Non-investor claim reverts.
        vm.prank(stranger);
        vm.expectRevert("No position");
        pool.claimYield();

        // Claims continue working after completePool().
        _depositRevenue(oracle, 500_000e6);
        vm.prank(platformAdmin);
        pool.completePool();

        vm.prank(alice);
        pool.claimYield();
        acl.cleanTransientStorage();

        assertEq(_balanceOf(alice), aliceBefore + 78_000e6, "alice received full cap");
        (,,, euint64 aFinalClaimed) = pool.getMyPosition(alice);
        assertEq(executor.decryptForTest(aFinalClaimed), 78_000e6, "alice final claimed");
    }

    function test_AclIsolationAndUnauthorizedDeposit() public {
        // Record logs across invest, depositRevenue, and claimYield to verify no plaintext amounts leak.
        vm.recordLogs();

        _invest(alice, 60_000e6);
        _invest(alice, 10_000e6); // Second deposit refreshes ACLs on overwritten handles.
        _invest(bob, 30_000e6);

        // Before activation, depositRevenue reverts.
        (externalEuint64 preRev, bytes memory preProof) = executor.createEncryptedInput(
            100_000e6,
            startup,
            address(pool)
        );
        vm.prank(startup);
        vm.expectRevert("Pool not active");
        pool.depositRevenue(preRev, preProof);

        vm.prank(platformAdmin);
        pool.activatePool();
        acl.cleanTransientStorage();

        // Unauthorized depositor reverts.
        (externalEuint64 badRev, bytes memory badProof) = executor.createEncryptedInput(
            100_000e6,
            alice,
            address(pool)
        );
        vm.prank(alice);
        vm.expectRevert("Unauthorized depositor");
        pool.depositRevenue(badRev, badProof);

        // Non-owner completePool reverts.
        vm.prank(startup);
        vm.expectRevert();
        pool.completePool();

        _depositRevenue(startup, 500_000e6);

        vm.prank(alice);
        pool.claimYield();
        acl.cleanTransientStorage();

        // Verify persistent ACL matrix for Alice's position handles.
        (euint64 aPrincipal, euint64 aCap, euint64 aClaimable, euint64 aClaimed) = pool.getMyPosition(alice);
        bytes32[4] memory aliceHandles = [
            euint64.unwrap(aPrincipal),
            euint64.unwrap(aCap),
            euint64.unwrap(aClaimable),
            euint64.unwrap(aClaimed)
        ];
        address[5] memory forbiddenForAlice = [bob, startup, platformAdmin, oracle, stranger];

        for (uint256 i = 0; i < aliceHandles.length; i++) {
            assertTrue(acl.persistAllowed(aliceHandles[i], address(pool)), "pool allowed on alice handle");
            assertTrue(acl.persistAllowed(aliceHandles[i], alice), "alice allowed on own handle");
            for (uint256 j = 0; j < forbiddenForAlice.length; j++) {
                assertFalse(
                    acl.isAllowed(aliceHandles[i], forbiddenForAlice[j]),
                    "unauthorized addr must not read alice handle"
                );
            }
        }

        // Verify persistent ACL matrix for pool totals.
        (euint64 totalPrincipal, euint64 totalRepaid) = pool.getPoolTotals();
        bytes32[2] memory totalHandles = [euint64.unwrap(totalPrincipal), euint64.unwrap(totalRepaid)];
        address[4] memory forbiddenForTotals = [alice, bob, oracle, stranger];

        for (uint256 i = 0; i < totalHandles.length; i++) {
            assertTrue(acl.persistAllowed(totalHandles[i], address(pool)), "pool allowed on total");
            assertTrue(acl.persistAllowed(totalHandles[i], startup), "startup allowed on total");
            assertTrue(acl.persistAllowed(totalHandles[i], platformAdmin), "admin allowed on total");
            for (uint256 j = 0; j < forbiddenForTotals.length; j++) {
                assertFalse(
                    acl.isAllowed(totalHandles[i], forbiddenForTotals[j]),
                    "investor/stranger must not read pool totals"
                );
            }
        }

        // Verify pool emitted no plaintext amounts in its event data.
        Vm.Log[] memory logs = vm.getRecordedLogs();
        for (uint256 i = 0; i < logs.length; i++) {
            if (logs[i].emitter == address(pool)) {
                assertEq(logs[i].data.length, 0, "pool events must not contain unencrypted amount payloads");
            }
        }
    }

    function test_BscTestnetConfig() public {
        vm.chainId(97);

        // Etch mocks at Zama's official BSC Testnet addresses to confirm ZamaBscConfig wires them.
        address bscAcl = 0x9Adac873Ae2f737AF011f0778305Cff0B220ac36;
        address bscCoproc = 0x24f6bBCd97E2FE90E43cb9C32B89A9828d8Ece08;

        MockACL tempAcl = new MockACL(bscCoproc);
        vm.etch(bscAcl, address(tempAcl).code);
        MockACL bscAclMock = MockACL(bscAcl);

        MockFHEVMExecutor tempExec = new MockFHEVMExecutor(bscAclMock);
        vm.etch(bscCoproc, address(tempExec).code);
        MockFHEVMExecutor(bscCoproc).setACL(bscAclMock);

        MockCUSDC bscUSDC = new MockCUSDC();
        ConfidentialRBFPool bscPool = new ConfidentialRBFPool(
            address(bscUSDC),
            startup,
            oracle,
            platformAdmin,
            platformFeeRecipient,
            FUNDING_GOAL,
            REVENUE_SHARE_BPS,
            ORIGINATION_FEE_BPS,
            SERVICING_FEE_BPS
        );

        assertEq(bscPool.confidentialProtocolId(), 10001, "BSC testnet protocol id");
        (euint64 tp, euint64 tr) = bscPool.getPoolTotals();
        assertTrue(bscAclMock.persistAllowed(euint64.unwrap(tp), startup), "BSC ACL wired for totalPrincipal");
        assertTrue(bscAclMock.persistAllowed(euint64.unwrap(tr), platformAdmin), "BSC ACL wired for totalRepaid");
    }
}
