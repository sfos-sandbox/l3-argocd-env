# The SFOS L3 check's sample app (cmd/l3app), built by sfos-l3-build.yml.
# The binary stays at /l3app: the build copies it out of the image for the
# SBOM, so the SBOM describes what the image ships.
#
# Built for linux/amd64 and linux/arm64 (GKE nodes, and kind on an Apple
# silicon laptop): the build stage runs on the runner's own platform and
# cross-compiles, so no emulation is needed.
FROM --platform=$BUILDPLATFORM golang:1.22 AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /l3app ./cmd/l3app

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /l3app /l3app
EXPOSE 9898
ENTRYPOINT ["/l3app"]
