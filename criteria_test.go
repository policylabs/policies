// SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package policies_test

// The checks of the admission criteria in CONTRIBUTING.md ("AMPEL
// versions"): what is in the main tree works with every supported version
// of AMPEL, and what needs a newer one is under preview/ and says so.

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/hjson/hjson-go/v4"
	"gopkg.in/yaml.v3"
)

const (
	previewDir = "preview"
	testsFile  = ".ptests.yaml"
)

// grandfathered lists the policies admitted to the main tree before the
// criteria were written whose tests skip older versions of AMPEL. They stay
// where they are. Nothing is added to this list: a policy that needs a
// newer AMPEL goes under preview/. Take an entry off when its tests no
// longer need to state a version.
var grandfathered = []string{
	"groups/cisa-sbom-2026/cisa-sbom-minimum-elements",
	"protobom/protobom-sbom-artifact-hashes",
	"protobom/protobom-sbom-author",
	"protobom/protobom-sbom-component-property",
	"protobom/protobom-sbom-concluded-licenses",
	"protobom/protobom-sbom-declared-licenses",
	"protobom/protobom-sbom-download-locations",
	"protobom/protobom-sbom-filenames",
	"protobom/protobom-sbom-format",
	"protobom/protobom-sbom-hash-algorithms",
	"protobom/protobom-sbom-no-vulnerabilities",
	"protobom/protobom-sbom-originators",
	"protobom/protobom-sbom-producers",
	"protobom/protobom-sbom-source-locations",
	"protobom/protobom-sbom-uri",
	"release/release-artifact-current",
	"release/release-evaluated-commit-passed",
	"release/release-evaluated-commit-tree",
	"release/release-freshness",
	"sets/bsi-tr-03183-2/policy",
	"sets/ntia-minimum-elements/policy",
}

// minAmpelVersion is the form of a min_ampel_version: a semantic version
// with its v, whole or cut short.
var minAmpelVersion = regexp.MustCompile(`^v(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?)?)?$`)

// previewReference matches a reference to something under preview/: in a
// locator, after the # that starts the path, or from the root of the
// repository the material is in.
var previewReference = regexp.MustCompile(`(#|\$/)` + previewDir + `/`)

// selfReference matches a reference to a file of the tree, written from
// its root, and captures the path of the file.
var selfReference = regexp.MustCompile(`"\$/([^"]+)"`)

func TestAdmissionCriteria(t *testing.T) {
	for _, violation := range admissionViolations(t, os.DirFS(".")) {
		t.Error(violation)
	}
}

