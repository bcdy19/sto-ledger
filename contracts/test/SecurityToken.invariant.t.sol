// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Test} from "forge-std/Test.sol";
import {IdentityRegistry} from "../src/IdentityRegistry.sol";
import {SecurityToken} from "../src/SecurityToken.sol";

/// @dev Drives the token with random registry operations, transfers and replayed instructions.
contract Handler is Test {
    IdentityRegistry internal registry;
    SecurityToken internal token;
    address internal registrar;

    address[] public holders;
    bytes32[] public institutions;
    mapping(bytes32 institution => address agent) public agentOf;
    address[] public pledgees;
    uint16[3] internal reasons = [uint16(100), 205, 316];

    bytes32[] internal usedIds;
    uint256 private _nonce;

    // Ghost accounting: what the off-chain ledger would compute from events alone.
    uint256 public ghostIssued;
    uint256 public ghostRedeemed;
    uint256 public replaySucceeded;

    constructor(IdentityRegistry registry_, SecurityToken token_, address registrar_) {
        registry = registry_;
        token = token_;
        registrar = registrar_;
    }

    function addHolder(address holder) external {
        holders.push(holder);
    }

    function addInstitution(bytes32 institution, address agent) external {
        institutions.push(institution);
        agentOf[institution] = agent;
    }

    function addPledgee(address pledgee) external {
        pledgees.push(pledgee);
    }

    function holderCount() external view returns (uint256) {
        return holders.length;
    }

    function institutionCount() external view returns (uint256) {
        return institutions.length;
    }

    function _id() private returns (bytes32 id) {
        id = keccak256(abi.encode("fuzz", ++_nonce));
        usedIds.push(id);
    }

    function _holder(uint256 seed) private view returns (address) {
        return holders[seed % holders.length];
    }

    function _reason(uint256 seed) private view returns (uint16) {
        return reasons[seed % reasons.length];
    }

    function issue(uint256 seed, uint256 amount) external {
        amount = bound(amount, 1, 1_000_000);
        vm.prank(registrar);
        token.issue(_id(), _holder(seed), amount);
        ghostIssued += amount;
    }

    function redeem(uint256 seed, uint256 amount) external {
        address from = _holder(seed);
        uint256 available = token.availableOf(from);
        if (available == 0) return;
        amount = bound(amount, 1, available);
        vm.prank(registrar);
        token.redeem(_id(), from, amount);
        ghostRedeemed += amount;
    }

    function bookTransfer(uint256 fromSeed, uint256 toSeed, uint256 amount) external {
        address from = _holder(fromSeed);
        address to = _holder(toSeed);
        uint256 available = token.availableOf(from);
        if (from == to || available == 0) return;
        amount = bound(amount, 1, available);
        vm.prank(agentOf[registry.institutionOf(from)]);
        token.bookTransfer(_id(), from, to, amount);
    }

    function holderTransfer(uint256 fromSeed, uint256 toSeed, uint256 amount) external {
        address from = _holder(fromSeed);
        address to = _holder(toSeed);
        uint256 available = token.availableOf(from);
        if (from == to || available == 0) return;
        amount = bound(amount, 1, available);
        vm.prank(from);
        token.transfer(to, amount);
    }

    function pledge(uint256 seed, uint256 pledgeeSeed, uint256 amount) external {
        address holder = _holder(seed);
        uint256 available = token.availableOf(holder);
        if (available == 0) return;
        amount = bound(amount, 1, available);
        vm.prank(registrar);
        token.pledge(_id(), holder, pledgees[pledgeeSeed % pledgees.length], amount);
    }

    function releasePledge(uint256 seed, uint256 pledgeeSeed, uint256 amount) external {
        address holder = _holder(seed);
        address pledgee = pledgees[pledgeeSeed % pledgees.length];
        uint256 pledged = token.pledgedTo(holder, pledgee);
        if (pledged == 0) return;
        amount = bound(amount, 1, pledged);
        vm.prank(registrar);
        token.releasePledge(_id(), holder, pledgee, amount);
    }

    function seize(uint256 seed, uint256 amount) external {
        address holder = _holder(seed);
        uint256 available = token.availableOf(holder);
        if (available == 0) return;
        amount = bound(amount, 1, available);
        vm.prank(registrar);
        token.seize(_id(), holder, amount);
    }

    function releaseSeizure(uint256 seed, uint256 amount) external {
        address holder = _holder(seed);
        uint256 seized = token.seizedOf(holder);
        if (seized == 0) return;
        amount = bound(amount, 1, seized);
        vm.prank(registrar);
        token.releaseSeizure(_id(), holder, amount);
    }

    function restrict(uint256 seed, uint256 reasonSeed, uint256 amount) external {
        address holder = _holder(seed);
        uint256 available = token.availableOf(holder);
        if (available == 0) return;
        amount = bound(amount, 1, available);
        vm.prank(registrar);
        token.restrict(_id(), holder, _reason(reasonSeed), amount);
    }

    function releaseAndRedeem(uint256 seed, uint256 reasonSeed, uint256 amount) external {
        address holder = _holder(seed);
        uint16 reason = _reason(reasonSeed);
        uint256 restricted = token.restrictedOf(holder, reason);
        if (restricted == 0) return;
        uint256 availableAfter = token.availableOf(holder) + restricted;
        amount = bound(amount, 1, availableAfter);
        vm.prank(registrar);
        token.releaseAndRedeem(_id(), holder, reason, restricted, amount);
        ghostRedeemed += amount;
    }

    function releaseAndTransfer(uint256 fromSeed, uint256 toSeed, uint256 reasonSeed, uint256 amount) external {
        address from = _holder(fromSeed);
        address to = _holder(toSeed);
        uint16 reason = _reason(reasonSeed);
        uint256 restricted = token.restrictedOf(from, reason);
        if (from == to || restricted == 0) return;
        amount = bound(amount, 1, token.availableOf(from) + restricted);
        vm.prank(registrar);
        token.releaseAndTransfer(_id(), from, to, reason, restricted, amount);
    }

    /// @dev Replays an instruction id that already ran. It must always revert.
    function replay(uint256 seed, uint256 amount) external {
        if (usedIds.length == 0) return;
        bytes32 id = usedIds[seed % usedIds.length];
        vm.prank(registrar);
        try token.issue(id, _holder(seed), bound(amount, 1, 1_000)) {
            replaySucceeded++;
        } catch {}
    }
}

