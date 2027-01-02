-include .config/praetor/engine.mk
# Why: CI has no go.work, so a developer's local workspace must not change what make builds; override keeps it off under -e and command-line assignments.
override export GOWORK := off

.PHONY: help test-all coverage-check-all lint-all vet-all vuln-all gosec-all cover-all tidy-all build-all fmt-all golines-all ci-all list-modules clean-all tools-install doc upstream-specs lint-exceptions lint-exceptions-gen module-scripts-check golangci-lint-install wrapcheck-new gowork-probe gowork-off-check

MODULES := $(shell bash tools/module-dirs.sh --all)
GOLANGCI_LINT_VERSION := v2.13.2

help:  ## Show this help
	@awk 'BEGIN{FS=":.*?## "} /^[a-zA-Z_-]+:.*?## /{printf "  \033[36m%-16s\033[0m %s\n",$$1,$$2}' $(MAKEFILE_LIST)

list-modules: ## Print every discovered go.mod directory
	@printf '%s\n' $(MODULES)

test-all: ## go test -race + coverage, all modules
	@for mod in $(MODULES); do \
		echo "==> Testing $$mod"; \
		(cd $$mod && go test -race -count=1 -coverprofile=coverage.out -covermode=atomic ./... ) || exit 1; \
	done

coverage-check-all: ## Enforce per-module coverage thresholds from tools/coverage-thresholds.json
	@command -v jq >/dev/null 2>&1 || { echo "jq is required for coverage-check-all"; exit 1; }
	@for mod in $(MODULES); do \
		key=$${mod#./}; \
		file="$$mod/coverage.out"; \
		if [ ! -s "$$file" ]; then \
			echo "==> Coverage $$key: no coverage.out, skipping"; \
			continue; \
		fi; \
		threshold=$$(jq -r --arg k "$$key" '.overrides[$$k] // .default' tools/coverage-thresholds.json); \
		cov=$$(cd "$$mod" && go tool cover -func=coverage.out | awk '/^total/{gsub("%","",$$3); print $$3}'); \
		if [ -z "$$cov" ]; then \
			echo "==> Coverage $$key: no executable statements, skipping"; \
			continue; \
		fi; \
		if [ "$$cov" = "0.0" ]; then \
			cov_lines=$$(awk '!/^mode:/ { n++ } END { print n + 0 }' "$$file"); \
			if [ "$$cov_lines" -eq 0 ]; then \
				echo "==> Coverage $$key: no executable statements, skipping"; \
				continue; \
			fi; \
		fi; \
		echo "==> Coverage $$key: $$cov% (threshold $$threshold%)"; \
		if awk -v c="$$cov" -v t="$$threshold" 'BEGIN { exit !(c+0 < t+0) }'; then \
			echo "coverage failure: $$key $$cov% < $$threshold%"; \
			exit 1; \
		fi; \
	done

cover-all: test-all ## Generate coverage.html per module
	@for mod in $(MODULES); do \
		(cd $$mod && go tool cover -html=coverage.out -o coverage.html) || exit 1; \
	done

lint-all: ## golangci-lint run, all modules
	@bash tools/golangci-modules.sh --all

vet-all: ## go vet, all modules
	@for mod in $(MODULES); do \
		echo "==> Vetting $$mod"; \
		(cd $$mod && go vet ./...) || exit 1; \
	done

vuln-all: ## govulncheck, all modules
	@for mod in $(MODULES); do \
		echo "==> govulncheck $$mod"; \
		(cd $$mod && govulncheck ./...) || exit 1; \
	done

gosec-all: ## gosec, all modules
	@for mod in $(MODULES); do \
		echo "==> gosec $$mod"; \
		(cd $$mod && gosec -quiet -exclude-generated ./...) || exit 1; \
	done

tidy-all: ## go mod tidy, all modules
	@for mod in $(MODULES); do \
		echo "==> Tidying $$mod"; \
		(cd $$mod && go mod tidy) || exit 1; \
	done

fmt-all: ## gofumpt + gci, all modules
	@for mod in $(MODULES); do \
		echo "==> Formatting $$mod"; \
		(cd $$mod && gofumpt -w . && gci write --skip-generated -s standard -s default -s 'prefix(github.com/plurano/goenvoy)' .) || exit 1; \
	done

golines-all: ## golines -m 120, all modules (opt-in, not a CI gate)
	@for mod in $(MODULES); do \
		echo "==> golines $$mod"; \
		(cd $$mod && golines -m 120 -w .) || exit 1; \
	done

build-all: ## go build, all modules
	@for mod in $(MODULES); do \
		echo "==> Building $$mod"; \
		(cd $$mod && go build ./...) || exit 1; \
	done

clean-all: ## Remove coverage artefacts
	@for mod in $(MODULES); do \
		rm -f $$mod/coverage.out $$mod/coverage.html; \
	done

ci-all: lint-all vet-all gosec-all vuln-all test-all coverage-check-all build-all ## Full local CI - matches GitHub Actions gates

tools-install: golangci-lint-install ## Install pinned local tools used by CI and release checks
	# gofumpt, gci, golines, gosec, govulncheck, apidiff: pinned in tools/go/go.mod (x/tools floor for Go 1.27.2 export data)
	cd tools/go && go install tool

golangci-lint-install: ## Install the pinned golangci-lint
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

upstream-specs: ## Upstream OpenAPI spec pins: planted cases, then every pinned file against its sha256
	cd tools/go && go vet ./upstreamspec/ && go test -count=1 ./upstreamspec/
	cd tools/go && go run ./upstreamspec check -manifest ../../upstream/specs.yaml
	cd tools/go && go run ./upstreamspec endpoints -manifest ../../upstream/specs.yaml -root ../..

.PHONY: tools-tidy-check
tools-tidy-check: ## tools/go go.mod and go.sum match go mod tidy: planted cases, then tools/go (a dependency bump that leaves the imports behind fails here)
	bash tools/tools-tidy_test.sh
	bash tools/tools-tidy.sh tools/go

.PHONY: examples-check
examples-check: ## Godoc examples have a playable form on pkg.go.dev: planted cases, then every _test.go file
	cd tools/go && go vet ./examplecheck/ && go test -count=1 ./examplecheck/
	cd tools/go && go run ./examplecheck -root ../..

.PHONY: os-neutral-check
os-neutral-check: ## Go files build the same on Linux, macOS and Windows, so Linux-only lint covers them: planted cases, then every tracked Go file
	cd tools/go && go vet ./osneutral/ && go test -count=1 ./osneutral/
	cd tools/go && go run ./osneutral -root ../..

.PHONY: subtest-names-check
subtest-names-check: ## Subtest names do not repeat within tables or sibling Run calls: planted cases, then every tracked Go test file
	cd tools/go && go vet ./subtestnames/ && go test -count=1 ./subtestnames/
	cd tools/go && go run ./subtestnames -root ../..

.PHONY: absence-tests-check
absence-tests-check: ## Absence checks in Go tests also assert expected content or non-emptiness: planted cases, then every tracked Go test file
	cd tools/go && go vet ./absenceonly/ && go test -count=1 ./absenceonly/
	cd tools/go && go run ./absenceonly -root ../..

.PHONY: guide-refs-check
guide-refs-check: ## Markdown names tracked upstream pages and Makefile targets, and agent guides mark readonly ledger duties and link the nearest guide: planted cases, then tracked Markdown files
	bash tools/bootstrap-service-agents_test.sh
	cd tools/go && go vet ./guiderefs/ && go test -count=1 ./guiderefs/
	cd tools/go && go run ./guiderefs -root ../..

.PHONY: doc-links-check
doc-links-check: ## Relative links in tracked Markdown lead to tracked files: planted cases, then every tracked file (needs Node.js and npm)
	node --test --test-reporter=dot tools/doc-links.test.mjs
	node tools/doc-links.mjs

gowork-probe: ## Print the effective Go workspace
	@go env GOWORK

gowork-off-check: ## Local go.work cannot change Makefile builds: planted cases, then the Makefile gate
	bash tools/gowork-off_test.sh

lint-exceptions: ## Check lint exceptions and list repository exceptions expiring within 14 days
# Why: Run the listing even when the check fails so the job summary still shows what is due, then exit with the check's status.
	cd tools/go && { \
		check_status=0; \
		go vet ./lintexceptions/... && go test -count=1 ./lintexceptions/... || check_status=$$?; \
		go run ./lintexceptions/expiring -root ../.. && exit "$$check_status"; \
	}

lint-exceptions-gen: ## Regenerate the dated complexity exceptions from a measured lint run (#141)
	bash tools/lint-exceptions.sh

hooks-test: ## Claude Code edit guard and pre-commit docstring range: planted cases
	bash .claude/hooks/guard-go-edit_test.sh
	bash tools/docstrings-range_test.sh
	bash tools/commit-message-hook_test.sh

.PHONY: badges-check
badges-check: ## README workflow badges point at existing workflows: planted cases, then the repository
	bash tools/readme-badges_test.sh

.PHONY: workflow-ready-check
workflow-ready-check: ## Workflows with pull_request trigger have ready_for_review: planted cases, then the repository
	bash tools/workflow-ready_test.sh

.PHONY: required-triggers-check
required-triggers-check: ## Required status checks run on merge groups and on pull requests into every ruleset branch: planted cases, then the repository
	cd tools/go && go vet ./requiredtriggers/ && go test -count=1 ./requiredtriggers/
	cd tools/go && go run ./requiredtriggers -root ../..

.PHONY: semgrep-local
# Why: without --strict and --timeout a file that runs into the time limit is skipped and the scan passes.
# Why: without --max-target-bytes 0 a file over 1 MB is skipped and the scan passes.
# Semgrep 1.180 reads 12 test files only partly and fails here; 1.183 reads them whole.
semgrep-local: ## Repository Semgrep rules: planted fixtures, then the tree (registry packs run in CI)
	@command -v semgrep >/dev/null 2>&1 || { echo "semgrep is required for semgrep-local"; exit 1; }
	semgrep --test --metrics=off tools/semgrep/
	semgrep scan --strict --timeout 60 --max-target-bytes 0 --config tools/semgrep/ --exclude tools/semgrep --error --metrics=off --disable-version-check .

.PHONY: osv-scan
osv-scan: ## OSV scan of every tracked go.mod, all severities (needs osv-scanner at OSV_SCANNER_VERSION from tools/tool-versions.env; CI runs it before merge)
	bash tools/osv-scan.sh

.PHONY: release-config-check
release-config-check: ## Release-please config matches its generator and carries the PR template headings: planted cases, then the repository
	bash tools/release-config_test.sh

.PHONY: pr-body-check
pr-body-check: ## PR body checker: planted Renovate-shaped and incomplete bodies fail, a filled template passes
	bash tools/pr-body_test.sh
	bash tools/pr-text_test.sh

.PHONY: pr-template-check
pr-template-check: ## PR template module boxes match the top-level module directories: planted cases, then the repository
	bash tools/pr-template-modules_test.sh

.PHONY: release-scripts-check
release-scripts-check: ## Release manifest, tagging, notes, publishing and tool pin scripts: planted cases, then the manifest
	bash tools/semver-sort_test.sh
	bash tools/module-tag_test.sh
	bash tools/testlib_test.sh
	bash tools/pin-literals_test.sh
	bash tools/tool-pin_test.sh
	bash tools/tool-pins_test.sh
	bash tools/privileged-write_test.sh
	bash tools/readme-module-count_test.sh
	bash tools/release-manifest_test.sh
	bash tools/release-manifest.sh check
	bash tools/release-tag_test.sh
	bash tools/release-notes_test.sh
	bash tools/release-package_test.sh
	bash tools/release-publish_test.sh

.PHONY: module-scripts-check
module-scripts-check: ## Module discovery, per-module lint scripts, and test-comment claims: planted cases, then the repository
	bash tools/test-claim-calls_test.sh
	bash tools/test-claim-calls.sh
	bash tools/module-dirs_test.sh
	bash tools/golangci-modules_test.sh
	bash tools/redact-parity_test.sh
	bash tools/redact-parity.sh

.PHONY: git-env-check
git-env-check: ## Shell tests leave an exported Git repository untouched: planted cases, then every tracked shell test
	bash tools/test-git-env_test.sh
	bash tools/test-git-env.sh

# Why: BASE defaults to origin/main; CI passes the pull request's target branch or the merge group's base commit.
.PHONY: wrapcheck-new
wrapcheck-new: ## Errors returned unwrapped on Go lines changed since BASE: planted cases, then the branch
	cd tools/go && go vet ./genericwrap/ ./internal/gitout/ && go test -count=1 ./genericwrap/ ./internal/gitout/
	bash tools/wrapcheck-new_test.sh
	bash tools/wrapcheck-new.sh "$${BASE:-origin/main}"

doc: ## Local godoc server at :6060
	@echo "Starting godoc server at http://localhost:6060"
	@godoc -http=:6060

# Why: verify-all runs docs-site-check, which skips by name when Docker is unavailable.
.PHONY: docs-site
docs-site: ## Strict mkdocs build of the docs site in the pinned image
	bash scripts/ci/mkdocs-build-policy_test.sh
	bash scripts/ci/docker-hub-mirror_test.sh
	bash scripts/ci/mkdocs-build.sh

.PHONY: docs-site-check
docs-site-check: ## Strict MkDocs build when Docker answers (named skip otherwise): planted cases, then the repository
	bash tools/docs-site-check_test.sh
	bash tools/docs-site-check.sh

.PHONY: codeql-check
codeql-check: ## Request URLs and credentials in errors, with CodeQL (named skip without its CLI): planted cases, then the tree
	bash tools/codeql.sh test
	@sarif=$$(mktemp) && trap 'rm -f "$$sarif"' EXIT && bash tools/codeql.sh scan "$$sarif"

# Praetor declared verification; existing project recipes remain unchanged.
# Praetor ships one binary under two names; resolve whichever is installed.
PRAETORCTL ?= $(shell command -v praetorctl 2>/dev/null || command -v standardsctl 2>/dev/null || echo praetorctl)
.PHONY: verify-all
verify-all:
	@$(PRAETORCTL) compile-context --verify
	@$(PRAETORCTL) caveman check --configured-sources
	@$(PRAETORCTL) audit
	@$(MAKE) --no-print-directory hooks-test
	@$(MAKE) --no-print-directory badges-check
	@$(MAKE) --no-print-directory workflow-ready-check
	@$(MAKE) --no-print-directory required-triggers-check
	@$(MAKE) --no-print-directory semgrep-local
	@$(MAKE) --no-print-directory release-config-check
	@$(MAKE) --no-print-directory pr-body-check
	@$(MAKE) --no-print-directory pr-template-check
	@$(MAKE) --no-print-directory release-scripts-check
	@$(MAKE) --no-print-directory tools-tidy-check
	@$(MAKE) --no-print-directory examples-check
	@$(MAKE) --no-print-directory os-neutral-check
	@$(MAKE) --no-print-directory subtest-names-check
	@$(MAKE) --no-print-directory absence-tests-check
	@$(MAKE) --no-print-directory guide-refs-check
	@$(MAKE) --no-print-directory doc-links-check
	@$(MAKE) --no-print-directory gowork-off-check
	@$(MAKE) --no-print-directory module-scripts-check
	@$(MAKE) --no-print-directory git-env-check
	@$(MAKE) --no-print-directory wrapcheck-new
	@$(MAKE) --no-print-directory docs-site-check
	@$(MAKE) --no-print-directory codeql-check
	@$(MAKE) --no-print-directory ci-all

compile-context:
	@$(PRAETORCTL) compile-context

audit:
	@$(PRAETORCTL) audit

# BEGIN praetor documentation gate
.PHONY: docs-lint docs-figures
verify-all: docs-lint docs-figures
docs-lint:
	@node tools/markdownlint/verify.mjs
docs-figures:
	@node tools/figures/build.mjs check
	@node tools/figures/build.mjs sources
# END praetor documentation gate
