// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {ConfidentialRBFPool} from "./ConfidentialRBFPool.sol";

/**
 * @title ConfidentialRBFPoolFactory
 * @notice Deploys and tracks `ConfidentialRBFPool` instances settled in ERC-7984 `cUSDCMock`
 *         on BNB Smart Chain (BSC) Testnet (Chain ID 97).
 */
contract ConfidentialRBFPoolFactory is Ownable {
    address public immutable cUSDC;
    address public platformFeeRecipient;

    address[] public allPools;
    mapping(address => address[]) public startupPools;

    event PoolCreated(
        address indexed poolAddress,
        address indexed startup,
        uint64 fundingGoal,
        uint64 revenueShareBps
    );
    event PlatformFeeRecipientUpdated(address indexed previousRecipient, address indexed newRecipient);

    constructor(address _cUSDC, address _platformFeeRecipient) Ownable(msg.sender) {
        require(_cUSDC != address(0), "Invalid cUSDC");
        require(_platformFeeRecipient != address(0), "Invalid fee recipient");

        cUSDC = _cUSDC;
        platformFeeRecipient = _platformFeeRecipient;
    }

    /**
     * @notice Updates the platform fee recipient used for newly created pools.
     */
    function setPlatformFeeRecipient(address _newRecipient) external onlyOwner {
        require(_newRecipient != address(0), "Invalid address");
        address previous = platformFeeRecipient;
        platformFeeRecipient = _newRecipient;
        emit PlatformFeeRecipientUpdated(previous, _newRecipient);
    }

    /**
     * @notice Deploys a new `ConfidentialRBFPool` owned by the factory owner (`platformAdmin`).
     */
    function createPool(
        address _startup,
        address _oracle,
        uint64 _fundingGoal,
        uint64 _revenueShareBps,
        uint64 _platformOriginationFeeBps,
        uint64 _platformServicingFeeBps
    ) external returns (address poolAddress) {
        ConfidentialRBFPool newPool = new ConfidentialRBFPool(
            cUSDC,
            _startup,
            _oracle,
            owner(),
            platformFeeRecipient,
            _fundingGoal,
            _revenueShareBps,
            _platformOriginationFeeBps,
            _platformServicingFeeBps
        );

        poolAddress = address(newPool);
        allPools.push(poolAddress);
        startupPools[_startup].push(poolAddress);

        emit PoolCreated(poolAddress, _startup, _fundingGoal, _revenueShareBps);
    }

    /**
     * @notice Returns the total number of pools created by this factory.
     */
    function totalPools() external view returns (uint256) {
        return allPools.length;
    }

    /**
     * @notice Returns all pool addresses deployed for `startup`.
     */
    function getStartupPools(address startup) external view returns (address[] memory) {
        return startupPools[startup];
    }
}
