FROM docker.io/library/caddy:2.11.4-alpine

USER root
RUN apk add --no-cache curl

ARG CONFIG

# Copy config into the image
COPY --chown=caddy:caddy $CONFIG /etc/caddy/Caddyfile

EXPOSE 80
