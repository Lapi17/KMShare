# KMShare = File Browser 2.63.23, rebuilt with current dependencies and security fixes (filebrowser/), + the KMShare front (server/)
FROM --platform=$BUILDPLATFORM alpine:3.24 AS source
RUN apk --no-cache add git
WORKDIR /fb
# the commit ID (v2.63.23) also guarantees the content
RUN git init -q . && git remote add origin https://github.com/filebrowser/filebrowser.git \
 && git fetch -q --depth 1 origin e8a388f840173580116f2743813d03b22286e44e && git checkout -q FETCH_HEAD
COPY filebrowser/kmshare.patch /tmp/
RUN git apply --whitespace=nowarn /tmp/kmshare.patch

FROM --platform=$BUILDPLATFORM node:24-alpine AS frontend
RUN npm install -g pnpm@10.33.4
WORKDIR /fb/frontend
COPY --from=source /fb/frontend/ .
RUN pnpm install --frozen-lockfile && pnpm run build && pnpm run test --run

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH TARGETVARIANT VERSION=dev
ENV CGO_ENABLED=0
WORKDIR /fb
COPY --from=source /fb/ .
RUN go mod download
COPY --from=frontend /fb/frontend/dist/ frontend/dist/
RUN go test ./...
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} go build -trimpath -o /out/filebrowser -ldflags "-s -w \
    -X github.com/filebrowser/filebrowser/v2/version.Version=2.63.23 -X github.com/filebrowser/filebrowser/v2/version.CommitSHA=e8a388f8-kmshare" .
WORKDIR /src
COPY server/ .
RUN go mod verify
RUN go vet ./... && go test ./...
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} go build -trimpath -ldflags "-s -w -X main.Version=$VERSION" -o /out/kmshare .

FROM alpine:3.24
RUN apk --no-cache upgrade && apk --no-cache add mailcap
COPY --from=source /fb/LICENSE /usr/share/licenses/filebrowser/LICENSE
COPY LICENSE NOTICE /usr/share/licenses/kmshare/
COPY --from=frontend /fb/frontend/node_modules/ace-builds/src-min-noconflict/ /usr/share/kmshare/ace/
COPY --from=build /out/ /usr/local/bin/
RUN mkdir -p /srv /config
LABEL org.opencontainers.image.title="KMShare" \
      org.opencontainers.image.description="Clean, customizable file manager and file sharing server" \
      org.opencontainers.image.source="https://github.com/Lapi17/KMShare" \
      org.opencontainers.image.licenses="Apache-2.0"
EXPOSE 8080
VOLUME ["/config"]
HEALTHCHECK --start-period=10s --interval=30s --timeout=5s CMD ["kmshare", "health"]
# Starts as root only to give /config to PUID:PGID, then continues as that user for good (server/main.go: dropPrivileges).
# "docker run --user" works as well.
ENTRYPOINT ["kmshare"]
