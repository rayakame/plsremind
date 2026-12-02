# plsremind-backup

An image that backs up a plsremind instance to an S3 bucket when it starts and then once a day: the database with
`pg_dump`, and the Discord bot's SQLite file with `VACUUM INTO`, which reads one consistent state while the bot keeps
writing. Each file is encrypted with [age](https://age-encryption.org) to a public key before it leaves the machine;
the dump is piped straight into age, so it touches no disk unencrypted. Only the holder of the private key can read a
backup, and the server never holds that key.

`ghcr.io/rayakame/plsremind-backup:main` is built for amd64 and arm64 from every change to this folder on `main`. It
is not part of plsremind's releases. It runs as uid 10001, the bot's user, so it can read the bot's volume; give it
that volume read-write, since SQLite in WAL mode may need to create its `-shm` file even to read.

## Settings

| Variable | Required | Meaning |
|---|---|---|
| `PGHOST`, `PGUSER`, `PGDATABASE` | yes | Where the database is, as PostgreSQL's own tools read them. |
| `BACKUP_DB_PASSWORD_FILE` | yes | A file with the database's password. |
| `BACKUP_AGE_RECIPIENT` | yes | The age public key (`age1...`) the backups are encrypted to. |
| `BACKUP_S3_ENDPOINT` | yes | The S3 endpoint, for R2 `https://<account>.r2.cloudflarestorage.com`. |
| `BACKUP_S3_BUCKET` | yes | The bucket. The backup never lists or creates it, so a token for its objects alone is enough. |
| `BACKUP_S3_ACCESS_KEY_ID_FILE`, `BACKUP_S3_SECRET_ACCESS_KEY_FILE` | yes | Files with the S3 credentials. |
| `BACKUP_S3_PROVIDER` | no | rclone's S3 provider, `Cloudflare` by default. |
| `BACKUP_S3_PREFIX` | no | Put in front of each run's folder, such as `plsremind/`. |
| `BACKUP_SQLITE` | no | SQLite files to back up too, separated by spaces, such as `/data/discord.db`. |
| `BACKUP_AT` | no | The time of day in UTC for the daily run, `03:00` by default. A failed run is tried again every five minutes. |
| `BACKUP_METRICS_URL` | no | Where the time of each success is sent as `plsremind_backup_last_success_timestamp_seconds`, in the Prometheus text format: VictoriaMetrics' `/api/v1/import/prometheus`, for example. |

Each run writes a folder named after its time in UTC and a random suffix, such as `2026-12-02T030000Z-5f1c9a2e/`, with
`plsremind.dump.age` and `discord.db.age` in it, and last a file `complete`. A folder without `complete` is from a run
that failed: its files may be cut short, though age decrypts them without complaint, so restore only from a folder that
has it. With the argument `once`, the image backs up once and exits, which suits a test or a backup before an update.

## Restoring

From a folder with `complete` in it:

```sh
age -d -i key.txt -o plsremind.dump plsremind.dump.age
age -d -i key.txt -o discord.db discord.db.age
```

Then restore the dump as [the backup guide](../docs/deploy/backups.md) describes, and put `discord.db` back on the
bot's volume while the bot is stopped. Losing the private key makes every backup unreadable.

`test.sh` runs a backup against a database, an S3 store and VictoriaMetrics in containers, and checks that what
arrives is encrypted, decrypts and restores.
