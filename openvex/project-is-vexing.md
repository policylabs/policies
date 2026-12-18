# Vulnerabilities Published and Vexed

Checks that the project **publishes the vulnerabilities found in the artifact and accounts in VEX for those that do not affect it**, by reading its attested [OSV](https://ossf.github.io/osv-schema/) vulnerability report with the project's VEX data applied to it.

The policy passes when there is a vulnerability report of the artifact and:

- the report has no findings, or
- every finding in it is taken out by a VEX statement.

It fails when there is no report, and when the report has a finding that no VEX statement accounts for.

**How VEX is applied.** A finding is left out of the report when an [OpenVEX](https://openvex.dev) statement attested about the artifact says it does not affect it:

- its `status` is `not_affected`,
- its **product** is the artifact the policy verifies, named by its digest or its identifier, and
- the vulnerable package is a **subcomponent** of that product, named by its package URL.

A vulnerability is found in a component *of* the scanned artifact, so a statement that names the package as the product says nothing of the artifact and is not applied. Statements with another status (`affected`, `fixed`, `under_investigation`) do not take a finding out. When several statements speak of the same finding, the latest one counts.

Only the findings in Go modules can be matched to a package URL today: those of other ecosystems stay in the report whatever the VEX data says.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `OPENVEX-VULNS-ARE-VEXED` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://openvex.dev/ns"]
        A1["📄 https://openvex.dev/ns/v0.2.0"]
        A2["📄 https://ossf.github.io/osv-schema/results"]
        A3["📄 https://ossf.github.io/osv-schema/results@v1"]
        A4["📄 https://ossf.github.io/osv-schema/results@v1.6.7"]
    end
    P["🛡️ Vulnerabilities Published and Vexed"]
    inputs --> P
    P --> P_M{"ALL tenets must pass"}
    P_M --> P_T0["📋 01<br/>ossf.github.io/osv-schema/results@v1.6.7, ossf.github.io/osv-schema/results@v1, ossf.github.io/osv-schema/results, openvex.dev/ns/v0.2.0, openvex.dev/ns"]
    P_M --> P_T1["📋 02<br/>ossf.github.io/osv-schema/results@v1.6.7, ossf.github.io/osv-schema/results@v1, ossf.github.io/osv-schema/results, openvex.dev/ns/v0.2.0, openvex.dev/ns"]
```

## Tenets

### Tenet: `01`

**Attestation types:**
- `https://ossf.github.io/osv-schema/results@v1.6.7`
- `https://ossf.github.io/osv-schema/results@v1`
- `https://ossf.github.io/osv-schema/results`
- `https://openvex.dev/ns/v0.2.0`
- `https://openvex.dev/ns`

**Evaluation:**
```cel
outputs.reports > 0
```

**Outputs:**
- `reports`: `size(predicates.filter(p, p.predicate_type.contains('osv-schema')))`

**On pass:** Found an attested vulnerability report of the artifact.

**On fail:** No attested vulnerability report of the artifact was found.
**Guidance:** Scan the artifact for vulnerabilities with a tool that writes OSV results, such as osv-scanner, and publish the results in an attestation.

### Tenet: `02`

**Attestation types:**
- `https://ossf.github.io/osv-schema/results@v1.6.7`
- `https://ossf.github.io/osv-schema/results@v1`
- `https://ossf.github.io/osv-schema/results`
- `https://openvex.dev/ns/v0.2.0`
- `https://openvex.dev/ns`

**Evaluation:**
```cel
outputs.reports > 0 && size(outputs.vulnerabilities) == 0
```

**Outputs:**
- `reports`: `size(predicates.filter(p, p.predicate_type.contains('osv-schema')))`
- `vulnerabilities`: `predicates.filter(p, p.predicate_type.contains('osv-schema')).map(p, has(p.da...`

**On pass:** The vulnerability report has no findings, or VEX statements account for all of them.

**On fail:** The vulnerability report has findings that no VEX statement accounts for.
**Guidance:** Update the dependencies that have the vulnerabilities. For those that do not affect the artifact, publish an OpenVEX statement with the status not_affected, the artifact as its product and the vulnerable package as a subcomponent.

