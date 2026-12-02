#!/bin/sh
# Backs up a plsremind instance when it starts and then once a day, or just once with the argument "once": the
# database with pg_dump and the given SQLite files, each encrypted with age before it is uploaded to an S3 bucket.
set -eu
# busybox ash, the image's sh, has pipefail.
# shellcheck disable=SC3040
set -o pipefail

log() { echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) $*"; }

fail() {
  log "$*" >&2
  exit 2
}

setting() {
  eval "value=\${$1:-}"
  [ -n "$value" ] || fail "$1 must be set."
  printf '%s' "$value"
}

secret() {
  path=$(setting "$1")
  [ -r "$path" ] || fail "$1 names a file that cannot be read: $path"
  tr -d '\r\n' < "$path"
}

configure() {
  missing=
  for name in PGHOST PGUSER PGDATABASE BACKUP_DB_PASSWORD_FILE BACKUP_AGE_RECIPIENT BACKUP_S3_ENDPOINT \
    BACKUP_S3_BUCKET BACKUP_S3_ACCESS_KEY_ID_FILE BACKUP_S3_SECRET_ACCESS_KEY_FILE; do
    eval "value=\${$name:-}"
    [ -n "$value" ] || missing="$missing $name"
  done
  [ -z "$missing" ] || fail "These settings must be set:$missing."
  PGPASSWORD=$(secret BACKUP_DB_PASSWORD_FILE)
  recipient=$(setting BACKUP_AGE_RECIPIENT)
  bucket=$(setting BACKUP_S3_BUCKET)
  RCLONE_CONFIG_STORE_TYPE=s3
  RCLONE_CONFIG_STORE_PROVIDER=${BACKUP_S3_PROVIDER:-Cloudflare}
  # The region R2 documents, and the one rclone's own setup for R2 writes.
  [ "$RCLONE_CONFIG_STORE_PROVIDER" != Cloudflare ] || RCLONE_CONFIG_STORE_REGION=auto
  RCLONE_CONFIG_STORE_ENDPOINT=$(setting BACKUP_S3_ENDPOINT)
  RCLONE_CONFIG_STORE_ACCESS_KEY_ID=$(secret BACKUP_S3_ACCESS_KEY_ID_FILE)
  RCLONE_CONFIG_STORE_SECRET_ACCESS_KEY=$(secret BACKUP_S3_SECRET_ACCESS_KEY_FILE)
  # A token limited to objects may neither list nor create buckets.
  RCLONE_CONFIG_STORE_NO_CHECK_BUCKET=true
  export PGPASSWORD RCLONE_CONFIG_STORE_TYPE RCLONE_CONFIG_STORE_PROVIDER RCLONE_CONFIG_STORE_ENDPOINT \
    RCLONE_CONFIG_STORE_ACCESS_KEY_ID RCLONE_CONFIG_STORE_SECRET_ACCESS_KEY RCLONE_CONFIG_STORE_NO_CHECK_BUCKET
  [ -z "${RCLONE_CONFIG_STORE_REGION:-}" ] || export RCLONE_CONFIG_STORE_REGION
  # The database's dump lands in the same folder.
  names="$PGDATABASE.dump"
  for file in ${BACKUP_SQLITE:-}; do
    name=$(basename "$file")
    case " $names " in
      *" $name "*) fail "BACKUP_SQLITE names a second file called $name, whose backup would overwrite another." ;;
    esac
    names="$names $name"
  done
  at=${BACKUP_AT:-03:00}
  case $at in
    [01][0-9]:[0-5][0-9] | 2[0-3]:[0-5][0-9]) ;;
    *) fail "BACKUP_AT must be a time of day in UTC, such as 03:00." ;;
  esac
}

upload() {
  age -r "$recipient" | rclone rcat --config /dev/null "store:$bucket/$1"
}

run() {
  # The suffix keeps two runs in the same second apart, so a failed one never shares a folder marked complete.
  folder=${BACKUP_S3_PREFIX:-}$(date -u +%Y-%m-%dT%H%M%SZ)-$(od -An -N4 -tx1 /dev/urandom | tr -d ' \n')
  log "backing up $PGDATABASE to $folder"
  # The copies are unencrypted, so they go whichever way this run ends.
  copies=$(mktemp -d)
  trap 'rm -rf "$copies"' EXIT
  trap 'exit 1' INT TERM
  for file in ${BACKUP_SQLITE:-}; do
    # sqlite3 would create a missing file and back up an empty database.
    [ -f "$file" ] || { log "$file does not exist" >&2; return 1; }
    # A fixed name, since the file's own could break the SQL string below.
    copy=$copies/snapshot.db
    # VACUUM INTO reads one consistent state while the bot keeps writing; a file copy could catch it halfway.
    sqlite3 -cmd '.timeout 30000' "$file" "VACUUM INTO '$copy'"
    [ "$(sqlite3 "$copy" 'PRAGMA integrity_check')" = ok ] || { log "$file: the copy is damaged" >&2; return 1; }
    upload "$folder/$(basename "$file").age" < "$copy"
    rm -f "$copy"
  done
  pg_dump --format custom | upload "$folder/$PGDATABASE.dump.age"
  # age closes a stream that pg_dump cut short as if it were whole, so only this marker says a folder is.
  echo "$folder" | rclone rcat --config /dev/null "store:$bucket/$folder/complete"
  log "done"
  if [ -n "${BACKUP_METRICS_URL:-}" ]; then
    printf 'plsremind_backup_last_success_timestamp_seconds %s\n' "$(date +%s)" |
      curl -fsS --max-time 30 --data-binary @- "$BACKUP_METRICS_URL" ||
      log "the time of this success did not reach $BACKUP_METRICS_URL"
  fi
}

wait_for_next() {
  hour=${at%:*}
  minute=${at#*:}
  now=$(date +%s)
  next=$((now - now % 86400 + ${hour#0} * 3600 + ${minute#0} * 60))
  [ "$next" -gt "$now" ] || next=$((next + 86400))
  log "next backup at $(date -u -d "@$next" +%Y-%m-%dT%H:%M:%SZ)"
  sleep $((next - now))
}

configure
case ${1:-} in
  once) run ;;
  "")
    # Right at the start too, so a wrong setting shows within minutes and not the next day.
    while :; do
      # A run of its own: inside a condition, sh would not stop the function at the first failing command.
      until "$0" once; do
        # Soon enough that a start before the database is up is caught up before anyone is alerted.
        log "the backup failed; trying again in five minutes"
        sleep 300
      done
      wait_for_next
    done
    ;;
  *) fail "usage: plsremind-backup [once]" ;;
esac
