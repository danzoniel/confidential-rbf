// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {ZamaBscConfig} from "@fhevm/solidity/config/ZamaConfig.sol";
import {ERC7984} from "@openzeppelin/confidential-contracts/token/ERC7984/ERC7984.sol";
import {FHE, euint64} from "@fhevm/solidity/lib/FHE.sol";

/// @notice Local Anvil 6-decimal USDCMock with open faucet minting.
contract LocalUSDCMock is ERC20 {
    constructor() ERC20("USD Coin Mock", "USDCMock") {}

    function decimals() public pure override returns (uint8) {
        return 6;
    }

    function mint(address to, uint256 amount) external {
        _mint(to, amount);
    }
}

/// @notice Local Anvil ERC-7984 confidential wrapper around LocalUSDCMock.
contract LocalCUSDC is ZamaBscConfig, ERC7984 {
    using SafeERC20 for IERC20;

    IERC20 public immutable underlying;

    constructor(address _underlying) ERC7984("Confidential USDC Mock", "cUSDC", "") {
        underlying = IERC20(_underlying);
    }

    function wrap(address to, uint256 amount) external returns (euint64) {
        require(amount <= type(uint64).max, "Amount exceeds uint64");
        underlying.safeTransferFrom(msg.sender, address(this), amount);
        return _mint(to, FHE.asEuint64(uint64(amount)));
    }
}
