FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder
WORKDIR /src
COPY go.mod ./
COPY nextip.go ./
COPY cmd/next-ip ./cmd/next-ip
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/next-ip ./cmd/next-ip

FROM scratch
COPY --from=builder /out/next-ip /next-ip
USER 65532:65532
# A one-shot CLI exits after producing its output; it has no health endpoint.
HEALTHCHECK NONE
ENTRYPOINT ["/next-ip"]
