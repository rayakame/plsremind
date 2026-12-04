# Alpine has no PostgreSQL 19 client, and the postgres image's VOLUME would leave an anonymous volume behind every task.
FROM debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0
RUN apt-get update \
    && apt-get install -y --no-install-recommends age ca-certificates curl sqlite3 tini \
    && install -d /usr/share/postgresql-common/pgdg \
    && curl -fsSo /usr/share/postgresql-common/pgdg/apt.postgresql.org.asc https://www.postgresql.org/media/keys/ACCC4CF8.asc \
    && echo "deb [signed-by=/usr/share/postgresql-common/pgdg/apt.postgresql.org.asc] https://apt.postgresql.org/pub/repos/apt trixie-pgdg main" \
        > /etc/apt/sources.list.d/pgdg.list \
    && apt-get update \
    && apt-get install -y --no-install-recommends postgresql-client-19 \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --uid 10001 --no-create-home --home-dir /tmp --shell /usr/sbin/nologin plsremind
# Debian's rclone is too old to serve S3, which the tests need.
COPY --from=rclone/rclone:1.76.0@sha256:7cbeec24a44f206067597c0368be4de90ae19a64d5113c7d1938bd737a81e466 /usr/local/bin/rclone /usr/local/bin/rclone
COPY --chmod=0755 backup.sh /usr/local/bin/plsremind-backup
# The bot's user, so the backup can read the bot's volume.
USER 10001
# The script as PID 1 would ignore a stop and wait to be killed; tini hands the signal to all of it.
ENTRYPOINT ["/usr/bin/tini", "-g", "--", "/usr/local/bin/plsremind-backup"]
