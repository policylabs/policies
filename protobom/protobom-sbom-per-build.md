# SBOM for This Build

Checks that **this version of the software has an SBOM of its own**: one attested for the exact commit or artifact being verified, by its digest.

A new build or revision has a new digest, so the SBOM of an earlier one is not found for it. Verifying each version this way shows that a new SBOM is made every time the software changes.

**Fails** when no SBOM that can be read is found for the subject. One attested for another version does not count.

**What it cannot tell** is whether the data is fresh: an old document attested again for a new version passes. And it needs the SBOM to be **attested**: a bare SBOM file handed to the verifier names no subject, so it is taken to be about whatever is being verified.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-PER-BUILD` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
    end
    P["🛡️ SBOM for This Build"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
outputs.sboms > 0
```

**Outputs:**
- `sboms`: `size(sboms)`

**On pass:** There is an SBOM for this version of the software

**On fail:** There is no SBOM for this version of the software
**Guidance:** Generate an SBOM every time the software is built or released, and attest it with the digest of that build or commit as its subject.

