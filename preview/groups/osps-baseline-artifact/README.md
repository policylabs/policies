# OSPS Baseline groups for an artifact

The [OSPS Baseline groups](../osps-baseline/) are verified on a commit. These
are the same groups for verifying **an artifact**: a binary, an image, a
release file, named by its digest.

Most of what the Baseline asks is attested about the source: its scorecard,
its security insights, its tests, the files it has, the settings of its
repository. Each group here first gets from the artifact to the commit it was
built from, and then checks the commit as the commit group does:

1. through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance),
   which names the commit among what the build resolved, or
2. when the artifact has no build provenance, through its SBOM, as the
   reference to the revision of the component the SBOM describes. The SBOM
   is read through [protobom](https://github.com/protobom/protobom), so one in
   SPDX 2, SPDX 3 or CycloneDX is followed alike.

A build provenance that names no commit does not fall back to the SBOM: the
SBOM is only read when there is no provenance.

The groups about the organization, the repository or the branch (AC-02,
AC-03, GV-02, QA-01, QA-03) then go on from the commit to the repository, as
their commit groups do.

## Controls with no group here

The evidence of these controls is about the artifact itself, so the commit
group is the one to use, on the artifact, as it is:

| Control | What it reads |
|---------|---------------|
| BR-02, LE-02, QA-02 | the SBOM of the artifact |
| BR-06 | the build provenance of the artifact |
| VM-04, VM-05 | the vulnerability reports and the VEX of the artifact |
| GV-04, SA-01, SA-02 | nothing yet: they are not implemented |

## Policy groups

<!-- policyctl:index:groups:begin -->
| ID | Name | Version | Blocks | Policies | Predicate types |
|----|------|---------|--------|----------|-----------------|
| [`OSPS-AC-01`](osps-ac-01.md) | Use MFA for Sensitive Actions |  | 1 | 2 | `https://cyclonedx.org/bom`<br>`https://github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft`<br>`https://github.com/slsa-framework/source-tool/source-provenance/v1`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-AC-02`](osps-ac-02.md) | Restrict Collaborator Permissions |  | 1 | 1 | `http://github.com/carabiner-dev/snappy/specs/github/org.yaml`<br>`http://github.com/carabiner-dev/snappy/specs/org.yaml` |
| [`OSPS-AC-03`](osps-ac-03.md) | Protect the Primary Branch |  | 1 | 1 | `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`<br>`http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml` |
| [`OSPS-AC-04`](osps-ac-04.md) | Least Privilege for CI/CD Pipelines |  | 1 | 1 | `https://scorecard.dev/result/v0.1` |
| [`OSPS-BR-01`](osps-br-01.md) | No Untrusted Input in Build Pipelines |  | 1 | 1 | `https://scorecard.dev/result/v0.1` |
| [`OSPS-BR-04`](osps-br-04.md) | Change Log With Release |  | 1 | 3 | `https://cyclonedx.org/bom`<br>`https://github.com/ossf/security-insights-spec`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-BR-05`](osps-br-05.md) | Standardized Dependency Tooling |  | 1 | 1 | `https://cyclonedx.org/bom`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-BR-07`](osps-br-07.md) | Secure Secrets and Credentials |  | 1 | 1 | `https://cyclonedx.org/bom`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-DO-01`](osps-do-01.md) | User Guides Published |  | 1 | 2 | `https://cyclonedx.org/bom`<br>`https://github.com/ossf/security-insights-spec`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-DO-02`](osps-do-02.md) | Defect Reporting Mechanism |  | 1 | 2 | `https://cyclonedx.org/bom`<br>`https://github.com/ossf/security-insights-spec`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-DO-03`](osps-do-03.md) | Release Verification Instructions |  | 1 | 1 | `https://github.com/ossf/security-insights-spec` |
| [`OSPS-DO-04`](osps-do-04.md) | Support Scope and Duration |  | 1 | 2 | `https://cyclonedx.org/bom`<br>`https://docs.oasis-open.org/openeox/core/v1.0`<br>`https://docs.oasis-open.org/openeox/eox-core/v1.0`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-DO-05`](osps-do-05.md) | Security Update Scope and Duration |  | 1 | 2 | `https://cyclonedx.org/bom`<br>`https://docs.oasis-open.org/openeox/core/v1.0`<br>`https://docs.oasis-open.org/openeox/eox-core/v1.0`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-DO-06`](osps-do-06.md) | Dependency Management Policy |  | 1 | 1 | `https://github.com/ossf/security-insights-spec` |
| [`OSPS-GV-01`](osps-gv-01.md) | Roles and Responsibilities Published |  | 1 | 1 | `https://github.com/ossf/security-insights-spec` |
| [`OSPS-GV-02`](osps-gv-02.md) | Public Discussion Mechanisms |  | 1 | 2 | `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`<br>`http://github.com/carabiner-dev/snappy/specs/repo.yaml`<br>`https://cyclonedx.org/bom`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-GV-03`](osps-gv-03.md) | Contribution Guide Published |  | 1 | 1 | `https://cyclonedx.org/bom`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-LE-03`](osps-le-03.md) | License in a Well Known Location |  | 1 | 1 | `https://cyclonedx.org/bom`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-QA-01`](osps-qa-01.md) | Source Code Publicly Readable |  | 1 | 1 | `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`<br>`http://github.com/carabiner-dev/snappy/specs/repo.yaml` |
| [`OSPS-QA-03`](osps-qa-03.md) | Status Checks Before Merging |  | 1 | 1 | `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`<br>`http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml` |
| [`OSPS-QA-04`](osps-qa-04.md) | Security Requirements on All Codebases |  | 1 | 1 | `https://github.com/ossf/security-insights-spec` |
| [`OSPS-QA-05`](osps-qa-05.md) | No Executables in the Codebase |  | 1 | 1 | `https://scorecard.dev/result/v0.1` |
| [`OSPS-QA-06`](osps-qa-06.md) | Automated Tests in CI/CD |  | 1 | 1 | `https://in-toto.io/attestation/test-result/v0.1` |
| [`OSPS-QA-07`](osps-qa-07.md) | Merge Approvals Required |  | 1 | 1 | `https://scorecard.dev/result/v0.1` |
| [`OSPS-SA-03`](osps-sa-03.md) | Security Assessment Maintained |  | 1 | 2 | `https://cyclonedx.org/bom`<br>`https://github.com/ossf/security-insights-spec`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-VM-01`](osps-vm-01.md) | Coordinated Vulnerability Disclosure Policy |  | 1 | 2 | `https://cyclonedx.org/bom`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-VM-02`](osps-vm-02.md) | Vulnerability Reporting Contacts |  | 1 | 2 | `https://cyclonedx.org/bom`<br>`https://github.com/ossf/security-insights-spec`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
| [`OSPS-VM-06`](osps-vm-06.md) | Application Security Testing Enforced |  | 1 | 1 | `https://scorecard.dev/result/v0.1` |
<!-- policyctl:index:groups:end -->
