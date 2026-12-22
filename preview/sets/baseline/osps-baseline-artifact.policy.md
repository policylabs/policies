# OpenSSF Security Baseline for an Artifact

Evaluates **an artifact** against the [Open Source Project Security Baseline](https://baseline.openssf.org), one policy group per control, each mapped to its OSPS control identifier. It is the Baseline set for a binary, an image or a release file, named by its digest, where the [OSPS Baseline set](../../../sets/baseline/) is verified on a commit.

Most of what the Baseline asks is attested about the source. Those groups get from the artifact to the commit it was built from, through its [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance) or, when it has none, its SBOM, and check the commit: see the [groups for an artifact](../../groups/osps-baseline-artifact/).

The controls whose evidence is about the artifact itself are checked on it with the groups of the commit set, as they are: its SBOM (BR-02, BR-03, LE-02, QA-02), its build provenance (BR-06) and its vulnerability reports (VM-04, VM-05).

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicySet |
| **ID** | `OSPS-ARTIFACT` |
| **Enforce** | ON |
| **Policies** | 0 |
| **Groups** | 38 |

## Structure

```mermaid
flowchart TD
    S["📦 OSPS-ARTIFACT"]
    S --> G0["📂 OSPS-AC-01"]
    G0 --> G0_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G0_B0 --> G0_B0_P0["🛡️ Hosted on GitHub"]
    G0_B0 --> G0_B0_P1["🛡️ Source on GitHub"]
    S --> G1["📂 OSPS-AC-02"]
    G1 --> G1_B0["⚡ Block 1"]
    G1_B0 --> G1_B0_P0["🛡️ Organization Data Available"]
    S --> G2["📂 OSPS-AC-03"]
    G2 --> G2_B0["⚡ Block 1"]
    G2_B0 --> G2_B0_P0["🛡️ Branch Protection Enabled"]
    S --> G3["📂 OSPS-AC-04"]
    G3 --> G3_B0["⚡ Block 1"]
    G3_B0 --> G3_B0_P0["🛡️ Least Privilege Tokens"]
    S --> G4["📂 OSPS-BR-01"]
    G4 --> G4_B0["⚡ Block 1"]
    G4_B0 --> G4_B0_P0["🛡️ No Dangerous Workflows"]
    S --> G5["📂 OSPS-BR-02"]
    G5 --> G5_B0["⚡ Block 1"]
    G5_B0 --> G5_B0_P0["🛡️ Component Versions in SBOM"]
    S --> G6["📂 OSPS-BR-03"]
    G6 --> G6_M{"ALL blocks must pass"}
    G6_M --> G6_B0["⚡ project-channels"]
    G6_B0 --> G6_B0_P0["🛡️ Encrypted Project Channels"]
    G6_M --> G6_B1["⚡ distribution-channels"]
    G6_B1 --> G6_B1_P0["🛡️ Encrypted Project Channels"]
    S --> G7["📂 OSPS-BR-04"]
    G7 --> G7_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G7_B0 --> G7_B0_P0["🛡️ Project Reference in SBOM"]
    G7_B0 --> G7_B0_P1["🛡️ Changelog in SBOM"]
    G7_B0 --> G7_B0_P2["🛡️ Changelog Linked"]
    S --> G8["📂 OSPS-BR-05"]
    G8 --> G8_B0["⚡ Block 1"]
    G8_B0 --> G8_B0_P0["🛡️ Dependency Lockfile in SBOM"]
    S --> G9["📂 OSPS-BR-06"]
    G9 --> G9_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G9_B0 --> G9_B0_P0["🛡️ SLSA Provenance Available"]
    G9_B0 --> G9_B0_P1["🛡️ SBOM as a Signed Manifest"]
    S --> G10["📂 OSPS-BR-07"]
    G10 --> G10_B0["⚡ Block 1"]
    G10_B0 --> G10_B0_P0["🛡️ No Secrets in the Repository"]
    S --> G11["📂 OSPS-DO-01"]
    G11 --> G11_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G11_B0 --> G11_B0_P0["🛡️ Project Reference in SBOM"]
    G11_B0 --> G11_B0_P1["🛡️ Documentation Linked"]
    S --> G12["📂 OSPS-DO-02"]
    G12 --> G12_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G12_B0 --> G12_B0_P0["🛡️ Project Reference in SBOM"]
    G12_B0 --> G12_B0_P1["🛡️ Vulnerability Reports Accepted"]
    S --> G13["📂 OSPS-DO-03"]
    G13 --> G13_B0["⚡ Block 1"]
    G13_B0 --> G13_B0_P0["🛡️ Signature Verification Instructions"]
    S --> G14["📂 OSPS-DO-04"]
    G14 --> G14_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G14_B0 --> G14_B0_P0["🛡️ Project Reference in SBOM"]
    G14_B0 --> G14_B0_P1["🛡️ OpenEoX Data Available"]
    S --> G15["📂 OSPS-DO-05"]
    G15 --> G15_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G15_B0 --> G15_B0_P0["🛡️ Project Reference in SBOM"]
    G15_B0 --> G15_B0_P1["🛡️ OpenEoX Data Available"]
    S --> G16["📂 OSPS-DO-06"]
    G16 --> G16_B0["⚡ Block 1"]
    G16_B0 --> G16_B0_P0["🛡️ Dependency Policy Linked"]
    S --> G17["📂 OSPS-GV-01"]
    G17 --> G17_B0["⚡ Block 1"]
    G17_B0 --> G17_B0_P0["🛡️ Administrators Listed"]
    S --> G18["📂 OSPS-GV-02"]
    G18 --> G18_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G18_B0 --> G18_B0_P0["🛡️ Issues Enabled"]
    G18_B0 --> G18_B0_P1["🛡️ Project Reference in SBOM"]
    S --> G19["📂 OSPS-GV-03"]
    G19 --> G19_B0["⚡ Block 1"]
    G19_B0 --> G19_B0_P0["🛡️ Contributing Guide in SBOM"]
    S --> G20["📂 OSPS-GV-04"]
    G20 --> G20_B0["⚡ Block 1"]
    G20_B0 --> G20_B0_P0["🛡️ Not Implemented"]
    S --> G21["📂 OSPS-LE-02"]
    G21 --> G21_B0["⚡ Block 1"]
    G21_B0 --> G21_B0_P0["🛡️ Open Source Licenses"]
    S --> G22["📂 OSPS-LE-03"]
    G22 --> G22_B0["⚡ Block 1"]
    G22_B0 --> G22_B0_P0["🛡️ License File in SBOM"]
    S --> G23["📂 OSPS-QA-01"]
    G23 --> G23_B0["⚡ Block 1"]
    G23_B0 --> G23_B0_P0["🛡️ Public Git Repository"]
    S --> G24["📂 OSPS-QA-02"]
    G24 --> G24_B0["⚡ Block 1"]
    G24_B0 --> G24_B0_P0["🛡️ SBOM Available"]
    S --> G25["📂 OSPS-QA-03"]
    G25 --> G25_B0["⚡ Block 1"]
    G25_B0 --> G25_B0_P0["🛡️ Status Checks Required"]
    S --> G26["📂 OSPS-QA-04"]
    G26 --> G26_B0["⚡ Block 1"]
    G26_B0 --> G26_B0_P0["🛡️ Subprojects Declared"]
    S --> G27["📂 OSPS-QA-05"]
    G27 --> G27_B0["⚡ Block 1"]
    G27_B0 --> G27_B0_P0["🛡️ No Binary Artifacts"]
    S --> G28["📂 OSPS-QA-06"]
    G28 --> G28_B0["⚡ Block 1"]
    G28_B0 --> G28_B0_P0["🛡️ Tests Pass"]
    S --> G29["📂 OSPS-QA-07"]
    G29 --> G29_B0["⚡ Block 1"]
    G29_B0 --> G29_B0_P0["🛡️ Code Review Required"]
    S --> G30["📂 OSPS-SA-01"]
    G30 --> G30_B0["⚡ Block 1"]
    G30_B0 --> G30_B0_P0["🛡️ Not Implemented"]
    S --> G31["📂 OSPS-SA-02"]
    G31 --> G31_B0["⚡ Block 1"]
    G31_B0 --> G31_B0_P0["🛡️ Not Implemented"]
    S --> G32["📂 OSPS-SA-03"]
    G32 --> G32_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G32_B0 --> G32_B0_P0["🛡️ Project Reference in SBOM"]
    G32_B0 --> G32_B0_P1["🛡️ Security Assessments Listed"]
    S --> G33["📂 OSPS-VM-01"]
    G33 --> G33_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G33_B0 --> G33_B0_P0["🛡️ Project Reference in SBOM"]
    G33_B0 --> G33_B0_P1["🛡️ Security Policy in SBOM"]
    S --> G34["📂 OSPS-VM-02"]
    G34 --> G34_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G34_B0 --> G34_B0_P0["🛡️ Project Reference in SBOM"]
    G34_B0 --> G34_B0_P1["🛡️ Vulnerability Reporting Contact"]
    S --> G35["📂 OSPS-VM-04"]
    G35 --> G35_M{"ANY block passing suffices"}
    G35_M --> G35_B0["⚡ Block 1"]
    G35_B0 --> G35_B0_P0["🛡️ Vulnerabilities Published and Vexed"]
    G35_M --> G35_B1["⚡ Block 2"]
    G35_B1 --> G35_B1_P0["🛡️ No Grype Vulnerabilities"]
    G35_M --> G35_B2["⚡ Block 3"]
    G35_B2 --> G35_B2_P0["🛡️ No Trivy Vulnerabilities"]
    S --> G36["📂 OSPS-VM-05"]
    G36 --> G36_B0["⚡ Block 1"]
    G36_B0 --> G36_B0_P0["🛡️ No Exploitable Vulnerabilities"]
    S --> G37["📂 OSPS-VM-06"]
    G37 --> G37_B0["⚡ Block 1"]
    G37_B0 --> G37_B0_P0["🛡️ SAST Tooling in Use"]
```

## Use MFA for Sensitive Actions

The project's version control system MUST require multi-factor authentication for collaborators modifying the project repository settings or accessing sensitive data.

GitHub requires two-factor authentication of those who contribute code, so the control is met by a repository that is on GitHub. The group establishes that it is in one of two ways, and either is enough:

- the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool) is of a repository on GitHub, with the `slsa-source/ghorg` policy, or
- its SBOM, in SPDX or CycloneDX, names a repository on GitHub as the source of what it describes, with the `sbom-source-on-github` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-AC-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-AC-01"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Hosted on GitHub"]
    G_B0 --> G_B0_P1["🛡️ Source on GitHub"]
