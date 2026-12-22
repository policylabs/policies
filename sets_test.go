// SPDX-FileCopyrightText: Copyright 2026 The Policy Labs Project Contributors
// SPDX-License-Identifier: Apache-2.0

package policies_test

import (
	"path/filepath"
	"strings"
	"testing"

	gointoto "github.com/in-toto/attestation/go/v1"
	ampelctx "github.com/policylabs/ampel/pkg/context"
	"github.com/policylabs/ampel/pkg/verifier"
	"github.com/policylabs/policy"
	papi "github.com/policylabs/policy/api/v1"
)

// The cases of .ptests.yaml say how a policy, a group or a set ends as a
// whole. For a set that is not much: no set of fixtures has the evidence of
// every control, so the Baseline sets fail in every case, whatever their
// groups do. A set that evaluates its groups on the wrong subject fails
// just the same.
//
// TestSetGroups evaluates a set and checks how the groups named end. What
// it guards is what only shows in a set: that a group referenced from it is
// evaluated as it is alone, with its chain, and that a context value
// reaches its policies.
func TestSetGroups(t *testing.T) {
	const (
		commit   = "sha1:5d0c1f2e3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d"
		artifact = "sha256:9a3f5c1e7b2d4f6a8c0e1b3d5f7a9c2e4b6d8f0a1c3e5b7d9f2a4c6e8b0d1f3a"
		// The commit most fixtures of testdata/sbom and testdata/project are of
		fixtureCommit = "gitCommit:0123456789abcdef0123456789abcdef01234567"
	)

	for _, tc := range []struct {
		name         string
		set          string
		subject      string
		attestations []string
		context      map[string]any
		expect       map[string]string
	}{
		{
			// The groups get from the artifact to the commit through their
			// chain, and some go on to the repository, the organization or
			// the branch.
			name:    "artifact-through-its-build-provenance",
			set:     "preview/sets/baseline/osps-baseline-artifact.policy.hjson",
			subject: artifact,
			attestations: []string{
				"artifact/build-provenance",
				"artifact/commit-sbom-references",
				"artifact/commit-sbom-files",
				"chain/source-provenance",
				"chain/repo-public",
				"chain/org",
				"chain/branch-rules-protected",
			},
			expect: map[string]string{
				"OSPS-AC-01": "PASS",
				"OSPS-AC-02": "PASS",
				"OSPS-AC-03": "PASS",
				"OSPS-BR-04": "PASS",
				"OSPS-BR-07": "PASS",
				"OSPS-DO-01": "PASS",
				"OSPS-DO-02": "PASS",
				"OSPS-GV-02": "PASS",
				"OSPS-QA-01": "PASS",
				"OSPS-QA-03": "PASS",
				"OSPS-SA-03": "PASS",
				"OSPS-VM-01": "PASS",
				"OSPS-VM-02": "PASS",
				"OSPS-DO-04": "FAIL",
			},
		},
		{
			// The same with no build provenance: the SBOM of the artifact
			// names the commit.
			name:    "artifact-through-its-sbom",
			set:     "preview/sets/baseline/osps-baseline-artifact.policy.hjson",
			subject: artifact,
			attestations: []string{
				"artifact/sbom-spdx3",
				"artifact/commit-sbom-references",
				"artifact/commit-sbom-files",
				"chain/repo-public",
			},
			expect: map[string]string{
				"OSPS-BR-04": "PASS",
				"OSPS-BR-07": "PASS",
				"OSPS-DO-01": "PASS",
				"OSPS-DO-02": "PASS",
				"OSPS-GV-02": "PASS",
				"OSPS-SA-03": "PASS",
				"OSPS-VM-01": "PASS",
				"OSPS-VM-02": "PASS",
				"OSPS-AC-02": "FAIL",
				"OSPS-QA-01": "FAIL",
			},
		},
		{
			// Nothing leads to the commit, so nothing about it counts.
			name:    "artifact-with-no-way-to-the-commit",
			set:     "preview/sets/baseline/osps-baseline-artifact.policy.hjson",
			subject: artifact,
			attestations: []string{
				"artifact/commit-sbom-references",
				"artifact/commit-sbom-files",
				"chain/repo-public",
			},
			expect: map[string]string{
				"OSPS-BR-04": "FAIL",
				"OSPS-BR-07": "FAIL",
				"OSPS-DO-01": "FAIL",
				"OSPS-DO-02": "FAIL",
				"OSPS-GV-02": "FAIL",
				"OSPS-SA-03": "FAIL",
				"OSPS-VM-01": "FAIL",
				"OSPS-VM-02": "FAIL",
			},
		},
		{
			name:    "commit",
			set:     "preview/sets/baseline/osps-baseline.policy.hjson",
			subject: commit,
			attestations: []string{
				"artifact/commit-sbom-references",
				"artifact/commit-sbom-files",
				"chain/source-provenance",
				"chain/repo-public",
				"chain/org",
				"chain/branch-rules-protected",
			},
			expect: map[string]string{
				"OSPS-AC-01": "PASS",
				"OSPS-AC-02": "PASS",
				"OSPS-AC-03": "PASS",
				"OSPS-BR-03": "PASS",
				"OSPS-BR-04": "PASS",
				"OSPS-BR-07": "PASS",
				"OSPS-DO-01": "PASS",
				"OSPS-DO-02": "PASS",
				"OSPS-GV-02": "PASS",
				"OSPS-QA-01": "PASS",
				"OSPS-QA-03": "PASS",
				"OSPS-SA-03": "PASS",
				"OSPS-VM-01": "PASS",
				"OSPS-VM-02": "PASS",
				"OSPS-DO-04": "FAIL",
			},
		},
		{
			// A context value reaches a policy of a group of the set: the key
			// among the test data is named as a secret.
			name:         "commit-with-a-key-among-its-test-data",
			set:          "preview/sets/baseline/osps-baseline.policy.hjson",
			subject:      fixtureCommit,
			attestations: []string{"project/secrets-fixture-key"},
			expect:       map[string]string{"OSPS-BR-07": "FAIL"},
		},
		{
			name:         "commit-with-its-test-data-allowed",
			set:          "preview/sets/baseline/osps-baseline.policy.hjson",
			subject:      fixtureCommit,
			attestations: []string{"project/secrets-fixture-key"},
			context:      map[string]any{"secrets_allowed_files": "testdata/**"},
			expect:       map[string]string{"OSPS-BR-07": "PASS"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			statuses := setGroupStatuses(t, tc.set, tc.subject, tc.attestations, tc.context)
			for id, expected := range tc.expect {
				actual, ok := statuses[id]
				if !ok {
					t.Errorf("%s: the set has no such group", id)
					continue
				}
				if actual != expected {
					t.Errorf("%s: expected %s, got %s", id, expected, actual)
				}
			}
		})
	}
}

