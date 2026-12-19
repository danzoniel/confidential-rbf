// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Script, console} from "forge-std/Script.sol";
import {ConfidentialRBFPoolFactory} from "../src/ConfidentialRBFPoolFactory.sol";

/**
 * @title DeployConfidentialFactoryScript
 * @notice Deploys `ConfidentialRBFPoolFactory` to BNB Smart Chain (BSC) Testnet (Chain ID 97).
 * @dev    Expects `PRIVATE_KEY`, `CUSDC_MOCK_ADDRESS`, and optionally `PLATFORM_FEE_RECIPIENT`.
 */
contract DeployConfidentialFactoryScript is Script {
    uint256 public constant BSC_TESTNET_CHAIN_ID = 97;

    function run() external returns (ConfidentialRBFPoolFactory factory) {
        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        address deployer = vm.addr(deployerPrivateKey);
        address cUSDCAddress = vm.envAddress("CUSDC_MOCK_ADDRESS");
        address platformFeeRecipient = vm.envOr("PLATFORM_FEE_RECIPIENT", deployer);

        require(cUSDCAddress != address(0), "CUSDC_MOCK_ADDRESS is zero");
        require(platformFeeRecipient != address(0), "PLATFORM_FEE_RECIPIENT is zero");

        vm.startBroadcast(deployerPrivateKey);
        factory = new ConfidentialRBFPoolFactory(cUSDCAddress, platformFeeRecipient);
        vm.stopBroadcast();

        console.log("Chain ID:", block.chainid);
        console.log("ConfidentialRBFPoolFactory deployed at:", address(factory));
        console.log("Configured cUSDCMock:", cUSDCAddress);
        console.log("Platform fee recipient:", platformFeeRecipient);
        console.log("Owner (Platform Admin):", factory.owner());
    }
}
