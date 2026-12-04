#!/usr/bin/env bash
# Backs up a database and a SQLite file into an S3 store, and checks that what arrived decrypts and restores.
# Needs Docker; run from the repository: backup/test.sh
set -euo pipefail

image=${IMAGE:-plsremind-backup:candidate}
victoriametrics=victoriametrics/victoria-metrics:v1.156.0@sha256:da8a90ac0912f16589be2b96a6441a2fca4bca415c83783d972d92e3b5b66970
postgres=postgres:19-alpine@sha256:cac45fb483caee3668946088a1c0532db89d5285c28dbfeac889b4068296e06f
run=backup-test-$$
work=$(mktemp -d)
cleanup() {
  docker rm -f "$run-db" "$run-s3" "$run-vm" "$run-daily" >/dev/null 2>&1 || true
  docker network rm "$run" >/dev/null 2>&1 || true
  docker volume rm "$run-data" "$run-store" >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

[ -n "${IMAGE:-}" ] || docker build -q -t "$image" "$(dirname "$0")" >/dev/null
tool() { docker run --rm -i --network "$run" --entrypoint "$1" "$image" "${@:2}"; }

docker network create "$run" >/dev/null
docker volume create "$run-data" >/dev/null
docker volume create "$run-store" >/dev/null

docker run -d --name "$run-db" --network "$run" -e POSTGRES_USER=plsremind -e POSTGRES_PASSWORD='pa$$ word' \
  "$postgres" >/dev/null
docker run -d --name "$run-s3" --network "$run" --user 0 -v "$run-store:/store" --entrypoint rclone "$image" \
  serve s3 --addr :9000 --auth-key test-id,test-secret /store >/dev/null
docker run -d --name "$run-vm" --network "$run" "$victoriametrics" -search.latencyOffset=0s >/dev/null
docker run --rm --user 0 -v "$run-store:/store" --entrypoint sh "$image" -c 'mkdir /store/backups' >/dev/null

until docker exec "$run-db" pg_isready -U plsremind -h 127.0.0.1 >/dev/null 2>&1; do sleep 1; done
docker exec "$run-db" psql -U plsremind -q -c "CREATE TABLE reminders (title text); INSERT INTO reminders VALUES ('water the plants')"

# The bot's file, in WAL mode and owned by the bot's user, as it is on the bot's volume.
docker run --rm --user 0 -v "$run-data:/data" --entrypoint chown "$image" 10001:10001 /data
docker run --rm -v "$run-data:/data" --entrypoint sqlite3 "$image" /data/discord.db \
  "PRAGMA journal_mode=WAL; CREATE TABLE settings (prefix text); INSERT INTO settings VALUES ('!')" >/dev/null

tool age-keygen > "$work/key.txt" 2>/dev/null
recipient=$(grep -o 'age1[0-9a-z]*' "$work/key.txt")
printf 'pa$$ word\n' > "$work/db_password"
printf 'test-id\n' > "$work/access_key_id"
printf 'test-secret\n' > "$work/secret_access_key"
# The image's user reads them through the bind mount, as it reads Swarm secrets mounted for it.
chmod 0755 "$work"
chmod 0644 "$work"/*

docker run --rm --network "$run" --read-only --tmpfs /tmp --cap-drop ALL \
  -v "$run-data:/data" -v "$work:/run/secrets:ro" \
  -e PGHOST="$run-db" -e PGUSER=plsremind -e PGDATABASE=plsremind \
  -e BACKUP_DB_PASSWORD_FILE=/run/secrets/db_password \
  -e BACKUP_SQLITE=/data/discord.db \
  -e BACKUP_AGE_RECIPIENT="$recipient" \
  -e BACKUP_S3_PROVIDER=Other \
  -e BACKUP_S3_ENDPOINT="http://$run-s3:9000" \
  -e BACKUP_S3_BUCKET=backups \
  -e BACKUP_S3_ACCESS_KEY_ID_FILE=/run/secrets/access_key_id \
  -e BACKUP_S3_SECRET_ACCESS_KEY_FILE=/run/secrets/secret_access_key \
  -e BACKUP_METRICS_URL="http://$run-vm:8428/api/v1/import/prometheus" \
  "$image" once || fail "the backup did not succeed"

objects=$(docker run --rm -v "$run-store:/store:ro" --entrypoint find "$image" /store/backups -type f | sort)
echo "$objects"
dump=$(grep '/plsremind\.dump\.age$' <<< "$objects") || fail "no encrypted dump arrived"
bot=$(grep '/discord\.db\.age$' <<< "$objects") || fail "no encrypted bot database arrived"
[ "$(dirname "$dump")" = "$(dirname "$bot")" ] || fail "the two files of one run are in different folders"
grep -qx "$(dirname "$dump")/complete" <<< "$objects" || fail "a whole run is not marked complete"

fetch() { docker run --rm -v "$run-store:/store:ro" --entrypoint cat "$image" "$1"; }
grep -aq 'age-encryption.org' <<< "$(fetch "$dump" | head -c 64)" || fail "the dump is not age-encrypted"
fetch "$dump" > "$work/dump.age"
tool age-keygen > "$work/other.txt" 2>/dev/null
chmod 0644 "$work/other.txt"
if docker run --rm -v "$work:/work" --entrypoint age "$image" -d -i /work/other.txt /work/dump.age >/dev/null 2>&1; then
  fail "the dump decrypts with another key"
fi
restored=$(docker run --rm -v "$work:/work" --entrypoint sh "$image" -c \
  'age -d -i /work/key.txt -o /tmp/dump /work/dump.age && pg_restore --data-only --table reminders -f - /tmp/dump')
grep -q 'water the plants' <<< "$restored" || fail "the dump does not restore the table"

fetch "$bot" > "$work/bot.age"
restored=$(docker run --rm -v "$work:/work" --entrypoint sh "$image" -c \
  'age -d -i /work/key.txt -o /tmp/bot.db /work/bot.age && sqlite3 /tmp/bot.db "SELECT prefix FROM settings"')
grep -qx '!' <<< "$restored" || fail "the bot database does not restore"

for _ in $(seq 1 20); do
  value=$(docker run --rm --network "$run" --entrypoint curl "$image" -fsS \
    "http://$run-vm:8428/api/v1/query?query=plsremind_backup_last_success_timestamp_seconds" | grep -o '"value":\[[^]]*\]' || true)
  [ -n "$value" ] && break
  sleep 1
done
[ -n "$value" ] || fail "the time of the last success never reached VictoriaMetrics"

if docker run --rm --network "$run" -e PGHOST="$run-db" "$image" once >/dev/null 2>"$work/err"; then
  fail "a backup without its settings succeeded"
fi
grep -q BACKUP_AGE_RECIPIENT "$work/err" || fail "a missing setting is not named: $(cat "$work/err")"

settings=(--network "$run" -v "$work:/run/secrets:ro" -e PGHOST="$run-db" -e PGUSER=plsremind -e PGDATABASE=plsremind
  -e BACKUP_DB_PASSWORD_FILE=/run/secrets/db_password -e BACKUP_AGE_RECIPIENT="$recipient"
  -e BACKUP_S3_ENDPOINT="http://$run-s3:9000" -e BACKUP_S3_BUCKET=backups
  -e BACKUP_S3_ACCESS_KEY_ID_FILE=/run/secrets/access_key_id
  -e BACKUP_S3_SECRET_ACCESS_KEY_FILE=/run/secrets/secret_access_key)
before=$(docker run --rm -v "$run-store:/store:ro" --entrypoint find "$image" /store/backups -name '*.dump.age' | wc -l)
docker run -d --name "$run-daily" "${settings[@]}" -e BACKUP_AT=23:59 "$image" >/dev/null
for _ in $(seq 1 30); do
  next=$(docker logs "$run-daily" 2>&1)
  grep -q "next backup at" <<< "$next" && break
  sleep 1
done
started=$(date +%s)
docker stop -t 30 "$run-daily" >/dev/null
[ $(($(date +%s) - started)) -lt 10 ] || fail "the backup does not stop when asked; Docker had to kill it"
docker rm -f "$run-daily" >/dev/null
after=$(docker run --rm -v "$run-store:/store:ro" --entrypoint find "$image" /store/backups -name '*.dump.age' | wc -l)
[ "$after" -gt "$before" ] || fail "a start does not back up at once: $next"
grep -Eq "next backup at [0-9-]{10}T23:59:00Z" <<< "$next" || fail "the daily run is not planned for 23:59: $next"
if docker run --rm "${settings[@]}" -e BACKUP_AT=25:00 "$image" once >/dev/null 2>"$work/err"; then
  fail "a time of day that does not exist was taken"
fi
grep -q BACKUP_AT "$work/err" || fail "a wrong time of day is not named: $(cat "$work/err")"

printf 'wrong-secret\n' > "$work/wrong_secret"
chmod 0644 "$work/wrong_secret"
left=$(docker run --rm --entrypoint sh "${settings[@]}" -v "$run-data:/data" -e BACKUP_SQLITE=/data/discord.db \
  -e BACKUP_S3_SECRET_ACCESS_KEY_FILE=/run/secrets/wrong_secret --read-only --tmpfs /tmp "$image" \
  -c 'plsremind-backup once >/dev/null 2>&1 && echo uploaded; ls -A /tmp')
[ -z "$left" ] || fail "a failed upload left this behind: $left"

if docker run --rm "${settings[@]}" -v "$run-data:/data" -e BACKUP_SQLITE=/data/discrod.db "$image" once \
  >/dev/null 2>"$work/err"; then
  fail "a SQLite file that does not exist was backed up"
fi
grep -q /data/discrod.db "$work/err" || fail "a missing SQLite file is not named: $(cat "$work/err")"
grep -q discrod <<< "$(docker run --rm -v "$run-data:/data" --entrypoint ls "$image" /data)" &&
  fail "a missing SQLite file was created"

if docker run --rm "${settings[@]}" -e BACKUP_SQLITE="/data/discord.db /other/discord.db" "$image" once \
  >/dev/null 2>"$work/err"; then
  fail "two SQLite files of the same name were taken"
fi
grep -q discord.db "$work/err" || fail "two files of the same name are not named: $(cat "$work/err")"

docker run --rm -v "$run-data:/data" --entrypoint sqlite3 "$image" /data/plsremind.dump "CREATE TABLE t (x)" >/dev/null
if docker run --rm "${settings[@]}" -v "$run-data:/data" -e BACKUP_SQLITE=/data/plsremind.dump "$image" once \
  >/dev/null 2>"$work/err"; then
  fail "a SQLite file named like the database's dump was taken"
fi
grep -q plsremind.dump "$work/err" || fail "the clash with the dump is not named: $(cat "$work/err")"

docker run --rm -v "$run-data:/data" --entrypoint sqlite3 "$image" "/data/bot's.db" "CREATE TABLE t (x)" >/dev/null
docker run --rm "${settings[@]}" -v "$run-data:/data" -e BACKUP_SQLITE="/data/bot's.db" "$image" once >/dev/null 2>&1 ||
  fail "a SQLite file with an apostrophe in its name was not backed up"
grep -q . <<< "$(docker run --rm -v "$run-store:/store:ro" --entrypoint find "$image" /store/backups -name "bot's.db.age")" ||
  fail "the file with an apostrophe in its name did not arrive"

if docker run --rm "${settings[@]}" -e PGDATABASE=missing "$image" once >"$work/out" 2>&1; then
  fail "a backup of a database that does not exist succeeded"
fi
folder=$(sed -n 's/.*backing up missing to //p' "$work/out")
[ -n "$folder" ] || fail "the failed run did not start: $(cat "$work/out")"
left=$(docker run --rm -v "$run-store:/store:ro" --entrypoint sh "$image" -c "ls -1 /store/backups/$folder 2>/dev/null")
grep -qx complete <<< "$left" && fail "a run whose dump failed is marked complete"

[ "$(docker image inspect "$image" --format '{{json .Config.Volumes}}')" = null ] ||
  fail "the image declares a volume, which every task would leave behind as an anonymous one"

echo "backup test passed"
