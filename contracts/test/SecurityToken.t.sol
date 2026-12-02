// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {Pausable} from "@openzeppelin/contracts/utils/Pausable.sol";
import {IdentityRegistry} from "../src/IdentityRegistry.sol";
import {SecurityToken} from "../src/SecurityToken.sol";
import {BaseTest} from "./Base.t.sol";

contract IdentityRegistryTest is BaseTest {
    function test_RegisterBindsWalletToInstitution() public view {
        assertTrue(registry.isVerified(alice));
        assertEq(registry.institutionOf(carol), INSTITUTION_B);
        assertEq(registry.investorOf(bob).investorId, keccak256("investor-bob"));
    }

    function test_RevertWhen_WalletRegisteredTwice() public {
        vm.prank(registrar);
        vm.expectRevert(abi.encodeWithSelector(IdentityRegistry.AlreadyRegistered.selector, alice));
        registry.register(alice, keccak256("someone-else"), INSTITUTION_B);
    }

    function test_RevertWhen_NotRegistrar() public {
        bytes32 role = registry.REGISTRAR_ROLE();
        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(IAccessControl.AccessControlUnauthorizedAccount.selector, alice, role));
        registry.register(outsider, keccak256("x"), INSTITUTION_A);
    }

    function test_SuspendAndRestore() public {
        vm.prank(registrar);
        registry.setVerified(alice, false);
        assertFalse(registry.isVerified(alice));
        assertEq(registry.institutionOf(alice), INSTITUTION_A, "suspension keeps the institution binding");
        vm.prank(registrar);
        registry.setVerified(alice, true);
        assertTrue(registry.isVerified(alice));
    }
}

contract IssuanceTest is BaseTest {
    function test_IssueCreditsWalletAndInstitution() public {
        bytes32 id = nextId();
        vm.expectEmit(address(token));
        emit SecurityToken.Issued(id, alice, 100, 100);
        vm.prank(registrar);
        token.issue(id, alice, 100);

        assertEq(token.balanceOf(alice), 100);
        assertEq(token.totalSupply(), 100);
        assertEq(token.institutionBalance(INSTITUTION_A), 100);
        assertTrue(token.instructionUsed(id));
    }

    function test_RevertWhen_InstructionReused() public {
        bytes32 id = nextId();
        vm.startPrank(registrar);
        token.issue(id, alice, 100);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.DuplicateInstruction.selector, id));
        token.issue(id, alice, 100);
        vm.stopPrank();
        assertEq(token.totalSupply(), 100, "a retried instruction must not issue twice");
    }

    function test_RevertWhen_InstructionReusedAcrossOperations() public {
        bytes32 id = nextId();
        vm.startPrank(registrar);
        token.issue(id, alice, 100);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.DuplicateInstruction.selector, id));
        token.redeem(id, alice, 10);
        vm.stopPrank();
    }

    function test_RevertWhen_IssueToUnverifiedWallet() public {
        vm.prank(registrar);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.NotVerified.selector, outsider));
        token.issue(nextId(), outsider, 100);
    }

    function test_RevertWhen_EmptyInstruction() public {
        vm.prank(registrar);
        vm.expectRevert(SecurityToken.EmptyInstruction.selector);
        token.issue(bytes32(0), alice, 100);
    }

    function test_RevertWhen_NotRegistrarIssues() public {
        bytes32 role = token.REGISTRAR_ROLE();
        bytes32 id = nextId();
        vm.prank(agentA);
        vm.expectRevert(abi.encodeWithSelector(IAccessControl.AccessControlUnauthorizedAccount.selector, agentA, role));
        token.issue(id, alice, 100);
    }

    function test_RedeemOnlyFromAvailable() public {
        issueTo(alice, 100);
        vm.startPrank(registrar);
        token.seize(nextId(), alice, 70);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.InsufficientAvailable.selector, alice, 30, 40));
        token.redeem(nextId(), alice, 40);
        token.redeem(nextId(), alice, 30);
        vm.stopPrank();
        assertEq(token.balanceOf(alice), 70);
        assertEq(token.availableOf(alice), 0);
        assertEq(token.totalSupply(), 70);
        assertEq(token.institutionBalance(INSTITUTION_A), 70);
    }

    function test_ReleaseAndRedeemIsAtomic() public {
        issueTo(alice, 100);
        vm.startPrank(registrar);
        token.restrict(nextId(), alice, 205, 60);
        bytes32 id = nextId();
        vm.expectEmit(address(token));
        emit SecurityToken.RestrictionReleased(id, alice, 205, 60, 0);
        vm.expectEmit(address(token));
        emit SecurityToken.Redeemed(id, alice, 100, 0);
        token.releaseAndRedeem(id, alice, 205, 60, 100);
        vm.stopPrank();
        assertEq(token.balanceOf(alice), 0);
        assertEq(token.restrictedTotalOf(alice), 0);
    }

    function test_ReleaseAndRedeemRevertsAsAWhole() public {
        issueTo(alice, 100);
        vm.startPrank(registrar);
        token.restrict(nextId(), alice, 205, 60);
        token.seize(nextId(), alice, 30);
        bytes32 id = nextId();
        // After releasing the restriction only 70 is available, so redeeming 100 fails and nothing is released.
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.InsufficientAvailable.selector, alice, 70, 100));
        token.releaseAndRedeem(id, alice, 205, 60, 100);
        vm.stopPrank();
        assertEq(token.restrictedOf(alice, 205), 60);
        assertFalse(token.instructionUsed(id), "a failed instruction can be retried");
    }
}

