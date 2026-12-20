# SPDX-FileCopyrightText: Copyright 2026 Carabiner Systems, Inc
# SPDX-License-Identifier: Apache-2.0

# policyctl runs at the version pinned by the tool directive in go.mod.
# Override it to use another build: make docs POLICYCTL=/path/to/policyctl
POLICYCTL ?= go tool policyctl

# Policy files that are neither compiled nor documented, as paths relative to
# this file. Work in progress that does not parse yet goes here.
EXCLUDE := sets/baseline/baseline-source-provenance.hjson

# Policy sources: every .hjson file, plus every .json file without an .hjson
# sibling (the .hjson version is the source of truth when both exist).
# Fixtures under testdata and dot directories are never sources.
HJSON_SOURCES := $(filter-out $(EXCLUDE),$(sort $(shell find . \( -path ./testdata -o -path './.*' \) -prune -o -name '*.hjson' -print | sed 's|^\./||')))
JSON_SOURCES  := $(filter-out $(EXCLUDE) $(EXCLUDE:.hjson=.json),$(sort $(shell find . \( -path ./testdata -o -path './.*' \) -prune -o -name '*.json' -print | sed 's|^\./||')))
POLICY_SOURCES := $(HJSON_SOURCES) $(filter-out $(HJSON_SOURCES:.hjson=.json),$(JSON_SOURCES))

# One document per source, next to it with the .md extension, and one index
# per directory holding sources, as its README.md.
POLICY_DOCS    := $(addsuffix .md,$(basename $(POLICY_SOURCES)))
POLICY_DIRS    := $(sort $(dir $(POLICY_SOURCES)))
POLICY_INDEXES := $(addsuffix README.md,$(POLICY_DIRS))

# The HJSON files are the canonical sources. Every one of them has a JSON
# twin compiled from it, for consumers that read plain JSON; the twins are
# generated and must not be edited by hand. A failed compile leaves no
# half-written twin behind.
JSON_TWINS := $(addsuffix .json,$(basename $(HJSON_SOURCES)))

.PHONY: json
json: $(JSON_TWINS) ## Compile the JSON twin of every HJSON policy source

%.json: %.hjson
	$(POLICYCTL) compile $< > $@ || { rm -f $@; exit 1; }

# The twins under preview/ are not compiled: they are their source as JSON,
# with its references as they are written. What is there references the
# tree it is in, and a twin with the policies assembled into it would have
# to be rebuilt whenever one of them changes. This rule is the more
# specific of the two, so it is the one make picks for them.
preview/%.json: preview/%.hjson
	$(POLICYCTL) parse $< > $@ || { rm -f $@; exit 1; }

.PHONY: docs
docs: $(POLICY_DOCS) $(POLICY_INDEXES) ## Generate the documentation of every policy material and the per directory indexes

# The .hjson rule comes first so it wins over a .json sibling.
%.md: %.hjson
	$(POLICYCTL) doc -o $@ $<

%.md: %.json
	$(POLICYCTL) doc -o $@ $<

# Each index lists the sources of its directory and is refreshed whenever
# one of them changes. Text outside the index markers of an existing
# README.md is preserved, so titles and introductions can be hand written.
define INDEX_RULE
$(1)README.md: $(foreach s,$(POLICY_SOURCES),$(if $(filter $(1),$(dir $(s))),$(s)))
	$$(POLICYCTL) doc index --title "$(patsubst %/,%,$(1))" -o $$@ $$^
endef
$(foreach d,$(POLICY_DIRS),$(eval $(call INDEX_RULE,$(d))))

# The index catalogs every policy material of the repository for the
# applications that search it. It is printed unless INDEX_FLAGS says
# otherwise: make index INDEX_FLAGS="--sign --push ghcr.io/org/policies/index"
# The excluded sources are left out of it together with their twins.
.PHONY: index
index: ## Build the index of the policy materials in the repository
	$(POLICYCTL) index build $(foreach e,$(EXCLUDE),--exclude '$(basename $(e)).*') $(INDEX_FLAGS)
