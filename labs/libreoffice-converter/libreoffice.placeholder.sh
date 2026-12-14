#!/bin/sh
# Downloads the LibreOffice deb bundle of The Document Foundation for one architecture into
# ./libreoffice/DEBS and checks it against the sha256 below. The pinned version comes from the
# download archive: the "stable" directory only keeps the newest releases.
# Usage: libreoffice.placeholder.sh [amd64|arm64] (default amd64)
# To bump: set LO_VERSION and both checksums (the .sha256 file next to each tarball in the archive).
set -ex
LO_VERSION=26.8.3.1
SHA256_AMD64=e7cd3538e85818ff9dd9bb65386769fde927011242aace5a144989f4000dcabf
SHA256_ARM64=378a0766e4a815a5a96fb7473f346d072e23e3cc28606bdc8cd6f834cfaa14db

ARCH="${1:-amd64}"
case "$ARCH" in
  amd64) DIR=x86_64; FILE="LibreOffice_${LO_VERSION}_Linux_x86-64_deb.tar.gz"; SHA256="$SHA256_AMD64" ;;
  arm64) DIR=aarch64; FILE="LibreOffice_${LO_VERSION}_Linux_aarch64_deb.tar.gz"; SHA256="$SHA256_ARM64" ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

URL="https://downloadarchive.documentfoundation.org/libreoffice/old/${LO_VERSION}/deb/${DIR}/${FILE}"

# The output folder appears only once the checksum matched
OUT="$PWD/libreoffice"
TMP="$OUT.tmp"
rm -rf "$OUT" "$TMP"
trap 'rm -rf "$TMP"' EXIT
mkdir "$TMP"
cd "$TMP"
curl -fsSL --retry 5 --retry-delay 10 --retry-all-errors -o "$FILE" "$URL"
echo "$SHA256  $FILE" | sha256sum -c -
tar -xzf "$FILE" --strip-components 1
rm "$FILE"
echo "$LO_VERSION" > RELEASE
cd ..
mv "$TMP" "$OUT"
