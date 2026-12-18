# Signed Releases

All releases MUST be signed or accounted for in a signed manifest including each asset's cryptographic hashes.

Checked with the `slsa/has-attestation` policy, which requires signed SLSA provenance for the release.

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
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ SLSA Provenance Available"]
```

## Block: `block-1` (assert: AND)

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


