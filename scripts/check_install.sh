#!/usr/bin/env bash
# Run the public quickstart as a consumer outside the SDK module.
set -euo pipefail

export GOWORK=off
module=$(go list -m)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
sdk=$PWD
cp examples/quickstart/main.go "$tmp/"
cd "$tmp"
go mod init example.com/check-release

case "$1" in
  local)
    export GOPROXY=off
    version=v0.0.0
    go mod edit -replace "$module=$sdk"
    go mod edit -require "$module@$version"
    ;;
  published)
    export GOPROXY=https://proxy.golang.org
    version=$2
    for delay in 0 10 20 40 60; do
      sleep "$delay"
      if go get "$module@$version"; then
        break
      fi
    done
    ;;
  *)
    echo 'Expected local or published <tag>' >&2
    exit 2
    ;;
esac

installed=$(go list -m -f '{{.Version}}' "$module")
if [[ "$installed" != "$version" ]]; then
  echo "Expected $module@$version, installed $installed" >&2
  exit 1
fi
output=$(go run -mod=readonly .)
echo "$output"
[[ "$output" == 'S001 演示店铺' ]]
