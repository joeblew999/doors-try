# Any Doors app as one small image: built with Go, then the program alone on a slim Debian. `mise run pack` uses this
# for a project that has no Dockerfile of its own. PKG is the app's folder in the repo.
#
# The build runs on your machine's own kind of processor and makes a program for the image's, so it is fast on a Mac.
FROM --platform=$BUILDPLATFORM golang:1.27-bookworm AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG PKG=.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/app ${PKG}

FROM debian:bookworm-slim
WORKDIR /app
RUN useradd --system --create-home --home-dir /app --shell /usr/sbin/nologin app && mkdir -p /data && chown -R app:app /app /data
COPY --from=build /out/app /app/app
# Root certificates, for an app that calls out over HTTPS.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
ENV PORT=8080
USER app
EXPOSE 8080
CMD ["/app/app"]
