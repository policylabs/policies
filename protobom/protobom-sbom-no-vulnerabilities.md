# No Vulnerability Information

Checks that the SBOM carries **no vulnerability information**. What an SBOM says of a version of the software stays true for as long as that version does not change, while what is known of its vulnerabilities changes over time: guidelines such as BSI TR-03183 ask that it be published apart, as a security advisory (CSAF) or a VEX document.

**Fails** when the document lists vulnerabilities: a `vulnerabilities` entry in CycloneDX, or an element of the security profile in SPDX 3 (a vulnerability or a VEX assessment). SPDX 2 has no place for them.

This check reads the document itself and not its protobom form, which does not carry vulnerabilities.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-NO-VULNERABILITIES` |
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
    P["🛡️ No Vulnerability Information"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.vulnerabilities) > 0 && outputs.vulnerabilities.all(n, n == 0)
```

**Outputs:**
- `vulnerabilities`: `predicates.map(p, (has(p.data.vulnerabilities) ? size(p.data.vulnerabilities)...`

**On pass:** The SBOM carries no vulnerability information

**On fail:** The SBOM carries vulnerability information
**Guidance:** Leave vulnerabilities out of the SBOM and publish them apart, as a CSAF advisory or a VEX document: drop the `vulnerabilities` of a CycloneDX document, the security profile elements of an SPDX 3 one.

