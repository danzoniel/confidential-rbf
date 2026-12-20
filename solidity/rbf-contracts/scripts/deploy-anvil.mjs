import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..', '..');
const contractsRoot = path.resolve(repoRoot, 'solidity', 'rbf-contracts');
const outDir = path.resolve(contractsRoot, 'out');

const require = createRequire(import.meta.url);
const { ethers } = require(path.resolve(repoRoot, 'engine', 'fhe-sidecar', 'node_modules', 'ethers'));

const RPC_URL = process.env.ANVIL_RPC_URL || 'http://127.0.0.1:8545';
const LOCAL_ACL_ADDR = '0x50157CFfD6bBFA2DECe204a89ec419c23ef5755D';
const LOCAL_EXECUTOR_ADDR = '0xe3a9105a3a932253A70F126eb1E3b589C643dD24';

function loadArtifact(relPath) {
  const fullPath = path.join(outDir, relPath);
  return JSON.parse(fs.readFileSync(fullPath, 'utf8'));
}

async function rpc(provider, method, params) {
  return provider.send(method, params);
}

async function main() {
  const provider = new ethers.JsonRpcProvider(RPC_URL);
  const rawDeployer = new ethers.Wallet(
    '0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80', // Anvil #0
    provider,
  );
  const deployer = new ethers.NonceManager(rawDeployer);
  const deployerAddr = await deployer.getAddress();

  const mockAclArtifact = loadArtifact('ConfidentialRBFPool.t.sol/MockACL.json');
  const mockExecArtifact = loadArtifact('ConfidentialRBFPool.t.sol/MockFHEVMExecutor.json');
  const usdcArtifact = loadArtifact('LocalAnvilFHE.sol/LocalUSDCMock.json');
  const cusdcArtifact = loadArtifact('LocalAnvilFHE.sol/LocalCUSDC.json');
  const factoryArtifact = loadArtifact('ConfidentialRBFPoolFactory.sol/ConfidentialRBFPoolFactory.json');

  // 1. Deploy MockACL(LOCAL_EXECUTOR_ADDR) and etch runtime code at LOCAL_ACL_ADDR
  const aclFactory = new ethers.ContractFactory(mockAclArtifact.abi, mockAclArtifact.bytecode.object, deployer);
  const tempAcl = await aclFactory.deploy(LOCAL_EXECUTOR_ADDR);
  await tempAcl.waitForDeployment();
  const aclRuntime = await provider.getCode(await tempAcl.getAddress());
  await rpc(provider, 'anvil_setCode', [LOCAL_ACL_ADDR, aclRuntime]);

  // 2. Deploy MockFHEVMExecutor(LOCAL_ACL_ADDR) and etch runtime code + slot 0 at LOCAL_EXECUTOR_ADDR
  const execFactory = new ethers.ContractFactory(mockExecArtifact.abi, mockExecArtifact.bytecode.object, deployer);
  const tempExec = await execFactory.deploy(LOCAL_ACL_ADDR);
  await tempExec.waitForDeployment();
  const execRuntime = await provider.getCode(await tempExec.getAddress());
  await rpc(provider, 'anvil_setCode', [LOCAL_EXECUTOR_ADDR, execRuntime]);
  const slot0 = ethers.zeroPadValue(LOCAL_ACL_ADDR, 32);
  await rpc(provider, 'anvil_setStorageAt', [LOCAL_EXECUTOR_ADDR, '0x0', slot0]);

  // 3. Deploy LocalUSDCMock & LocalCUSDC
  const usdcFactory = new ethers.ContractFactory(usdcArtifact.abi, usdcArtifact.bytecode.object, deployer);
  const usdc = await usdcFactory.deploy();
  await usdc.waitForDeployment();
  const usdcAddr = await usdc.getAddress();

  const cusdcFactory = new ethers.ContractFactory(cusdcArtifact.abi, cusdcArtifact.bytecode.object, deployer);
  const cusdc = await cusdcFactory.deploy(usdcAddr);
  await cusdc.waitForDeployment();
  const cusdcAddr = await cusdc.getAddress();

  // 4. Deploy ConfidentialRBFPoolFactory & create a demo pool
  const poolFactoryFactory = new ethers.ContractFactory(factoryArtifact.abi, factoryArtifact.bytecode.object, deployer);
  const factory = await poolFactoryFactory.deploy(cusdcAddr, deployerAddr);
  await factory.waitForDeployment();
  const factoryAddr = await factory.getAddress();

  const txPool = await factory.createPool(
    deployerAddr, // startup
    deployerAddr, // oracle
    10_000_000_000n, // $10,000 funding goal (6 decimals)
    500n, // 5% revenue share
    400n, // 4% origination fee
    100n, // 1% servicing fee
  );
  await txPool.wait();
  const demoPoolAddr = await factory.allPools(0);

  // 5. Write frontend/.env for local Anvil testing
  const frontendEnvPath = path.resolve(repoRoot, 'frontend', '.env');
  const frontendEnv = [
    'VITE_CHAIN_ID=31337',
    `VITE_ANVIL_RPC_URL=${RPC_URL}`,
    `VITE_FACTORY_ADDRESS=${factoryAddr}`,
    `VITE_USDC_MOCK_ADDRESS=${usdcAddr}`,
    `VITE_CUSDC_MOCK_ADDRESS=${cusdcAddr}`,
    `VITE_DEFAULT_POOL_ADDRESS=${demoPoolAddr}`,
    '',
  ].join('\n');
  fs.writeFileSync(frontendEnvPath, frontendEnv, 'utf8');

  console.log(JSON.stringify({
    chainId: 31337,
    deployer: deployerAddr,
    acl: LOCAL_ACL_ADDR,
    executor: LOCAL_EXECUTOR_ADDR,
    usdcMock: usdcAddr,
    cUsdcMock: cusdcAddr,
    factory: factoryAddr,
    demoPool: demoPoolAddr,
    frontendEnv: frontendEnvPath,
  }, null, 2));
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
