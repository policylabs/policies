# Use Encrypted Channels for Development & Release Activity

When the project lists a URI as an official project channel, that URI MUST be exclusively delivered using encrypted channels. When it lists a URI as an official distribution channel, that channel MUST be protected from adversary-in-the-middle attacks using cryptographically authenticated channels.

Checked with the `encrypted-channels` policy, once for each of the two. It reads the URLs the project lists for itself in its SBOM and in its [Security Insights](https://github.com/ossf/security-insights) file, and fails when one is not reached over `https`, `ssh` or another encrypted channel. Either document is enough, and what is there is checked: with both, an unencrypted URL in either fails the group.

- **Project channels:** the home page, the documentation links and the other references.
- **Distribution channels:** where the project is downloaded and cloned from: its download location, its repositories and the distribution points of its releases.

Only the URLs of the project are read, not those of its dependencies or the pages of others it links to. A document that lists no URL of a kind meets that part: the framework asks this of the channels a project lists.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-03` |
| **Blocks** | 2 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-03"]
    G --> G_M{"ALL blocks must pass"}
    G_M --> G_B0["⚡ project-channels"]
    G_B0 --> G_B0_P0["🛡️ Encrypted Project Channels"]
    G_M --> G_B1["⚡ distribution-channels"]
    G_B1 --> G_B1_P0["🛡️ Encrypted Project Channels"]
```

## Block: `project-channels` (assert: AND)

### Encrypted Project Channels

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

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `project-encrypted-channels` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `encrypted_channels_urls` |  | no |  |

#### Tenets

##### Tenet: `01-sbom`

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

##### Tenet: `02-security-insights`

**Evaluation:**
```cel
context.encrypted_channels_urls in ['all', 'channels', 'distribution'] && size(outputs.unencrypted) == 0
```

**Outputs:**
- `unencrypted`: `predicates.filter(p, has(p.data.header)).map(p, ((context.encrypted_channels_...`

**On pass:** The Security Insights file lists no URL for the project that is not reached over an encrypted channel, or there is no file to read.

**On fail:** The Security Insights file lists a URL for the project that is not reached over an encrypted channel.
**Guidance:** Change the links in security-insights.yml to https:// URLs, and the distribution points of the releases to locations served over https or ssh.


## Block: `distribution-channels` (assert: AND)

### Encrypted Project Channels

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

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `project-encrypted-distribution` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `encrypted_channels_urls` |  | no |  |

#### Tenets

##### Tenet: `01-sbom`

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

##### Tenet: `02-security-insights`

**Evaluation:**
```cel
context.encrypted_channels_urls in ['all', 'channels', 'distribution'] && size(outputs.unencrypted) == 0
```

**Outputs:**
- `unencrypted`: `predicates.filter(p, has(p.data.header)).map(p, ((context.encrypted_channels_...`

**On pass:** The Security Insights file lists no URL for the project that is not reached over an encrypted channel, or there is no file to read.

**On fail:** The Security Insights file lists a URL for the project that is not reached over an encrypted channel.
**Guidance:** Change the links in security-insights.yml to https:// URLs, and the distribution points of the releases to locations served over https or ssh.


