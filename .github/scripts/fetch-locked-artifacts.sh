#!/usr/bin/env bash
# Fetch the artifacts both capture locks name into a content store, and check
# each against its locked sha256. Prints the store's path.
#
# A lock names its artifact by a URL, or by an image layer:
# <registry>/<repository>@<index>?platform=..&manifest=..&layer=<digest>.
# A layer is a blob the registry serves by digest to an anonymous pull token,
# the way cmd/schema-capture reads it.
#
# Usage: fetch-locked-artifacts.sh <store directory>
set -euo pipefail
store="$1"
mkdir -p "$store/sha256"
for lock in schemas/capture.lock.json schemas/floor.lock.json; do
  location=$(jq -er '.source.location' "$lock")
  sha=$(jq -er '.source.sha256' "$lock")
  out="$store/sha256/$sha"
  if [ -f "$out" ] && echo "$sha  $out" | sha256sum --check --status -; then
    continue
  fi
  case "$location" in
    https://*)
      curl --fail --location --silent --show-error --output "$out" "$location"
      ;;
    *'&layer='* | *'?layer='*)
      image=${location%%\?*}
      name=${image%@*}
      registry=${name%%/*}
      repository=${name#*/}
      layer=$(printf '%s' "$location" | sed -nE 's/.*[?&]layer=([^&]+).*/\1/p')
      if [ "$layer" != "sha256:$sha" ]; then
        echo "$lock names layer $layer but sha256 $sha" >&2
        exit 1
      fi
      token=$(curl --fail --silent --show-error \
        "https://$registry/token?scope=repository:$repository:pull" | jq -er .token)
      curl --fail --location --silent --show-error --output "$out" \
        --header "Authorization: Bearer $token" \
        "https://$registry/v2/$repository/blobs/$layer"
      ;;
    *)
      echo "$lock: unrecognised source location: $location" >&2
      exit 1
      ;;
  esac
  echo "$sha  $out" | sha256sum --check -
done
