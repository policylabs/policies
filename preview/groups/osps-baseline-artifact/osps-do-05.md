# Security Update Scope and Duration

The project documentation MUST provide a descriptive statement when releases or versions will no longer receive security updates.

Checked with the `openeox/has-openeox` policy, which requires an OpenEoX statement describing the release's end of support.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-05` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-05"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ OpenEoX Data Available"]
```

## Block: `block-1` (assert: AND)

### OpenEoX Data Available

Checks that the project **says when support for the artifact ends**, by looking for an attested [OpenEoX](https://openeox.org) document about it.

OpenEoX is the OASIS format for the end of life and end of security support dates of a product. The policy only looks for the attestation: the dates in it are not read, and a product whose support has ended passes as one that is supported does. Policies that read the dates can build on it.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `OPENEOX-EXISTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-openeox`

**Attestation types:**
- `https://docs.oasis-open.org/openeox/core/v1.0`
- `https://docs.oasis-open.org/openeox/eox-core/v1.0`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested OpenEoX document about the artifact.

**On fail:** No attested OpenEoX document about the artifact was found.
**Guidance:** Write the end of life and end of security support dates of the project in an OpenEoX document and publish it in an attestation.