// admissionViolations returns what in the tree breaks the criteria, one
// line for each.
func admissionViolations(t *testing.T, tree fs.FS) []string {
	t.Helper()
	var violations []string
	err := fs.WalkDir(tree, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Fixtures, results and what is hidden or set aside are not
			// policy material.
			base := d.Name()
			if name != "." && (base == "testdata" || base == "test-results" ||
				strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_")) {
				return fs.SkipDir
			}
			return nil
		}
		inPreview := name == previewDir || strings.HasPrefix(name, previewDir+"/")
		ext := path.Ext(name)
		switch {
		case d.Name() == testsFile:
			found, err := testViolations(tree, name, inPreview)
			if err != nil {
				return err
			}
			violations = append(violations, found...)
		case ext == ".hjson" || ext == ".json":
			data, err := fs.ReadFile(tree, name)
			if err != nil {
				return err
			}
			if inPreview {
				violations = append(violations, previewMaterialViolations(name, data)...)
				violations = append(violations, selfReferenceViolations(tree, name, data)...)
			} else if previewReference.Match(data) {
				violations = append(violations, fmt.Sprintf(
					"%s: references a policy under %s/, which only what is under it can do", name, previewDir,
				))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("checking the admission criteria: %v", err)
	}
	slices.Sort(violations)
	return violations
}

// previewMaterialViolations checks that a policy, set or group under
// preview/ states the AMPEL it needs.
func previewMaterialViolations(name string, data []byte) []string {
	var material struct {
		Meta struct {
			Snake string `json:"min_ampel_version"`
			Camel string `json:"minAmpelVersion"`
		} `json:"meta"`
	}
	if err := hjson.Unmarshal(data, &material); err != nil {
		return []string{fmt.Sprintf("%s: reading it: %v", name, err)}
	}
	version := material.Meta.Snake
	if version == "" {
		version = material.Meta.Camel
	}
	switch {
	case version == "":
		return []string{fmt.Sprintf(
			"%s: everything under %s/ must state the oldest AMPEL that evaluates it in meta.min_ampel_version",
			name, previewDir,
		)}
	case !minAmpelVersion.MatchString(version):
		return []string{fmt.Sprintf("%s: meta.min_ampel_version %q is not a version such as v1.6", name, version)}
	}
	return nil
}

// selfReferenceViolations checks that what a file under preview/ references
// in the tree is there. Its twin keeps the references as they are written,
// so nothing fails when it is built if one of them names no file.
func selfReferenceViolations(tree fs.FS, name string, data []byte) []string {
	var violations []string
	for _, match := range selfReference.FindAllSubmatch(data, -1) {
		target := path.Clean(string(match[1]))
		if _, err := fs.Stat(tree, target); err != nil {
			violations = append(violations, fmt.Sprintf("%s: references $/%s, which is not in the tree", name, match[1]))
		}
	}
	return violations
}

// testViolations checks the cases of a tests file. Those under preview/
// state the first AMPEL they run on. Those of the main tree do not, as they
// run on every supported version, but for the policies grandfathered.
func testViolations(tree fs.FS, name string, inPreview bool) ([]string, error) {
	data, err := fs.ReadFile(tree, name)
	if err != nil {
		return nil, err
	}
	var file struct {
		Tests []struct {
			Name         string `yaml:"name"`
			Policy       string `yaml:"policy"`
			AmpelVersion string `yaml:"ampel-version"`
		} `yaml:"tests"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		return []string{fmt.Sprintf("%s: reading it: %v", name, err)}, nil
	}
	var violations []string
	for _, tc := range file.Tests {
		switch {
		case inPreview && tc.AmpelVersion == "":
			violations = append(violations, fmt.Sprintf(
				"%s: test %q must state in ampel-version the min_ampel_version of its policy", name, tc.Name,
			))
		case !inPreview && tc.AmpelVersion != "":
			// The policy as the list names it: its path without the extension.
			policy := path.Join(path.Dir(name), tc.Policy)
			policy = strings.TrimSuffix(policy, path.Ext(policy))
			if !slices.Contains(grandfathered, policy) {
				violations = append(violations, fmt.Sprintf(
					"%s: test %q is skipped on AMPEL before %s, and a policy has to work with every "+
						"supported version: drop its ampel-version or move the policy under %s/",
					name, tc.Name, tc.AmpelVersion, previewDir,
				))
			}
		}
	}
	return violations, nil
}

// The checks find what they are for.
func TestAdmissionViolations(t *testing.T) {
	const (
		good       = `{id: "p", meta: {min_ampel_version: "v1.6"}}`
		unstated   = `{id: "p", meta: {name: "P"}}`
		floored    = "tests:\n  - name: a\n    policy: p.hjson\n    ampel-version: v1.6\n"
		notFloored = "tests:\n  - name: a\n    policy: p.hjson\n"
	)
	file := func(data string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(data)} }

	for _, tc := range []struct {
		name string
		tree fstest.MapFS
		// want is part of each violation expected, in order.
		want []string
	}{
		{
			name: "all-good",
			tree: fstest.MapFS{
				"slsa/p.hjson":               file(unstated),
				"slsa/.ptests.yaml":          file(notFloored),
				"preview/slsa/p.hjson":       file(good),
				"preview/slsa/p.json":        file(`{"id": "p", "meta": {"minAmpelVersion": "v1.6.0"}}`),
				"preview/slsa/.ptests.yaml":  file(floored),
				"preview/sets/s.hjson":       file(`{id: "s", meta: {min_ampel_version: "v2"}, policies: [{source: {location: {uri: "git+https://example.com/r@abc#preview/slsa/p.json"}}}]}`),
				"preview/README.md":          file("# Preview"),
				"testdata/preview/x.json":    file(`{"uri": "#preview/x"}`),
				"_tmp/p.hjson":               file(`{uri: "#preview/x"}`),
				"preview/testdata/a.json":    file(`{}`),
				"protobom/.ptests.yaml":      file("tests:\n  - name: a\n    policy: protobom-sbom-author.json\n    ampel-version: v1.5.1-0\n"),
				"protobom/sbom-author.hjson": file(unstated),
			},
		},
		{
			name: "preview-without-a-version",
			tree: fstest.MapFS{"preview/slsa/p.hjson": file(unstated)},
			want: []string{"preview/slsa/p.hjson: everything under preview/ must state"},
		},
		{
			name: "preview-with-what-is-not-a-version",
			tree: fstest.MapFS{"preview/slsa/p.hjson": file(`{meta: {min_ampel_version: "1.6"}}`)},
			want: []string{`"1.6" is not a version`},
		},
		{
			name: "preview-references-what-is-not-in-the-tree",
			tree: fstest.MapFS{
				"slsa/p.hjson":           file(unstated),
				"preview/groups/g.hjson": file(`{meta: {min_ampel_version: "v1.6"}, blocks: [{policies: [{source: {location: {uri: "$/slsa/p.hjson"}}}, {source: {location: {uri: "$/slsa/gone.json"}}}]}]}`),
			},
			want: []string{"preview/groups/g.hjson: references $/slsa/gone.json, which is not in the tree"},
		},
		{
			name: "preview-test-without-a-floor",
			tree: fstest.MapFS{"preview/slsa/.ptests.yaml": file(notFloored)},
			want: []string{`preview/slsa/.ptests.yaml: test "a" must state in ampel-version`},
		},
		{
			name: "main-tree-test-with-a-floor",
			tree: fstest.MapFS{"slsa/.ptests.yaml": file(floored)},
			want: []string{`slsa/.ptests.yaml: test "a" is skipped on AMPEL before v1.6`},
		},
		{
			// Grandfathered is the policy, not its directory
			name: "new-policy-next-to-a-grandfathered-one",
			tree: fstest.MapFS{"protobom/.ptests.yaml": file(floored)},
			want: []string{`protobom/.ptests.yaml: test "a" is skipped`},
		},
		{
			name: "main-tree-references-preview",
			tree: fstest.MapFS{
				"sets/s.hjson":   file(`{policies: [{source: {location: {uri: "git+https://example.com/r@abc#preview/slsa/p.json"}}}]}`),
				"groups/g.hjson": file(`{blocks: [{policies: [{source: {location: {uri: "$/preview/slsa/p.json"}}}]}]}`),
			},
			want: []string{"groups/g.hjson: references a policy under preview/", "sets/s.hjson: references a policy under preview/"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := admissionViolations(t, tc.tree)
			if len(got) != len(tc.want) {
				t.Fatalf("expected %d violations, got %d: %v", len(tc.want), len(got), got)
			}
			for i := range tc.want {
				if !strings.Contains(got[i], tc.want[i]) {
					t.Errorf("violation %d: expected %q in %q", i, tc.want[i], got[i])
				}
			}
		})
	}
}
