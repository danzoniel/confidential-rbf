// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import "./RBFPool.sol";
import "@openzeppelin/contracts/access/Ownable.sol";

contract RBFPoolFactory is Ownable {
    address public immutable paymentToken; // USDC
    address public platformFeeRecipient;
    address public defaultPool;
    
    address[] public allPools;
    mapping(address => address[]) public startupPools;

    event PoolCreated(
        address indexed poolAddress,
        address indexed startup,
        uint256 fundingGoal,
        uint256 capMultiplierBps,
        uint256 duration
    );

    constructor(
        address _paymentToken,
        address _platformFeeRecipient,
        address _defaultPool
    ) Ownable(msg.sender) {
        require(_paymentToken != address(0), "Invalid token");
        require(_platformFeeRecipient != address(0), "Invalid fee recipient");
        require(_defaultPool != address(0), "Invalid default pool");

        paymentToken = _paymentToken;
        platformFeeRecipient = _platformFeeRecipient;
        defaultPool = _defaultPool;
    }

    function setPlatformFeeRecipient(address _newRecipient) external onlyOwner {
        require(_newRecipient != address(0), "Invalid address");
        platformFeeRecipient = _newRecipient;
    }

    function setDefaultPool(address _newDefaultPool) external onlyOwner {
        require(_newDefaultPool != address(0), "Invalid address");
        defaultPool = _newDefaultPool;
    }

    /// @notice Cria uma nova pool passando todos os parâmetros e taxas configuradas
    function createPool(
        string memory _tokenName,
        string memory _tokenSymbol,
        address _startup,
        uint256 _fundingGoal,
        uint256 _duration,
        uint256 _capMultiplierBps,
        uint256 _platformOriginationFeeBps,
        uint256 _defaultFundFeeBps,
        uint256 _platformServicingFeeBps
    ) external returns (address poolAddress) {
        if (msg.sender != owner()) {
            require(_platformOriginationFeeBps >= 100, "Origination fee too low");
            require(_defaultFundFeeBps >= 300, "Default fund fee too low");
            require(_platformServicingFeeBps >= 100, "Servicing fee too low");
        }
        RBFPool newPool = new RBFPool(
            _tokenName,
            _tokenSymbol,
            paymentToken,
            _startup,
            owner(),
            platformFeeRecipient,
            defaultPool,
            _fundingGoal,
            _duration,
            _capMultiplierBps,
            _platformOriginationFeeBps,
            _defaultFundFeeBps,
            _platformServicingFeeBps
        );

        poolAddress = address(newPool);
        allPools.push(poolAddress);
        startupPools[_startup].push(poolAddress);

        emit PoolCreated(
            poolAddress,
            _startup,
            _fundingGoal,
            _capMultiplierBps,
            _duration
        );
    }

    function totalPools() external view returns (uint256) {
        return allPools.length;
    }
}