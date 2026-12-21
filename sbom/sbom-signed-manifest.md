# SBOM as a Signed Manifest

Checks that **the SBOM is a signed manifest of what it describes**: its attestation is signed, and it records the cryptographic hashes of the software it is of.

A release does not have to be signed asset by asset when a signed document accounts for each of them by its hash. An attested SBOM can be that document. The policy asks two things of it:

- **It is signed.** The SBOM came in a signed attestation and AMPEL verified the signature. What is checked is the signature on the envelope around the SBOM: neither SPDX nor CycloneDX carry one inside.
- **It has the hashes.** Every top-level component of the SBOM, the project or the assets the SBOM is of, has at least one hash. Those with none are listed in the `missing` output.

The policy does not say who signed the SBOM: pin the identities of its signers where the policy is used to ask that too. The hashes of the dependencies are not read; `protobom/protobom-sbom-hashes` checks them.

It fails when the attestation is not signed or its signature does not verify, when a top-level component has no hash, when the SBOM has no top-level component and when there is no SBOM.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-signed-manifest` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
    end
    P["🛡️ SBOM as a Signed Manifest"]
    inputs --> P
    P --> P_M{"ALL tenets must pass"}
    P_M --> P_T0["📋 01-signed"]
    P_M --> P_T1["📋 02-hashes"]
```

## Tenets

### Tenet: `01-signed`

**Evaluation:**
```cel
size(predicates) > 0 && predicates.all(p, size(p.verification.signers) > 0)
```

**On pass:** The signature of the SBOM attestation was verified.

**On fail:** The SBOM attestation is not signed, or its signature could not be verified.
**Guidance:** Publish the SBOM in a signed attestation, for example a sigstore bundle signed by the workflow that builds the release.

### Tenet: `02-hashes`

**Evaluation:**
```cel
outputs.assets > 0 && size(outputs.missing) == 0
```

**Outputs:**
- `assets`: `size(sboms) > 0 ? size(sboms[0].get_node_list().get_root_nodes()) : 0`
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().filter(n, !(size(...`

**On pass:** Every top-level component of the SBOM has a hash.

**On fail:** A top-level component of the SBOM has no hash, or the SBOM has none.
**Guidance:** Generate the SBOM with the hash of each asset it describes: the checksums of an SPDX package, the hashes of a CycloneDX component. The components at fault are in the `missing` output.

