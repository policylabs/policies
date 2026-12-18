# No Trivy Vulnerabilities

Checks that **a trivy scan of the artifact found no vulnerabilities**, by reading an attested [trivy](https://github.com/aquasecurity/trivy) vulnerability report.

The policy passes when no target in the report has vulnerabilities and fails with any, whatever its severity. To let some severities through, use `trivy-allow-severity`.

VEX data is not applied here: to leave a vulnerability out, give trivy the VEX document or an ignore file before the report is attested.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `trivy-no-vulns` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://predicates.policylabs.dev/trivy/v1"]
    end
    P["🛡️ No Trivy Vulnerabilities"]
    inputs --> P
    P --> P_T0["📋 01-trivy<br/>predicates.policylabs.dev/trivy/v1"]
```

## Tenets

### Tenet: `01-trivy`

**Attestation types:**
- `https://predicates.policylabs.dev/trivy/v1`

**Evaluation:**
```cel
outputs.vulnCount == 0
```

**Outputs:**
- `vulnCount`: `has(predicate.data.Results) ? size(predicate.data.Results.map(r, has(r.Vulner...`

**On pass:** The attested trivy report has no vulnerabilities.

**On fail:** Attested trivy report has {{ .Outputs.vulnCount }} vulnerabilities
**Guidance:** Update the packages trivy reports as vulnerable, or give trivy a VEX document or an ignore file for those that do not apply, and attest the report again.

