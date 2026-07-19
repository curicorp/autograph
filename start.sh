#!/bin/bash

# NOTE: This script requires "Run all Konsole windows in a single process"
# to be enabled in Konsole settings (Settings -> Configure Konsole -> General)

zed . &

# Tab 1: Frontend dev server
konsole --new-tab --workdir ~/work/ci-cd/src/front-end -e /bin/bash -l -c "npm run dev; exec /bin/bash"

# Tab 2: Backend server
konsole --new-tab --workdir ~/work/ci-cd/src/back-end/src -e /bin/bash -l -c "./run.sh; exec /bin/bash"

# Tab 3: Docker caddy
# On Linux with --net=host, Docker does not automatically provide host.docker.internal.
# Add an explicit host-gateway mapping so the dev caddy config can still resolve it.
konsole --new-tab --workdir ~/work/ci-cd -e /bin/bash -l -c "docker build --build-arg CONFIG=Caddyfile -t caddy -f caddy.Dockerfile . && docker run -v $PWD/Caddyfile.dev:/etc/caddy/Caddyfile --net=host --add-host host.docker.internal:host-gateway caddy; exec /bin/bash"

# Tab 4: Sqlite Browser
konsole --new-tab --workdir ~/work/ci-cd -e /bin/bash -l -c "flatpak run org.sqlitebrowser.sqlitebrowser"

flatpak run org.mozilla.firefox > /dev/null 2>&1 &

echo "All tabs created!"
