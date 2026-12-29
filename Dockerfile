# KMShare = the official File Browser release + the KMShare front (server/)
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH TARGETVARIANT VERSION=dev
WORKDIR /src
COPY server/ .
RUN go vet ./... && go test ./...
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -trimpath -ldflags "-s -w -X main.Version=$VERSION" -o /out/kmshare .

FROM --platform=$BUILDPLATFORM alpine:3.24 AS filebrowser
ARG TARGETARCH TARGETVARIANT FILEBROWSER_VERSION=2.63.23
RUN set -eu; case "$TARGETARCH$TARGETVARIANT" in \
      amd64)      a=amd64; s=b14db2bb8033caa3f80205eb6578b2ed0744ebd9e716b790bc4a9703ce909e88 ;; \
      arm64|arm64v8) a=arm64; s=c55b3450b6ac07ef73b5b49f0b2955a8e755100b71af1df73f9e5d25b12fd27a ;; \
      armv7)      a=armv7; s=dee508c90f30434cb7cce0cac5359dece2e938792bbcaff03cbccb7f8e37bd8c ;; \
      *) echo "unsupported platform: $TARGETARCH$TARGETVARIANT" >&2; exit 1 ;; esac; \
    wget -qO /fb.tar.gz "https://github.com/filebrowser/filebrowser/releases/download/v$FILEBROWSER_VERSION/linux-$a-filebrowser.tar.gz"; \
    echo "$s  /fb.tar.gz" | sha256sum -c -; mkdir /fb; tar -xzf /fb.tar.gz -C /fb filebrowser LICENSE

FROM alpine:3.24
RUN apk --no-cache add mailcap
COPY --from=filebrowser --chown=root:root /fb/LICENSE /usr/share/licenses/filebrowser/LICENSE
COPY LICENSE NOTICE /usr/share/licenses/kmshare/
COPY --from=filebrowser --chown=root:root --chmod=755 /fb/filebrowser /usr/local/bin/filebrowser
COPY --from=build /out/kmshare /usr/local/bin/kmshare
RUN mkdir -p /srv /config
LABEL org.opencontainers.image.title="KMShare" \
      org.opencontainers.image.description="Clean, customizable file manager and file sharing server" \
      org.opencontainers.image.source="https://github.com/Lapi17/KMShare" \
      org.opencontainers.image.licenses="Apache-2.0"
EXPOSE 8080
VOLUME ["/srv", "/config"]
HEALTHCHECK --start-period=10s --interval=30s --timeout=5s CMD ["kmshare", "health"]
ENTRYPOINT ["kmshare"]