// setGroupStatuses evaluates a policy set on a subject with the fixtures
// named, read from testdata, and returns how each of its groups ended.
func setGroupStatuses(
	t *testing.T, set, subject string, fixtures []string, values map[string]any,
) map[string]string {
	t.Helper()

	compiled, _, _, err := policy.NewCompiler().CompileFile(set)
	if err != nil {
		t.Fatalf("compiling %s: %v", set, err)
	}
	if compiled == nil {
		t.Fatalf("%s is not a policy set", set)
	}

	algorithm, digest, ok := strings.Cut(subject, ":")
	if !ok {
		t.Fatalf("subject %q is not algorithm:digest", subject)
	}

	opts := verifier.NewVerificationOptions()
	for _, fixture := range fixtures {
		opts.AttestationFiles = append(
			opts.AttestationFiles, filepath.Join("testdata", fixture+".intoto.json"),
		)
	}
	// The fixtures are unsigned, as those of the test cases are.
	opts.AdmitUnverified = true
	if len(values) > 0 {
		provider := ampelctx.MapAnyProvider(values)
		opts.ContextProviders = append(opts.ContextProviders, &provider)
	}

	ampel, err := verifier.New()
	if err != nil {
		t.Fatalf("creating the verifier: %v", err)
	}
	results, err := ampel.Verify(t.Context(), &opts, compiled, &gointoto.ResourceDescriptor{
		Digest: map[string]string{algorithm: digest},
	})
	if err != nil {
		t.Fatalf("evaluating %s: %v", set, err)
	}
	resultSet, ok := results.(*papi.ResultSet)
	if !ok {
		t.Fatalf("evaluating %s gave %T, not the results of a set", set, results)
	}

	statuses := map[string]string{}
	for _, group := range resultSet.GetGroups() {
		statuses[group.GetGroup().GetId()] = group.GetStatus()
	}
	return statuses
}
