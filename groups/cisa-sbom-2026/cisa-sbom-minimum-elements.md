# CISA 2026 SBOM Minimum Elements

Checks that a Software Bill of Materials carries the **data fields** of the [2026 Minimum Elements for a Software Bill of Materials (SBOM)](https://www.cisa.gov/sites/default/files/2026-07/2026_cisa_sbom_minimum_elements_508c.pdf), published by CISA and its partner agencies on July 29, 2026. The document updates and replaces the minimum elements NTIA published in 2021.

The group has **one block per element**: the nine *SBOM Metadata* elements, about the document itself, and the eight *Component Data* elements, about the target component and its subcomponents. Every block has to pass for the SBOM to conform; the *SBOM Author Signature* is advisory.

The component fields are checked on **every component** the SBOM lists: the document's *Coverage* element sets no minimum depth and asks for all the components that make up the software.

The document's *Practices and Processes* elements are about how SBOMs are produced and shared and cannot be checked against one document, so they are not part of this group. That information which is missing is said to be unknown, which the document also asks, is only honoured for licenses.

Each block references the framework-agnostic policies under `protobom/` that do the check and lays the control it answers over them.

For the minimum elements of 2021 see the `NIST-SBOM-ME` set.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `CISA-SBOM-2026` |
| **Version** | 2 |
| **Blocks** | 17 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 CISA-SBOM-2026"]
    G --> G_M{"ALL blocks must pass"}
    G_M --> G_B0["⚡ sbom-author"]
    G_B0 --> G_B0_P0["🛡️ SBOM Author"]
    G_M --> G_B1["⚡ sbom-author-signature"]
    G_B1 --> G_B1_P0["🛡️ SBOM Author Signature"]
    G_M --> G_B2["⚡ sbom-data-format-name"]
    G_B2 --> G_B2_P0["🛡️ SBOM Data Format Name"]
    G_M --> G_B3["⚡ sbom-data-format-version"]
    G_B3 --> G_B3_P0["🛡️ SBOM Data Format Version"]
    G_M --> G_B4["⚡ sbom-generation-context"]
    G_B4 --> G_B4_P0["🛡️ SBOM Generation Context"]
    G_M --> G_B5["⚡ sbom-timestamp"]
    G_B5 --> G_B5_P0["🛡️ SBOM Timestamp"]
    G_M --> G_B6["⚡ sbom-tool-name"]
    G_B6 --> G_B6_P0["🛡️ SBOM Tool Name"]
    G_M --> G_B7["⚡ sbom-tool-version"]
    G_B7 --> G_B7_P0["🛡️ SBOM Tool Version"]
    G_M --> G_B8["⚡ sbom-version"]
    G_B8 --> G_B8_P0["🛡️ SBOM Version"]
    G_M --> G_B9["⚡ component-producer"]
    G_B9 --> G_B9_P0["🛡️ Component Producers"]
    G_M --> G_B10["⚡ component-dependency-relationship"]
    G_B10 --> G_B10_P0["🛡️ Dependency Relationships"]
    G_M --> G_B11["⚡ component-hash-value"]
    G_B11 --> G_B11_P0["🛡️ Deployable Component Hashes"]
    G_M --> G_B12["⚡ component-hash-algorithm"]
    G_B12 --> G_B12_P0["🛡️ Component Hash Algorithms"]
    G_M --> G_B13{"⚡ component-identifiers<br/>ALL policies must pass"}
    G_B13 --> G_B13_P0["🛡️ Component Identifiers"]
    G_B13 --> G_B13_P1["🛡️ Dependency Identifiers"]
    G_M --> G_B14["⚡ component-license"]
    G_B14 --> G_B14_P0["🛡️ Component Licenses"]
    G_M --> G_B15["⚡ component-name"]
    G_B15 --> G_B15_P0["🛡️ Component Names"]
    G_M --> G_B16["⚡ component-version"]
    G_B16 --> G_B16_P0["🛡️ Component Versions"]
```

## Block: `sbom-author` (assert: AND)

### SBOM Author

Checks that the SBOM names the **author of the SBOM data**: the entity that created the SBOM, which is not necessarily the author of the software it describes.

**Fails** when the SBOM names no author.

With the context value `requireContact` set, a name is not enough: at least one author has to carry an **email address or a URL**, its own or that of one of its contacts, as guidelines such as BSI TR-03183 ask. Reading an author's contact needs AMPEL v1.5.1 or newer.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike: the author is a creator of an SPDX document and an author or the manufacturer of a CycloneDX one.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-AUTHOR` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `requireContact` | bool | no | `false` |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.authors) > 0 && (!context.requireContact || outputs.reachable)
```

**Outputs:**
- `authors`: `size(sboms) > 0 ? sboms[0].get_authors() : []`
- `reachable`: `size(sboms) > 0 && context.requireContact && sboms[0].get_authors().exists(a,...`

**On pass:** The SBOM names the author of its data

**On fail:** The SBOM names no author of its data, or none that can be reached
**Guidance:** Record who created the SBOM in its metadata: the creators of an SPDX document (`creationInfo.creators`, a `Person` or an `Organization`), or `metadata.authors` or `metadata.manufacturer` in CycloneDX. Where a contact is required, give the author an email address or a URL: in SPDX, `Organization: ACME (sbom@acme.example)`; in CycloneDX, the manufacturer's `url` or a contact's `email`.


## Block: `sbom-author-signature` (assert: AND)

### SBOM Author Signature

Checks that the SBOM was ingested from a signed attestation and that
AMPEL verified its signature. This implements the _SBOM Author
Signature_ element of the CISA 2026 SBOM Minimum Elements.

Note that this policy checks the signature on the attestation
envelope wrapping the SBOM, not data inside the SBOM document
itself (neither SPDX nor CycloneDX embed author signatures).

This standalone policy enforces the signature requirement. As most
SBOMs are still distributed unsigned, the CISA-SBOM-2026 group
carries it with enforce OFF to make the check advisory; set
`enforce: OFF` (or pin author identities) to match that behavior.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-SIGNED` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | OFF |

#### Tenets

##### Tenet: `signed`

**Evaluation:**
```cel
size(predicates) > 0 && predicates.all(p, size(p.verification.signers) > 0)
```

**On pass:** SBOM attestation signature verified

**On fail:** The SBOM attestation is not signed or its signature could not be verified
**Guidance:** Distribute the SBOM wrapped in a signed attestation (for example a sigstore bundle) attributable to the SBOM author


## Block: `sbom-data-format-name` (assert: AND)

### SBOM Data Format Name

Checks that the SBOM is expressed in one of the widely used,
machine-processable SBOM data formats: SPDX or CycloneDX. This
implements the _SBOM Data Format Name_ element of the CISA 2026
SBOM Minimum Elements.

The format is read from the source data protobom captures when
ingesting the SBOM (for example `text/spdx+json;version=2.3`).

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-FORMAT-NAME` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `format-name`

**Evaluation:**
```cel
outputs.format.startsWith('text/spdx') || outputs.format.startsWith('application/vnd.cyclonedx')
```

**Outputs:**
- `format`: `size(sboms) > 0 ? sboms[0].get_metadata().source_data.format : ''`

**On pass:** SBOM data format identified

**On fail:** No SBOM in a widely used machine-processable data format was found
**Guidance:** Provide the SBOM as an SPDX or CycloneDX document


## Block: `sbom-data-format-version` (assert: AND)

### SBOM Data Format Version

Checks that the version of the SBOM's data format can be
determined. This implements the _SBOM Data Format Version_ element
of the CISA 2026 SBOM Minimum Elements.

The version is read from the format string protobom captures when
ingesting the SBOM (for example `text/spdx+json;version=2.3` or
`application/vnd.cyclonedx+json;version=1.6`).

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-FORMAT-VERSION` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `format-version`

**Evaluation:**
```cel
outputs.format.contains(';version=') && !outputs.format.endsWith('=')
```

**Outputs:**
- `format`: `size(sboms) > 0 ? sboms[0].get_metadata().source_data.format : ''`

**On pass:** SBOM data format version identified

**On fail:** The version of the SBOM's data format could not be determined
**Guidance:** Generate the SBOM in a versioned release of SPDX or CycloneDX


## Block: `sbom-generation-context` (assert: AND)

### SBOM Generation Context

Checks that the SBOM declares the software lifecycle phase it was
generated in (before build, build, after build, etc). This
implements the _SBOM Generation Context_ element of the CISA 2026
SBOM Minimum Elements.

CycloneDX captures this in `metadata.lifecycles`, which protobom
maps to the document types. SPDX 2.x has no equivalent field, so
SPDX documents are exempted from the check: the policy passes when
the SBOM is SPDX and requires at least one declared lifecycle
phase when it is CycloneDX.

This policy uses the protobom transformer because the lifecycle
data is only reachable through the transformed predicate.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-GENERATION-CONTEXT` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `generation-context`

**Attestation types:**
- `application/protobom`

**Evaluation:**
```cel
outputs.format.startsWith('text/spdx') || size(outputs.lifecycles) > 0
```

**Outputs:**
- `format`: `size(predicates) > 0 && has(predicates[0].data.metadata.sourceData) ? predica...`
- `lifecycles`: `size(predicates) > 0 && has(predicates[0].data.metadata.documentTypes) ? pred...`

**On pass:** SBOM declares its generation context

**On fail:** The SBOM does not declare the lifecycle phase it was generated in
**Guidance:** Record the generation context in the CycloneDX metadata.lifecycles field (for example: build)


## Block: `sbom-timestamp` (assert: AND)

### SBOM Timestamp

Checks that the SBOM records its **timestamp**: the date and time its data was assembled.

**Fails** when the SBOM carries no timestamp.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-TIMESTAMP` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
outputs.date > 0
```

**Outputs:**
- `date`: `size(sboms) > 0 ? int(sboms[0].get_metadata().date) : 0`

**On pass:** The SBOM records when it was created

**On fail:** The SBOM does not record when it was created
**Guidance:** Record the date and time the SBOM was generated in its metadata: `creationInfo.created` in SPDX, or `metadata.timestamp` in CycloneDX.


## Block: `sbom-tool-name` (assert: AND)

### SBOM Tool Name

Checks that the SBOM records the name of the tool used to generate
it. This implements the _SBOM Tool Name_ element of the CISA 2026
SBOM Minimum Elements.

This policy uses the protobom transformer because the tool
metadata is only reachable through the transformed predicate.

Note: protobom does not yet populate the tools collection when
reading CycloneDX documents, so CycloneDX SBOMs currently fail
this check even when `metadata.tools` is set.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-TOOL-NAME` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `tool-name`

**Attestation types:**
- `application/protobom`

**Evaluation:**
```cel
size(outputs.tools) > 0 && outputs.tools.all(t, has(t.name) && t.name != '')
```

**Outputs:**
- `tools`: `size(predicates) > 0 && has(predicates[0].data.metadata.tools) ? predicates[0...`

**On pass:** SBOM records the tool that generated it

**On fail:** The SBOM does not record the name of the tool that generated it
**Guidance:** Record the generator in the SBOM metadata (SPDX Tool creator or CycloneDX metadata.tools)


## Block: `sbom-tool-version` (assert: AND)

### SBOM Tool Version

Checks that the SBOM records the version of the tool used to
generate it. This implements the _SBOM Tool Version_ element of
the CISA 2026 SBOM Minimum Elements.

SPDX encodes the tool version in the creator string by convention
(`Tool: name-version`) and protobom does not yet split it out, so
a tool entry also passes when its name embeds a version.

This policy uses the protobom transformer because the tool
metadata is only reachable through the transformed predicate.

Note: protobom does not yet populate the tools collection when
reading CycloneDX documents, so CycloneDX SBOMs currently fail
this check even when `metadata.tools` is set.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-TOOL-VERSION` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `tool-version`

**Attestation types:**
- `application/protobom`

**Evaluation:**
```cel
size(outputs.tools) > 0 && outputs.tools.all(t, (has(t.version) && t.version != '') || (has(t.name) && t.name.matches('.*[-_/ ]v?[0-9].*')))
```

**Outputs:**
- `tools`: `size(predicates) > 0 && has(predicates[0].data.metadata.tools) ? predicates[0...`

**On pass:** SBOM records the version of the tool that generated it

**On fail:** The SBOM does not record the version of the tool that generated it
**Guidance:** Record the generator version in the SBOM metadata (SPDX Tool creator string or CycloneDX metadata.tools)


## Block: `sbom-version` (assert: AND)

### SBOM Version

Checks that the SBOM document itself is versioned, either through
a version identifier or through a unique document identifier
(serial number). This implements the _SBOM Version_ element of the
CISA 2026 SBOM Minimum Elements, which admits both semantic
versions and RFC 9562 style unique identifiers.

CycloneDX captures this in the document `version` and
`serialNumber` fields, which must be stated explicitly: a document
that omits `version` is version 1 by the CycloneDX default, but it
does not identify its revision. SPDX 2 conveys it through the unique
document namespace, SPDX 3 through the `spdxId` of the document's
`SpdxDocument` element.

Not to be confused with PROTOBOM-SBOM-VERSIONS, which checks the
versions of the components listed in the SBOM.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-DOC-VERSION` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `doc-version`

**Evaluation:**
```cel
outputs.version != '' || outputs.serial != '' || outputs.namespace != '' || outputs.spdxId != ''
```

**Outputs:**
- `namespace`: `size(predicates) > 0 && has(predicates[0].data.documentNamespace) ? predicate...`
- `serial`: `size(predicates) > 0 && has(predicates[0].data.serialNumber) ? predicates[0]....`
- `spdxId`: `size(predicates) > 0 && '@graph' in predicates[0].data ? (predicates[0].data[...`
- `version`: `size(predicates) > 0 && has(predicates[0].data.version) ? string(predicates[0...`

**On pass:** SBOM document is versioned

**On fail:** The SBOM document has no version or unique identifier
**Guidance:** Set the CycloneDX version/serialNumber, the SPDX 2 document namespace or the SPDX 3 SpdxDocument spdxId to identify this revision of the SBOM


## Block: `component-producer` (assert: AND)

### Component Producers

Checks that the SBOM names the **producer** of the software it describes and of its dependencies: the entity that created or developed the component.

**Fails** when any of them names no producer, or when the SBOM describes no software. The components at fault are listed in the `missing` output.

The producer is read from the component's **originators** and, where it names none, from its **suppliers**: most SBOM generators record the producing entity as the supplier. To ask for a creator apart from the supplier, see `PROTOBOM-ORIGINATORS`.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-PRODUCERS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked name their producer

**On fail:** Components of the SBOM name no producer
**Guidance:** Record who produced each component listed in the `missing` output: the originator or the supplier of an SPDX package, the manufacturer or the supplier of a CycloneDX component.


## Block: `component-dependency-relationship` (assert: AND)

### Dependency Relationships

Checks that the SBOM records **what the software it describes includes**: every top-level component has at least one relationship to another component.

**Fails** when a top-level component has none, or when the SBOM describes no software.

An SBOM cannot say through protobom that a component has no dependencies, so software that truly has none fails this check.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-RELATIONSHIPS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.edges) > 0 && outputs.edges.all(e, e > 0)
```

**Outputs:**
- `edges`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, size(sboms...`

**On pass:** The software described records its dependency relationships

**On fail:** The software described records no dependency relationships
**Guidance:** List the direct dependencies of the software and relate them to it: a `DEPENDS_ON` or `CONTAINS` relationship in SPDX, or an entry of the `dependencies` graph in CycloneDX.


## Block: `component-hash-value` (assert: AND)

### Deployable Component Hashes

Checks that the SBOM records a **hash of the deployable form** of the software it describes and of its dependencies: a checksum of the file a component is delivered as, by which the file can be checked against the SBOM.

**Fails** when any of them records no such hash, or when the SBOM describes no software. The components at fault are listed in the `missing` output of each tenet.

The context value `algorithm` names the hash algorithm that has to be there, as protobom names it (`SHA256`, `SHA512`). Left empty, the default, any hash will do. BSI TR-03183 asks for `SHA512`.

**Two shapes are accepted**, as the formats differ in where they keep what is known about the file a component is delivered as. In CycloneDX it is recorded on the component itself. In SPDX 3 the file is an element of its own, tied to the package as its *distribution artifact* (`hasDistributionArtifact`). The policy passes when every component checked is in order one way or the other. On a CycloneDX component the hash is one of the component's own or one of an external reference of it, where the BSI guideline puts it (the `distribution` reference). In SPDX 3 it is a hash of the distribution artifact.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom). Reading the hashes of a reference needs AMPEL v1.5.1 or newer.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-ARTIFACT-HASHES` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `algorithm` | string | no | `` |
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |

#### Tenets

##### Tenet: `component`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked record a hash of their deployable form

**On fail:** Components of the SBOM record no hash of their deployable form, or none of the algorithm asked for
**Guidance:** In CycloneDX, give each component listed in the `missing` output the hash of the file it is delivered as: in the `hashes` of its `distribution` external reference, or in its own.

##### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked have a distribution artifact with a hash

**On fail:** Components of the SBOM have no distribution artifact with a hash, or none of the algorithm asked for
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as by a `hasDistributionArtifact` relationship, and give that file a hash in `verifiedUsing`.


## Block: `component-hash-algorithm` (assert: AND)

### Component Hash Algorithms

Checks that the hashes of the software the SBOM describes and of its dependencies say **which algorithm** produced them, so they can be computed again.

**Fails** when any of them carries no hash, or one of an algorithm that is not recognized, or when the SBOM describes no software. The components at fault are listed in the `missing` output.

protobom normalizes the names of the algorithms when it reads the SBOM: a hash of an algorithm it does not know is read as `UNKNOWN`.

**Two shapes are accepted**, as the formats differ in where they keep the hash of the file a component is delivered as. The hashes are the component's own or, where it has none, those of its external references, as CycloneDX may record them. Or, in SPDX 3, they are those of the package's *distribution artifact*. The policy passes when every component checked is in order one way or the other. Reading the hashes of a reference or of an artifact needs AMPEL v1.5.1 or newer.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-HASH-ALGORITHMS` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |

#### Tenets

##### Tenet: `component`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The hashes of the components checked name their algorithm

**On fail:** Components of the SBOM carry no hash of a recognized algorithm
**Guidance:** Name the algorithm of each hash of the components listed in the `missing` output by its standard name: `SHA256`.

##### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The hashes of the distribution artifacts of the components checked name their algorithm

**On fail:** Components of the SBOM have no distribution artifact with a hash of a recognized algorithm
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as by a `hasDistributionArtifact` relationship, and give that file a hash in `verifiedUsing` with its `algorithm`.


## Block: `component-identifiers` (assert: AND)

### Component Identifiers

Checks that the software the SBOM describes carries at least one **software identifier**, such as a package URL (purl) or a CPE.

Software does not always have one, so the policy is **advisory**: when a top-level component has none, or the SBOM describes no software, it fails softly. A set that requires the identifier turns enforcement on.

The identifiers of its dependencies are checked by `PROTOBOM-DEPENDENCY-IDENTIFIERS`.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-IDENTIFIERS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, sboms[0].g...`

**On pass:** The software described carries a software identifier

**On fail:** The software described carries no software identifier
**Guidance:** Give the software the SBOM describes an identifier others can look it up by, such as a package URL (purl) or a CPE: an external reference (`externalRefs`) of an SPDX package, or the `purl` or `cpe` of a CycloneDX component.

### Dependency Identifiers

Checks that the dependencies of the software the SBOM describes carry **software identifiers**, such as package URLs (purl) or CPEs.

An identifier may not exist for every component, so not all of them need one: at least one identified dependency is taken as the sign that whoever made the SBOM looked up what could be looked up.

**Fails** when the software has dependencies within the depth checked and none of them carries an identifier, or when the SBOM describes no software. Software with no dependencies passes. The dependencies with no identifier are listed in the `missing` output.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks nothing and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The identifiers of the software itself are checked by `PROTOBOM-IDENTIFIERS`.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-DEPENDENCY-IDENTIFIERS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.counts) > 0 && outputs.counts.all(c, c[0] == 0 || c[1] > 0)
```

**Outputs:**
- `counts`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, [size((int...`
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** Direct dependencies of the software described carry software identifiers

