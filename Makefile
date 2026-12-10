# Quality gates of the project. Decisions: specs/001-instance-manager/research.md (R19).
GO ?= go
GOFMT ?= gofmt
GOLANGCI_LINT ?= golangci-lint
GOVULNCHECK ?= govulncheck
DOCKER ?= docker

# The scanner runs in a container. On Linux it shares the host network, so localhost is the
# computer; Docker Desktop on macOS runs containers in a VM, where the computer is
# host.docker.internal (specs/036-macos-support/research.md, R12).
ifeq ($(shell uname -s),Darwin)
SONAR_HOST_URL ?= http://host.docker.internal:9000
SONAR_DOCKER_NETWORK :=
else
SONAR_HOST_URL ?= http://localhost:9000
SONAR_DOCKER_NETWORK := --network host
endif
# Pinned by digest so every analysis runs the same scanner (tag 12.5.0.4351_8.5.0).
SONAR_SCANNER_IMAGE ?= sonarsource/sonar-scanner-cli:12.5.0.4351_8.5.0@sha256:8bb84373f00346f9a579adb7ccb2999f8cd050ab7167fa9ae08a16069de03c84

# Oldest supported Lima release and newest validated one. Integration tests
# always run against both.
LIMA_TEST_VERSIONS ?= 2.0.0 2.3.0

# Directories with Go code; gofmt must not scan temporary files outside them.
GO_DIRS := $(wildcard cmd internal)

# Packages without Fyne must stay buildable on macOS and Windows (constitution VII).
PORTABLE_DIRS := $(wildcard $(addprefix internal/,lima environment inventory platform applog singleinstance buildinfo))
PORTABLE_PKGS := $(addprefix ./,$(addsuffix /...,$(PORTABLE_DIRS)))

VERSION ?= dev

.PHONY: install-icon uninstall-icon build package-appimage validate-appimage package-macos-app validate-macos-app package-macos-dmg validate-macos-dmg check fmt-check vet vet-portable lint test test-integration vuln sonar sonar-reports verify

check: fmt-check vet vet-portable lint test test-integration vuln

fmt-check:
# Without arguments gofmt would read standard input and hang.
ifneq ($(GO_DIRS),)
	@files="$$($(GOFMT) -l $(GO_DIRS))" || exit 1; \
	if [ -n "$$files" ]; then echo "Files need gofmt:"; echo "$$files"; exit 1; fi
endif

vet:
	$(GO) vet ./...

vet-portable:
ifneq ($(PORTABLE_PKGS),)
	GOOS=darwin $(GO) vet $(PORTABLE_PKGS)
	GOOS=windows $(GO) vet $(PORTABLE_PKGS)
endif

lint:
	$(GOLANGCI_LINT) run

# The interface tests run on one goroutine: their dispatcher calls the work at
# once. The race detector makes them about eight times slower and finds nothing
# there, so they run without it, except those that start real goroutines.
# Every other package keeps it. Decision: specs/018-network-management/research.md (R14).
UI_PKG := ./internal/ui
UI_RACE_TESTS := ^(TestNewWindowRunsInTheBackground|TestMonitoringCollectorsLifecycleRace)$$

test:
	$(GO) test -race -covermode=atomic -coverprofile=coverage-race.out $$($(GO) list ./... | grep -vx 'lima-desktop/internal/ui')
	$(GO) test -race -run '$(UI_RACE_TESTS)' $(UI_PKG)
	$(GO) test -covermode=atomic -coverprofile=coverage-ui.out $(UI_PKG)
	{ cat coverage-race.out; tail -n +2 coverage-ui.out; } > coverage.out
	rm -f coverage-race.out coverage-ui.out

# -count=1 disables the test cache, because the Lima binary is not a Go input.
test-integration:
	scripts/fetch-lima.sh $(LIMA_TEST_VERSIONS)
	@for version in $(LIMA_TEST_VERSIONS); do \
		echo "==> integration tests with Lima $$version"; \
		LIMACTL="$(CURDIR)/bin/lima/$$version/bin/limactl" LIMA_DESKTOP_IT_VERSION="$$version" \
			$(GO) test -race -count=1 -tags integration -run Integration ./... || exit 1; \
	done

vuln:
	$(GOVULNCHECK) ./...

sonar-reports: test
	$(GO) vet ./... 2> govet-report.out
	$(GOLANGCI_LINT) run --issues-exit-code=0 --output.checkstyle.path=golangci-lint-report.xml

# The token is passed through the environment so it never shows up in the command line.
sonar: sonar-reports
	@test -n "$$SONAR_TOKEN" || { echo "SONAR_TOKEN is not set"; exit 1; }
	$(DOCKER) run --rm $(SONAR_DOCKER_NETWORK) \
		-e SONAR_HOST_URL="$(SONAR_HOST_URL)" \
		-e SONAR_TOKEN \
		-v "$(CURDIR):/usr/src" \
		$(SONAR_SCANNER_IMAGE) -Dsonar.qualitygate.wait=true

# Full quality pipeline; must pass before merging into dev, stg or main.
verify:
	$(MAKE) check
	$(MAKE) sonar

# Optional: show the icon of the application in the window and the task bar, for
# the current user only (specs/002-visual-identity/contracts/desktop-integration.md).
install-icon:
	@sh scripts/desktop-integration.sh install

uninstall-icon:
	@sh scripts/desktop-integration.sh uninstall

build:
	@VERSION="$(VERSION)" bash scripts/build-release.sh dist/lima-desktop

package-appimage: build
	@VERSION="$(VERSION)" bash scripts/package-appimage.sh dist/lima-desktop dist

validate-appimage:
	@bash scripts/validate-appimage.sh "dist/lima-desktop_$(VERSION)_linux_amd64.AppImage" "$(VERSION)"

# The bundle is built on Apple Silicon, then optionally packaged as a DMG.
package-macos-app: build
	@VERSION="$(VERSION)" bash scripts/package-macos-app.sh dist/lima-desktop dist

validate-macos-app:
	@bash scripts/validate-macos-app.sh "dist/lima-desktop_$(VERSION)_darwin_arm64.app" "$(VERSION)"

package-macos-dmg: package-macos-app
	@VERSION="$(VERSION)" bash scripts/package-macos-dmg.sh "dist/lima-desktop_$(VERSION)_darwin_arm64.app" dist

validate-macos-dmg:
	@bash scripts/validate-macos-dmg.sh "dist/lima-desktop_$(VERSION)_darwin_arm64.dmg" "$(VERSION)"
