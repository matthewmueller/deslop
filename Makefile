DIST_VERSION := v$(shell awk '/^\# [0-9]+\.[0-9]+\.[0-9]+/ {print $$2; exit}' Changelog.md)
DIST_GOFLAGS := --trimpath --ldflags="-s -w -X main.version=$(DIST_VERSION)"

build-dist: VERSION := $(DIST_VERSION)
build-dist: GOFLAGS := $(DIST_GOFLAGS)
build-dist:
	@ rm -rf dist
	@ mkdir -p dist

	@ echo "==> building linux arm64 ($(VERSION))"
	@ GOARCH=arm64 GOOS=linux go build -o dist/deslop_$(VERSION)_linux_arm64/deslop $(GOFLAGS) .
	@ cp *.md dist/deslop_$(VERSION)_linux_arm64
	@ tar -C dist/deslop_$(VERSION)_linux_arm64 -czf dist/deslop_$(VERSION)_linux_arm64.tar.gz deslop Readme.md Changelog.md
	@ rm -r dist/deslop_$(VERSION)_linux_arm64

	@ echo "==> building linux amd64 ($(VERSION))"
	@ GOARCH=amd64 GOOS=linux go build -o dist/deslop_$(VERSION)_linux_amd64/deslop $(GOFLAGS) .
	@ cp *.md dist/deslop_$(VERSION)_linux_amd64
	@ tar -C dist/deslop_$(VERSION)_linux_amd64 -czf dist/deslop_$(VERSION)_linux_amd64.tar.gz deslop Readme.md Changelog.md
	@ rm -r dist/deslop_$(VERSION)_linux_amd64

	@ echo "==> building darwin arm64 ($(VERSION))"
	@ GOARCH=arm64 GOOS=darwin go build -o dist/deslop_$(VERSION)_darwin_arm64/deslop $(GOFLAGS) .
	@ cp *.md dist/deslop_$(VERSION)_darwin_arm64
	@ tar -C dist/deslop_$(VERSION)_darwin_arm64 -czf dist/deslop_$(VERSION)_darwin_arm64.tar.gz deslop Readme.md Changelog.md
	@ rm -r dist/deslop_$(VERSION)_darwin_arm64

	@ echo "==> building darwin amd64 ($(VERSION))"
	@ GOARCH=amd64 GOOS=darwin go build -o dist/deslop_$(VERSION)_darwin_amd64/deslop $(GOFLAGS) .
	@ cp *.md dist/deslop_$(VERSION)_darwin_amd64
	@ tar -C dist/deslop_$(VERSION)_darwin_amd64 -czf dist/deslop_$(VERSION)_darwin_amd64.tar.gz deslop Readme.md Changelog.md
	@ rm -r dist/deslop_$(VERSION)_darwin_amd64

	@ sha256sum dist/*.tar.gz > dist/deslop_$(VERSION)_checksums.txt

test:
	@ go vet ./...
	@ go run honnef.co/go/tools/cmd/staticcheck@latest ./...
	@ go run golang.org/x/tools/go/analysis/passes/modernize/cmd/modernize@latest -fix -test ./...
	@ go test -race ./...
	@ go run . ./...

precommit: test

release: VERSION := $(DIST_VERSION)
release: test build-dist
	@ go mod tidy
	@ test -n "$(VERSION)" || (echo "Unable to read the version." && false)
	@ test -z "`git tag -l $(VERSION)`" || (echo "Aborting because the $(VERSION) tag already exists." && false)
	@ test -z "`git status --porcelain | grep -vE '^ ?M Changelog\.md$$'`" || (echo "Aborting from uncommitted changes." && false)
	@ test -n "`git status --porcelain Changelog.md`" || (echo "Changelog.md must have changes" && false)
	@ git commit -am "Release $(VERSION)"
	@ git tag "$(VERSION)"
	@ git push origin main "$(VERSION)"
	@ GH_HOST=github.com go run github.com/cli/cli/v2/cmd/gh@latest release create --generate-notes "$(VERSION)" dist/*.tar.gz dist/*.txt
	@ # Republish the new release in the public matthewmueller/bins snapshot
	@ GH_HOST=github.com curl -fsSL https://raw.githubusercontent.com/matthewmueller/bins/main/release.sh | GH_HOST=github.com sh
	@ $(MAKE) install

install:
	@ go install --ldflags="-X main.version=$(DIST_VERSION)" .
