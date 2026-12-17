# NTIA Minimum Elements for an SBOM

Checks that a Software Bill of Materials carries the **data fields** of [The Minimum Elements For a Software Bill of Materials (SBOM)](https://www.ntia.gov/files/ntia/publications/sbom_minimum_elements_report.pdf), published by the United States Department of Commerce and NTIA on July 12, 2021: the supplier, name, version, identifiers and dependency relationships of its components, and the author and timestamp of the SBOM itself. It also checks three of the report's other minimum elements: the SBOM's **format**, its **depth** and its **frequency**, that this version of the software has an SBOM of its own.

The component fields are checked on the software the SBOM describes and on its **direct dependencies**, the depth the report asks for at a minimum ("all top-level dependencies must be listed with enough detail to seek out the transitive dependencies recursively").

The report's remaining practices are not part of this set. *Distribution and Delivery*, *Access Control* and *Accommodation of Mistakes* are about how SBOMs are produced and shared and cannot be checked against one document, and *Known Unknowns* is not something protobom can read from one.

Each policy references the framework-agnostic policy under `protobom/` that does the check and lays the control it answers over it. The identifiers are named `NIST-ME` after the set, though the publisher is NTIA.

For the 2026 update of these elements by CISA see the `CISA-SBOM-2026` group.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicySet |
| **ID** | `NIST-SBOM-ME` |
| **Version** | 4 |
| **Enforce** | ON |
| **Policies** | 11 |

## Structure

```mermaid
flowchart TD
    S["📦 NIST-SBOM-ME"]
    S --> P0["🛡️ Supplier Name"]
    P0 --> P0_T0["📋 tenet-1"]
    S --> P1["🛡️ Component Name"]
    P1 --> P1_T0["📋 tenet-1"]
    S --> P2["🛡️ Version of the Component"]
    P2 --> P2_T0["📋 tenet-1"]
    S --> P3["🛡️ Other Unique Identifiers of the Software"]
    P3 --> P3_T0["📋 tenet-1"]
    S --> P4["🛡️ Other Unique Identifiers of the Dependencies"]
    P4 --> P4_T0["📋 tenet-1"]
    S --> P5["🛡️ Dependency Relationship"]
    P5 --> P5_T0["📋 tenet-1"]
    S --> P6["🛡️ Author of SBOM Data"]
    P6 --> P6_T0["📋 tenet-1"]
    S --> P7["🛡️ Timestamp"]
    P7 --> P7_T0["📋 tenet-1"]
    S --> P8["🛡️ Interoperable Data Format"]
    P8 --> P8_T0["📋 format-name"]
    S --> P9["🛡️ Depth"]
    P9 --> P9_T0["📋 tenet-1"]
    S --> P10["🛡️ Frequency"]
    P10 --> P10_T0["📋 tenet-1"]
```

## Policies

### Supplier Name

Checks that the software the SBOM describes and each of its direct dependencies names its **supplier**, the originator or manufacturer of the component. The report defines the field as: *The name of an entity that creates, defines, and identifies components.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-SUPPLIER` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` | int | no | `1` |
| `includeFiles` | bool | no | `false` |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The software described and its direct dependencies name their supplier

**On fail:** Components of the SBOM name no supplier
**Guidance:** Record the supplier of each component listed in the `missing` output: the `supplier` of an SPDX package or of a CycloneDX component.

### Component Name

Checks that the software the SBOM describes and each of its direct dependencies has a **name**. The report defines the field as: *Designation assigned to a unit of software defined by the original supplier.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-NAME` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` | int | no | `1` |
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

### Version of the Component

Checks that the software the SBOM describes and each of its direct dependencies has a **version**. The report defines the field as: *Identifier used by the supplier to specify a change in software from a previously identified version.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-VERSION` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` | int | no | `1` |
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

### Other Unique Identifiers of the Software

Checks that the software the SBOM describes carries a **software identifier**, such as a package URL or a CPE. The report says these identifiers "may not be available for every piece of software, but should be used if they exist", so this check is **advisory**: it fails softly. The report defines the field as: *Other identifiers that are used to identify a component, or serve as a look-up key for relevant databases.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-IDENTIFIERS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | OFF |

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

### Other Unique Identifiers of the Dependencies

Checks that the direct dependencies of the software carry **software identifiers**. Not every component has one, so not all of them need it: at least one identified dependency is taken as the sign that the SBOM's author looked up what could be looked up. The report defines the field as: *Other identifiers that are used to identify a component, or serve as a look-up key for relevant databases.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-DEPENDENCY-IDENTIFIERS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` | int | no | `1` |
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

### Dependency Relationship

Checks that the SBOM records **what the software it describes includes**: every top-level component is related to at least one other component. Software with no dependencies at all fails, since an SBOM cannot say so through protobom. The report defines the field as: *Characterizing the relationship that an upstream component X is included in software Y.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-RELATIONSHIPS` |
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

### Author of SBOM Data

Checks that the SBOM names the **author of its data**, which is the source of the SBOM and not necessarily the author of the software. The report defines the field as: *The name of the entity that creates the SBOM data for this component.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-AUTHOR` |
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

### Timestamp

Checks that the SBOM records **when it was assembled**. The report defines the field as: *Record of the date and time of the SBOM data assembly.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-TIMESTAMP` |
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

### Interoperable Data Format

Checks that the SBOM is in one of the **interoperable formats** tools read: SPDX or CycloneDX. The report accepts *SWID tags* too, which this check does not read. The report asks for the element under *Automation Support*: *Support for automation, including via automatic generation and machine-readability to allow for scaling across the software ecosystem.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-FORMAT` |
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

### Depth

Checks that the SBOM lists direct dependencies of the software and that each can be **followed to its own**, by an identifier, a download location or its dependencies being listed. It cannot tell whether a direct dependency was left out. The report asks that *all top-level dependencies must be listed with enough detail to seek out the transitive dependencies recursively.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-DEPTH` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.counts) > 0 && outputs.counts.all(c, c > 0) && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `counts`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, size(sboms...`
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, sboms[0].g...`

**On pass:** The direct dependencies are listed and each can be followed to its own

**On fail:** The SBOM does not list direct dependencies that can all be followed to their own
**Guidance:** List the direct dependencies of the software. Give each one in the `missing` output an identifier, such as a package URL, or its download location, or list its dependencies too.

### Frequency

Checks that there is an SBOM attested for **the version being verified**, not only for an earlier one. It cannot tell whether an old document was attested again. The report asks that *if the software component is updated with a new build or release, a new SBOM must be created to reflect the new version of the software.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `NIST-ME-FREQUENCY` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
outputs.sboms > 0
```

**Outputs:**
- `sboms`: `size(sboms)`

**On pass:** There is an SBOM for this version of the software

**On fail:** There is no SBOM for this version of the software
**Guidance:** Generate an SBOM every time the software is built or released, and attest it with the digest of that build or commit as its subject.

