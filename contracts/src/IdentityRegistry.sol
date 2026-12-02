// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";

/// @title IdentityRegistry
/// @notice Records which wallets may hold the security and which account institution keeps each one.
/// @dev No personal data goes on chain: `investorId` is a hash the institution derives from its own customer record.
///      A wallet stays with the institution it was registered under. That keeps every institution's total equal to
///      the sum of its wallets, which is what the off-chain ledger reconciles against.
contract IdentityRegistry is AccessControl {
    /// @notice Registers investors after KYC and can suspend them (an account institution or the registry operator).
    bytes32 public constant REGISTRAR_ROLE = keccak256("REGISTRAR_ROLE");

    struct Investor {
        bytes32 investorId;
        bytes32 institution;
        bool verified;
    }

    mapping(address wallet => Investor) private _investors;

    event InvestorRegistered(address indexed wallet, bytes32 indexed investorId, bytes32 indexed institution);
    event InvestorVerificationChanged(address indexed wallet, bool verified);

    error ZeroAddress();
    error EmptyIdentifier();
    error AlreadyRegistered(address wallet);
    error NotRegistered(address wallet);

    constructor(address admin) {
        if (admin == address(0)) revert ZeroAddress();
        _grantRole(DEFAULT_ADMIN_ROLE, admin);
    }

    /// @notice Binds a wallet to an investor and an account institution. A wallet can be registered once.
    function register(address wallet, bytes32 investorId, bytes32 institution) external onlyRole(REGISTRAR_ROLE) {
        if (wallet == address(0)) revert ZeroAddress();
        if (investorId == bytes32(0) || institution == bytes32(0)) revert EmptyIdentifier();
        if (_investors[wallet].institution != bytes32(0)) revert AlreadyRegistered(wallet);
        _investors[wallet] = Investor({investorId: investorId, institution: institution, verified: true});
        emit InvestorRegistered(wallet, investorId, institution);
        emit InvestorVerificationChanged(wallet, true);
    }

    /// @notice Suspends or restores a wallet (expired KYC, sanctions hit). Its holdings stay where they are.
    function setVerified(address wallet, bool verified) external onlyRole(REGISTRAR_ROLE) {
        Investor storage investor = _investors[wallet];
        if (investor.institution == bytes32(0)) revert NotRegistered(wallet);
        if (investor.verified == verified) return;
        investor.verified = verified;
        emit InvestorVerificationChanged(wallet, verified);
    }

    function isVerified(address wallet) external view returns (bool) {
        return _investors[wallet].verified;
    }

    function institutionOf(address wallet) external view returns (bytes32) {
        return _investors[wallet].institution;
    }

    function investorOf(address wallet) external view returns (Investor memory) {
        return _investors[wallet];
    }
}
