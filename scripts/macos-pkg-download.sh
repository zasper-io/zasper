#!/bin/sh
# Downloads a release's two macOS binaries into <dir>/arm64 and <dir>/amd64, checked against the
# release's checksums, and leaves the checksums file in <dir>.
#
#   scripts/macos-pkg-download.sh v2.3.2 <dir>
set -eu

tag="$1"
dir="$2"
version="${tag#v}"
sums="zasper_${version}_checksums.txt"

mkdir -p "$dir/arm64" "$dir/amd64"
cd "$dir"
# Named, since the download folder is not a checkout gh could read the repository from.
gh release download "$tag" -R "${GITHUB_REPOSITORY:-zasper-io/zasper}" --clobber \
	-p "zasper-webapp-$version-darwin-*.tar.gz" -p "$sums"
grep -E "  zasper-webapp-$version-darwin-(arm64|amd64)\.tar\.gz\$" "$sums" | shasum -a 256 -c -
tar -xzf "zasper-webapp-$version-darwin-arm64.tar.gz" -C arm64 zasper
tar -xzf "zasper-webapp-$version-darwin-amd64.tar.gz" -C amd64 zasper
