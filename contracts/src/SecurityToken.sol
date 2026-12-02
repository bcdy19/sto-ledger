// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";
import {Pausable} from "@openzeppelin/contracts/utils/Pausable.sol";
import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {IdentityRegistry} from "./IdentityRegistry.sol";

/// @title SecurityToken
/// @notice A permissioned security token in the style of ERC-3643, with a book-entry model on top:
///         every holding is split into an available part and encumbered parts (pledge, seizure, restriction),
///         and every registry operation carries an instruction id so that a retried instruction cannot run twice.
/// @dev Invariants (checked by the invariant test suite):
///        - totalSupply == sum of all balances == sum of all institution balances
///        - for every holder: pledged + seized + restricted <= balance
///        - an institution's balance == sum of the balances of the wallets registered under it
contract SecurityToken is IERC20, AccessControl, Pausable {
    /// @notice The registry operator: issues, redeems, and sets or releases encumbrances.
    bytes32 public constant REGISTRAR_ROLE = keccak256("REGISTRAR_ROLE");
    bytes32 public constant PAUSER_ROLE = keccak256("PAUSER_ROLE");

    string public name;
    string public symbol;
    /// @notice Identifier of the underlying security (for example an ISIN).
    string public securityCode;
    /// @notice Securities are counted in whole units.
    uint8 public constant decimals = 0;

    IdentityRegistry public immutable identityRegistry;

    uint256 public totalSupply;
    mapping(address holder => uint256) public balanceOf;
    mapping(address holder => mapping(address spender => uint256)) public allowance;

    mapping(address holder => mapping(address pledgee => uint256)) public pledgedTo;
    mapping(address holder => uint256) public pledgedOf;
    mapping(address holder => uint256) public seizedOf;
    mapping(address holder => mapping(uint16 reason => uint256)) public restrictedOf;
    mapping(address holder => uint256) public restrictedTotalOf;

    mapping(bytes32 institution => uint256) public institutionBalance;
    /// @notice Account institution an agent acts for. An agent may only move wallets of its own institution.
    mapping(address agent => bytes32 institution) public agentInstitution;
    mapping(bytes32 instructionId => bool) public instructionUsed;

    event Issued(bytes32 indexed instructionId, address indexed to, uint256 amount, uint256 balanceAfter);
    event Redeemed(bytes32 indexed instructionId, address indexed from, uint256 amount, uint256 balanceAfter);
    event BookTransfer(bytes32 indexed instructionId, address indexed from, address indexed to, uint256 amount);
    event Pledged(
        bytes32 indexed instructionId,
        address indexed holder,
        address indexed pledgee,
        uint256 amount,
        uint256 pledgedAfter
    );
    event PledgeReleased(
        bytes32 indexed instructionId,
        address indexed holder,
        address indexed pledgee,
        uint256 amount,
        uint256 pledgedAfter
    );
    event Seized(bytes32 indexed instructionId, address indexed holder, uint256 amount, uint256 seizedAfter);
    event SeizureReleased(bytes32 indexed instructionId, address indexed holder, uint256 amount, uint256 seizedAfter);
    event Restricted(
        bytes32 indexed instructionId,
        address indexed holder,
        uint16 indexed reason,
        uint256 amount,
        uint256 restrictedAfter
    );
    event RestrictionReleased(
        bytes32 indexed instructionId,
        address indexed holder,
        uint16 indexed reason,
        uint256 amount,
        uint256 restrictedAfter
    );
    event AgentSet(address indexed agent, bytes32 indexed institution);

    error ZeroAddress();
    error ZeroAmount();
    error EmptyInstruction();
    error DuplicateInstruction(bytes32 instructionId);
    error NotVerified(address wallet);
    error InsufficientAvailable(address holder, uint256 available, uint256 required);
    error InsufficientEncumbrance(address holder, uint256 encumbered, uint256 required);
    error NotAgentFor(address agent, address holder);
    error SameWallet();
    error InsufficientAllowance(address spender, uint256 allowed, uint256 required);

    constructor(
        string memory name_,
        string memory symbol_,
        string memory securityCode_,
        IdentityRegistry registry,
        address admin
    ) {
        if (address(registry) == address(0) || admin == address(0)) revert ZeroAddress();
        name = name_;
        symbol = symbol_;
        securityCode = securityCode_;
        identityRegistry = registry;
        _grantRole(DEFAULT_ADMIN_ROLE, admin);
    }

    // ---------------------------------------------------------------- views

    function encumberedOf(address holder) public view returns (uint256) {
        return pledgedOf[holder] + seizedOf[holder] + restrictedTotalOf[holder];
    }

    /// @notice The part of a holding that can be transferred or redeemed right now.
    function availableOf(address holder) public view returns (uint256) {
        return balanceOf[holder] - encumberedOf(holder);
    }

    // ---------------------------------------------------------------- administration

    function setAgent(address agent, bytes32 institution) external onlyRole(DEFAULT_ADMIN_ROLE) {
        if (agent == address(0)) revert ZeroAddress();
        agentInstitution[agent] = institution;
        emit AgentSet(agent, institution);
    }

    function pause() external onlyRole(PAUSER_ROLE) {
        _pause();
    }

    function unpause() external onlyRole(PAUSER_ROLE) {
        _unpause();
    }

    // ---------------------------------------------------------------- issuance and redemption

    /// @notice Issues new units straight into an investor's wallet.
    function issue(bytes32 instructionId, address to, uint256 amount) external onlyRole(REGISTRAR_ROLE) whenNotPaused {
        _useInstruction(instructionId);
        _requireVerified(to);
        _requirePositive(amount);
        totalSupply += amount;
        balanceOf[to] += amount;
        institutionBalance[identityRegistry.institutionOf(to)] += amount;
        emit Transfer(address(0), to, amount);
        emit Issued(instructionId, to, amount, balanceOf[to]);
    }

    /// @notice Cancels units from the available part of a holding.
    function redeem(bytes32 instructionId, address from, uint256 amount)
        external
        onlyRole(REGISTRAR_ROLE)
        whenNotPaused
    {
        _useInstruction(instructionId);
        _redeem(instructionId, from, amount);
    }

    /// @notice Releases a restriction and redeems in one step, so the units are never left unrestricted in between.
    function releaseAndRedeem(bytes32 instructionId, address from, uint16 reason, uint256 releaseAmount, uint256 amount)
        external
        onlyRole(REGISTRAR_ROLE)
        whenNotPaused
    {
        _useInstruction(instructionId);
        _releaseRestriction(instructionId, from, reason, releaseAmount);
        _redeem(instructionId, from, amount);
    }

    // ---------------------------------------------------------------- transfers

    /// @notice Book-entry transfer instructed by the sending wallet's account institution.
    function bookTransfer(bytes32 instructionId, address from, address to, uint256 amount) external whenNotPaused {
        bytes32 institution = agentInstitution[msg.sender];
        if (institution == bytes32(0) || institution != identityRegistry.institutionOf(from)) {
            revert NotAgentFor(msg.sender, from);
        }
        _useInstruction(instructionId);
        _move(from, to, amount);
        emit BookTransfer(instructionId, from, to, amount);
    }

    /// @notice Releases a restriction and transfers in one step (for example when a restricted holding is sold).
    function releaseAndTransfer(
        bytes32 instructionId,
        address from,
        address to,
        uint16 reason,
        uint256 releaseAmount,
        uint256 amount
    ) external onlyRole(REGISTRAR_ROLE) whenNotPaused {
        _useInstruction(instructionId);
        _releaseRestriction(instructionId, from, reason, releaseAmount);
        _move(from, to, amount);
        emit BookTransfer(instructionId, from, to, amount);
    }

    /// @notice Holder-initiated transfer. Both wallets must be verified and only the available part can move.
    function transfer(address to, uint256 amount) external whenNotPaused returns (bool) {
        _move(msg.sender, to, amount);
        return true;
    }

    function approve(address spender, uint256 amount) external returns (bool) {
        if (spender == address(0)) revert ZeroAddress();
        allowance[msg.sender][spender] = amount;
        emit Approval(msg.sender, spender, amount);
        return true;
    }

    function transferFrom(address from, address to, uint256 amount) external whenNotPaused returns (bool) {
        uint256 allowed = allowance[from][msg.sender];
        if (allowed != type(uint256).max) {
            if (allowed < amount) revert InsufficientAllowance(msg.sender, allowed, amount);
            allowance[from][msg.sender] = allowed - amount;
        }
        _move(from, to, amount);
        return true;
    }

    // ---------------------------------------------------------------- encumbrances

    function pledge(bytes32 instructionId, address holder, address pledgee, uint256 amount)
        external
        onlyRole(REGISTRAR_ROLE)
        whenNotPaused
    {
        _useInstruction(instructionId);
        if (pledgee == address(0)) revert ZeroAddress();
        _requireAvailable(holder, amount);
        pledgedTo[holder][pledgee] += amount;
        pledgedOf[holder] += amount;
        emit Pledged(instructionId, holder, pledgee, amount, pledgedTo[holder][pledgee]);
    }

    function releasePledge(bytes32 instructionId, address holder, address pledgee, uint256 amount)
        external
        onlyRole(REGISTRAR_ROLE)
        whenNotPaused
    {
        _useInstruction(instructionId);
        _requirePositive(amount);
        uint256 current = pledgedTo[holder][pledgee];
        if (current < amount) revert InsufficientEncumbrance(holder, current, amount);
        pledgedTo[holder][pledgee] = current - amount;
        pledgedOf[holder] -= amount;
        emit PledgeReleased(instructionId, holder, pledgee, amount, current - amount);
    }

    function seize(bytes32 instructionId, address holder, uint256 amount)
        external
        onlyRole(REGISTRAR_ROLE)
        whenNotPaused
    {
        _useInstruction(instructionId);
        _requireAvailable(holder, amount);
        seizedOf[holder] += amount;
        emit Seized(instructionId, holder, amount, seizedOf[holder]);
    }

    function releaseSeizure(bytes32 instructionId, address holder, uint256 amount)
        external
        onlyRole(REGISTRAR_ROLE)
        whenNotPaused
    {
        _useInstruction(instructionId);
        _requirePositive(amount);
        uint256 current = seizedOf[holder];
        if (current < amount) revert InsufficientEncumbrance(holder, current, amount);
        seizedOf[holder] = current - amount;
        emit SeizureReleased(instructionId, holder, amount, current - amount);
    }

    /// @notice Restricts disposal of part of a holding for a reason code (for example while a certificate is issued).
    function restrict(bytes32 instructionId, address holder, uint16 reason, uint256 amount)
        external
        onlyRole(REGISTRAR_ROLE)
        whenNotPaused
    {
        _useInstruction(instructionId);
        _requireAvailable(holder, amount);
        restrictedOf[holder][reason] += amount;
        restrictedTotalOf[holder] += amount;
        emit Restricted(instructionId, holder, reason, amount, restrictedOf[holder][reason]);
    }

    function releaseRestriction(bytes32 instructionId, address holder, uint16 reason, uint256 amount)
        external
        onlyRole(REGISTRAR_ROLE)
        whenNotPaused
    {
        _useInstruction(instructionId);
        _releaseRestriction(instructionId, holder, reason, amount);
    }

    // ---------------------------------------------------------------- internals

    function _useInstruction(bytes32 instructionId) private {
        if (instructionId == bytes32(0)) revert EmptyInstruction();
        if (instructionUsed[instructionId]) revert DuplicateInstruction(instructionId);
        instructionUsed[instructionId] = true;
    }

    function _redeem(bytes32 instructionId, address from, uint256 amount) private {
        _requireAvailable(from, amount);
        balanceOf[from] -= amount;
        totalSupply -= amount;
        institutionBalance[identityRegistry.institutionOf(from)] -= amount;
        emit Transfer(from, address(0), amount);
        emit Redeemed(instructionId, from, amount, balanceOf[from]);
    }

    function _releaseRestriction(bytes32 instructionId, address holder, uint16 reason, uint256 amount) private {
        _requirePositive(amount);
        uint256 current = restrictedOf[holder][reason];
        if (current < amount) revert InsufficientEncumbrance(holder, current, amount);
        restrictedOf[holder][reason] = current - amount;
        restrictedTotalOf[holder] -= amount;
        emit RestrictionReleased(instructionId, holder, reason, amount, current - amount);
    }

    function _move(address from, address to, uint256 amount) private {
        if (from == to) revert SameWallet();
        _requireVerified(from);
        _requireVerified(to);
        _requireAvailable(from, amount);
        balanceOf[from] -= amount;
        balanceOf[to] += amount;
        bytes32 fromInstitution = identityRegistry.institutionOf(from);
        bytes32 toInstitution = identityRegistry.institutionOf(to);
        if (fromInstitution != toInstitution) {
            institutionBalance[fromInstitution] -= amount;
            institutionBalance[toInstitution] += amount;
        }
        emit Transfer(from, to, amount);
    }

    function _requireVerified(address wallet) private view {
        if (!identityRegistry.isVerified(wallet)) revert NotVerified(wallet);
    }

    function _requirePositive(uint256 amount) private pure {
        if (amount == 0) revert ZeroAmount();
    }

    function _requireAvailable(address holder, uint256 amount) private view {
        _requirePositive(amount);
        uint256 available = availableOf(holder);
        if (available < amount) revert InsufficientAvailable(holder, available, amount);
    }
}
