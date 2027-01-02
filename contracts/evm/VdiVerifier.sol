// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";

/// Experimental signature adapter only. Does not authorize payments or track rounds.
contract VdiVerifier is EIP712 {
    bytes32 private constant TYPEHASH = keccak256("Attestation(bytes header)");
    bytes32 public immutable network;
    uint32 public immutable setId;
    mapping(address => bool) public operator;

    constructor(bytes32 networkId, uint32 id, address[5] memory members)
        EIP712("VDI EVM Pilot", "1")
    {
        require(networkId != 0 && id != 0, "configuration");
        network = networkId;
        setId = id;
        for (uint256 i; i < members.length; ++i) {
            address member = members[i];
            require(member != address(0) && !operator[member], "member");
            operator[member] = true;
        }
    }

    // Caller must pin feed and schema, enforce its freshness limits and decode value.
    function verify(bytes calldata h, bytes calldata value, bytes32 feed, bytes32 schema,
                    bytes[3] calldata signatures) external view returns (uint64) {
        // V2 layout, experimental suite 0x03. Never reinterpret suite 0x01.
        require(h.length == 217 && bytes18(h[:18]) == hex"5644492d4154544553542d56320000000203", "profile");
        require(bytes32(h[18:50]) == network && uint32(bytes4(h[178:182])) == setId, "target");
        require(bytes32(h[50:82]) == feed && bytes32(h[82:114]) == schema, "identity");
        require(value.length <= type(uint32).max && bytes32(h[114:146]) ==
            sha256(abi.encodePacked("VDI-VALUE-V2\x00", schema, uint32(value.length), value)), "value");
        uint64 issued = uint64(bytes8(h[154:162]));
        require(uint64(bytes8(h[146:154])) <= issued && issued <= block.timestamp &&
            block.timestamp < uint64(bytes8(h[162:170])), "time");

        bytes32 digest = _hashTypedDataV4(keccak256(abi.encode(TYPEHASH, keccak256(h))));
        address previous;
        for (uint256 i; i < signatures.length; ++i) {
            address signer = ECDSA.recover(digest, signatures[i]);
            require(operator[signer] && signer > previous, "quorum");
            previous = signer;
        }
        return uint64(bytes8(h[170:178]));
    }
}
