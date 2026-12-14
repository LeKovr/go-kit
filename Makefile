# Run from the workspace root. Package Makefiles remain independent.
GO ?= go
GOVULNCHECK ?= $(GO) run golang.org/x/vuln/cmd/govulncheck@v1.5.0

.PHONY: help check test race vet vuln tidy-check
help:
	@echo 'make check | test | race | vet | vuln | tidy-check'

# Use the same compiler for standalone tests as for the workspace.
export GOWORK := $(CURDIR)/go.work
export GOTOOLCHAIN := $(shell GOWORK="$(CURDIR)/go.work" $(GO) env GOVERSION)
MODULES := $(subst $(CURDIR)/,,$(shell GOWORK="$(CURDIR)/go.work" $(GO) list -m -f '{{.Dir}}'))
ifeq ($(strip $(MODULES)),)
$(error Cannot list modules in go.work)
endif
PACKAGES := $(addprefix ./,$(addsuffix /...,$(MODULES)))

# Fail on the first error, including failures in an intermediate module.
define standalone
	@set -e; for dir in $(MODULES); do \
		echo "==> $$dir (GOWORK=off)"; \
		(cd "$$dir" && GOWORK=off $(1)); \
	done
endef

check: tidy-check test race vet vuln

test race: FLAGS = $(if $(filter race,$@),-race)
test race:
	$(GO) test $(FLAGS) $(PACKAGES)
	$(call standalone,$(GO) test $(FLAGS) ./...)

vet:
	$(GO) vet $(PACKAGES)
	$(call standalone,$(GO) vet ./...)

# govulncheck requires a go.mod even when scanning the entire workspace.
vuln:
	$(GOVULNCHECK) -C $(firstword $(MODULES)) $(abspath $(PACKAGES))
	$(call standalone,$(GOVULNCHECK) ./...)

tidy-check:
	$(call standalone,$(GO) mod tidy -diff)
