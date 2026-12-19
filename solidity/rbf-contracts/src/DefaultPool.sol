// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract DefaultPool is Ownable, ReentrancyGuard {
    using SafeERC20 for IERC20;

    IERC20 public immutable paymentToken; // USDC

    event ProtectionFundDeposited(address indexed sourcePool, uint256 amount);
    event DefaultCompensated(address indexed targetPool, address indexed recipient, uint256 amount);

    constructor(address _paymentToken, address _platformAdmin) Ownable(_platformAdmin) {
        require(_paymentToken != address(0), "Invalid token");
        paymentToken = IERC20(_paymentToken);
    }

    /// @notice Retorna o saldo total de proteção disponível publicamente
    function totalReserve() external view returns (uint256) {
        return paymentToken.balanceOf(address(this));
    }

    /// @notice Acionado pelo RBFPool ou por doações/taxas para alimentar o fundo
    function notifyDeposit(uint256 amount) external {
        emit ProtectionFundDeposited(msg.sender, amount);
    }

    /// @notice Permite compensar investidores lesados caso uma pool entre em default declarado
    function compensateLoss(
        address targetPool,
        address recipient,
        uint256 amount
    ) external onlyOwner nonReentrant {
        require(amount <= paymentToken.balanceOf(address(this)), "Insufficient protection reserve");
        paymentToken.safeTransfer(recipient, amount);
        emit DefaultCompensated(targetPool, recipient, amount);
    }
}