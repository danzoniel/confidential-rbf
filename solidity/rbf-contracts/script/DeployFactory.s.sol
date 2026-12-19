// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "forge-std/Script.sol";
import "forge-std/console.sol";
import "src/RBFPoolFactory.sol";

contract DeployFactoryScript is Script {
    function run() external {
        // Lê a chave privada do arquivo .env
        uint256 deployerPrivateKey = vm.envUint("PRIVATE_KEY");
        
        // Endereço oficial do USDC (exemplo: Base Sepolia Testnet)
        // Para Mainnet Base: 0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913
        // Para Base Sepolia: 0x036CbD53842c5426634e7929541eC2318f3dCF7e
        address usdcAddress = vm.envOr("USDC_ADDRESS", address(0x036CbD53842c5426634e7929541eC2318f3dCF7e));

        vm.startBroadcast(deployerPrivateKey);

        // Parâmetros adicionais do construtor
        address platformAdmin = vm.envOr("PLATFORM_ADMIN", vm.addr(deployerPrivateKey));
        address platformFeeRecipient = vm.envOr("PLATFORM_FEE_RECIPIENT", vm.addr(deployerPrivateKey));

        // Faz o deploy da Factory uma única vez
        RBFPoolFactory factory = new RBFPoolFactory(usdcAddress, platformAdmin, platformFeeRecipient);

        vm.stopBroadcast();

        console.log("RBFPoolFactory deployed at:", address(factory));
        console.log("Configured USDC Token:", usdcAddress);
        console.log("Owner (Platform Admin):", factory.owner());
    }
}