contract SecurityTokenInvariantTest is Test {
    IdentityRegistry internal registry;
    SecurityToken internal token;
    Handler internal handler;

    function setUp() public {
        address admin = makeAddr("admin");
        address registrar = makeAddr("registrar");
        registry = new IdentityRegistry(admin);
        token = new SecurityToken("Seoul Office REIT 1", "SOR1", "KR0000000001", registry, admin);
        handler = new Handler(registry, token, registrar);

        bytes32[3] memory institutionCodes = [bytes32("INST-A"), "INST-B", "INST-C"];
        vm.startPrank(admin);
        registry.grantRole(registry.REGISTRAR_ROLE(), registrar);
        token.grantRole(token.REGISTRAR_ROLE(), registrar);
        for (uint256 i; i < institutionCodes.length; i++) {
            address agent = makeAddr(string(abi.encodePacked("agent", i)));
            token.setAgent(agent, institutionCodes[i]);
            handler.addInstitution(institutionCodes[i], agent);
        }
        vm.stopPrank();

        vm.startPrank(registrar);
        for (uint256 i; i < 6; i++) {
            address holder = makeAddr(string(abi.encodePacked("holder", i)));
            registry.register(holder, keccak256(abi.encode(holder)), institutionCodes[i % institutionCodes.length]);
            handler.addHolder(holder);
        }
        vm.stopPrank();
        handler.addPledgee(makeAddr("bankA"));
        handler.addPledgee(makeAddr("bankB"));

        targetContract(address(handler));
        bytes4[] memory operations = new bytes4[](12);
        operations[0] = Handler.issue.selector;
        operations[1] = Handler.redeem.selector;
        operations[2] = Handler.bookTransfer.selector;
        operations[3] = Handler.holderTransfer.selector;
        operations[4] = Handler.pledge.selector;
        operations[5] = Handler.releasePledge.selector;
        operations[6] = Handler.seize.selector;
        operations[7] = Handler.releaseSeizure.selector;
        operations[8] = Handler.restrict.selector;
        operations[9] = Handler.releaseAndRedeem.selector;
        operations[10] = Handler.releaseAndTransfer.selector;
        operations[11] = Handler.replay.selector;
        // Only registry operations are fuzzed; the setup helpers (addHolder, ...) are not.
        targetSelector(FuzzSelector({addr: address(handler), selectors: operations}));
    }

    function invariant_SupplyEqualsSumOfBalances() public view {
        uint256 sum;
        for (uint256 i; i < handler.holderCount(); i++) {
            sum += token.balanceOf(handler.holders(i));
        }
        assertEq(sum, token.totalSupply());
    }

    function invariant_SupplyEqualsSumOfInstitutions() public view {
        uint256 sum;
        for (uint256 i; i < handler.institutionCount(); i++) {
            sum += token.institutionBalance(handler.institutions(i));
        }
        assertEq(sum, token.totalSupply());
    }

    function invariant_InstitutionEqualsItsWallets() public view {
        for (uint256 j; j < handler.institutionCount(); j++) {
            bytes32 institution = handler.institutions(j);
            uint256 sum;
            for (uint256 i; i < handler.holderCount(); i++) {
                address holder = handler.holders(i);
                if (registry.institutionOf(holder) == institution) sum += token.balanceOf(holder);
            }
            assertEq(sum, token.institutionBalance(institution));
        }
    }

    function invariant_EncumbranceNeverExceedsBalance() public view {
        for (uint256 i; i < handler.holderCount(); i++) {
            address holder = handler.holders(i);
            assertLe(token.encumberedOf(holder), token.balanceOf(holder));
        }
    }

    function invariant_SupplyMatchesIssuedMinusRedeemed() public view {
        assertEq(token.totalSupply(), handler.ghostIssued() - handler.ghostRedeemed());
    }

    function invariant_ReplayedInstructionsNeverRun() public view {
        assertEq(handler.replaySucceeded(), 0);
    }
}
