# Alpine and its pg_dump rather than the postgres image, whose VOLUME would leave an anonymous volume behind every task.
FROM alpine:3.23@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2
RUN apk add --no-cache age curl postgresql18-client rclone sqlite tini \
    && adduser -D -H -h /tmp -u 10001 backup
COPY --chmod=0755 backup.sh /usr/local/bin/plsremind-backup
# The bot's user, so the backup can read the bot's volume.
USER 10001
# The script as PID 1 would ignore a stop and wait to be killed; tini hands the signal to all of it.
ENTRYPOINT ["/sbin/tini", "-g", "--", "/usr/local/bin/plsremind-backup"]
