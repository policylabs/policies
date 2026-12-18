# Discovered Vulnerabilities Published

The project MUST publicly publish data about discovered vulnerabilities.

Checked with the `openvex/project-is-vexing` policy, which requires an attested vulnerability report whose findings are addressed by OpenVEX statements.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-VM-04` |
| **Blocks** | 3 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-VM-04"]
    G --> G_M{"ANY block passing suffices"}
    G_M --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Vulnerabilities Published and Vexed"]
    G_M --> G_B1["⚡ Block 2"]
    G_B1 --> G_B1_P0["🛡️ No Grype Vulnerabilities"]
    G_M --> G_B2["⚡ Block 3"]
    G_B2 --> G_B2_P0["🛡️ No Trivy Vulnerabilities"]
```

## Block: `block-1` (assert: AND)

### Vulnerabilities Published and Vexed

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

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `OPENVEX-VULNS-ARE-VEXED` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01`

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

##### Tenet: `02`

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


## Block: `block-2` (assert: AND)

### No Grype Vulnerabilities

Checks that **a grype scan of the artifact found no vulnerabilities**, by reading an attested [grype](https://github.com/anchore/grype) vulnerability report.

The policy passes when the report has no matches at all and fails with any, whatever its severity. To let some severities through, use `grype-allow-severity`.

VEX data is not applied here: to leave a match out, suppress it in grype's own configuration before the report is attested.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `grype-no-vulns` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-grype`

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


## Block: `block-3` (assert: AND)

### No Trivy Vulnerabilities

Checks that **a trivy scan of the artifact found no vulnerabilities**, by reading an attested [trivy](https://github.com/aquasecurity/trivy) vulnerability report.

The policy passes when no target in the report has vulnerabilities and fails with any, whatever its severity. To let some severities through, use `trivy-allow-severity`.

VEX data is not applied here: to leave a vulnerability out, give trivy the VEX document or an ignore file before the report is attested.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `trivy-no-vulns` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-trivy`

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


