#!/usr/bin/env bash
set -euo pipefail

version=0.154.5
asset="hugo_${version}_linux-amd64.tar.gz"
checksum=99b2f2f3db3e65bbbdb5840bc5158e271975b17d152904bb750ebae3c2a2aecc
tools_dir="$(mktemp -d)"
trap 'rm -rf "$tools_dir"' EXIT

curl --fail --silent --show-error --location --retry 3 \
  "https://github.com/gohugoio/hugo/releases/download/v${version}/${asset}" \
  --output "$tools_dir/$asset"
printf '%s  %s\n' "$checksum" "$tools_dir/$asset" | sha256sum --check
tar -xzf "$tools_dir/$asset" -C "$tools_dir" hugo
if [[ "${1:-}" == test ]]; then
  PATH="$tools_dir:$PATH" go test -count=1 ./...
else
  "$tools_dir/hugo" --minify --panicOnWarning
fi
