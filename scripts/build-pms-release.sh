#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
ROOT=$(git rev-parse --show-toplevel)
cd "$ROOT"
[ -z "$(git status --porcelain=v1)" ] || { echo 'Commit or discard working-tree changes before building a release.' >&2; exit 1; }
CONFIG="$ROOT/scripts/pms/deploy.local.env"
[ -f "$CONFIG" ] || { echo 'Missing ignored scripts/pms/deploy.local.env; copy the blank example and fill its server settings.' >&2; exit 1; }
# The local file contains host settings only, never passwords or tokens.
. "$CONFIG"
for key in PMS_SSH_TARGET PMS_HOSTNAME PMS_IP PMS_APP_USER PMS_APP_DIR PMS_SITE_URL PMS_PORT PMS_SERVICE; do
 [ -n "${!key:-}" ] || { echo "Missing deployment setting: $key" >&2; exit 1; }
done
[[ "$PMS_SSH_TARGET" =~ ^[a-z_][a-z0-9_-]*@[A-Za-z0-9.-]+$ ]] || { echo 'Invalid PMS_SSH_TARGET' >&2; exit 1; }
[[ "$PMS_APP_USER" =~ ^[a-z_][a-z0-9_-]*$ ]] || { echo 'Invalid PMS_APP_USER' >&2; exit 1; }
[[ "$PMS_IP" =~ ^[0-9.]+$ ]] || { echo 'Invalid PMS_IP' >&2; exit 1; }
[[ "$PMS_HOSTNAME" =~ ^[A-Za-z0-9.-]+$ ]] || { echo 'Invalid PMS_HOSTNAME' >&2; exit 1; }
[[ "$PMS_APP_DIR" = /* && "$PMS_APP_DIR" != *' '* ]] || { echo 'Invalid PMS_APP_DIR' >&2; exit 1; }
[[ "$PMS_SITE_URL" = https://* ]] || { echo 'PMS_SITE_URL must be HTTPS' >&2; exit 1; }
[[ "$PMS_PORT" =~ ^[0-9]+$ ]] || { echo 'Invalid PMS_PORT' >&2; exit 1; }
[[ "$PMS_SERVICE" =~ ^[A-Za-z0-9_.-]+\.service$ ]] || { echo 'Invalid PMS_SERVICE' >&2; exit 1; }
for cmd in git go npm node python3 tar sha256sum; do command -v "$cmd" >/dev/null 2>&1 || { echo "Missing build tool: $cmd" >&2; exit 1; }; done
OUT=${1:-"$ROOT/release-output"}
mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
COMMIT=$(git rev-parse HEAD)
SHORT=$(git rev-parse --short HEAD)
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
ID="pms-$SHORT-$STAMP"
[ ! -e "$OUT/$ID.tar.gz" ] || { echo 'Release ID already exists; retry in one second.' >&2; exit 1; }
LOG="$OUT/$ID-build.log"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
exec > >(tee -a "$LOG") 2>&1
printf 'Release: %s\nCommit: %s\nStarted UTC: %s\n' "$ID" "$COMMIT" "$STAMP"
printf 'Go: %s\nNode: %s\nNpm: %s\n' "$(go version)" "$(node --version)" "$(npm --version)"
mkdir -p "$TMP/src" "$TMP/$ID/app/frontend"
git archive HEAD | tar -x -C "$TMP/src"
(
 cd "$TMP/src/backend"
 printf '\n== Go tests ==\n'
 go test ./internal/... ./cmd/...
 printf '\n== Go release build ==\n'
 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -o "$TMP/$ID/app/hotelos-api" ./cmd/api
)
(
 cd "$TMP/src/frontend"
 printf '\n== Frontend dependencies and build ==\n'
 npm ci --no-audit --no-fund
 npm run build
)
cp -a "$TMP/src/frontend/dist" "$TMP/$ID/app/frontend/dist"
cp "$TMP/src/scripts/pms/server-release.template.sh" "$TMP/$ID/server-release.sh"
chmod 755 "$TMP/$ID/server-release.sh" "$TMP/$ID/app/hotelos-api"
printf '%s\n' "$ID" > "$TMP/$ID/RELEASE_ID"
printf 'commit=%s\nbuilt_utc=%s\n' "$COMMIT" "$STAMP" > "$TMP/$ID/SOURCE"
for key in PMS_SSH_TARGET PMS_HOSTNAME PMS_IP PMS_APP_USER PMS_APP_DIR PMS_SITE_URL PMS_PORT PMS_SERVICE; do
 printf '%s=%q\n' "$key" "${!key}" >> "$TMP/$ID/release.env"
done
chmod 600 "$TMP/$ID/release.env"
(
 cd "$TMP/$ID"
 find app -type f -print0 | sort -z | xargs -0 sha256sum > checksums.sha256
 sha256sum -c --status checksums.sha256
 bash -n server-release.sh
)
tar -czf "$OUT/$ID.tar.gz" -C "$TMP" "$ID"
PACKAGE_SHA=$(sha256sum "$OUT/$ID.tar.gz" | awk '{print $1}')
python3 - "$TMP/src/scripts/pms/operator-release.template.sh" "$OUT/deploy-$ID.sh" "$ID" "$PACKAGE_SHA" "$PMS_SSH_TARGET" "$PMS_APP_USER" <<'PY'
from pathlib import Path
import sys
src, dst, release_id, package_sha, ssh_target, app_user = sys.argv[1:]
text = Path(src).read_text()
text = text.replace('@RELEASE_ID@', release_id).replace('@PACKAGE_SHA256@', package_sha)
text = text.replace('@SSH_TARGET@', ssh_target).replace('@APP_USER@', app_user)
Path(dst).write_text(text)
PY
chmod 755 "$OUT/deploy-$ID.sh"
bash -n "$OUT/deploy-$ID.sh"
printf '\nSUCCESS release=%s\npackage=%s\nsha256=%s\nlauncher=%s\nbuild_log=%s\n' "$ID" "$OUT/$ID.tar.gz" "$PACKAGE_SHA" "$OUT/deploy-$ID.sh" "$LOG"