```

### Block: `block-1` (assert: OR)

#### Hosted on GitHub

Checks that **the repository is on GitHub**, by reading the repository's [SLSA source provenance](https://slsa.dev/spec/v1.2/source-requirements).

The policy takes the repository the provenance is about (`repoUri`) and passes when it is a repository on `github.com`. It is the first link of the policies that go from a commit to its repository and its organization: those that read GitHub settings build on it.

It fails for a repository on another host, and when there is no source provenance of the commit.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SLSA-SRC-GHORG` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01`

**Attestation types:**
- `https://github.com/slsa-framework/source-tool/source-provenance/v1`
- `https://github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft`

**Evaluation:**
```cel
outputs.org.name.indexOf('github.com') == 0 
```

**Outputs:**
- `org`: `github.orgDescriptorFromURI(predicate.data.repoUri)`

**On pass:** The source provenance is of a repository on GitHub.

**On fail:** The source provenance is not of a repository on GitHub.
**Guidance:** The policies that read GitHub settings need the repository to be on github.com. Check the repository the SLSA source provenance was generated for.

#### Source on GitHub

Checks that **the code the SBOM describes is on GitHub**, by reading the reference to its repository in the SBOM.

The policy looks at the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one has a reference to a version control repository on `github.com`: an external reference of the version control type, or one written for a version control tool, as `git+https://github.com/owner/repo`, with or without the revision after an `@`. The repositories found are listed in the `repositories` output.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX 2, SPDX 3 and CycloneDX documents are handled alike. This is the next version of the policy: the one in the main tree reads SPDX 2 documents only.

It answers the same question as `slsa-source/ghorg` does from the SLSA source provenance, for a commit that has an SBOM and no source provenance.

It fails when the repository is on another host, when the SBOM names no repository and when there is no SBOM. The references of the dependencies are not read.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-source-on-github` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
outputs.repositories.exists(u, u.matches('^(git[+])?(https|ssh)://(git@)?github[.]com/[^/@]+/[^/@]+'))
```

**Outputs:**
- `repositories`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(n, n.external...`

**On pass:** The SBOM names a repository on GitHub as the source of what it describes.

**On fail:** The SBOM does not name a repository on GitHub as the source of what it describes.
**Guidance:** Generate the SBOM of the repository with a reference to it, as unpack does, and publish it in an attestation whose subject is the commit. The policies that rely on GitHub need the repository to be on github.com.


## Restrict Collaborator Permissions

The project's version control system MUST restrict collaborator permissions to the lowest available privileges by default.

Checked through the attested GitHub organization data with the `snappy/org-exists` policy.

The evidence is about the organization, not the commit. The group gets from the commit to it through the repository named in the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool). When the commit has no source provenance, it reads the repository from its SBOM instead, in the same way.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-AC-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-AC-02"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Organization Data Available"]
```

### Block: `block-1` (assert: AND)

#### Organization Data Available

Checks that **attested data about the GitHub organization of the project is available**: a [snappy](https://github.com/carabiner-dev/snappy) snapshot of the organization's settings.

The policy only looks for the attestation and reads nothing in it. It is the first link of the policies that go from a repository to its organization, and those that read the settings of the organization build on it.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-ORG-EXISTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/org.yaml`
- `http://github.com/carabiner-dev/snappy/specs/org.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the GitHub organization.

**On fail:** No attested snapshot of the GitHub organization was found.
**Guidance:** Take a snapshot of the organization with snappy (the github/org spec) and publish it in an attestation.


## Protect the Primary Branch

The project's version control system MUST prevent unintentional modification of the primary branch.

Checked through the attested branch protection rules with the `snappy/branch-branch-protection` policy, which requires force pushes to be blocked and deletion to be restricted on the branch.

The evidence is about the `main` branch, not the commit. The group gets from the commit to it through the repository named in the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool). When the commit has no source provenance, it reads the repository from its SBOM instead, in the same way.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-AC-03` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-AC-03"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Branch Protection Enabled"]
```

### Block: `block-1` (assert: AND)

#### Branch Protection Enabled

Checks that the **branch is protected from force pushes and from deletion**, by reading the rules GitHub applies to it, attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot of the branch rules.

The policy passes when the branch has both rules:

- **Block force pushes** (`non_fast_forward`)
- **Restrict deletions** (`deletion`)

and fails when one is missing or when there is no snapshot of the rules of the branch.

Only **rulesets** are read: the snapshot is of the rules GitHub applies to the branch from the rulesets of the repository and of its organization. A branch protected with the older branch protection rules alone has none, and fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-BRANCH-PROTECTION` |
| **Assert mode** | AND |
| **Tenets** | 3 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `00`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the rules of the branch.

**On fail:** No attested snapshot of the rules of the branch was found.
**Guidance:** Take a snapshot of the branch rules with snappy (the github/branch-rules spec) and publish it in an attestation.

###### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
has(predicates[0].data.values) ? predicates[0].data.values.exists(rule, rule.type == "non_fast_forward") : false
```

**On pass:** Force pushes to the branch are blocked.

**On fail:** Force pushes to the branch are not blocked.
**Guidance:** Create a ruleset that targets the branch and enable "Block force pushes" in it. The older branch protection rules are not read.

###### Tenet: `02`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
has(predicates[0].data.values) ? predicates[0].data.values.exists(rule, rule.type == "deletion") : false
```

**On pass:** The branch is protected from deletion.

**On fail:** The branch is not protected from deletion.
**Guidance:** Create a ruleset that targets the branch and enable "Restrict deletions" in it. The older branch protection rules are not read.


## Least Privilege for CI/CD Pipelines

The project's permissions in CI/CD pipelines MUST follow the principle of least privilege.

Checked through the attested OpenSSF Scorecard results with the `scorecard/token-permissions` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-AC-04` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-AC-04"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Least Privilege Tokens"]
```

### Block: `block-1` (assert: AND)

#### Least Privilege Tokens

Checks that the project's **workflows run with the least privileges they need**, by reading the `Token-Permissions` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard scores 10 when every workflow sets its permissions read-only at the top and declares the write permissions it needs in each job. It scores 9 when every job declares its permissions but the top of the workflow does not, which is as safe today. Below that a workflow has write permissions it did not ask for by job. The policy passes when the score of the check is at least the minimum.

The minimum is a context value, `minTokenPermissionsScore`, **9** by default.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

The policy is **not enforced**: when it fails the result is a soft failure, reported and not counted against the project.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-TOKEN-PERMISSIONS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | OFF |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minTokenPermissionsScore` | int | no | `9` |

##### Tenets

###### Tenet: `01-scorecard`

**Attestation types:**
- `https://scorecard.dev/result/v0.1`

**Evaluation:**
```cel
size(outputs.perms) > 0 && outputs.perms.all(c, c.score >= int(context.minTokenPermissionsScore))
```

**Outputs:**
- `perms`: `has(predicates[0].data.checks) ? predicates[0].data.checks.filter(c, c.name =...`

**On pass:** The Scorecard Token-Permissions check scores at least the minimum.

**On fail:** The Scorecard Token-Permissions check scores below the minimum, or the results do not have it.
**Guidance:** Set `permissions: read-all` or `permissions: {}` at the top of each workflow and give each job only the write permissions it needs. Then attest the Scorecard results again.


## No Untrusted Input in Build Pipelines

The project's build and release pipelines MUST NOT permit untrusted input that allows access to privileged resources.

Checked through the attested OpenSSF Scorecard results with the `scorecard/dangerous-workflow` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-01"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ No Dangerous Workflows"]
```

### Block: `block-1` (assert: AND)

#### No Dangerous Workflows

Checks that the project's **GitHub Actions workflows have no dangerous patterns**, by reading the `Dangerous-Workflow` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard looks for untrusted code checked out in privileged workflows (`pull_request_target`, `workflow_run`) and for untrusted input used in scripts. The check scores 10 when it finds neither and 0 when it finds any. The policy passes when the score of the check is at least the minimum.

The minimum is a context value, `minDangerousWorkflowScore`, **10** by default. As the check only scores 0 or 10, a lower minimum lets every project through.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-DANGEROURS-WF` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minDangerousWorkflowScore` | int | no | `10` |

##### Tenets

###### Tenet: `01-scorecard`

**Attestation types:**
- `https://scorecard.dev/result/v0.1`

