FROM golang:1.27.4-bookworm AS build-env
ENV GOTOOLCHAIN=local
WORKDIR /starhub
COPY go.mod go.sum ./
RUN go mod download
COPY . .

ARG CSGHUB_TAGS
ARG CI_COMMIT_SHORT_SHA
ARG IMAGE_TAG
RUN CGO_ENABLED=1 GOOS=linux go build \
      -tags="$CSGHUB_TAGS" \
      -ldflags "-X opencsg.com/csghub-server/version.GitRevision=${CI_COMMIT_SHORT_SHA} -X opencsg.com/csghub-server/version.StarhubAPIVersion=${IMAGE_TAG}" \
      -o /go/bin/starhub ./cmd/csghub-server

FROM debian:bookworm-slim
RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates cron curl jq procps wget && \
    rm -rf /var/lib/apt/lists/*

# Used by the dataset viewer.
ARG TARGETARCH
RUN set -e; dir=/root/.duckdb/extensions/v0.9.2/linux_${TARGETARCH}; mkdir -p "$dir"; \
    for ext in json httpfs; do \
        curl -fsSL "https://extensions.duckdb.org/v0.9.2/linux_${TARGETARCH}/${ext}.duckdb_extension.gz" -o /tmp/ext.gz; \
        gunzip -c /tmp/ext.gz > "$dir/${ext}.duckdb_extension"; rm /tmp/ext.gz; \
    done; chmod 755 "$dir"/*

WORKDIR /starhub-bin
ENV GIN_MODE=release
COPY --from=build-env /go/bin/starhub .
COPY docker/spaces/templates/ /starhub-bin/docker/spaces/templates/
COPY configs/ /starhub-bin/configs/
COPY common/config/config.toml.example /starhub-bin/config/config.toml

EXPOSE 8080
CMD ["/starhub-bin/starhub", "start", "server", "--config=/starhub-bin/config/config.toml"]
