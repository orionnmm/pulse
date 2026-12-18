#!/bin/sh

set -eu

# ==================================================
# PULSE Installer
# Repository: https://github.com/orionnmm/pulse
# ==================================================

REPO="orionnmm/pulse"
BINARY_NAME="pulse"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

info() {
    printf '[INFO] %s\n' "$1"
}

error() {
    printf '[ERROR] %s\n' "$1" >&2
    exit 1
}

ACTION="install"
case "${1:-}" in
    "")
        ;;
    --upgrade|upgrade)
        ACTION="upgrade"
        ;;
    --help|-h)
        printf '%s\n' "Usage: sh install.sh [--upgrade]"
        printf '%s\n' "  --upgrade  Replace an existing PULSE installation with the latest release"
        exit 0
        ;;
    *)
        error "Unknown option: $1 (try --help)"
        ;;
esac

[ "$#" -le 1 ] || error "Too many arguments (try --help)"

# --------------------------------------------------
# 1. Check dependencies
# --------------------------------------------------

for cmd in curl tar awk grep tr uname install mktemp rm mkdir; do
    command -v "$cmd" >/dev/null 2>&1 ||
        error "Required command not found: $cmd"
done

# --------------------------------------------------
# 2. Detect operating system
# --------------------------------------------------

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"

case "$OS" in
    linux|darwin)
        ;;
    *)
        error "Unsupported operating system: $OS"
        ;;
esac

# --------------------------------------------------
# 3. Detect CPU architecture
# --------------------------------------------------

ARCH="$(uname -m)"

case "$ARCH" in
    x86_64|x86-64)
        ARCH="amd64"
        ;;
    aarch64|arm64)
        ARCH="arm64"
        ;;
    *)
        error "Unsupported CPU architecture: $ARCH"
        ;;
esac

info "Detected platform: ${OS}/${ARCH}"

# --------------------------------------------------
# 4. Resolve latest GitHub release
# --------------------------------------------------

LATEST_URL="https://github.com/${REPO}/releases/latest"

FINAL_URL="$(
    curl -fsSL -o /dev/null \
        -w '%{url_effective}' \
        "$LATEST_URL"
)" || error "Could not retrieve latest release"

VERSION="${FINAL_URL##*/}"

case "$VERSION" in
    v[0-9]*.[0-9]*.[0-9]*)
        ;;
    *)
        error "Invalid release version: $VERSION"
        ;;
esac

VERSION_NUMBER="${VERSION#v}"

info "Latest PULSE version: $VERSION"

# --------------------------------------------------
# 5. Construct release asset names
# --------------------------------------------------

ARCHIVE="${BINARY_NAME}_${VERSION_NUMBER}_${OS}_${ARCH}.tar.gz"

BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"

ARCHIVE_URL="${BASE_URL}/${ARCHIVE}"
CHECKSUM_URL="${BASE_URL}/checksums.txt"

# --------------------------------------------------
# 6. Create temporary directory
# --------------------------------------------------

TMP_DIR="$(mktemp -d)" ||
    error "Could not create temporary directory"

cleanup() {
    rm -rf "$TMP_DIR"
}

trap cleanup 0
trap 'exit 1' HUP INT TERM

# --------------------------------------------------
# 7. Download release assets
# --------------------------------------------------

info "Downloading PULSE archive..."

curl -fsSL "$ARCHIVE_URL" \
    -o "$TMP_DIR/$ARCHIVE" ||
    error "Failed to download $ARCHIVE"

info "Downloading checksums..."

curl -fsSL "$CHECKSUM_URL" \
    -o "$TMP_DIR/checksums.txt" ||
    error "Failed to download checksums.txt"

# --------------------------------------------------
# 8. Verify SHA-256 checksum
# --------------------------------------------------

EXPECTED_HASH="$(
    awk -v file="$ARCHIVE" '
        $2 == file || $2 == "*" file {
            count++
            hash = $1
        }
        END {
            if (count == 1) {
                print hash
            }
        }
    ' "$TMP_DIR/checksums.txt"
)"

[ -n "$EXPECTED_HASH" ] ||
    error "Missing or duplicate archive checksum"

