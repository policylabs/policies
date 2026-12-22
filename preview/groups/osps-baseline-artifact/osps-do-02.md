# Defect Reporting Mechanism

When the project has made a release, the project documentation MUST include a guide for reporting defects.

The group takes either of two documents, and one is enough:

- the project's SBOM points to its issue tracker, with the `sbom-has-reference` policy: an external reference of type `ISSUE_TRACKER` on the component the SBOM describes, or
- its Security Insights file says how vulnerabilities are reported, with the `security-insights/vulnerability-reporting` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-02"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ Vulnerability Reports Accepted"]
```

## Block: `block-1` (assert: OR)

### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-issue-tracker` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

#### Tenets

##### Tenet: `01`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs.types) > 0 && size(outputs.found) > 0
```

**Outputs:**
- `found`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(n, n.external...`
- `types`: `context.reference_types.upperAscii().replace('-', '_').replace(',', ' ').spli...`

**On pass:** The SBOM has a reference of the type asked for in the component it describes.

**On fail:** The SBOM has no reference of the type asked for in the component it describes.
**Guidance:** Generate the SBOM with an external reference of that type on the component it describes, in CycloneDX or SPDX 3: its issue tracker, its security policy or whichever resource the check is for.

### Vulnerability Reports Accepted

Checks that the project **accepts vulnerability reports and names who to send them to**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when, under `project.vulnerability-reporting`:

- `reports-accepted` is true, and
- there is a `contact` to send the reports to.

The contact itself is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-VULN-REPORTING` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs["reporting"]  
```

**Outputs:**
- `reporting`: `has(predicates[0].data.project) && "vulnerability-reporting" in predicates[0]...`

**On pass:** The Security Insights file says the project accepts vulnerability reports.

**On fail:** The Security Insights file does not say the project accepts vulnerability reports.
**Guidance:** Set reports-accepted to true in the Security Insights file, under project.vulnerability-reporting.

##### Tenet: `02`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs["vulnerability-report-contact"]  
```

**Outputs:**
- `vulnerability-report-contact`: `has(predicates[0].data.project) && "vulnerability-reporting" in predicates[0]...`

**On pass:** The Security Insights file has a contact for vulnerability reports.

**On fail:** The Security Insights file has no contact for vulnerability reports.
**Guidance:** Name who receives vulnerability reports in the Security Insights file, under project.vulnerability-reporting.contact.