**Evaluation:**
```cel
size(outputs.dangerous_workflow_checks) > 0 && outputs.dangerous_workflow_checks.all(c, c.score >= int(context.minDangerousWorkflowScore))
```

**Outputs:**
- `dangerous_workflow_checks`: `has(predicates[0].data.checks) ? predicates[0].data.checks.filter(c, c.name =...`

**On pass:** The Scorecard Dangerous-Workflow check scores at least the minimum.

**On fail:** The Scorecard Dangerous-Workflow check scores below the minimum, or the results do not have it.
**Guidance:** Fix the workflows Scorecard reports: do not check out the code of a pull request in a pull_request_target or workflow_run workflow, and do not use untrusted values such as an issue title in a script. Then attest the Scorecard results again.


## Unique Version Identifiers

All releases and released software assets MUST be assigned a unique version identifier for each release intended to be used by users.

Checked through the release SBOM with the `sbom/sbom-has-versions` policy, which requires a version on every top-level component.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-02"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Component Versions in SBOM"]
```

### Block: `block-1` (assert: AND)

#### Component Versions in SBOM

Checks that **what the SBOM describes has a version**: every top-level component of the SBOM, the project or the artifact the SBOM is of.

The policy fails when:

- a top-level component has no version, or
- the SBOM has no top-level component.

Any value counts as a version: a release number, a tag or the commit the SBOM was generated from. The versions of the dependencies are not read.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-versions` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-sbom`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs.versions) > 0 && outputs.versions.all(s, s != "")
```

**Outputs:**
- `versions`: `sboms[0].get_node_list().get_root_nodes().map(s, s.version)`

**On pass:** Every top-level component of the SBOM has a version.

**On fail:** The SBOM has no top-level component, or one that has no version.
**Guidance:** Generate the SBOM with a tool that records the version of the project in the component the SBOM describes: its release, its tag or its commit.


## Use Encrypted Channels for Development & Release Activity

When the project lists a URI as an official project channel, that URI MUST be exclusively delivered using encrypted channels. When it lists a URI as an official distribution channel, that channel MUST be protected from adversary-in-the-middle attacks using cryptographically authenticated channels.