contract TransferTest is BaseTest {
    function setUp() public override {
        super.setUp();
        issueTo(alice, 100);
    }

    function test_AgentMovesWalletOfItsInstitution() public {
        bytes32 id = nextId();
        vm.expectEmit(address(token));
        emit SecurityToken.BookTransfer(id, alice, carol, 40);
        vm.prank(agentA);
        token.bookTransfer(id, alice, carol, 40);

        assertEq(token.balanceOf(alice), 60);
        assertEq(token.balanceOf(carol), 40);
        assertEq(token.institutionBalance(INSTITUTION_A), 60);
        assertEq(token.institutionBalance(INSTITUTION_B), 40);
    }

    function test_TransferWithinInstitutionKeepsInstitutionTotal() public {
        vm.prank(agentA);
        token.bookTransfer(nextId(), alice, bob, 40);
        assertEq(token.institutionBalance(INSTITUTION_A), 100);
    }

    function test_RevertWhen_AgentOfAnotherInstitution() public {
        vm.prank(agentB);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.NotAgentFor.selector, agentB, alice));
        token.bookTransfer(nextId(), alice, carol, 10);
    }

    function test_RevertWhen_RecipientNotVerified() public {
        vm.prank(agentA);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.NotVerified.selector, outsider));
        token.bookTransfer(nextId(), alice, outsider, 10);
    }

    function test_RevertWhen_SenderSuspended() public {
        vm.prank(registrar);
        registry.setVerified(alice, false);
        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.NotVerified.selector, alice));
        token.transfer(bob, 10);
    }

    function test_EncumberedUnitsCannotMove() public {
        vm.startPrank(registrar);
        token.pledge(nextId(), alice, bank, 50);
        token.restrict(nextId(), alice, 100, 30);
        vm.stopPrank();
        assertEq(token.availableOf(alice), 20);

        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.InsufficientAvailable.selector, alice, 20, 21));
        token.transfer(bob, 21);

        vm.prank(alice);
        token.transfer(bob, 20);
        assertEq(token.balanceOf(alice), 80);
        assertEq(token.encumberedOf(alice), 80);
    }

    function test_ReleaseAndTransfer() public {
        vm.startPrank(registrar);
        token.restrict(nextId(), alice, 205, 100);
        token.releaseAndTransfer(nextId(), alice, carol, 205, 100, 100);
        vm.stopPrank();
        assertEq(token.balanceOf(carol), 100);
        assertEq(token.institutionBalance(INSTITUTION_B), 100);
    }

    function test_TransferFromUsesAllowance() public {
        vm.prank(alice);
        token.approve(bob, 30);
        vm.prank(bob);
        token.transferFrom(alice, carol, 30);
        assertEq(token.balanceOf(carol), 30);
        assertEq(token.allowance(alice, bob), 0);

        vm.prank(bob);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.InsufficientAllowance.selector, bob, 0, 1));
        token.transferFrom(alice, carol, 1);
    }

    function test_RevertWhen_Paused() public {
        vm.prank(admin);
        token.pause();
        vm.prank(alice);
        vm.expectRevert(Pausable.EnforcedPause.selector);
        token.transfer(bob, 1);
    }
}

contract EncumbranceTest is BaseTest {
    function setUp() public override {
        super.setUp();
        issueTo(alice, 100);
    }

    function test_PledgeIsTrackedPerPledgee() public {
        address otherBank = makeAddr("otherBank");
        vm.startPrank(registrar);
        token.pledge(nextId(), alice, bank, 30);
        token.pledge(nextId(), alice, otherBank, 20);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.InsufficientEncumbrance.selector, alice, 20, 25));
        token.releasePledge(nextId(), alice, otherBank, 25);
        token.releasePledge(nextId(), alice, bank, 30);
        vm.stopPrank();
        assertEq(token.pledgedOf(alice), 20);
        assertEq(token.pledgedTo(alice, otherBank), 20);
        assertEq(token.availableOf(alice), 80);
    }

    function test_CannotEncumberMoreThanAvailable() public {
        vm.startPrank(registrar);
        token.seize(nextId(), alice, 60);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.InsufficientAvailable.selector, alice, 40, 50));
        token.pledge(nextId(), alice, bank, 50);
        vm.stopPrank();
    }

    function test_RestrictionsAreTrackedPerReason() public {
        vm.startPrank(registrar);
        token.restrict(nextId(), alice, 205, 10);
        token.restrict(nextId(), alice, 316, 15);
        token.releaseRestriction(nextId(), alice, 205, 10);
        vm.stopPrank();
        assertEq(token.restrictedOf(alice, 205), 0);
        assertEq(token.restrictedOf(alice, 316), 15);
        assertEq(token.restrictedTotalOf(alice), 15);
    }

    function test_SeizureRelease() public {
        vm.startPrank(registrar);
        token.seize(nextId(), alice, 40);
        vm.expectRevert(abi.encodeWithSelector(SecurityToken.InsufficientEncumbrance.selector, alice, 40, 41));
        token.releaseSeizure(nextId(), alice, 41);
        token.releaseSeizure(nextId(), alice, 40);
        vm.stopPrank();
        assertEq(token.seizedOf(alice), 0);
    }
}
