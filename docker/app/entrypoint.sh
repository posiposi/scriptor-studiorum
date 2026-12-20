#!/bin/sh
set -e

stamp=node_modules/.package-lock.sha256
current=$(sha256sum package-lock.json | cut -d' ' -f1)
if [ "$(cat "$stamp" 2>/dev/null)" != "$current" ]; then
    npm ci
    echo "$current" > "$stamp"
fi

exec "$@"
