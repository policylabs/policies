# BSI TR-03183-2: Software Bill of Materials

Checks a Software Bill of Materials against Part 2 of the Technical Guideline [TR-03183](https://bsi.bund.de/dok/TR-03183-en), *Cyber Resilience Requirements for Manufacturers and Products*, of the German Federal Office for Information Security (BSI), version 2.1.0: the format of the SBOM, that it carries no vulnerability information, and the **data fields** it has to record about itself and about each of its components.

The component fields are checked on **every component** the SBOM lists. The guideline asks less of a component that is only identified or only referenced from another BOM, which cannot be told apart here: an SBOM that uses them will see failures on those components.

The fields the guideline requires are enforced. Those it asks for **if they exist** (the SBOM-URI, the source code URI, the URI of the deployable form and the original licences) are **advisory**: a failure is reported and does not fail the set.

**Two formats, two shapes.** The guideline maps what it asks of the file a component is delivered as (its filename, its hash, whether it is executable, an archive or structured) to properties of the component in CycloneDX and to a separate file, the package's *distribution artifact*, in SPDX 3. The policies accept either.

**Not checked**: that an SBOM is made per software version, that it holds what the build knew, how deep the dependencies are resolved and that their enumeration is marked as complete, that licences are named by SPDX identifiers, and the instances of a component. None of them can be told from one document as it is read here.

Each policy references the framework-agnostic policy under `protobom/` that does the check and lays the control it answers over it. The guideline names no control: the identifiers are those of the framework as the Carabiner platform ships it.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicySet |
| **ID** | `BSI-TR03183-2` |
| **Version** | 1 |
| **Enforce** | ON |
| **Policies** | 19 |

## Structure

```mermaid
flowchart TD
    S["📦 BSI-TR03183-2"]
    S --> P0["🛡️ SBOM format"]
    P0 --> P0_T0["📋 tenet-1"]
    S --> P1["🛡️ No vulnerability information"]
    P1 --> P1_T0["📋 tenet-1"]
    S --> P2["🛡️ Creator of the SBOM"]
    P2 --> P2_T0["📋 tenet-1"]
    S --> P3["🛡️ Timestamp"]
    P3 --> P3_T0["📋 tenet-1"]
    S --> P4["🛡️ SBOM-URI"]
    P4 --> P4_T0["📋 tenet-1"]
    S --> P5["🛡️ Component creator"]
    P5 --> P5_T0["📋 tenet-1"]
    S --> P6["🛡️ Component name"]
    P6 --> P6_T0["📋 tenet-1"]
    S --> P7["🛡️ Component version"]
    P7 --> P7_T0["📋 tenet-1"]
    S --> P8["🛡️ Filename of the component"]
    P8 --> P8_M{"ANY tenet passing suffices"}
    P8_M --> P8_T0["📋 component"]
    P8_M --> P8_T1["📋 artifact"]
    S --> P9["🛡️ Dependencies on other components"]
    P9 --> P9_T0["📋 tenet-1"]
    S --> P10["🛡️ Distribution licences"]
    P10 --> P10_T0["📋 tenet-1"]
    S --> P11["🛡️ Hash value of the deployable component"]
    P11 --> P11_M{"ANY tenet passing suffices"}
    P11_M --> P11_T0["📋 component"]
    P11_M --> P11_T1["📋 artifact"]
    S --> P12["🛡️ Executable property"]
    P12 --> P12_M{"ANY tenet passing suffices"}
    P12_M --> P12_T0["📋 component"]
    P12_M --> P12_T1["📋 artifact"]
    S --> P13["🛡️ Archive property"]
    P13 --> P13_M{"ANY tenet passing suffices"}
    P13_M --> P13_T0["📋 component"]
    P13_M --> P13_T1["📋 artifact"]
    S --> P14["🛡️ Structured property"]
    P14 --> P14_M{"ANY tenet passing suffices"}
    P14_M --> P14_T0["📋 component"]
    P14_M --> P14_T1["📋 artifact"]
    S --> P15["🛡️ Source code URI"]
    P15 --> P15_M{"ANY tenet passing suffices"}
    P15_M --> P15_T0["📋 component"]
    P15_M --> P15_T1["📋 artifact"]
    S --> P16["🛡️ URI of the deployable form of the component"]
    P16 --> P16_M{"ANY tenet passing suffices"}
    P16_M --> P16_T0["📋 component"]
    P16_M --> P16_T1["📋 artifact"]
    S --> P17["🛡️ Other unique identifiers"]
    P17 --> P17_T0["📋 tenet-1"]
    S --> P18["🛡️ Original licences"]
    P18 --> P18_T0["📋 tenet-1"]
```

## Policies

### SBOM format

Checks that the SBOM is in one of the formats the guideline accepts, in a version it accepts: *CycloneDX, version 1.6 or higher; System Package Data Exchange (SPDX), version 3.0.1 or higher*.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-FORMAT` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minCycloneDX` |  | no |  |
| `minSPDX` |  | no |  |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
(outputs.format.startsWith('text/spdx') || outputs.format.startsWith('application/vnd.cyclonedx')) && (outputs.version[0] > outputs.minimum[0] || (outputs.version[0] == outputs.minimum[0] && (outputs.version[1] > outputs.minimum[1] || (outputs.version[1] == outputs.minimum[1] && outputs.version[2] >= outputs.minimum[2]))))
```

**Outputs:**
- `format`: `(size(sboms) > 0 ? sboms[0].get_metadata().source_data.format : '')`
- `minimum`: `((((size(sboms) > 0 ? sboms[0].get_metadata().source_data.format : '').contai...`
- `version`: `(((size(sboms) > 0 ? sboms[0].get_metadata().source_data.format : '').contain...`

**On pass:** The SBOM is in an accepted format and version: {{ .Outputs.format }}

**On fail:** The SBOM is not in an accepted format, or its version is older than the minimum
**Guidance:** Generate the SBOM as CycloneDX or SPDX, in the minimum version asked for or a newer one. The `format` output shows what the document was read as.

### No vulnerability information

Checks that the SBOM lists no vulnerabilities. The guideline: *An SBOM MUST NOT contain vulnerability information, because SBOM data is static with respect to software that is not changing.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-NO-VULNERABILITIES` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.vulnerabilities) > 0 && outputs.vulnerabilities.all(n, n == 0)
```

**Outputs:**
- `vulnerabilities`: `predicates.map(p, (has(p.data.vulnerabilities) ? size(p.data.vulnerabilities)...`

**On pass:** The SBOM carries no vulnerability information

**On fail:** The SBOM carries vulnerability information
**Guidance:** Leave vulnerabilities out of the SBOM and publish them apart, as a CSAF advisory or a VEX document: drop the `vulnerabilities` of a CycloneDX document, the security profile elements of an SPDX 3 one.

### Creator of the SBOM

Checks that the SBOM names its **creator** and how to reach it. The guideline defines the field as: *Email address of the entity that created the SBOM. If no email address is available this MUST be a "Uniform Resource Locator (URL)", e.g. the creator's home page or the project's web page.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-SBOM-CREATOR` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `requireContact` |  | no |  |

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

Checks that the SBOM records **when its data was compiled**. The guideline defines the field as: *Date and time of the SBOM data compilation according to the specification of the formats.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-TIMESTAMP` |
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

### SBOM-URI

Checks that the SBOM carries its own **URI**. The guideline defines the field as: *"Uniform Resource Identifier (URI)" of this SBOM.* The guideline asks for this field only **if it exists**, and whether it does cannot be told from the SBOM, so a failure here is **advisory**.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-SBOM-URI` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | OFF |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
outputs.uri != ''
```

**Outputs:**
- `uri`: `size(sboms) > 0 ? sboms[0].get_metadata().id : ''`

**On pass:** The SBOM carries its URI: {{ .Outputs.uri }}

**On fail:** The SBOM carries no URI of its own
**Guidance:** Give the document an identifier: a `serialNumber` in CycloneDX (`urn:uuid:...`), a document namespace in SPDX 2, the `spdxId` of the `SpdxDocument` in SPDX 3.

### Component creator

Checks that every component the SBOM lists names its **creator** and how to reach it. The guideline defines the field as: *Email address of the entity that created and, if applicable, maintains the respective component. If no email address is available this MUST be a "Uniform Resource Locator (URL)", e.g. the creator's home page or the project's web page.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-COMPONENT-CREATOR` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |
| `requireContact` |  | no |  |

#### Tenets

##### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked name their creator

**On fail:** Components of the SBOM name no creator, or none that can be reached
**Guidance:** Record the creator of each component listed in the `missing` output: the originator of an SPDX package (`originatedBy`, `PackageOriginator`), or the `manufacturer` of a CycloneDX component. Where a contact is required, give the creator an email address or a URL: an external identifier of the SPDX agent, or the `url` or a contact's `email` of the CycloneDX manufacturer.

### Component name

Checks that every component the SBOM lists has a **name**. The guideline defines the field as: *Name assigned to the component by the component creator. If no name is assigned this MUST be the actual filename.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-COMPONENT-NAME` |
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

### Component version

Checks that every component the SBOM lists states its **version**. The guideline defines the field as: *Identifier used by the creator to specify changes in the component to a previously created version.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-COMPONENT-VERSION` |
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

### Filename of the component

Checks that every component the SBOM lists records its **filename**. The guideline defines the field as: *The actual filename of the component (i.e. not its file system path).* In CycloneDX it is the property `bsi:component:filename`; in SPDX 3, the name of the package's distribution artifact.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-FILENAME` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |
| `property` | string | no | `bsi:component:filename` |

#### Tenets

##### Tenet: `component`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked record their filename

**On fail:** Components of the SBOM record no filename
**Guidance:** In CycloneDX, give each component listed in the `missing` output a property holding the name of the file it is delivered as: `bsi:component:filename`.

##### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked have a named distribution artifact

**On fail:** Components of the SBOM have no named distribution artifact
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as, a `software_File` with a `name`, by a `hasDistributionArtifact` relationship.

### Dependencies on other components

Checks that the SBOM records the **dependencies** of the software it describes. The guideline defines the field as: *Enumeration of all components on which this component is directly dependent, or which this component contains.* Whether the enumeration is complete, which the guideline also asks to be stated, is not checked.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-DEPENDENCIES` |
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

### Distribution licences

Checks that every component the SBOM lists states its **distribution licence**, which the formats call the concluded licence. The guideline defines the field as: *Distribution licence(s) of the component under which it can be used by a licensee.* That the licence is named by an SPDX identifier is not checked.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-DISTRIBUTION-LICENCES` |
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

**On pass:** The components checked state the licence

**On fail:** Components of the SBOM do not state the licence
**Guidance:** Record the licence of each component listed in the `missing` output as an SPDX licence identifier or expression. It is the licence a package is tied to by `hasConcludedLicense` in SPDX 3, the concluded licence of an SPDX 2 package, and a licence acknowledged as `concluded` in CycloneDX.

### Hash value of the deployable component

Checks that every component the SBOM lists records the **SHA-512 hash** of the file it is delivered as. The guideline defines the field as: *Cryptographically secure checksum (hash value) of the deployed/deployable component (i.e. as a file on a mass storage device) as SHA-512.*

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-HASH` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `algorithm` |  | no |  |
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

### Executable property

Checks that every component the SBOM lists says whether it is **executable**. The guideline defines the field as: *Describes whether the component is executable; possible values are "executable" and "non-executable".* In CycloneDX it is the property `bsi:component:executable`. In SPDX 3 it is a purpose of the distribution artifact, listed only when it holds, so there only the artifact can be asked for.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-EXECUTABLE` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |
| `property` |  | no |  |
| `values` |  | no |  |

#### Tenets

##### Tenet: `component`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked state the property

**On fail:** Components of the SBOM do not state the property, or state a value that is not allowed
**Guidance:** In CycloneDX, give each component listed in the `missing` output the property with one of its allowed values, in `properties`.

##### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked have a distribution artifact to carry the property

**On fail:** Components of the SBOM have no distribution artifact
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as by a `hasDistributionArtifact` relationship, and list what holds of the file in its `software_additionalPurpose`.

### Archive property

Checks that every component the SBOM lists says whether it is an **archive**. The guideline defines the field as: *Describes whether the component is an archive; possible values are "archive" and "no archive".* In CycloneDX it is the property `bsi:component:archive`. In SPDX 3 it is a purpose of the distribution artifact, listed only when it holds, so there only the artifact can be asked for.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-ARCHIVE` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |
| `property` |  | no |  |
| `values` |  | no |  |

#### Tenets

##### Tenet: `component`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked state the property

**On fail:** Components of the SBOM do not state the property, or state a value that is not allowed
**Guidance:** In CycloneDX, give each component listed in the `missing` output the property with one of its allowed values, in `properties`.

##### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked have a distribution artifact to carry the property

**On fail:** Components of the SBOM have no distribution artifact
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as by a `hasDistributionArtifact` relationship, and list what holds of the file in its `software_additionalPurpose`.

### Structured property

Checks that every component the SBOM lists says whether it is a **structured** file. The guideline defines the field as: *Describes whether the component is a structured file, i.e. metadata of the contents is still present; possible values are "structured" and "unstructured".* In CycloneDX it is the property `bsi:component:structured`. In SPDX 3 it is a purpose of the distribution artifact, listed only when it holds, so there only the artifact can be asked for.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-STRUCTURED` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` |  | no |  |
| `includeFiles` | bool | no | `false` |
| `property` |  | no |  |
| `values` |  | no |  |

#### Tenets

##### Tenet: `component`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked state the property

**On fail:** Components of the SBOM do not state the property, or state a value that is not allowed
**Guidance:** In CycloneDX, give each component listed in the `missing` output the property with one of its allowed values, in `properties`.

##### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked have a distribution artifact to carry the property

**On fail:** Components of the SBOM have no distribution artifact
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as by a `hasDistributionArtifact` relationship, and list what holds of the file in its `software_additionalPurpose`.

### Source code URI

Checks that every component the SBOM lists says **where its source code is**. The guideline defines the field as: *"Uniform Resource Identifier (URI)" of the source code of the component, e.g. the URL of the utilised source code version in its repository, or if a version cannot be specified the utilised source code repository itself.* The guideline asks for this field only **if it exists**, and whether it does cannot be told from the SBOM, so a failure here is **advisory**.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-SOURCE-URI` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | OFF |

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

**On pass:** The components checked reference their source code

**On fail:** Components of the SBOM reference no source code
**Guidance:** In CycloneDX, give each component listed in the `missing` output an external reference of type `source-distribution` to the source it was built from, or one of type `vcs` to its repository.

##### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked are generated from a source that states its location

**On fail:** Components of the SBOM are generated from no source that states its location
**Guidance:** In SPDX 3, describe the source of each package listed in the `missing` output as an element with an external reference of type `sourceArtifact`, tied to the package by a `generates` relationship.

### URI of the deployable form of the component

Checks that every component the SBOM lists says **where its deployable form can be had**. The guideline defines the field as: *"Uniform Resource Identifier (URI)", which points directly to the deployable (e.g. downloadable) form of the component.* The guideline asks for this field only **if it exists**, and whether it does cannot be told from the SBOM, so a failure here is **advisory**.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-DEPLOYABLE-URI` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | OFF |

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

**On pass:** The components checked state where they can be downloaded

**On fail:** Components of the SBOM do not state where they can be downloaded
**Guidance:** Give each component listed in the `missing` output the location of the file it is delivered as: the download location of an SPDX package, or an external reference of type `distribution` on a CycloneDX component.

##### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked have a distribution artifact that states its location

**On fail:** Components of the SBOM have no distribution artifact that states its location
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as by a `hasDistributionArtifact` relationship, and give that file an external reference of type `binaryArtifact`.

### Other unique identifiers

Checks that the dependencies of the software the SBOM describes carry **unique identifiers**. The guideline defines the field as: *Other identifiers that can be used to identify the component or to look it up in relevant databases, such as Common Platform Enumeration (CPE) or Package URL (purl).* It asks for them only where they exist, so not every dependency has to carry one: the check passes when at least one does, which shows that whoever made the SBOM looked them up.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-IDENTIFIERS` |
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

### Original licences

Checks that every component the SBOM lists states its **original licences**, which the formats call the declared licences. The guideline defines the field as: *The licence(s) that have been assigned by the creator of the component.* The guideline asks for this field only **if it exists**, and whether it does cannot be told from the SBOM, so a failure here is **advisory**.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `BSI-TR03183-ORIGINAL-LICENCES` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | OFF |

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

**On pass:** The components checked state the licence

**On fail:** Components of the SBOM do not state the licence
**Guidance:** Record the licence of each component listed in the `missing` output as an SPDX licence identifier or expression. They are the licences a package is tied to by `hasDeclaredLicense` in SPDX 3, the declared licence of an SPDX 2 package, and the licences of a CycloneDX component that are not acknowledged as concluded.

