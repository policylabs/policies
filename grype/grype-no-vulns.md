# No Grype Vulnerabilities

Checks that **a grype scan of the artifact found no vulnerabilities**, by reading an attested [grype](https://github.com/anchore/grype) vulnerability report.

The policy passes when the report has no matches at all and fails with any, whatever its severity. To let some severities through, use `grype-allow-severity`.

VEX data is not applied here: to leave a match out, suppress it in grype's own configuration before the report is attested.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `grype-no-vulns` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://predicates.policylabs.dev/grype/v1"]
    end
    P["🛡️ No Grype Vulnerabilities"]
    inputs --> P
    P --> P_T0["📋 01-grype<br/>predicates.policylabs.dev/grype/v1"]
```

## Tenets

### Tenet: `01-grype`

**Attestation types:**
- `https://predicates.policylabs.dev/grype/v1`

**Evaluation:**
```cel
outputs.vulnCount == 0
```

**Outputs:**
- `vulnCount`: `has(predicate.data.matches) ? size(predicate.data.matches) : 0`

**On pass:** The attested grype report has no vulnerability matches.

**On fail:** Attested grype report has {{ .Outputs.vulnCount }} vulnerability matches
**Guidance:** Update the packages grype reports as vulnerable, or suppress in grype's configuration the matches that do not apply, and attest the report again.

