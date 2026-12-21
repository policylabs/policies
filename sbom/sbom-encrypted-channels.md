# Encrypted Project Channels

Checks that **the URLs the project lists for itself are reached over an encrypted channel**, by reading them from its SBOM.

The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of: the packages an [SPDX](https://spdx.dev) 2 document describes, or the component in the metadata of a [CycloneDX](https://cyclonedx.org) one. Their URLs are of two kinds, and the context value `urls` says which are checked:

- `distribution`: **where the project is distributed from.** The download location and the references to its version control repository. In SPDX, the external references written for a version control tool, as `git+https://`; in CycloneDX, those of type `vcs`, `distribution` and `distribution-intake`.
- `channels`: **its other channels.** The home page and every other external reference.
- `all`, the default: both.

A URL passes when its scheme is `https`, `ssh`, `sftp` or `ftps`, alone or behind a tool as in `git+https://` and `git+ssh://`. Any other scheme fails: `http`, `ftp`, `git`, `svn` and the like, and a tool over them, as `git+http://`. The URLs at fault are listed in the `unencrypted` output.

Only URLs are read. A package URL, a CPE, an address written as `git@host:path` and a location that is not stated are left alone, so an SBOM that lists no URL of the kind checked passes. The URLs of the dependencies are not read.

The policy fails when a URL of those checked is not encrypted, when the SBOM has no top-level component and when there is no SBOM.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-encrypted-channels` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `urls` | string | no | `all` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        C0["⚙️ urls: string = #quot;all#quot;"]
    end
    P["🛡️ Encrypted Project Channels"]
    inputs --> P
    P --> P_T0["📋 01<br/>spdx.dev/Document, cyclonedx.org/bom"]
```

## Tenets

### Tenet: `01`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
context.urls in ['all', 'channels', 'distribution'] && size(outputs.components) > 0 && outputs.components.all(c, c > 0) && size(outputs.unencrypted) == 0
```

**Outputs:**
- `components`: `predicates.map(p, (has(p.data.packages) && has(p.data.relationships) ? size(p...`
- `unencrypted`: `predicates.map(p, (has(p.data.packages) && has(p.data.relationships) ? p.data...`

**On pass:** The URLs the SBOM lists for the project use an encrypted channel.

**On fail:** The SBOM lists a URL for the project that is not reached over an encrypted channel, or it has no top-level component.
**Guidance:** Give the URLs of the project as https:// URLs, and its repository as an https:// or ssh:// one (git+https://, git+ssh://), and generate the SBOM again.

