FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY . .
ARG TARGETOS TARGETARCH
RUN go vet ./... && go test ./... && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /site .

FROM scratch
COPY --from=build /site /site
USER 65534:65534
ENTRYPOINT ["/site"]
