#!/bin/sh
# Starts as root only long enough to make sure the data volume (often a host
# bind mount such as /mnt/data/kaiboard that Docker created as root) is owned by
# the unprivileged kaiboard user, then drops privileges for the real process.
set -eu

DATA_DIR="${KAIBOARD_DATA_DIR:-/data}"

if [ "$(id -u)" = "0" ]; then
  mkdir -p "$DATA_DIR"
  if [ "$(stat -c %u "$DATA_DIR")" != "1000" ]; then
    chown -R 1000:1000 "$DATA_DIR"
  fi
  exec su-exec kaiboard:kaiboard "$@"
fi

exec "$@"
