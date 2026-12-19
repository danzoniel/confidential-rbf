// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import "forge-std/Script.sol";
import "forge-std/console.sol";
import "src/RBFPoolFactory.sol";
import "src/DefaultPool.sol";
import "src/RBFPool.sol";
import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
    
contract MockUSDC is ERC20 {
    constructor() ERC20("USDC Coin", "USDC") {
        _mint(msg.sender, 10_000_000 * 1e6);
    } 
    function decimals() public pure override returns (uint8) { return 6; }
    function mint(address to, uint256 amount) external {
        _mint(to, amount);
    }
}

contract DeployLocalScript is Script {
    function run() external {
        // Anvil default account #0 private key
        uint256 deployerKey = 0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80;
        address deployer = vm.addr(deployerKey);
        address plataformFeeRecipient = address(0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC);
        // Anvil account #1 as sample startup
        address sampleStartup = address(0x70997970C51812dc3A010C7d01b50e0d17dc79C8);
    
        vm.startBroadcast(deployerKey);

        MockUSDC usdc = new MockUSDC();
        console.log("MockUSDC deployed at:", address(usdc));

        DefaultPool defaultPool = new DefaultPool(address(usdc), deployer);
        console.log("DefaultPool deployed at:", address(defaultPool));

        RBFPoolFactory factory = new RBFPoolFactory(
            address(usdc),
            plataformFeeRecipient,
            address(defaultPool)
        );
        console.log("RBFPoolFactory deployed at:", address(factory));

        // Create a Demo RBFPool: $100k goal, 1.30x cap, 90 days duration
        uint256 fundingGoal = 100_000 * 1e6; // 100k USDC
        address poolAddr = factory.createPool(
            "Demo Startup RBF",
            "dSTART",
            sampleStartup,
            fundingGoal,
            90 days,
            13000, // 1.30x cap
            400,   // 4% origination fee
            300,   // 3% default fund fee
            100    // 1% servicing fee
        );
        console.log("Demo RBFPool created at:", poolAddr);

        RBFPool pool = RBFPool(poolAddr);

        // Deployer invests 100% of the funding goal to activate the pool
        usdc.approve(poolAddr, fundingGoal);
        pool.invest(fundingGoal);
        console.log("Demo RBFPool funded and activated. State:", uint256(pool.state()));

        // Deployer (Oracle) approves maximum USDC to pool so oracle can execute depositRoyalty
        usdc.approve(poolAddr, type(uint256).max);
        console.log("Deployer approved max USDC for pool royalty deposits");

        vm.stopBroadcast();

        console.log("\n--- Copy these to engine/.env ---");
        console.log("FACTORY_ADDRESS=%s", address(factory));
        console.log("DEFAULT_POOL_ADDRESS=%s", address(defaultPool));
        console.log("DEMO_POOL_ADDRESS=%s", poolAddr);
        console.log("USDC_ADDRESS=%s", address(usdc));
    }
}