Checked with the `encrypted-channels` policy, once for each of the two. It reads the URLs the project lists for itself in its SBOM and in its [Security Insights](https://github.com/ossf/security-insights) file, and fails when one is not reached over `https`, `ssh` or another encrypted channel. Either document is enough, and what is there is checked: with both, an unencrypted URL in either fails the group.

- **Project channels:** the home page, the documentation links and the other references.
- **Distribution channels:** where the project is downloaded and cloned from: its download location, its repositories and the distribution points of its releases.

Only the URLs of the project are read, not those of its dependencies or the pages of others it links to. A document that lists no URL of a kind meets that part: the framework asks this of the channels a project lists.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-03` |
| **Blocks** | 2 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-03"]
    G --> G_M{"ALL blocks must pass"}
    G_M --> G_B0["⚡ project-channels"]
    G_B0 --> G_B0_P0["🛡️ Encrypted Project Channels"]
    G_M --> G_B1["⚡ distribution-channels"]
    G_B1 --> G_B1_P0["🛡️ Encrypted Project Channels"]
```

### Block: `project-channels` (assert: AND)

#### Encrypted Project Channels

Checks that **the URLs a project lists for itself are reached over an encrypted channel**, in the documents that describe it: its SBOM and its [Security Insights](https://github.com/ossf/security-insights) file.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX 2, SPDX 3 and CycloneDX documents are handled alike. This is the next version of the policy: the one in the main tree reads SPDX 2 and CycloneDX documents as they are written, and no SPDX 3.

**Either document is enough, and what is there is checked.** The policy reads whichever of the two is attested about the subject. With both, an unencrypted URL in either fails it: a clean SBOM does not make up for a Security Insights file that lists one. With neither there is nothing to read, and it fails.

The URLs are of two kinds, and the context value `encrypted_channels_urls` says which are checked:

| | `distribution`: where the project is distributed from | `channels`: its other channels |
|---|---|---|
| **SBOM**, in its top-level component | The download location and the references to its version control repository and to where it is downloaded from: those of the version control, download and distribution types, and those written for a version control tool, as `git+https://` | The home page and every other external reference |
| **Security Insights** | The URL of the repository and of the repositories of the project, the distribution points of its releases and the location of their attestations | The home page, the roadmap, the funding page, the vulnerability reporting policy and bug bounty program, the documentation links of the project and of the repository, the changelog, and where the file itself is published |

`all`, the default, checks both kinds.

A URL passes when its scheme is `https`, `ssh`, `sftp` or `ftps`, alone or behind a tool as in `git+https://` and `git+ssh://`. Any other scheme fails: `http`, `ftp`, `git`, `svn` and the like, and a tool over them, as `git+http://`. The URLs at fault are listed in the `unencrypted` output of each check.

**What is not read.** Anything that is not a URL: a package URL, a CPE, an email, an address written as `git@host:path`. The URLs of the dependencies in the SBOM. In the Security Insights file, the pages of others the project links to: its steward's, the text of its license and the evidence of its assessments. A document that lists no URL of the kind checked passes.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `project-encrypted-channels` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `encrypted_channels_urls` |  | no |  |

##### Tenets

###### Tenet: `01-sbom`

**Evaluation:**
```cel
context.encrypted_channels_urls in ['all', 'channels', 'distribution'] && outputs.components.all(c, c > 0) && size(outputs.unencrypted) == 0
```

**Outputs:**
- `components`: `sboms.map(s, size(s.get_node_list().get_root_nodes()))`
- `unencrypted`: `sboms.map(s, s.get_node_list().get_root_nodes().map(n, ((context.encrypted_ch...`

**On pass:** The SBOM lists no URL for the project that is not reached over an encrypted channel, or there is no SBOM to read.

**On fail:** The SBOM lists a URL for the project that is not reached over an encrypted channel, or it has no top-level component.
**Guidance:** Give the URLs of the project as https:// URLs, and its repository as an https:// or ssh:// one (git+https://, git+ssh://), and generate the SBOM again.

###### Tenet: `02-security-insights`

**Evaluation:**
```cel
context.encrypted_channels_urls in ['all', 'channels', 'distribution'] && size(outputs.unencrypted) == 0
```

**Outputs:**
- `unencrypted`: `predicates.filter(p, has(p.data.header)).map(p, ((context.encrypted_channels_...`

**On pass:** The Security Insights file lists no URL for the project that is not reached over an encrypted channel, or there is no file to read.

**On fail:** The Security Insights file lists a URL for the project that is not reached over an encrypted channel.
**Guidance:** Change the links in security-insights.yml to https:// URLs, and the distribution points of the releases to locations served over https or ssh.


### Block: `distribution-channels` (assert: AND)

#### Encrypted Project Channels

Checks that **the URLs a project lists for itself are reached over an encrypted channel**, in the documents that describe it: its SBOM and its [Security Insights](https://github.com/ossf/security-insights) file.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX 2, SPDX 3 and CycloneDX documents are handled alike. This is the next version of the policy: the one in the main tree reads SPDX 2 and CycloneDX documents as they are written, and no SPDX 3.

**Either document is enough, and what is there is checked.** The policy reads whichever of the two is attested about the subject. With both, an unencrypted URL in either fails it: a clean SBOM does not make up for a Security Insights file that lists one. With neither there is nothing to read, and it fails.

The URLs are of two kinds, and the context value `encrypted_channels_urls` says which are checked:

| | `distribution`: where the project is distributed from | `channels`: its other channels |
|---|---|---|
| **SBOM**, in its top-level component | The download location and the references to its version control repository and to where it is downloaded from: those of the version control, download and distribution types, and those written for a version control tool, as `git+https://` | The home page and every other external reference |
| **Security Insights** | The URL of the repository and of the repositories of the project, the distribution points of its releases and the location of their attestations | The home page, the roadmap, the funding page, the vulnerability reporting policy and bug bounty program, the documentation links of the project and of the repository, the changelog, and where the file itself is published |

`all`, the default, checks both kinds.

A URL passes when its scheme is `https`, `ssh`, `sftp` or `ftps`, alone or behind a tool as in `git+https://` and `git+ssh://`. Any other scheme fails: `http`, `ftp`, `git`, `svn` and the like, and a tool over them, as `git+http://`. The URLs at fault are listed in the `unencrypted` output of each check.

**What is not read.** Anything that is not a URL: a package URL, a CPE, an email, an address written as `git@host:path`. The URLs of the dependencies in the SBOM. In the Security Insights file, the pages of others the project links to: its steward's, the text of its license and the evidence of its assessments. A document that lists no URL of the kind checked passes.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `project-encrypted-distribution` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `encrypted_channels_urls` |  | no |  |

##### Tenets

###### Tenet: `01-sbom`

**Evaluation:**
```cel
context.encrypted_channels_urls in ['all', 'channels', 'distribution'] && outputs.components.all(c, c > 0) && size(outputs.unencrypted) == 0
```

**Outputs:**
- `components`: `sboms.map(s, size(s.get_node_list().get_root_nodes()))`
- `unencrypted`: `sboms.map(s, s.get_node_list().get_root_nodes().map(n, ((context.encrypted_ch...`

**On pass:** The SBOM lists no URL for the project that is not reached over an encrypted channel, or there is no SBOM to read.

**On fail:** The SBOM lists a URL for the project that is not reached over an encrypted channel, or it has no top-level component.
**Guidance:** Give the URLs of the project as https:// URLs, and its repository as an https:// or ssh:// one (git+https://, git+ssh://), and generate the SBOM again.

###### Tenet: `02-security-insights`

**Evaluation:**
```cel
context.encrypted_channels_urls in ['all', 'channels', 'distribution'] && size(outputs.unencrypted) == 0
```

**Outputs:**
- `unencrypted`: `predicates.filter(p, has(p.data.header)).map(p, ((context.encrypted_channels_...`

**On pass:** The Security Insights file lists no URL for the project that is not reached over an encrypted channel, or there is no file to read.

**On fail:** The Security Insights file lists a URL for the project that is not reached over an encrypted channel.
**Guidance:** Change the links in security-insights.yml to https:// URLs, and the distribution points of the releases to locations served over https or ssh.


## Change Log With Release

All releases MUST provide a descriptive log of functional and security modifications.

The group takes any of three things, and one is enough:

- the project's SBOM points to its release notes, with the `sbom-has-reference` policy: an external reference of type `RELEASE_NOTES` or `RELEASE_HISTORY` on the component the SBOM describes,
- the SBOM lists a changelog among the files of the repository, with the `sbom/sbom-contains-changelog` policy, or
- the project's Security Insights file says where the changelog is, with the `security-insights/changelog` policy.

None of them reads the log, so what it describes is not checked.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-04` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-04"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ Changelog in SBOM"]
    G_B0 --> G_B0_P2["🛡️ Changelog Linked"]
```

### Block: `block-1` (assert: OR)

#### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-release-notes` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

##### Tenets

###### Tenet: `01`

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

#### Changelog in SBOM

Checks that the project keeps a **changelog** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it has one of these names, alone or with a `.md`, `.rst`, `.txt` or `.adoc` extension:

- `CHANGELOG`
- `CHANGES`
- `HISTORY`
- `NEWS`
- `RELEASE_NOTES`, `RELEASE-NOTES` or `RELEASENOTES`

and is at the top of the repository or in `docs/`. Upper and lower case are not told apart. A file of that name anywhere else, such as in the code of a dependency, does not count, and neither does a package of that name.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files. It does not read the file: what the changelog says of a release is not checked.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-changelog` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-sbom`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs["files"]) > 0
```

**Outputs:**
- `files`: `sboms[0].get_node_list().get_nodes().filter(n, string(n.type) == 'FILE' && n....`

**On pass:** Found a changelog in the project's SBOM.

**On fail:** Could not find a changelog among the files in the SBOM.
**Guidance:** Keep a log of the changes of each release in a CHANGELOG.md file at the top of the repository or in docs/. If the file is there, check that the SBOM lists the project's files.

#### Changelog Linked

Reads the project's attested [Security Insights](https://github.com/ossf/security-insights-spec) file. Fails when the release changelog field is not set.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-CHANGELOG` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs.changelog != '' 
```

**Outputs:**
- `changelog`: `has(predicates[0].data.repository) ? (has(predicates[0].data.repository.relea...`

**On pass:** Found a changelog entry in the project's security insights file.

**On fail:** Could not detect a changelog file in the security insights file.
**Guidance:** Add a changelog entry to your SI file under repository.release.changelog


## Standardized Dependency Tooling

All build and release pipelines MUST use standardized tooling where available to ingest dependencies at build time.

Checked through the release SBOM with the `sbom/sbom-contains-lockfile` policy, which looks for a language dependency lockfile among the project's files.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-05` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-05"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Dependency Lockfile in SBOM"]
```

### Block: `block-1` (assert: AND)

#### Dependency Lockfile in SBOM

Checks that the project keeps a **dependency lockfile** under version control, by looking for one among the files listed in its SBOM.

A lockfile is what the dependency tooling of a language writes to fix the versions a build takes. A file counts when its name is one of:

- **Go**: `go.mod`, `go.sum`
- **Python**: `requirements.txt`, `poetry.lock`, `Pipfile.lock`, `uv.lock`, `pdm.lock`, `pylock.toml`
- **JavaScript**: `package-lock.json`, `npm-shrinkwrap.json`, `yarn.lock`, `pnpm-lock.yaml`, `bun.lock`, `bun.lockb`, `deno.lock`
- **Ruby**: `Gemfile.lock`, `gems.locked`
- **Rust**: `Cargo.lock`
- **PHP**: `composer.lock`
- **Java and Kotlin**: `gradle.lockfile`
- **.NET**: `packages.lock.json`
- **Swift and Objective-C**: `Package.resolved`, `Podfile.lock`
- **Dart**: `pubspec.lock`
- **Elixir**: `mix.lock`
- **Haskell**: `cabal.project.freeze`, `stack.yaml.lock`
- **Nix**: `flake.lock`
- **Bazel**: `MODULE.bazel.lock`
- **C and C++**: `conan.lock`
- **Terraform and OpenTofu**: `.terraform.lock.hcl`
- **Helm**: `Chart.lock`

The file can be in any directory of the project: it is matched by its name, whatever the path before it, and upper and lower case are told apart.

The policy fails when the SBOM lists none of them, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-lockfile` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-lockfile`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs["files"]) > 0
```

**Outputs:**
- `files`: `sboms[0].get_node_list().get_nodes().filter(n, ['go.mod', 'go.sum', 'requirem...`

**On pass:** Found a package lock file

**On fail:** Could not detect a package lock file
**Guidance:** Handle the project's dependencies with the tooling of its language and commit the lockfile it writes, for example go.sum, package-lock.json, poetry.lock, Cargo.lock or Gemfile.lock (the policy's description lists every name it recognizes). If the lockfile is in the repository, check that the SBOM lists the project's files.


## Signed Releases

When an official release is created, that release MUST be signed or accounted for in a signed manifest including each asset's cryptographic hashes.

The group takes either of two documents, and one is enough:

- the [SLSA provenance](https://slsa.dev/spec/v1.2/build-provenance) of the release, with the `slsa/has-attestation` policy, or
- its SBOM as the signed manifest, with the `sbom/sbom-signed-manifest` policy: the SBOM attestation is signed and the SBOM has the hash of each asset it describes.

This is the next version of the group: the one in the main tree takes the provenance only.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-06` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-06"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ SLSA Provenance Available"]
    G_B0 --> G_B0_P1["🛡️ SBOM as a Signed Manifest"]
```

### Block: `block-1` (assert: OR)

#### SLSA Provenance Available

Checks that **the build of the artifact is recorded**, by looking for an attested [SLSA provenance](https://slsa.dev/spec/v1.2/build-provenance) of it.

Both versions of the provenance format are taken: v0.2 and v1. The policy only looks for the attestation: who built the artifact, from what and how is not read. The other `slsa` policies read the provenance.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-has-attestation` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `slsa`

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

#### SBOM as a Signed Manifest

Checks that **the SBOM is a signed manifest of what it describes**: its attestation is signed, and it records the cryptographic hashes of the software it is of.

A release does not have to be signed asset by asset when a signed document accounts for each of them by its hash. An attested SBOM can be that document. The policy asks two things of it:

- **It is signed.** The SBOM came in a signed attestation and AMPEL verified the signature. What is checked is the signature on the envelope around the SBOM: neither SPDX nor CycloneDX carry one inside.
- **It has the hashes.** Every top-level component of the SBOM, the project or the assets the SBOM is of, has at least one hash. Those with none are listed in the `missing` output.

The policy does not say who signed the SBOM: pin the identities of its signers where the policy is used to ask that too. The hashes of the dependencies are not read; `protobom/protobom-sbom-hashes` checks them.

It fails when the attestation is not signed or its signature does not verify, when a top-level component has no hash, when the SBOM has no top-level component and when there is no SBOM.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-signed-manifest` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-signed`

**Evaluation:**
```cel
size(predicates) > 0 && predicates.all(p, size(p.verification.signers) > 0)
```

**On pass:** The signature of the SBOM attestation was verified.

**On fail:** The SBOM attestation is not signed, or its signature could not be verified.
**Guidance:** Publish the SBOM in a signed attestation, for example a sigstore bundle signed by the workflow that builds the release.

###### Tenet: `02-hashes`

**Evaluation:**
```cel
outputs.assets > 0 && size(outputs.missing) == 0
```

**Outputs:**
- `assets`: `size(sboms) > 0 ? size(sboms[0].get_node_list().get_root_nodes()) : 0`
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().filter(n, !(size(...`

**On pass:** Every top-level component of the SBOM has a hash.

**On fail:** A top-level component of the SBOM has no hash, or the SBOM has none.
**Guidance:** Generate the SBOM with the hash of each asset it describes: the checksums of an SPDX package, the hashes of a CycloneDX component. The components at fault are in the `missing` output.


## Secure Secrets and Credentials

The project MUST prevent the unintentional storage of unencrypted sensitive data, such as secrets and credentials, in the version control system.

Checked through the SBOM of the repository with the `no-secrets` policy, which looks among the files the SBOM lists for those named as the files that keep secrets are: private keys, environment files, credentials of tools and services.

The files are not read, so the group finds the file committed by mistake and not the secret written into a source file. The control also asks for a policy on how the secrets of the project are managed, which is not checked.

This is the group for an artifact. The SBOM that lists the files is that of the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-07` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-07"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ No Secrets in the Repository"]
```

### Block: `block-1` (assert: AND)

#### No Secrets in the Repository

Checks that **the repository of the project holds no file that is known to keep secrets**: private keys, credentials, tokens and the like.

The policy belongs to those about a project: it states one fact and is to read it from every document that can tell. For now there is one, the SBOM. A scan of the repository for secrets is the next.

## The SBOM

The SBOM of a repository lists its files. The policy reads them through [protobom](https://github.com/protobom/protobom), so SPDX 2, SPDX 3 and CycloneDX documents are handled alike, and fails when a file is named as those that keep secrets are:

| Kind | Names |
|---|---|
| Environment files | `.env` and `.env.*`, as `.env.local` or `.env.production`. Not the examples: `.env.example`, `.env.sample`, `.env.template`, `.env.dist`, `.env.defaults` |
| SSH private keys | `id_rsa`, `id_dsa`, `id_ecdsa`, `id_ed25519` |
| Keys and key stores | `*.key`, `*.p12`, `*.pfx`, `*.jks`, `*.keystore`, `*.ppk`, `*.kdbx` |
| Credentials of tools | `.pypirc`, `.netrc`, `.git-credentials`, `.htpasswd`, `.dockercfg`, `.docker/config.json`, `.aws/credentials`, `kubeconfig`, `.kube/config` |
| Credentials of services | `credentials.json`, `client_secret*.json`, `service-account*.json`, `secret.yaml`, `secrets.yaml` and the same in JSON and TOML |
| Terraform state | `*.tfstate`, `*.tfstate.backup` |

The names are matched in any directory and in any case.

**The files are not read.** The policy tells from the name alone, so it finds the file that was committed by mistake and not the token pasted into a source file. A file named so that holds no secret fails it too: a key used as a test fixture, for example. The context value `secrets_allowed_files` takes those out: it lists the paths that are not checked.

## The files that are allowed

`secrets_allowed_files` is one or more patterns, separated by spaces or commas:

| Pattern | Allows |
|---|---|
| `testdata/**` | everything under `testdata/`, at the top of the repository |
| `**/testdata/**` | everything under a `testdata/` directory, anywhere |
| `certs/*.key` | the keys in `certs/`, not those in its subdirectories |
| `*.test.key` | the files named so, in any directory |
| `deploy/dev.env` | that one file |

`*` stands for any characters within a name, `**` for any directories and `?` for one character. A pattern with no `/` is matched against the name of the file, wherever it is. The patterns in effect are listed in the `allowed` output, so the report shows what was left out.

The SBOM has to list files. One that lists none says nothing about the repository, and fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `project-no-secrets` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `secrets_allowed_files` | string | no | `` |

##### Tenets

###### Tenet: `01-sbom`

**Evaluation:**
```cel
size(outputs.allowed) >= 0 && outputs.files > 0 && size(outputs.secrets) == 0
```

**Outputs:**
- `allowed`: `context.secrets_allowed_files.replace(',', ' ').split(' ').filter(p, p != '')`
- `files`: `size(sboms.map(s, s.get_node_list().get_nodes().filter(n, string(n.type) == '...`
- `secrets`: `cel.bind(allowed, context.secrets_allowed_files.replace(',', ' ').split(' ')....`

**On pass:** The SBOM lists the files of the repository, and none is named as the files that keep secrets are.

**On fail:** The SBOM lists a file named as those that keep secrets are, or it lists no files.
**Guidance:** Take the file out of the repository and its history, and replace the secret it held: once pushed, it is to be taken as disclosed. Add the name to .gitignore. If the file holds no secret, name its path in the secrets_allowed_files context value. If the SBOM lists no files, generate it from the repository.


## User Guides Published

The project documentation MUST provide user guides for all basic functionality.

The group takes either of two documents, and one is enough:

- the project's SBOM points to its documentation, with the `sbom-has-reference` policy: an external reference of type `DOCUMENTATION` on the component the SBOM describes, or
- its Security Insights file links to the detailed guide of the project, with the `security-insights/has-documentation` policy.

Neither follows the link, so what the documentation covers is not checked.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-01"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ Documentation Linked"]
```

### Block: `block-1` (assert: OR)

#### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-documentation` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

##### Tenets

###### Tenet: `01`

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

#### Documentation Linked

Checks that the project **links to its documentation**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file links to the detailed guide of the project, in `project.documentation.detailed-guide`. The document the link points to is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-HAS-DOCUMENTATION` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `00`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested Security Insights file.

**On fail:** No attested Security Insights file was found.
**Guidance:** Add a Security Insights file to the repository and publish it in an attestation.

###### Tenet: `01`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs["docs"] != ""
```

**Outputs:**
- `docs`: `has(predicates[0].data.project) && "documentation" in predicates[0].data.proj...`

**On pass:** The Security Insights file links to the project's detailed guide.

**On fail:** The Security Insights file does not link to the project's detailed guide.
**Guidance:** Link to the documentation of the project from the Security Insights file, under project.documentation.detailed-guide.


## Defect Reporting Mechanism

When the project has made a release, the project documentation MUST include a guide for reporting defects.

The group takes either of two documents, and one is enough:

- the project's SBOM points to its issue tracker, with the `sbom-has-reference` policy: an external reference of type `ISSUE_TRACKER` on the component the SBOM describes, or
- its Security Insights file says how vulnerabilities are reported, with the `security-insights/vulnerability-reporting` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-02"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ Vulnerability Reports Accepted"]
```

### Block: `block-1` (assert: OR)

#### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-issue-tracker` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

##### Tenets

###### Tenet: `01`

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

#### Vulnerability Reports Accepted

Checks that the project **accepts vulnerability reports and names who to send them to**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when, under `project.vulnerability-reporting`:

- `reports-accepted` is true, and
- there is a `contact` to send the reports to.

The contact itself is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-VULN-REPORTING` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01`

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

###### Tenet: `02`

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


## Release Verification Instructions

The project documentation MUST provide instructions to verify the integrity and authenticity of release assets, including the expected identity of the person or process authoring the software release.

Checked through the project's Security Insights data with the `security-insights/signature-verify` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-03` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-03"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Signature Verification Instructions"]
```

### Block: `block-1` (assert: AND)

#### Signature Verification Instructions

Checks that the project **tells its users how to verify its signatures**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file links to the instructions to verify the signatures of the project's releases, in `project.documentation.signature-verification`. The document the link points to is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-SIGNATURE-VERIFY` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs['verify'] != '' 
```

**Outputs:**
- `verify`: `has(predicates[0].data.project) ? (has(predicates[0].data.project.documentati...`

**On pass:** The Security Insights file links to the instructions to verify signatures.

**On fail:** The Security Insights file does not link to instructions to verify signatures.
**Guidance:** Write down how to verify the signatures of the project's releases and link to the document from the Security Insights file, under project.documentation.signature-verification.


## Support Scope and Duration

The project documentation MUST include a descriptive statement about the scope and duration of support for each release.

The group takes either of two documents, and one is enough:

- the project's SBOM points to its end of life notice, with the `sbom-has-reference` policy: an external reference of type `EOL_NOTICE` on the component the SBOM describes, or
- an attested [OpenEoX](https://openeox.org) document about it, with the `openeox/has-openeox` policy.

SPDX 3 has a reference type for the end of life notice and CycloneDX has none, so a CycloneDX SBOM does not meet the first. Neither policy reads the dates, only that the statement is there.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-04` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-04"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ OpenEoX Data Available"]
```

### Block: `block-1` (assert: OR)

#### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-eol-notice` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

##### Tenets

###### Tenet: `01`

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

#### OpenEoX Data Available

Checks that the project **says when support for the artifact ends**, by looking for an attested [OpenEoX](https://openeox.org) document about it.

OpenEoX is the OASIS format for the end of life and end of security support dates of a product. The policy only looks for the attestation: the dates in it are not read, and a product whose support has ended passes as one that is supported does. Policies that read the dates can build on it.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `OPENEOX-EXISTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-openeox`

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


## Security Update Scope and Duration

The project documentation MUST provide a descriptive statement when releases or versions will no longer receive security updates.

The group takes either of two documents, and one is enough:

- the project's SBOM points to its end of life notice, with the `sbom-has-reference` policy: an external reference of type `EOL_NOTICE` on the component the SBOM describes, or
- an attested [OpenEoX](https://openeox.org) document about it, with the `openeox/has-openeox` policy.

SPDX 3 has a reference type for the end of life notice and CycloneDX has none, so a CycloneDX SBOM does not meet the first. Neither policy reads the dates, only that the statement is there.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-05` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-05"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ OpenEoX Data Available"]
```

### Block: `block-1` (assert: OR)

#### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-eol-notice` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

##### Tenets

###### Tenet: `01`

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

#### OpenEoX Data Available

Checks that the project **says when support for the artifact ends**, by looking for an attested [OpenEoX](https://openeox.org) document about it.

OpenEoX is the OASIS format for the end of life and end of security support dates of a product. The policy only looks for the attestation: the dates in it are not read, and a product whose support has ended passes as one that is supported does. Policies that read the dates can build on it.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `OPENEOX-EXISTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-openeox`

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


## Dependency Management Policy

The project documentation MUST include a description of how the project selects, obtains, and tracks its dependencies.

Checked through the project's Security Insights data with the `security-insights/dependency-policy` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-06` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-06"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Dependency Policy Linked"]
```

### Block: `block-1` (assert: AND)

#### Dependency Policy Linked

Checks that the project **publishes how it manages its dependencies**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file links to the dependency management policy of the repository, in `repository.documentation.dependency-management-policy`. The document the link points to is not read.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-DEPENDENCY-POLICY` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs.deppolicy != '' 
```

**Outputs:**
- `deppolicy`: `has(predicates[0].data.repository) ? (has(predicates[0].data.repository.docum...`

**On pass:** The Security Insights file links to the dependency management policy.

**On fail:** The Security Insights file does not link to a dependency management policy.
**Guidance:** Write down how the project chooses, updates and checks its dependencies, and link to the document from the Security Insights file, under repository.documentation.dependency-management-policy.


## Roles and Responsibilities Published

The project documentation MUST include the roles and responsibilities for members of the project.

Checked through the project's Security Insights data with the `security-insights/roles` policy, which requires the project administrators to be listed.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-GV-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-GV-01"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Administrators Listed"]
```

### Block: `block-1` (assert: AND)

#### Administrators Listed

Checks that the project **names its administrators**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file lists at least one administrator of the project, in `project.administrators`. Who they are is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-ROLES` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs.admins.found && size(outputs.admins.admins) > 0
```

**Outputs:**
- `admins`: `has(predicates[0].data.project) ? (has(predicates[0].data.project.administrat...`

**On pass:** The Security Insights file lists the administrators of the project.

**On fail:** The Security Insights file lists no administrators of the project.
**Guidance:** List the people who administer the project in the Security Insights file, under project.administrators.


## Public Discussion Mechanisms

The project MUST have one or more mechanisms for public discussions about proposed changes and usage obstacles.

The group takes either of two things, and one is enough:

- the attested repository data shows issues are enabled, with the `snappy/repo-issues` policy, or
- the project's SBOM points to a place for discussion, with the `sbom-has-reference` policy: an external reference to an issue tracker, a mailing list, a chat, a social channel or a support page on the component the SBOM describes.

The repository data is about the repository, not the commit. The group gets from the commit to it through the repository named in the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool). When the commit has no source provenance, it reads the repository from its SBOM instead, in SPDX or CycloneDX: the reference to the version control repository of the component the SBOM describes.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-GV-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-GV-02"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Issues Enabled"]
    G_B0 --> G_B0_P1["🛡️ Project Reference in SBOM"]
```

### Block: `block-1` (assert: OR)

#### Issues Enabled

Checks that the **repository takes issues**, by reading the settings of the repository attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot.

The policy passes when the issues feature of the repository is enabled (`has_issues`), and fails when it is off or when there is no snapshot of the repository.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-REPO-HAS-ISSUES` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `00`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the repository.

**On fail:** No attested snapshot of the repository was found.
**Guidance:** Take a snapshot of the repository with snappy (the github/repo spec) and publish it in an attestation.

###### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
outputs["issues"]
```

**Outputs:**
- `issues`: `has(predicates[0].data.values.has_issues) ? predicates[0].data.values.has_iss...`

**On pass:** Issues are enabled in the repository.

**On fail:** Issues are not enabled in the repository.
**Guidance:** Turn on Issues in the settings of the repository, under Features.

#### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-discussion-channel` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

##### Tenets

###### Tenet: `01`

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


## Contribution Guide Published

The project documentation MUST include an explanation of the contribution process.

Checked through the release SBOM with the `sbom/sbom-contains-contributing-md` policy, which looks for a `CONTRIBUTING.md` file.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-GV-03` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-GV-03"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Contributing Guide in SBOM"]
```

### Block: `block-1` (assert: AND)

#### Contributing Guide in SBOM

Checks that the project has a **contributing guide** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it is named `CONTRIBUTING`, alone or with a `.md`, `.rst`, `.txt` or `.adoc` extension, and is in one of the places a contributing guide is looked for:

- the top of the repository
- `docs/`
- `.github/`

Upper and lower case are not told apart. A file of that name anywhere else, such as in the code of a dependency, does not count.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-contributing-md` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs['files']) > 0
```

**Outputs:**
- `files`: `sboms[0].get_node_list().get_nodes().filter(n, string(n.type) == 'FILE' && n....`

**On pass:** Found the project's contributing guide in its SBOM.

**On fail:** Could not find a contributing guide among the files in the SBOM.
**Guidance:** Write up how to contribute to the project in a CONTRIBUTING.md file at the top of the repository, in docs/ or in .github/. If the file is there, check that the SBOM lists the project's files.


## Formal Review of Permission Grants

The project documentation MUST have a policy that code contributors are reviewed prior to granting escalated permissions to sensitive resources.

Not implemented yet: AMPEL has no evidence source for this requirement, so the group is not enforced.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-GV-04` |
| **Blocks** | 1 |
| **Enforce** | OFF |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-GV-04"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Not Implemented"]
```

### Block: `block-1` (assert: AND)

#### Not Implemented

Placeholder: AMPEL has no evidence source for this requirement yet, so this block always fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **Assert mode** | AND |
| **Tenets** | 1 |

##### Tenets

###### Tenet: `01`

**Attestation types:**
- `https://slsa.dev/provenance/v0.2`

**Evaluation:**
```cel
false
```

**On fail:** Not implemented yet
**Guidance:** We don't have a way to detect if contributors are reviewed


## Fully Open Source Licenses

All licenses for the project MUST meet the OSI Open Source Definition or the FSF Free Software Definition.

Checked through the release SBOM with the `sbom/sbom-licenses-are-foss` policy.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-LE-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-LE-02"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Open Source Licenses"]
```

### Block: `block-1` (assert: AND)

#### Open Source Licenses

Checks that **every license in the SBOM** is an open source license: those of the project and those of each of its dependencies and files.

The policy reads the licenses of all the components the SBOM lists and fails when:

- one of them is not an approved license, or
- no component in the SBOM has a license.

A component with no license is passed over: the policy checks the licenses there are, not that each component has one.

The licenses approved are those the [OSI](https://opensource.org/licenses) or the [FSF](https://www.gnu.org/licenses/license-list.html) approve, by their [SPDX identifier](https://spdx.org/licenses/). A license written any other way, or an expression of several (`MIT OR Apache-2.0`), is not recognized.

To check the license of the project alone, and not those of what it depends on, use `sbom-project-licenses-are-foss`.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-licenses-are-foss` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-sbom`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs.licenses) > 0 && outputs.licenses.all(license, license in outputs.license_list)
```

**Outputs:**
- `license_list`: `['0BSD', 'AAL', 'AFL-1.1', 'AFL-1.2', 'AFL-2.0', 'AFL-2.1', 'AFL-3.0', 'AGPL-...`
- `licenses`: `sboms[0].get_node_list().get_nodes().map(n, n.licenses).flatten()`

**On pass:** Every license in the SBOM is an approved open source license.

**On fail:** The SBOM has no licenses, or has licenses that are not approved open source licenses.
**Guidance:** Generate the SBOM with a tool that records the license of each component. If a dependency has a license that the OSI or the FSF do not approve, replace it.


## License in a Well Known Location

All licenses for the project's source code MUST be maintained in a standard location within the project's repository.

Checked through the release SBOM with the `sbom/sbom-contains-license-file` policy, which looks for a license file among the project's files.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-LE-03` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-LE-03"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ License File in SBOM"]
```

### Block: `block-1` (assert: AND)

#### License File in SBOM

Checks that the project has its **license** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it is at the top of the repository and is named:

- `LICENSE` or `LICENCE`
- `COPYING`
- `UNLICENSE`

alone or followed by a dot or a dash and anything else, as in `LICENSE.md`, `LICENSE-MIT` or `COPYING.LESSER`. Any file in a `LICENSE/` or `LICENSES/` directory at the top of the repository counts too. Upper and lower case are not told apart.

A license file in another directory does not count: it is most often that of a dependency kept with the code.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files. It does not read the file: which license it is, is not checked.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-license-file` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-sbom`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs["files"]) > 0
```

**Outputs:**
- `files`: `sboms[0].get_node_list().get_nodes().filter(n, string(n.type) == 'FILE' && n....`

**On pass:** Found a license file in the project's SBOM.

**On fail:** Could not find a license file among the files in the SBOM.
**Guidance:** Add the text of the project's license in a file named LICENSE at the top of the repository. If the file is there, check that the SBOM lists the project's files.


## Source Code Publicly Readable

The project's source code and change history MUST be publicly readable and have a static URL.

Checked through the attested repository data with the `snappy/repo-public-git` policy.

The evidence is about the repository, not the commit. The group gets from the commit to it through the repository named in the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool). When the commit has no source provenance, it reads the repository from its SBOM instead, in the same way.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-01"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Public Git Repository"]
```

### Block: `block-1` (assert: AND)

#### Public Git Repository

Checks that the **code of the project is in a public git repository**, by reading the settings of the repository attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot.

The policy passes when:

- the visibility of the repository is `public`, and
- the repository has a git URL to read it from.

It fails when the repository is private or internal.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-REPO-PUBLIC-GIT` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
outputs["public"]
```

**Outputs:**
- `public`: `has(predicates[0].data.values.visibility) ? predicates[0].data.values.visibil...`

**On pass:** The repository is public.

**On fail:** The repository is not public.
**Guidance:** Change the visibility of the repository to public in its settings.

###### Tenet: `02`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
outputs["git"] != ''
```

**Outputs:**
- `git`: `has(predicates[0].data.values.git_url) ? predicates[0].data.values.git_url : '' `

**On pass:** The code is in a git repository.

**On fail:** The snapshot of the repository has no git URL.
**Guidance:** Keep the code of the project in a git repository. If it is, take the snapshot again with a snappy spec that keeps git_url.


## Software Dependencies Published

The project MUST provide a list of dependencies used in the software.

Checked with the `sbom/sbom-exists` policy, which requires an attested SBOM for the release.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-02"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ SBOM Available"]
```

### Block: `block-1` (assert: AND)

#### SBOM Available

Checks that **an SBOM of the artifact is available**: an attestation with a software bill of materials whose subject is the artifact.

The SBOM can be in either format:

- [SPDX](https://spdx.dev), versions 2 and 3
- [CycloneDX](https://cyclonedx.org)

One is enough. The policy only looks for the attestation: what the SBOM lists is not read. The policies `sbom-has-versions`, `sbom-licenses-are-foss` and the `sbom-contains-*` ones build on it.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-exists` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-spdx`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested SPDX SBOM of the artifact.

**On fail:** No attested SPDX SBOM of the artifact was found.
**Guidance:** Generate an SBOM of the artifact, in SPDX or CycloneDX, and publish it in an attestation whose subject is the artifact.

###### Tenet: `02-cyclonedx`

**Attestation types:**
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested CycloneDX SBOM of the artifact.

**On fail:** No attested CycloneDX SBOM of the artifact was found.
**Guidance:** Generate an SBOM of the artifact, in SPDX or CycloneDX, and publish it in an attestation whose subject is the artifact.


## Status Checks Before Merging

Automated status checks for commits MUST pass or be manually bypassed prior to merging into the primary branch.

Checked through the attested branch protection rules with the `snappy/branch-status-checks` policy.

The evidence is about the `main` branch, not the commit. The group gets from the commit to it through the repository named in the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool). When the commit has no source provenance, it reads the repository from its SBOM instead, in the same way.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-03` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-03"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Status Checks Required"]
```

### Block: `block-1` (assert: AND)

#### Status Checks Required

Checks that **changes to the branch have to pass status checks before they merge**, by reading the rules GitHub applies to it, attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot of the branch rules.

The policy passes when the branch has the **Require status checks to pass** rule (`required_status_checks`). Which checks the rule requires is not read.

Only **rulesets** are read: the snapshot is of the rules GitHub applies to the branch from the rulesets of the repository and of its organization. A branch protected with the older branch protection rules alone has none, and fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-BRANCH-STATUS-CHECKS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
has(predicates[0].data.values) ? predicates[0].data.values.exists(rule, rule.type == "required_status_checks") : false
```

**On pass:** Changes to the branch have to pass status checks.

**On fail:** The branch does not require status checks to pass.
**Guidance:** Create a ruleset that targets the branch, enable "Require status checks to pass" in it and add the checks a change has to pass. The older branch protection rules are not read.


## Security Requirements on All Codebases

Any additional subproject code repositories produced by the project and compiled into a release MUST enforce the same security requirements as the primary repository.

Checked through the project's Security Insights data with the `security-insights/has-subprojects` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-04` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-04"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Subprojects Declared"]
```

### Block: `block-1` (assert: AND)

#### Subprojects Declared

Checks that the project **lists its repositories**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file has the list of the repositories of the project, in `project.repositories`. The list itself is not read: one with no entries passes.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-HAS-SUBPROJECTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs.subprojects.found
```

**Outputs:**
- `subprojects`: `has(predicates[0].data.project) ? (has(predicates[0].data.project.repositorie...`

**On pass:** The Security Insights file lists the repositories of the project.

**On fail:** The Security Insights file does not list the repositories of the project.
**Guidance:** List the repositories of the project, this one and its subprojects, in the Security Insights file under project.repositories.


## No Executables in the Codebase

The version control system MUST NOT contain generated executable artifacts.

Checked through the attested OpenSSF Scorecard results with the `scorecard/binary-artifacts` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-05` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-05"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ No Binary Artifacts"]
```

### Block: `block-1` (assert: AND)

#### No Binary Artifacts

Checks that the repository has **no generated executables checked in**, by reading the `Binary-Artifacts` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard starts the check at 10 and takes a point off for each binary it finds, so 10 means it found none. The policy passes when the score of the check is at least the minimum.

The minimum is a context value, `minBinaryArtifactsScore`, **10** by default. Lower it to let a project keep some binaries: 8 allows two.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-BINARY-ARTIFACTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minBinaryArtifactsScore` | int | no | `10` |

##### Tenets

###### Tenet: `01-scorecard`

**Attestation types:**
- `https://scorecard.dev/result/v0.1`

**Evaluation:**
```cel
size(outputs.bin_artifacts_checks) > 0 && outputs.bin_artifacts_checks.all(c, c.score >= int(context.minBinaryArtifactsScore))
```

**Outputs:**
- `bin_artifacts_checks`: `has(predicates[0].data.checks) ? predicates[0].data.checks.filter(c, c.name =...`

**On pass:** The Scorecard Binary-Artifacts check scores at least the minimum.

**On fail:** The Scorecard Binary-Artifacts check scores below the minimum, or the results do not have it.
**Guidance:** Remove the executables checked into the repository and build them from source, then attest the Scorecard results again. The check's details in the Scorecard results list the files.


## Automated Tests in CI/CD

The project's CI/CD pipelines MUST run at least one automated test suite to ensure the changes meet expectations.

Checked with the `test-results/tests-pass` policy, which requires an attested test run with all tests passing.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-06` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-06"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Tests Pass"]
```

### Block: `block-1` (assert: AND)

#### Tests Pass

Checks that **the tests of the artifact were run and passed**, by reading an attested test run in the in-toto [test result](https://github.com/in-toto/attestation/blob/main/spec/predicates/test-result.md) format.

The policy passes when there is a test result of the artifact and:

- its overall `result` is `PASSED`, and
- it lists no failed tests (`failedTests`).

A run that ended with warnings (`WARNED`) or failures (`FAILED`) fails the policy. The `result` is read in any case, and `pass` is taken as `PASSED`: some tools write it that way.

Which tests ran is not read: a run with a single test passes as one with a thousand does. When there are several test results of the artifact, the first is read.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `test-results-pass` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01a`

**Attestation types:**
- `https://in-toto.io/attestation/test-result/v0.1`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested test run of the artifact.

**On fail:** No attested test run of the artifact was found.
**Guidance:** Run the tests of the project in CI and publish their result in an in-toto test result attestation, with a tool such as beaker.

###### Tenet: `01b`

**Attestation types:**
- `https://in-toto.io/attestation/test-result/v0.1`

**Evaluation:**
```cel
outputs.result in ['passed', 'pass'] && outputs.failed == 0
```

**Outputs:**
- `failed`: `has(predicates[0].data.failedTests) ? size(predicates[0].data.failedTests) : 0`
- `result`: `has(predicates[0].data.result) ? predicates[0].data.result.lowerAscii() : '' `

**On pass:** The attested test run passed, with no failed tests.

**On fail:** The attested test run did not pass, or it lists failed tests.
**Guidance:** Fix the tests that fail and run them again. The failedTests field of the attestation names them.


## Merge Approvals Required

The version control system MUST require at least one non-author approval of changes before merging into the primary branch.

Checked through the attested OpenSSF Scorecard results with the `scorecard/code-review` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-07` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-07"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Code Review Required"]
```

### Block: `block-1` (assert: AND)

#### Code Review Required

Checks that **changes to the project are reviewed by someone else before they merge**, by reading the `Code-Review` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard looks at the last 30 or so changes and scores the check in steps:

| Score | The recent changes |
|---|---|
| 10 | all reviewed |
| 7 | changes by bots merged without review |
| 3 | one change by a person merged without review |
| 0 | several changes by people merged without review |

The policy passes when the score of the check is at least the minimum. It reads what was done, not what the repository requires: a rule that asks for reviews does not pass a project whose recent changes skipped it.

The minimum is a context value, `minCodeReviewScore`, **7** by default. That is every change by a person reviewed. Set it to 10 to ask the same of the changes by bots.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-CODE-REVIEW` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minCodeReviewScore` | int | no | `7` |

##### Tenets

###### Tenet: `01-scorecard`

**Attestation types:**
- `https://scorecard.dev/result/v0.1`

**Evaluation:**
```cel
size(outputs.codereview) > 0 && outputs.codereview.all(c, c.score >= int(context.minCodeReviewScore))
```

**Outputs:**
- `codereview`: `has(predicates[0].data.checks) ? predicates[0].data.checks.filter(c, c.name =...`

**On pass:** The Scorecard Code-Review check scores at least the minimum.

**On fail:** The Scorecard Code-Review check scores below the minimum, or the results do not have it.
**Guidance:** Have every pull request approved by someone other than its author before it merges, and require it with a branch rule. The score looks at the last 30 or so changes, so it recovers as reviewed changes merge. Then attest the Scorecard results again.


## System Design Documentation

The project documentation MUST provide design documentation demonstrating all actions and actors within the system.

Not implemented yet: AMPEL has no evidence source for this requirement, so the group is not enforced.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-SA-01` |
| **Blocks** | 1 |
| **Enforce** | OFF |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-SA-01"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Not Implemented"]
```

### Block: `block-1` (assert: AND)

#### Not Implemented

Placeholder: AMPEL has no evidence source for this requirement yet, so this block always fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **Assert mode** | AND |
| **Tenets** | 1 |

##### Tenets

###### Tenet: `01`

**Attestation types:**
- `https://slsa.dev/provenance/v0.2`

**Evaluation:**
```cel
false
```

**On fail:** Not implemented yet
**Guidance:** We don't have a way to detect documentation about actors and actions in the system


## External Interface Descriptions

The project documentation MUST include descriptions of all external software interfaces of the released software assets.

Not implemented yet: AMPEL has no evidence source for this requirement, so the group is not enforced.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-SA-02` |
| **Blocks** | 1 |
| **Enforce** | OFF |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-SA-02"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Not Implemented"]
```

### Block: `block-1` (assert: AND)

#### Not Implemented

Placeholder: AMPEL has no evidence source for this requirement yet, so this block always fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **Assert mode** | AND |
| **Tenets** | 1 |

##### Tenets

###### Tenet: `01`

**Attestation types:**
- `https://slsa.dev/provenance/v0.2`

**Evaluation:**
```cel
false
```

**On fail:** Not implemented yet
**Guidance:** We don't have a way to detect documentation about the external interfaces


## Security Assessment Maintained

The project MUST assess the security posture of all software assets in the project.

The group takes either of two documents, and one is enough:

- the project's SBOM points to a security assessment, with the `sbom-has-reference` policy: an external reference of type `RISK_ASSESSMENT`, `SECURITY_THREAT_MODEL`, `SECURITY_ADVERSARY_MODEL` or `SECURITY_PENTEST_REPORT` on the component the SBOM describes, or
- its Security Insights file lists its security assessments, with the `security-insights/assessments` policy.

The control asks for a security assessment and, at the highest maturity level, for a threat model too. The group does not tell the two apart: any of them is enough. Neither policy reads the assessment or how old it is.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-SA-03` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-SA-03"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ Security Assessments Listed"]
```

### Block: `block-1` (assert: OR)

#### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-security-assessment` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

##### Tenets

###### Tenet: `01`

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

#### Security Assessments Listed

Checks that the project **lists its security assessments**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file has security assessments under `repository.security.assessments`: the project's own (`self`) or those of third parties (`third-party`). What the assessments say, and how old they are, is not read.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-ASSESSMENTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
size(outputs.assessments) > 0
```

**Outputs:**
- `assessments`: `has(predicates[0].data.repository) && has(predicates[0].data.repository.secur...`

**On pass:** The Security Insights file lists a security assessment.

**On fail:** The Security Insights file lists no security assessment.
**Guidance:** Assess the security of the project and record the assessment in the Security Insights file, under repository.security.assessments.


## Coordinated Vulnerability Disclosure Policy

The project documentation MUST include a policy for coordinated vulnerability disclosure, with a clear timeframe for response.

The group reads the project's SBOM in either of two ways, and one is enough:

- the SBOM points to the security policy, with the `sbom-has-reference` policy: an external reference of type `SECURITY_POLICY` on the component the SBOM describes, or
- the SBOM lists the security policy among the files of the repository, with the `sbom/sbom-contains-security-md` policy, which looks for a `SECURITY.md` file.

Neither reads the policy, so the timeframe for response is not checked.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-VM-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-VM-01"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ Security Policy in SBOM"]
```

### Block: `block-1` (assert: OR)

#### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-security-policy` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

##### Tenets

###### Tenet: `01`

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

#### Security Policy in SBOM

Checks that the project has a **security policy** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it is named `SECURITY`, alone or with a `.md`, `.rst`, `.txt` or `.adoc` extension, and is in one of the places a security policy is looked for:

- the top of the repository
- `docs/`
- `.github/`

Upper and lower case are not told apart. A file of that name anywhere else, such as in the code of a dependency, does not count.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-security-md` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-sbom`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs["files"]) > 0
```

**Outputs:**
- `files`: `sboms[0].get_node_list().get_nodes().filter(n, string(n.type) == 'FILE' && n....`

**On pass:** Found the project's security policy in its SBOM.

**On fail:** Could not find a security policy among the files in the SBOM.
**Guidance:** Write how to report a vulnerability to the project in a SECURITY.md file at the top of the repository, in docs/ or in .github/. If the file is there, check that the SBOM lists the project's files.


## Vulnerability Reporting Contacts

The project MUST publish contacts and process for reporting vulnerabilities.

The group takes either of two documents, and one is enough:

- the project's SBOM points to its security contact, with the `sbom-has-reference` policy: an external reference of type `SECURITY_CONTACT` on the component the SBOM describes, or
- its Security Insights file names who to report a vulnerability to, with the `security-insights/vulnerability-reporting-contact` policy.

CycloneDX has a reference type for the security contact and SPDX has none, so an SPDX SBOM does not meet the first.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-VM-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-VM-02"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ Vulnerability Reporting Contact"]
```

### Block: `block-1` (assert: OR)

#### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-security-contact` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

##### Tenets

###### Tenet: `01`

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

#### Vulnerability Reporting Contact

Checks that the project **names who to report a vulnerability to**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file has a contact for vulnerability reports, in `project.vulnerability-reporting.contact`. Whether the project accepts reports is checked by `SI-VULN-REPORTING`.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-VULN-REP-CONTACT` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs.contact != null 
```

**Outputs:**
- `contact`: `has(predicates[0].data.project) ? ('vulnerability-reporting' in predicates[0]...`

**On pass:** The Security Insights file has a contact for vulnerability reports.

**On fail:** The Security Insights file has no contact for vulnerability reports.
**Guidance:** Name who receives vulnerability reports in the Security Insights file, under project.vulnerability-reporting.contact.


## Discovered Vulnerabilities Published

The project MUST publicly publish data about discovered vulnerabilities.

Checked with the `openvex/project-is-vexing` policy, which requires an attested vulnerability report whose findings are addressed by OpenVEX statements.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-VM-04` |
| **Blocks** | 3 |
| **Enforce** | ON |

### Structure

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

### Block: `block-1` (assert: AND)

#### Vulnerabilities Published and Vexed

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

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `OPENVEX-VULNS-ARE-VEXED` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01`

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

###### Tenet: `02`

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


### Block: `block-2` (assert: AND)

#### No Grype Vulnerabilities

Checks that **a grype scan of the artifact found no vulnerabilities**, by reading an attested [grype](https://github.com/anchore/grype) vulnerability report.

The policy passes when the report has no matches at all and fails with any, whatever its severity. To let some severities through, use `grype-allow-severity`.

VEX data is not applied here: to leave a match out, suppress it in grype's own configuration before the report is attested.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `grype-no-vulns` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-grype`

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


### Block: `block-3` (assert: AND)

#### No Trivy Vulnerabilities

Checks that **a trivy scan of the artifact found no vulnerabilities**, by reading an attested [trivy](https://github.com/aquasecurity/trivy) vulnerability report.

The policy passes when no target in the report has vulnerabilities and fails with any, whatever its severity. To let some severities through, use `trivy-allow-severity`.

VEX data is not applied here: to leave a vulnerability out, give trivy the VEX document or an ignore file before the report is attested.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `trivy-no-vulns` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `01-trivy`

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


## No Exploitable Vulnerabilities

The project MUST publish and enforce a dependency remediation policy so released software carries no exploitable vulnerabilities.

Checked with the `openvex/no-exploitable-vulns-osv` policy, which fails on findings not addressed by OpenVEX statements.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-VM-05` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-VM-05"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ No Exploitable Vulnerabilities"]
```

### Block: `block-1` (assert: AND)

#### No Exploitable Vulnerabilities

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

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `openvex-no-exploitable-vulns` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Tenets

###### Tenet: `02-osv+vex`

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


## Application Security Testing Enforced

The project MUST publish and enforce an application security testing policy, with a threshold for the remediation of SAST findings.

Checked through the attested OpenSSF Scorecard results with the `scorecard/sast` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

### Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-VM-06` |
| **Blocks** | 1 |
| **Enforce** | ON |

### Structure

```mermaid
flowchart TD
    G["📂 OSPS-VM-06"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ SAST Tooling in Use"]
```

### Block: `block-1` (assert: AND)

#### SAST Tooling in Use

Checks that the project **runs a static analysis (SAST) tool on its code**, by reading the `SAST` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard looks for a CodeQL workflow and for known tools, such as CodeQL and SonarCloud, running on the recent pull requests. It scores 10 when a tool ran on every recent change, at least 7 when CodeQL is set up in a workflow but did not run on all of them, and less when no tool is set up and only some changes were analyzed. The policy passes when the score of the check is at least the minimum.

Scorecard only knows some tools: a project that uses another one can score low here.

The minimum is a context value, `minSASTScore`, **7** by default. That is a tool set up. Set it to 10 to ask that it ran on every recent change.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

##### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-SAST` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

##### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minSASTScore` | int | no | `7` |

##### Tenets

###### Tenet: `01-scorecard`

**Attestation types:**
- `https://scorecard.dev/result/v0.1`

**Evaluation:**
```cel
size(outputs.sast) > 0 && outputs.sast.all(c, c.score >= int(context.minSASTScore))
```

**Outputs:**
- `sast`: `has(predicates[0].data.checks) ? predicates[0].data.checks.filter(c, c.name =...`

**On pass:** The Scorecard SAST check scores at least the minimum.

**On fail:** The Scorecard SAST check scores below the minimum, or the results do not have it.
**Guidance:** Set up a static analysis tool that Scorecard knows, such as CodeQL with github/codeql-action, to run on every pull request. Then attest the Scorecard results again.


