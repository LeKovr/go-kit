# Makefile.mk included in golang package Makefiles

GO          ?= go

SOURCE_DIRS ?= ./...
TEST_TAGS   ?= test

GOLANGCI_IMAGE ?= registry.gitflic.ru/project/dcape/gocilint/gocilint:v2.15.0

# Install: go install go.gitflic.ru/vinteo/pkg-changelog@latest
PKG_CHANGELOG ?= pkg-changelog

.PHONY: all help lint vet test cov-html clean changelog

all: help

# ------------------------------------------------------------------------------
## Compile
#:


## run `golint` and `golangci-lint`
lint:
	@golint ./...
	@docker run --rm -v .:/src -w /src $(GOLANGCI_IMAGE) golangci-lint run --color always $(SOURCE_DIRS)

UID := $(shell id -u)
GID := $(shell id -g)

## Run golangci-lint with fix
ci-lint-fix:
	@docker run --rm -v .:/src -w /src -v $$HOME/.cache/go-build:/.cache --user $(UID):$(GID) $(GOLANGCI_IMAGE) golangci-lint run --fix $(SOURCE_DIRS)

## run `go vet`
vet:
	$(GO) vet ./...

## run tests
test: clean coverage.out

coverage.out: $(SOURCES)
	@echo "*** $@ ***" ; \
	$(GO) test -tags="$(strip $(TEST_TAGS) $(TEST_TAGS_MORE))" -covermode=atomic -coverprofile=$@ ./...

## show package coverage in html
cov-html: coverage.html

coverage.html: coverage.out
	$(GO) tool cover -html=$< -o $@

## clean generated files
clean:
	@echo "*** $@ ***" ; \
	[ ! -f coverage.out ] || rm coverage.out

# ------------------------------------------------------------------------------
## Other
#:

## update CHANGELOG.md from commits touching this package
changelog:
	"$(PKG_CHANGELOG)"

# This code handles group header and target comment with one or two lines only
## list Makefile targets
## (this is default target)
help:
	@grep -A 1 -h "^## " $(MAKEFILE_LIST) \
  | sed -E 's/^--$$// ; /./{H;$$!d} ; x ; s/^\n## ([^\n]+)\n(## (.+)\n)*(.+):(.*)$$/"    " "\4" "\1" "\3"/' \
  | sed -E 's/^"    " "#" "(.+)" "(.*)"$$/"" "" "" ""\n"\1 \2" "" "" ""/' \
  | xargs printf "%s\033[36m%-15s\033[0m %s %s\n"