case "$EXPECTED_HASH" in
    *[!0-9a-fA-F]*)
        error "Invalid SHA-256 checksum format"
        ;;
esac

[ "${#EXPECTED_HASH}" -eq 64 ] ||
    error "Invalid SHA-256 checksum length"

if command -v sha256sum >/dev/null 2>&1; then
    ACTUAL_HASH="$(
        sha256sum "$TMP_DIR/$ARCHIVE" | awk '{print $1}'
    )"
elif command -v shasum >/dev/null 2>&1; then
    ACTUAL_HASH="$(
        shasum -a 256 "$TMP_DIR/$ARCHIVE" | awk '{print $1}'
    )"
else
    error "sha256sum or shasum is required"
fi

[ "$EXPECTED_HASH" = "$ACTUAL_HASH" ] ||
    error "SHA-256 verification failed"

info "SHA-256 checksum verified successfully"

# --------------------------------------------------
# 9. Validate archive contents
# --------------------------------------------------

info "Validating release archive..."

tar -tzf "$TMP_DIR/$ARCHIVE" \
    > "$TMP_DIR/archive-files.txt" ||
    error "Invalid release archive"

grep -Fxq "$BINARY_NAME" "$TMP_DIR/archive-files.txt" ||
    error "PULSE executable not found in archive root"

# --------------------------------------------------
# 10. Extract executable
# --------------------------------------------------

info "Extracting PULSE..."

mkdir "$TMP_DIR/extracted"

tar -xzf "$TMP_DIR/$ARCHIVE" \
    -C "$TMP_DIR/extracted" \
    "$BINARY_NAME" ||
    error "Failed to extract PULSE executable"

[ -f "$TMP_DIR/extracted/$BINARY_NAME" ] ||
    error "PULSE executable not found"

# --------------------------------------------------
# 11. Install executable
# --------------------------------------------------

if [ ! -d "$INSTALL_DIR" ]; then
    error "Installation directory does not exist: $INSTALL_DIR"
fi

if [ "$ACTION" = "upgrade" ]; then
    info "Upgrading PULSE in $INSTALL_DIR..."
else
    info "Installing PULSE into $INSTALL_DIR..."
fi

if [ -w "$INSTALL_DIR" ]; then
    install -m 0755 \
        "$TMP_DIR/extracted/$BINARY_NAME" \
        "$INSTALL_DIR/$BINARY_NAME" ||
        error "Failed to install PULSE"
else
    command -v sudo >/dev/null 2>&1 ||
        error "Write permission denied and sudo is unavailable"

    printf '\n'
    info "Administrator permission is required."
    info "Please enter your system password if prompted."
    printf '\n'

    sudo -v ||
        error "Administrator authentication failed"

    sudo install -m 0755 \
        "$TMP_DIR/extracted/$BINARY_NAME" \
        "$INSTALL_DIR/$BINARY_NAME" ||
        error "Failed to install PULSE"
fi

info "PULSE installation completed."

# --------------------------------------------------
# 12. Verify installation
# --------------------------------------------------

[ -x "$INSTALL_DIR/$BINARY_NAME" ] ||
    error "PULSE installation failed"

INSTALLED_VERSION="$(
    "$INSTALL_DIR/$BINARY_NAME" --version 2>&1
)" || error "PULSE installed, but version verification failed"

[ -n "$INSTALLED_VERSION" ] ||
    error "PULSE version command returned empty output"

case "$INSTALLED_VERSION" in
    *"$VERSION_NUMBER"*)
        ;;
    *)
        error "Installed version does not match release $VERSION"
        ;;
esac

# --------------------------------------------------
# 13. Installation summary
# --------------------------------------------------

printf '\n'
printf '%s\n' "===================================="
if [ "$ACTION" = "upgrade" ]; then
    printf '%s\n' "     PULSE upgraded successfully"
else
    printf '%s\n' "     PULSE installed successfully"
fi
printf '%s\n' "===================================="
printf 'Version: %s\n' "$INSTALLED_VERSION"
printf 'Path:    %s\n' "$INSTALL_DIR/$BINARY_NAME"
printf '%s\n' "===================================="
printf '\n'

info "Run 'pulse' to start monitoring."
