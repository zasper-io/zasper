#!/bin/sh
# Builds one installer for both Mac chips: zasper-webapp-<version>-darwin-universal.pkg. It installs the
# zasper binary to /usr/local/zasper and links /usr/local/bin/zasper to it. A bare binary opened from Finder after a download is refused by
# Gatekeeper even when it is notarized, and a binary cannot carry its notarization ticket; a stapled
# .pkg can, so it installs offline too.
#
#   VERSION=2.3.2 scripts/macos-pkg.sh <darwin-arm64 binary> <darwin-amd64 binary> <out dir>
#
# Signing needs, as in the release job: MACOS_SIGN_P12 and MACOS_SIGN_PASSWORD (Developer ID
# Application), MACOS_INSTALLER_P12 and MACOS_INSTALLER_PASSWORD (Developer ID Installer), and
# MACOS_NOTARY_KEY, MACOS_NOTARY_KEY_ID and MACOS_NOTARY_ISSUER_ID (an App Store Connect API key). The
# certificates are base64 .p12 files. UNSIGNED=1 builds an unsigned package, for trying the script out.
set -eu

arm64="$1"
amd64="$2"
out="$3"
: "${VERSION:?set VERSION, the version without its v}"

work="$(mktemp -d)"
keychain="$work/signing.keychain-db"
cleanup() {
	security delete-keychain "$keychain" 2>/dev/null || true
	rm -rf "$work"
}
trap cleanup EXIT

# The payload is /usr/local/zasper alone. The installer gives folders already on disk the payload's
# permissions, and on an Intel Mac Homebrew owns /usr/local/bin, so the link is made by postinstall.
root="$work/root"
scripts="$work/scripts"
mkdir -p "$root" "$scripts" "$out"
chmod 755 "$root"
# lipo invalidates the two signatures, so the universal binary is signed again below.
lipo -create "$arm64" "$amd64" -output "$root/zasper"
chmod 755 "$root/zasper"
cat > "$scripts/postinstall" <<'SH'
#!/bin/sh
mkdir -p /usr/local/bin
ln -sf /usr/local/zasper/zasper /usr/local/bin/zasper
SH
chmod 755 "$scripts/postinstall"

# Extended attributes would reach the payload as ._ files.
export COPYFILE_DISABLE=1
build() {
	xattr -cr "$root"
	pkgbuild --root "$root" --scripts "$scripts" --identifier io.zasper.zasper --version "$VERSION" \
		--install-location /usr/local/zasper "$1"
	# com.apple.provenance cannot be cleared, and pkgbuild packs it as ._zasper.
	if pkgutil --payload-files "$1" | grep -q '/\._'; then
		echo "The payload has ._ files from extended attributes that could not be cleared:" >&2
		pkgutil --payload-files "$1" >&2
		exit 1
	fi
}

name="zasper-webapp-$VERSION-darwin-universal.pkg"
pkg="$out/$name"

if [ "${UNSIGNED:-}" = 1 ]; then
	build "$pkg"
	echo "Built $pkg, unsigned"
	exit 0
fi

: "${MACOS_SIGN_P12:?}" "${MACOS_SIGN_PASSWORD:?}" "${MACOS_INSTALLER_P12:?}" "${MACOS_INSTALLER_PASSWORD:?}"
: "${MACOS_NOTARY_KEY:?}" "${MACOS_NOTARY_KEY_ID:?}" "${MACOS_NOTARY_ISSUER_ID:?}"

# A keychain of its own, so nothing is left in the runner's login keychain and the identities found
# are only these two.
password="$(openssl rand -hex 16)"
security create-keychain -p "$password" "$keychain"
security set-keychain-settings -lut 3600 "$keychain"
security unlock-keychain -p "$password" "$keychain"
printf '%s' "$MACOS_SIGN_P12" | base64 -d > "$work/application.p12"
printf '%s' "$MACOS_INSTALLER_P12" | base64 -d > "$work/installer.p12"
security import "$work/application.p12" -k "$keychain" -P "$MACOS_SIGN_PASSWORD" -T /usr/bin/codesign
security import "$work/installer.p12" -k "$keychain" -P "$MACOS_INSTALLER_PASSWORD" -T /usr/bin/productsign
security set-key-partition-list -S apple-tool:,apple: -s -k "$password" "$keychain" > /dev/null
security list-keychains -d user -s "$keychain" $(security list-keychains -d user | tr -d '"')

identity() {
	security find-identity -v "$keychain" | awk -v kind="$1" 'index($0, kind) { print $2; exit }'
}
application="$(identity 'Developer ID Application')"
installer="$(identity 'Developer ID Installer')"
[ -n "$application" ] || { echo "No Developer ID Application identity in MACOS_SIGN_P12" >&2; exit 1; }
[ -n "$installer" ] || { echo "No Developer ID Installer identity in MACOS_INSTALLER_P12" >&2; exit 1; }

# The same hardened runtime and entitlements GoReleaser signs the single-chip binaries with.
codesign --force --timestamp --options runtime \
	--entitlements "$(dirname "$0")/../resources/entitlements.mac.plist" \
	--keychain "$keychain" --sign "$application" "$root/zasper"
codesign --verify --strict "$root/zasper"

build "$work/unsigned.pkg"
productsign --timestamp --keychain "$keychain" --sign "$installer" "$work/unsigned.pkg" "$pkg"

# The key as the release job already holds it: a .p8 file, or that file base64-encoded.
case "$MACOS_NOTARY_KEY" in
-----BEGIN*) printf '%s\n' "$MACOS_NOTARY_KEY" > "$work/notary.p8" ;;
*) printf '%s' "$MACOS_NOTARY_KEY" | base64 -d > "$work/notary.p8" ;;
esac
result="$(xcrun notarytool submit "$pkg" --key "$work/notary.p8" --key-id "$MACOS_NOTARY_KEY_ID" \
	--issuer "$MACOS_NOTARY_ISSUER_ID" --wait --timeout 30m --output-format json)"
echo "$result"
id="$(printf '%s' "$result" | plutil -extract id raw -o - -)"
status="$(printf '%s' "$result" | plutil -extract status raw -o - -)"
if [ "$status" != Accepted ]; then
	xcrun notarytool log "$id" --key "$work/notary.p8" --key-id "$MACOS_NOTARY_KEY_ID" \
		--issuer "$MACOS_NOTARY_ISSUER_ID" >&2 || true
	echo "Notarization ended $status" >&2
	exit 1
fi

xcrun stapler staple "$pkg"
xcrun stapler validate "$pkg"
spctl --assess --type install -vv "$pkg"
echo "Built $pkg"
