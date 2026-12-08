#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
MODE=${1:---preflight}
case "$MODE" in --preflight|--deploy) ;; *) echo 'Usage: server-release.sh --preflight|--deploy' >&2; exit 2;; esac
RELEASE_DIR=$(cd -- "$(dirname -- "$0")" && pwd)
. "$RELEASE_DIR/release.env"
APP=$PMS_APP_DIR
SITE=$PMS_SITE_URL
APP_USER=$PMS_APP_USER
SERVICE=$PMS_SERVICE
PORT=$PMS_PORT
RELEASE_ID=$(cat "$RELEASE_DIR/RELEASE_ID")
BACKUP="$APP/backups/release-$RELEASE_ID"
LOG="/var/log/hotelos-deploy/$RELEASE_ID.log"
if [ "$MODE" = --deploy ]; then mkdir -p "$(dirname "$LOG")"; exec > >(tee -a "$LOG") 2>&1; fi
step() { printf '\n[%s] %s\n' "$(date -u +%FT%TZ)" "$*"; }
fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
health() {
 python3 - "$1" <<'PY'
import sys, time, urllib.request
url = sys.argv[1]
for attempt in range(12):
    try:
        with urllib.request.urlopen(url, timeout=5) as response:
            if response.status == 200 and b'"operational"' in response.read(4096):
                print(f'PASS health {url}')
                raise SystemExit(0)
    except Exception as exc:
        print(f'health attempt {attempt+1}/12: {type(exc).__name__}')
    time.sleep(2)
raise SystemExit(1)
PY
}
rollback() {
 trap - ERR
 step 'Activation failed; restoring previous app files'
 systemctl stop "$SERVICE" 2>/dev/null || true
 cp -a "$BACKUP/hotelos-api" "$APP/hotelos-api" || true
 rm -rf "$APP/frontend/dist"
 cp -a "$BACKUP/dist" "$APP/frontend/dist" || true
 chown "$APP_USER:$APP_USER" "$APP/hotelos-api" 2>/dev/null || true
 chown -R "$APP_USER:$APP_USER" "$APP/frontend/dist" 2>/dev/null || true
 systemctl start "$SERVICE" 2>/dev/null || true
 if health "http://127.0.0.1:$PORT/health"; then
  step 'Previous app restored and healthy; database schema was not rolled back'
 else
  step 'URGENT: previous app did not become healthy; use backup and service logs for manual recovery'
 fi
 printf 'Log: %s\nBackup: %s\n' "$LOG" "$BACKUP"
 exit 1
}
[ "$(id -u)" -eq 0 ] || fail 'Run as root via the operator launcher'
[ "$(hostname)" = "$PMS_HOSTNAME" ] || fail "Wrong host; expected $PMS_HOSTNAME"
ip -o -4 addr show | awk -v target="$PMS_IP" '{split($4, a, "/"); if (a[1] == target) found=1} END {exit !found}' || fail "Wrong IP; expected $PMS_IP"
[ -f "$APP/.env" ] && [ -x "$APP/start-app.sh" ] || fail 'Existing PMS installation missing'
[ -d "$APP/frontend/dist" ] && [ ! -L "$APP/frontend/dist" ] || fail 'Current frontend/dist is not a plain directory'
[ -x "$RELEASE_DIR/app/hotelos-api" ] && [ -f "$RELEASE_DIR/app/frontend/dist/index.html" ] || fail 'Release artifact incomplete'
step 'Verify package and current service'
(cd "$RELEASE_DIR" && sha256sum -c --status checksums.sha256) || fail 'Release checksum mismatch'
. "$APP/.env"
[ "${APP_ENV:-}" = production ] || fail 'APP_ENV is not production'
[ "${PORT:-}" = "$PMS_PORT" ] || fail 'PORT does not match release target'
[ "${CORS_ORIGIN:-}" = "$SITE" ] || fail 'CORS_ORIGIN mismatch'
[ "${FRONTEND_DIST_DIR:-}" = "$APP/frontend/dist" ] || fail 'FRONTEND_DIST_DIR mismatch'
[ "${SEED_DEMO_DATA:-}" = false ] || fail 'Demo seeding must be disabled'
[ "${DB_SSLMODE:-}" != disable ] && [ -n "${DB_SSLMODE:-}" ] || fail 'Database TLS is disabled or unset'
[ -n "${DB_PASSWORD:-}" ] || fail 'Database password missing'
[ "$(systemctl is-active "$SERVICE")" = active ] || fail 'System service is not active'
[ "$(systemctl is-enabled "$SERVICE")" = enabled ] || fail 'System service is not enabled'
pid=$(systemctl show "$SERVICE" -p MainPID --value)
[ "$pid" -gt 0 ] && [ -r "/proc/$pid/cgroup" ] || fail 'System service has no live PID'
[ "$(readlink "/proc/$pid/exe")" = "$APP/hotelos-api" ] || fail 'System service executable differs from expected app'
grep -Fq "/$SERVICE" "/proc/$pid/cgroup" || fail 'App process is outside the system service'
[ "$(pgrep -u "$APP_USER" -x hotelos-api | wc -l)" -eq 1 ] || fail 'Expected exactly one HotelOS process'
cron_entries=$(crontab -u "$APP_USER" -l 2>/dev/null || true)
if printf '%s\n' "$cron_entries" | grep -q 'start-app-background.sh'; then fail 'Old cron app startup still exists'; fi
free_kb=$(df -Pk "$APP" | awk 'NR==2{print $4}')
[ "$free_kb" -ge 1048576 ] || fail 'Less than 1 GiB free on app filesystem'
health "http://127.0.0.1:$PORT/health" || fail 'Current local app unhealthy'
step 'Check PostgreSQL backup access'
PG_BIN=$(find "$APP/postgres/usr/lib/postgresql" -mindepth 2 -maxdepth 2 -type d -name bin -print -quit 2>/dev/null)
[ -n "$PG_BIN" ] || fail 'Bundled PostgreSQL binary directory missing'
[ -x "$PG_BIN/pg_dump" ] && [ -x "$PG_BIN/pg_restore" ] || fail 'Bundled PostgreSQL backup tools missing'
libpq=$(find "$APP/postgres" -name libpq.so.5 -print -quit)
[ -n "$libpq" ] || fail 'Bundled libpq.so.5 missing'
export LD_LIBRARY_PATH="$(dirname "$libpq"):$(dirname "$PG_BIN")/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
"$PG_BIN/pg_dump" --version
"$PG_BIN/pg_restore" --version
export PGPASSWORD="$DB_PASSWORD" PGSSLMODE="$DB_SSLMODE"
"$PG_BIN/pg_dump" -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" --schema-only -f /dev/null || fail 'Database authentication check failed'
unset PGPASSWORD
if [ "$MODE" = --preflight ]; then unset LD_LIBRARY_PATH; step "READINESS PASS $RELEASE_ID; no running app changed"; exit 0; fi
[ ! -e "$BACKUP" ] || fail 'Backup directory already exists; release ID must be unique'
step 'Back up database and previous app before stopping service'
mkdir -p "$BACKUP"; chmod 700 "$BACKUP"
cp -a "$APP/hotelos-api" "$BACKUP/hotelos-api"
cp -a "$APP/frontend/dist" "$BACKUP/dist"
cp -a "$APP/.env" "$BACKUP/.env"
cp -a "/etc/systemd/system/$SERVICE" "$BACKUP/system-service"
export PGPASSWORD="$DB_PASSWORD"
"$PG_BIN/pg_dump" -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -Fc -f "$BACKUP/database.dump" || fail 'Database backup failed; service unchanged'
unset PGPASSWORD
[ -s "$BACKUP/database.dump" ] || fail 'Database backup empty; service unchanged'
"$PG_BIN/pg_restore" -l "$BACKUP/database.dump" >/dev/null || fail 'Database backup invalid; service unchanged'
unset LD_LIBRARY_PATH
step 'Activate new app with existing system service'
trap rollback ERR
systemctl stop "$SERVICE"
install -o "$APP_USER" -g "$APP_USER" -m 755 "$RELEASE_DIR/app/hotelos-api" "$APP/hotelos-api"
rm -rf "$APP/frontend/dist"
cp -a "$RELEASE_DIR/app/frontend/dist" "$APP/frontend/dist"
chown -R "$APP_USER:$APP_USER" "$APP/frontend/dist"
systemctl start "$SERVICE"
health "http://127.0.0.1:$PORT/health"
health "$SITE/health"
sleep 5
health "http://127.0.0.1:$PORT/health"
[ "$(systemctl is-active "$SERVICE")" = active ] || false
trap - ERR
step "SUCCESS $RELEASE_ID"
printf 'Log: %s\nDatabase backup: %s\nPrevious files: %s\n' "$LOG" "$BACKUP/database.dump" "$BACKUP"
