#!/usr/bin/env bash
# Sign the macOS app with Developer ID + hardened runtime, then notarize and
# staple it. Run after `wails build`.
#
#   scripts/sign-macos.sh [path/to/loadcell.app]
#
# SIGN_IDENTITY   codesign identity (defaults to Brica Studio's Developer ID)
# NOTARY_KEY      path to the App Store Connect API key (.p8)
# NOTARY_KEY_ID   that key's ID
# NOTARY_ISSUER   the team's issuer ID
#
# With no NOTARY_KEY it signs only, which is enough to test the hardened runtime.
set -euo pipefail

APP="${1:-build/bin/loadcell.app}"
IDENTITY="${SIGN_IDENTITY:-Developer ID Application: Brica Studio LLC (NQMUAFCUN5)}"

codesign --force --options runtime --timestamp --sign "$IDENTITY" "$APP"
codesign --verify --strict --verbose=2 "$APP"

if [[ -z "${NOTARY_KEY:-}" ]]; then
  echo "NOTARY_KEY not set: signed, not notarized."
  exit 0
fi

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
AUTH=(--key "$NOTARY_KEY" --key-id "$NOTARY_KEY_ID" --issuer "$NOTARY_ISSUER")

ditto -c -k --keepParent "$APP" "$WORK/app.zip"
xcrun notarytool submit "$WORK/app.zip" "${AUTH[@]}" --wait --timeout 30m \
  --output-format plist > "$WORK/result.plist" || true
cat "$WORK/result.plist"

# notarytool can exit 0 for a rejected build, so check the status itself.
STATUS="$(plutil -extract status raw "$WORK/result.plist" 2>/dev/null || true)"
if [[ "$STATUS" != "Accepted" ]]; then
  if grep -q "Timeout of" "$WORK/result.plist"; then
    echo "Timed out waiting for Apple. This is not a rejection: the submission" >&2
    echo "above is still processing. Check it with 'xcrun notarytool info <id>'." >&2
    exit 1
  fi
  echo "Notarization failed: ${STATUS:-no status returned}" >&2
  if ID="$(plutil -extract id raw "$WORK/result.plist" 2>/dev/null)"; then
    xcrun notarytool log "$ID" "${AUTH[@]}" >&2 || true
  fi
  exit 1
fi

xcrun stapler staple "$APP"
xcrun stapler validate "$APP"
spctl --assess --type execute --verbose=2 "$APP"