**On fail:** None of the direct dependencies of the software described carries a software identifier
**Guidance:** Record the identifiers of the dependencies that have one, such as a package URL (purl) or a CPE: an external reference (`externalRefs`) of an SPDX package, or the `purl` or `cpe` of a CycloneDX component. Most SBOM generators add them when they know the package ecosystem.


## Block: `component-license` (assert: AND)

### Component Licenses

Checks that the SBOM carries **license information** for the software it describes and for its dependencies.

**Fails** when any of them carries none, or when the SBOM describes no software. The components at fault are listed in the `missing` output.

Either the declared licenses or the concluded license will do. A statement that the license is not known (the `NOASSERTION` of SPDX) **counts as license information**: guidelines such as the CISA minimum elements ask that what is unknown be said so and not left out. To ask for a licence that is known, see `PROTOBOM-CONCLUDED-LICENSES` and `PROTOBOM-DECLARED-LICENSES`.

This policy only checks that license data is there. To check that the licenses are OSI or FSF approved, pair it with `sbom-licenses-are-foss`.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-LICENSES` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked carry license information

**On fail:** Components of the SBOM carry no license information
**Guidance:** Give each component listed in the `missing` output its license as an SPDX identifier or expression, or state that it is not known.


## Block: `component-name` (assert: AND)

### Component Names

Checks that the SBOM **names** the software it describes and its dependencies.

**Fails** when any of them has no name, or when the SBOM describes no software. The components at fault are listed in the `missing` output.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-NAME` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The software described and its direct dependencies have a name

**On fail:** Components of the SBOM have no name
**Guidance:** Record the name its supplier gives each component listed in the `missing` output.


## Block: `component-version` (assert: AND)

### Component Versions

Checks that the SBOM records the **version** of the software it describes and of its dependencies: the identifier its supplier uses to tell one delivery of the software from another.

**Fails** when any of them has no version, or when the SBOM describes no software. The components at fault are listed in the `missing` output.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-VERSIONS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The software described and its direct dependencies have a version

**On fail:** Components of the SBOM have no version
**Guidance:** Record the version of each component listed in the `missing` output, as its supplier states it: `versionInfo` of an SPDX package, or the `version` of a CycloneDX component.


