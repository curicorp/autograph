FROM golang:1.26.3-alpine AS builder

# Install build dependencies for CGO
RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /usr/src/app

# Copy go mod files first (for better layer caching)
COPY ./src/go.mod .
COPY ./src/go.sum .

# Download dependencies (replaces the deprecated go get -d)
RUN go mod download

# Now copy the rest of the source code
COPY ./src .

RUN CGO_ENABLED=1 go build -v -gcflags='-N -l' -o ezbuild

FROM alpine:latest

COPY --from=docker@sha256:cdfd70216347d3cbc202a64752101dd76d11f87396749c33641eb487e2e9effc /usr/local/bin/docker /usr/local/bin/docker

RUN apk add --no-cache ca-certificates sqlite git curl

WORKDIR /usr/src/app

COPY ./test-backend.sh ./test-backend.sh

RUN mkdir ./sqlite

RUN touch ./sqlite/database.db

COPY --from=builder /usr/src/app/ezbuild ./ezbuild

ENV ENVIRONMENT=development

EXPOSE 8080

CMD ["/bin/sh", "-c", "./test-backend.sh"]
