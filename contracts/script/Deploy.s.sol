// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Script, console} from "forge-std/Script.sol";
import {IdentityRegistry} from "../src/IdentityRegistry.sol";
import {SecurityToken} from "../src/SecurityToken.sol";

/// @notice Deploys the registry and the token, and gives the deployer the operator roles for a demo network.
/// @dev The key is read from DEPLOYER_PRIVATE_KEY (with or without 0x) so it never appears on a command line:
///        DEPLOYER_PRIVATE_KEY=... forge script script/Deploy.s.sol --rpc-url $RPC_URL --broadcast
///      Optional env: TOKEN_NAME, TOKEN_SYMBOL, SECURITY_CODE, AGENT_INST_A, AGENT_INST_B, DEPLOYMENT_FILE.
///      AGENT_INST_A / AGENT_INST_B appoint the account institutions' agents (addresses only).
///      DEPLOYMENT_FILE (e.g. ../deployments/3643.json) records the addresses for the off-chain services.
contract Deploy is Script {
    bytes32 internal constant INSTITUTION_A = "INST-A";
    bytes32 internal constant INSTITUTION_B = "INST-B";

    function run() external returns (IdentityRegistry registry, SecurityToken token) {
        string memory name = vm.envOr("TOKEN_NAME", string("Seoul Office REIT 1"));
        string memory symbol = vm.envOr("TOKEN_SYMBOL", string("SOR1"));
        string memory securityCode = vm.envOr("SECURITY_CODE", string("KR0000000001"));
        address agentA = vm.envOr("AGENT_INST_A", address(0));
        address agentB = vm.envOr("AGENT_INST_B", address(0));

        // Read before broadcasting: the contracts land in a later block, so indexing from here misses nothing.
        uint256 startBlock = block.number;

        uint256 key = _deployerKey();
        // msg.sender is not the broadcaster when the key is passed to startBroadcast; derive it from the key.
        address operator = vm.addr(key);
        vm.startBroadcast(key);
        registry = new IdentityRegistry(operator);
        token = new SecurityToken(name, symbol, securityCode, registry, operator);
        registry.grantRole(registry.REGISTRAR_ROLE(), operator);
        token.grantRole(token.REGISTRAR_ROLE(), operator);
        token.grantRole(token.PAUSER_ROLE(), operator);
        if (agentA != address(0)) token.setAgent(agentA, INSTITUTION_A);
        if (agentB != address(0)) token.setAgent(agentB, INSTITUTION_B);
        vm.stopBroadcast();

        console.log("IdentityRegistry", address(registry));
        console.log("SecurityToken   ", address(token));
        console.log("Operator        ", operator);

        string memory file = vm.envOr("DEPLOYMENT_FILE", string(""));
        if (bytes(file).length > 0) {
            string memory json = "deployment";
            vm.serializeUint(json, "chainId", block.chainid);
            vm.serializeUint(json, "startBlock", startBlock);
            vm.serializeAddress(json, "operator", operator);
            vm.serializeAddress(json, "agentInstA", agentA);
            vm.serializeAddress(json, "agentInstB", agentB);
            vm.serializeAddress(json, "identityRegistry", address(registry));
            vm.writeJson(vm.serializeAddress(json, "securityToken", address(token)), file);
            console.log("Deployment file ", file);
        }
    }

    /// @dev MetaMask exports keys without the 0x prefix; accept both forms.
    function _deployerKey() internal view returns (uint256) {
        string memory raw = vm.envString("DEPLOYER_PRIVATE_KEY");
        if (bytes(raw).length == 64) raw = string.concat("0x", raw);
        return vm.parseUint(raw);
    }
}
