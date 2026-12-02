// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Test} from "forge-std/Test.sol";
import {IdentityRegistry} from "../src/IdentityRegistry.sol";
import {SecurityToken} from "../src/SecurityToken.sol";

/// @dev Two account institutions (A, B), investors under each, one registry operator and one agent per institution.
abstract contract BaseTest is Test {
    bytes32 internal constant INSTITUTION_A = "INST-A";
    bytes32 internal constant INSTITUTION_B = "INST-B";

    address internal admin = makeAddr("admin");
    address internal registrar = makeAddr("registrar");
    address internal agentA = makeAddr("agentA");
    address internal agentB = makeAddr("agentB");
    address internal alice = makeAddr("alice"); // INST-A
    address internal bob = makeAddr("bob"); // INST-A
    address internal carol = makeAddr("carol"); // INST-B
    address internal outsider = makeAddr("outsider"); // never registered
    address internal bank = makeAddr("bank"); // pledgee

    IdentityRegistry internal registry;
    SecurityToken internal token;

    uint256 private _nonce;

    function setUp() public virtual {
        registry = new IdentityRegistry(admin);
        token = new SecurityToken("Seoul Office REIT 1", "SOR1", "KR0000000001", registry, admin);

        vm.startPrank(admin);
        registry.grantRole(registry.REGISTRAR_ROLE(), registrar);
        token.grantRole(token.REGISTRAR_ROLE(), registrar);
        token.grantRole(token.PAUSER_ROLE(), admin);
        token.setAgent(agentA, INSTITUTION_A);
        token.setAgent(agentB, INSTITUTION_B);
        vm.stopPrank();

        vm.startPrank(registrar);
        registry.register(alice, keccak256("investor-alice"), INSTITUTION_A);
        registry.register(bob, keccak256("investor-bob"), INSTITUTION_A);
        registry.register(carol, keccak256("investor-carol"), INSTITUTION_B);
        vm.stopPrank();
    }

    /// @dev A fresh instruction id, like the slip number an institution would assign.
    function nextId() internal returns (bytes32) {
        return keccak256(abi.encode("instruction", ++_nonce));
    }

    function issueTo(address to, uint256 amount) internal {
        vm.prank(registrar);
        token.issue(nextId(), to, amount);
    }
}
