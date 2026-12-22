# Encrypted Project Channels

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

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `project-encrypted-channels` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `encrypted_channels_urls` | string | no | `all` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://github.com/ossf/security-insights-spec"]
        A2["📄 https://spdx.dev/Document"]
        A3["📄 https://spdx.dev/Document/v3"]
        C0["⚙️ encrypted_channels_urls: string = #quot;all#quot;"]
    end
    P["🛡️ Encrypted Project Channels"]
    inputs --> P
    P --> P_M{"ALL tenets must pass"}
    P_M --> P_T0["📋 01-sbom"]
    P_M --> P_T1["📋 02-security-insights"]
```

## Tenets

### Tenet: `01-sbom`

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

### Tenet: `02-security-insights`

**Evaluation:**
```cel
context.encrypted_channels_urls in ['all', 'channels', 'distribution'] && size(outputs.unencrypted) == 0
```

**Outputs:**
- `unencrypted`: `predicates.filter(p, has(p.data.header)).map(p, ((context.encrypted_channels_...`

**On pass:** The Security Insights file lists no URL for the project that is not reached over an encrypted channel, or there is no file to read.

**On fail:** The Security Insights file lists a URL for the project that is not reached over an encrypted channel.
**Guidance:** Change the links in security-insights.yml to https:// URLs, and the distribution points of the releases to locations served over https or ssh.

