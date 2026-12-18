# SLSA Provenance Available

Checks that **the build of the artifact is recorded**, by looking for an attested [SLSA provenance](https://slsa.dev/spec/v1.2/build-provenance) of it.

Both versions of the provenance format are taken: v0.2 and v1. The policy only looks for the attestation: who built the artifact, from what and how is not read. The other `slsa` policies read the provenance.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-has-attestation` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://slsa.dev/provenance/v0.2"]
        A1["📄 https://slsa.dev/provenance/v1"]
    end
    P["🛡️ SLSA Provenance Available"]
    inputs --> P
    P --> P_T0["📋 slsa<br/>slsa.dev/provenance/v0.2, slsa.dev/provenance/v1"]
```

## Tenets

### Tenet: `slsa`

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

