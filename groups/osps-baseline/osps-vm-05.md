# No Exploitable Vulnerabilities

The project MUST publish and enforce a dependency remediation policy so released software carries no exploitable vulnerabilities.

Checked with the `openvex/no-exploitable-vulns-osv` policy, which fails on findings not addressed by OpenVEX statements.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-VM-05` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-VM-05"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ No Exploitable Vulnerabilities"]
```

## Block: `block-1` (assert: AND)

### No Exploitable Vulnerabilities

Checks that the artifact has **no known vulnerabilities that affect it**, by reading its attested [OSV](https://ossf.github.io/osv-schema/) vulnerability report with the project's VEX data applied to it.

The policy passes when:

- the report has no findings, or
- every finding in it is taken out by a VEX statement.

It fails when a finding is left, and when there is no vulnerability report of the artifact.

**How VEX is applied.** A finding is left out of the report when an [OpenVEX](https://openvex.dev) statement attested about the artifact says it does not affect it:

- its `status` is `not_affected`,
- its **product** is the artifact the policy verifies, named by its digest or its identifier, and
- the vulnerable package is a **subcomponent** of that product, named by its package URL.

A vulnerability is found in a component *of* the scanned artifact, so a statement that names the package as the product says nothing of the artifact and is not applied. Statements with another status (`affected`, `fixed`, `under_investigation`) do not take a finding out. When several statements speak of the same finding, the latest one counts.

Only the findings in Go modules can be matched to a package URL today: those of other ecosystems stay in the report whatever the VEX data says.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `openvex-no-exploitable-vulns` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `02-osv+vex`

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

**On pass:** The vulnerability report has no findings that affect the artifact.

**On fail:** The vulnerability report has findings that no VEX statement takes out, or there is no vulnerability report.
**Guidance:** Update the dependencies that have the vulnerabilities. For those that do not affect the artifact, publish an OpenVEX statement with the status not_affected, the artifact as its product and the vulnerable package as a subcomponent.


