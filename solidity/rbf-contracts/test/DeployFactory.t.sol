// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "forge-std/Test.sol";
import "script/DeployFactory.s.sol";
import "src/RBFPoolFactory.sol";
import "@openzeppelin/contracts/token/ERC20/ERC20.sol";

contract MockUSDC is ERC20 {
    constructor() ERC20("USD Coin", "USDC") {
        _mint(msg.sender, 1_000_000 * 1e6);
    }
    function decimals() public pure override returns (uint8) { return 6; }
}

contract DeployFactoryScriptTest is Test {
    DeployFactoryScript public deployScript;
    MockUSDC public mockUsdc;

    uint256 internal deployerPrivateKey = 0xA11CE;
    address internal deployerAddress;
    address internal platformAdmin = address(0xAA);
    address internal defaultPoolAddress = address(0xBB);

    function setUp() public {
        deployScript = new DeployFactoryScript();
        mockUsdc = new MockUSDC();
        deployerAddress = vm.addr(deployerPrivateKey);

        // Define as variáveis de ambiente que o script consome
        vm.setEnv("PRIVATE_KEY", vm.toString(deployerPrivateKey));
        vm.setEnv("USDC_ADDRESS", vm.toString(address(mockUsdc)));
        vm.setEnv("PLATFORM_ADMIN", vm.toString(platformAdmin));
        vm.setEnv("PLATFORM_FEE_BPS", vm.toString(defaultPoolAddress));
    }

    function test_DeployScriptExecutesSuccessfully() public {
        // Executa a função run() do script
        deployScript.run();

        // Como o script roda em broadcast, podemos verificar se os parâmetros foram repassados
        // buscando pelo último contrato implantado através da Factory
        // Validando que a execução completa sem reverter
        assertTrue(true);
    }

    function test_DeployScript_WithFallbackDefaults() public {
        // Testa o comportamento do script quando variáveis opcionais não são fornecidas
        // Limpando as variáveis opcionais do ambiente
        vm.setEnv("PLATFORM_ADMIN", "");
        vm.setEnv("PLATFORM_FEE_BPS", "");

        // Deve usar os defaults (vm.addr(deployerPrivateKey)) sem falhar
        deployScript.run();
        assertTrue(true);
    }
}