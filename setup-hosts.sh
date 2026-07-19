#!/usr/bin/env bash
#
# Adds the `ezbuild.test` hostname to /etc/hosts so that the same URL works
# for browsers on the host AND for services running inside the docker network.
#
#   - Host browser:    http://ezbuild.test:3334  -> 127.0.0.1 -> published port 3334 -> proxy
#   - Inside docker:   http://ezbuild.test:3334  -> proxy container (via the `ezbuild.test` network alias)
#
# The proxy listens on 3334 both internally and on the host-published port so
# that a single PUBLIC_PROXY_URL works for the host browser AND for browsers
# running inside the network (e.g. playwright).
#
# The docker network alias only resolves *inside* the compose network, so the
# host still needs this /etc/hosts entry to reach the published port.
#
# NOTE: the host-side published port (3334) differs from the original default
# (3333) to keep port 3333 free for local non-docker development. The hostname
# is what stays consistent across both contexts.
set -euo pipefail

HOSTNAME="ezbuild.test"
IP="127.0.0.1"

if grep -qE "^[^#]*[[:space:]]${HOSTNAME//./\\.}([[:space:]]|\$)" /etc/hosts; then
	echo "${HOSTNAME} is already present in /etc/hosts — nothing to do."
else
	echo "Adding '${IP} ${HOSTNAME}' to /etc/hosts (requires sudo)..."
	echo "${IP} ${HOSTNAME}" | sudo tee -a /etc/hosts > /dev/null
	echo "Done. You can now open http://${HOSTNAME}:3334"
fi
