# Signed Releases

When an official release is created, that release MUST be signed or accounted for in a signed manifest including each asset's cryptographic hashes.

The group takes either of two documents, and one is enough:

- the [SLSA provenance](https://slsa.dev/spec/v1.2/build-provenance) of the release, with the `slsa/has-attestation` policy, or
- its SBOM as the signed manifest, with the `sbom/sbom-signed-manifest` policy: the SBOM attestation is signed and the SBOM has the hash of each asset it describes.

This is the next version of the group: the one in the main tree takes the provenance only.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-06` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-06"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ SLSA Provenance Available"]
    G_B0 --> G_B0_P1["🛡️ SBOM as a Signed Manifest"]
```

## Block: `block-1` (assert: OR)

### SLSA Provenance Available

Checks that **the build of the artifact is recorded**, by looking for an attested [SLSA provenance](https://slsa.dev/spec/v1.2/build-provenance) of it.

Both versions of the provenance format are taken: v0.2 and v1. The policy only looks for the attestation: who built the artifact, from what and how is not read. The other `slsa` policies read the provenance.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-has-attestation` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `slsa`

**Attestation types:**
- `https://slsa.dev/provenance/v0.2`
- `https://slsa.dev/provenance/v1`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested SLSA provenance of the artifact.

**On fail:** No attested SLSA provenance of the artifact was found.
**Guidance:** Build the artifact with a build system that writes SLSA provenance and publish the provenance in an attestation.

### SBOM as a Signed Manifest

Checks that **the SBOM is a signed manifest of what it describes**: its attestation is signed, and it records the cryptographic hashes of the software it is of.

A release does not have to be signed asset by asset when a signed document accounts for each of them by its hash. An attested SBOM can be that document. The policy asks two things of it:

- **It is signed.** The SBOM came in a signed attestation and AMPEL verified the signature. What is checked is the signature on the envelope around the SBOM: neither SPDX nor CycloneDX carry one inside.
- **It has the hashes.** Every top-level component of the SBOM, the project or the assets the SBOM is of, has at least one hash. Those with none are listed in the `missing` output.

The policy does not say who signed the SBOM: pin the identities of its signers where the policy is used to ask that too. The hashes of the dependencies are not read; `protobom/protobom-sbom-hashes` checks them.

It fails when the attestation is not signed or its signature does not verify, when a top-level component has no hash, when the SBOM has no top-level component and when there is no SBOM.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-signed-manifest` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-signed`

**Evaluation:**
```cel
size(predicates) > 0 && predicates.all(p, size(p.verification.signers) > 0)
```

**On pass:** The signature of the SBOM attestation was verified.

**On fail:** The SBOM attestation is not signed, or its signature could not be verified.
**Guidance:** Publish the SBOM in a signed attestation, for example a sigstore bundle signed by the workflow that builds the release.

##### Tenet: `02-hashes`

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


