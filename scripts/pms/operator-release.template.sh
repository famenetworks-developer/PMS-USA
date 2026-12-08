#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
RELEASE_ID='@RELEASE_ID@'
PACKAGE_SHA256='@PACKAGE_SHA256@'
HOST='@SSH_TARGET@'
MODE=${1:---preflight}
case "$MODE" in --preflight|--deploy) ;; *) echo 'Usage: deploy-pms-release.sh --preflight|--deploy' >&2; exit 2;; esac
SCRIPT_DIR=$(cd -- "$(dirname -- "$0")" && pwd)
PACKAGE="$SCRIPT_DIR/$RELEASE_ID.tar.gz"
[ -f "$PACKAGE" ] || { echo "Missing release package: $PACKAGE" >&2; exit 1; }
printf '%s  %s\n' "$PACKAGE_SHA256" "$PACKAGE" | sha256sum -c -
printf 'Target: %s\nRelease: %s\n' "$HOST" "$RELEASE_ID"
if [ "$MODE" = --deploy ]; then
 printf 'This updates the PMS API and frontend on %s. No nginx host is changed.\n' "$HOST"
 read -r -p "Type DEPLOY $RELEASE_ID to continue: " confirmation
 [ "$confirmation" = "DEPLOY $RELEASE_ID" ] || { echo 'Cancelled before connecting.'; exit 1; }
else printf 'Readiness mode: stages the package and checks prerequisites; does not change the running app.\n'; fi
SOCKET_DIR=$(mktemp -d)
SOCKET="$SOCKET_DIR/ssh.sock"
LOG_DIR="$PWD/pms-deploy-logs"
mkdir -p "$LOG_DIR"
LOG="$LOG_DIR/$RELEASE_ID-${MODE#--}-$(date -u +%Y%m%dT%H%M%SZ).log"
cleanup() {
 ssh -F /dev/null -S "$SOCKET" -O exit "$HOST" >/dev/null 2>&1 || true
 rm -rf "$SOCKET_DIR"
}
trap cleanup EXIT
SSH_ASKPASS_REQUIRE=never ssh -F /dev/null -M -S "$SOCKET" -fN \
  -o PubkeyAuthentication=no \
  -o PreferredAuthentications=password,keyboard-interactive \
  -o NumberOfPasswordPrompts=1 \
  -o StrictHostKeyChecking=ask \
  -o ConnectTimeout=10 \
  "$HOST"
ssh -F /dev/null -S "$SOCKET" -O check "$HOST" >/dev/null
scp -F /dev/null -o ControlPath="$SOCKET" "$PACKAGE" "$HOST:/home/@APP_USER@/$RELEASE_ID.tar.gz"
printf 'SSH upload complete. Enter the root password at the remote su prompt; it is not stored by this script.\n'
set +e
ssh -F /dev/null -S "$SOCKET" -tt "$HOST" \
  "su -c 'install -m 600 /home/@APP_USER@/$RELEASE_ID.tar.gz /root/$RELEASE_ID.tar.gz && printf \"%s  %s\\n\" $PACKAGE_SHA256 /root/$RELEASE_ID.tar.gz | sha256sum -c - && mkdir -p /root/pms-releases && tar -xzf /root/$RELEASE_ID.tar.gz -C /root/pms-releases && bash /root/pms-releases/$RELEASE_ID/server-release.sh $MODE'" 2>&1 | tee "$LOG"
status=${PIPESTATUS[0]}
set -e
printf '\nRemote exit status: %s\nLocal log: %s\n' "$status" "$LOG" | tee -a "$LOG"
exit "$status"
