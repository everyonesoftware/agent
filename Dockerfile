# Downloads run natively on the builder; TARGETARCH chooses the pinned runtime.
FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS codex-download
ARG TARGETARCH
RUN apk add --no-cache curl
COPY scripts/install-codex.sh /install-codex.sh
RUN sh /install-codex.sh "$TARGETARCH" /out

FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS build
WORKDIR /src
ARG VERSION=dev
ARG TARGETOS
ARG TARGETARCH
COPY go.mod ./
COPY . .
RUN mkdir -p /out/data && chown 65532:65532 /out/data
# Tests run in the native CI verification job; cross-compile here to avoid emulation.
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/daemon .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=codex-download /out/ /
ENV PATH="/usr/local/bin:/usr/bin:/bin"
COPY --from=build /out/daemon /daemon
# Keep existing deployments' health checks working during the executable rename.
COPY --from=build /out/daemon /agent
COPY --from=build /out/daemon /everyoneagent
COPY --from=build --chown=65532:65532 /out/data /data
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/daemon"]
