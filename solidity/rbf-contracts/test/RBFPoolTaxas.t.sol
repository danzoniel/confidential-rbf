// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "forge-std/Test.sol";
import "src/RBFPool.sol";
import "src/DefaultPool.sol";
import "@openzeppelin/contracts/token/ERC20/ERC20.sol";

contract MockUSDC is ERC20 {
    constructor() ERC20("USD Coin", "USDC") {
        _mint(msg.sender, 1_000_000 * 1e6);
    }
    function decimals() public pure override returns (uint8) { return 6; }
}

contract RBFPoolTaxasTest is Test {
    RBFPool public pool;
    DefaultPool public defaultPool;
    MockUSDC public usdc;

    address public admin = address(1);
    address public platformFeeRecipient = address(2);
    address public startup = address(3);
    address public investorA = address(4);
    address public investorB = address(5);

    // Parâmetros da Captação
    uint256 public fundingGoal = 100_000 * 1e6; // $100k USDC
    uint256 public duration = 30 days;
    uint256 public capMultiplierBps = 13000;    // 1.30x -> $130k cap total
    
    // Taxas
    uint256 public platformOriginationFeeBps = 400; // 4% -> $4,000
    uint256 public defaultFundFeeBps = 300;         // 3% -> $3,000
    uint256 public platformServicingFeeBps = 100;   // 1% sobre royalties

    function setUp() public {
        usdc = new MockUSDC();

        // 1. Faz o deploy do DefaultPool
        vm.prank(admin);
        defaultPool = new DefaultPool(address(usdc), admin);

        // 2. Faz o deploy do RBFPool
        vm.prank(admin);
        pool = new RBFPool(
            "",
            "",
            address(usdc),
            startup,
            admin,
            platformFeeRecipient,
            address(defaultPool),
            fundingGoal,
            duration,
            capMultiplierBps,
            platformOriginationFeeBps,
            defaultFundFeeBps,
            platformServicingFeeBps
        );

        // 3. Distribui saldos de teste
        usdc.transfer(investorA, 60_000 * 1e6);
        usdc.transfer(investorB, 40_000 * 1e6);
        usdc.transfer(startup, 200_000 * 1e6);

        // 4. Concede aprovações (Approvals)
        vm.prank(investorA);
        usdc.approve(address(pool), type(uint256).max);

        vm.prank(investorB);
        usdc.approve(address(pool), type(uint256).max);

        vm.prank(startup);
        usdc.approve(address(pool), type(uint256).max);
    }

    function test_FundingAndFeeSplitsOnActivation() public {
        // Investidor A coloca $60k
        vm.prank(investorA);
        pool.invest(60_000 * 1e6);

        // Investidor B completa com $40k -> Bate a meta e dispara a ativação
        vm.prank(investorB);
        pool.invest(40_000 * 1e6);

        assertEq(uint(pool.state()), uint(RBFPool.PoolState.Active));

        // 1. Verifica taxa de originação repassada para a carteira da plataforma (4% de $100k = $4,000)
        uint256 expectedPlatformFee = 4_000 * 1e6;
        assertEq(usdc.balanceOf(platformFeeRecipient), expectedPlatformFee);

        // 2. Verifica taxa enviada para o Fundo Garantidor (3% de $100k = $3,000)
        uint256 expectedDefaultFundFee = 3_000 * 1e6;
        assertEq(usdc.balanceOf(address(defaultPool)), expectedDefaultFundFee);
        assertEq(defaultPool.totalReserve(), expectedDefaultFundFee);

        // 3. Verifica alocação líquida destinada para a startup (93% de $100k = $93,000)
        uint256 expectedNetStartup = 93_000 * 1e6;
        assertEq(pool.netStartupAllocation(), expectedNetStartup);

        // 4. Garante que o saldo restante no contrato do pool corresponde exatamente ao valor líquido da startup
        assertEq(usdc.balanceOf(address(pool)), expectedNetStartup);
    }

    function test_TrancheUnlockCannotExceedNetAllocation() public {
        // Completa a captação
        vm.prank(investorA);
        pool.invest(60_000 * 1e6);
        vm.prank(investorB);
        pool.invest(40_000 * 1e6);

        // Tentar desbloquear o valor bruto ($100k) deve reverter, pois o limite líquido é $93k
        vm.prank(admin);
        vm.expectRevert("Exceeds net startup allocation");
        pool.unlockTranche(100_000 * 1e6);

        // Desbloqueia 50% do líquido ($46,500) com sucesso
        vm.prank(admin);
        pool.unlockTranche(46_500 * 1e6);

        vm.prank(startup);
        pool.withdrawUnlockedFunds();
        assertEq(usdc.balanceOf(startup), (200_000 + 46_500) * 1e6);
    }

    function test_ServicingFeeOnRoyaltyDepositAndClaims() public {
        // Completa captação
        vm.prank(investorA);
        pool.invest(60_000 * 1e6); // 60% de cota
        vm.prank(investorB);
        pool.invest(40_000 * 1e6); // 40% de cota

        uint256 platformFeeBefore = usdc.balanceOf(platformFeeRecipient); // Já tem $4,000 da originação

        // Startup deposita $10,000 de royalty no mês 1
        uint256 grossRoyalty = 10_000 * 1e6;
        vm.prank(startup);
        pool.depositRoyalty(grossRoyalty);

        // Taxa de servicing esperada: 1% de $10,000 = $100
        uint256 expectedServicingFee = 100 * 1e6;

        // 1. Verifica se a taxa de servicing foi transferida imediatamente para a plataforma
        assertEq(usdc.balanceOf(platformFeeRecipient), platformFeeBefore + expectedServicingFee);

        // 2. Verifica se os investidores recebem a fatia pro-rata baseada no valor LÍQUIDO ($9,900)
        // Investidor A (60%): 60% de $9,900 = $5,940
        vm.prank(investorA);
        pool.claimRoyalty();
        assertEq(usdc.balanceOf(investorA), 5_940 * 1e6);

        // Investidor B (40%): 40% de $9,900 = $3,960
        vm.prank(investorB);
        pool.claimRoyalty();
        assertEq(usdc.balanceOf(investorB), 3_960 * 1e6);
    }

    function test_DefaultPoolCompensation() public {
        // Ativa a pool para alimentar o DefaultPool com $3,000
        vm.prank(investorA);
        pool.invest(60_000 * 1e6);
        vm.prank(investorB);
        pool.invest(40_000 * 1e6);

        // Simula inadimplência e compensação de $1,000 para o investidor A pelo Admin
        vm.prank(admin);
        pool.declareDefault();
        assertEq(uint(pool.state()), uint(RBFPool.PoolState.Defaulted));

        uint256 investorABalanceBefore = usdc.balanceOf(investorA);

        vm.prank(admin);
        defaultPool.compensateLoss(address(pool), investorA, 1_000 * 1e6);

        assertEq(usdc.balanceOf(investorA), investorABalanceBefore + 1_000 * 1e6);
        assertEq(defaultPool.totalReserve(), 2_000 * 1e6); // Sobram $2,000 no fundo
    }
}