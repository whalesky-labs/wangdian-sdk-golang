SDK_SOURCE ?= .upstream
LEGACY_PHP ?= ../wangdian-sdk-php
SYNC = python3 scripts/sync_sources.py --source "$(SDK_SOURCE)" --legacy "$(LEGACY_PHP)"

.PHONY: generate sync check-sources check-generated check test example check-install changelog-check changelog-sync release-notes

generate:
	go generate .

sync:
	$(SYNC)

check-sources:
	$(SYNC) --check

check-generated:
	go run ./cmd/sdkgen -check

check:
	go mod tidy -diff
	@unformatted=$$(find . -type d -name '.*' ! -name . -prune -o -type f -name '*.go' -exec gofmt -l {} +) || exit 1; \
	if [ -n "$$unformatted" ]; then echo "$$unformatted"; exit 1; fi
	go build -mod=readonly ./...
	go vet ./...
	$(MAKE) test

test:
	go test -race -count=1 ./...

example:
	go run ./examples/quickstart
	go run ./examples/order

check-install:
	bash scripts/check_install.sh local

changelog-check:
	@python3 scripts/release_changelog.py staged

changelog-sync:
	@python3 scripts/release_changelog.py sync

release-notes:
	@python3 scripts/release_changelog.py notes --tag "$$TAG"
