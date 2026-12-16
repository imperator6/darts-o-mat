# Builds the apps of darts-o-cam and generates the code. Everything else works with the go command alone (go run,
# go test), see README.md.

# All apps; the macOS app only on macOS.
.PHONY: apps
apps: linux windows $(if $(filter Darwin,$(shell uname -s)),macapp)

# darts-o-cam.app in the project's directory (macOS only, see tools/macapp). Version like for linux.
.PHONY: macapp
macapp:
	go -C tools run ./macapp $(if $(VERSION),-version $(VERSION))

# The Linux packages of darts-o-cam and of the server for amd64 and arm64 in dist/: .deb,
# .rpm and .tar.gz each (see tools/linuxpkg). The version comes from
# the latest vX.Y.Z tag; set one with VERSION=1.2.3.
.PHONY: linux 
linux:
	go -C tools run ./linuxpkg $(if $(VERSION),-version $(VERSION))

# A .zip with darts-o-cam.exe for amd64 and arm64 in dist/ (see tools/winpkg). Version like for linux.
.PHONY: windows
windows:
	go -C tools run ./winpkg $(if $(VERSION),-version $(VERSION))

# The project page (site/) with the fonts and icons of the app in dist/site, ready to be
# published as GitHub Pages (.github/workflows/pages.yml) or opened with a local server.
.PHONY: site
site:
	rm -rf dist/site
	mkdir -p dist/site/assets
	cp -R site/. dist/site/
	cp internal/common/static/*.woff2 internal/common/static/favicon.svg internal/common/static/apple-touch-icon.png internal/common/static/*-OFL.txt dist/site/assets/

# The generated code: the templ views of the server and of darts-o-cam, then the CSS
# (internal/common/static, built from the classes the views use).
.PHONY: generate
generate:
	go tool templ generate
	go generate ./internal/common/...

# Generate SQL and update the schema snapshot for both database dialects.
.PHONY: migrations
migrations: export MIGRATION_NAME = $(NAME)
migrations:
	@test -n "$$MIGRATION_NAME" || { echo "Usage: make migrations NAME=describe_change"; exit 2; }
	go run ./internal/server/store/cmd/migrations sqlite diff "$$MIGRATION_NAME"
	go run ./internal/server/store/cmd/migrations postgres diff "$$MIGRATION_NAME"

# go mod tidy in both modules (needs the network).
.PHONY: tidy
tidy:
	go mod tidy
	go -C tools mod tidy

.PHONY: clean
clean:
	rm -rf darts-o-cam.app dist
