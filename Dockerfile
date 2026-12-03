# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27.4

FROM golang:${GO_VERSION} AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH
RUN mkdir -p /out/tmp \
    && chmod 1777 /out/tmp \
    && CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} go build -trimpath -ldflags="-s -w" -o /out/cladflow-api ./cmd/api \
    && CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} go build -trimpath -ldflags="-s -w" -o /out/cladflow-worker ./cmd/worker

FROM golang:${GO_VERSION} AS development

WORKDIR /app
RUN GODEBUG=http2client=0 go install github.com/air-verse/air@v1.67.4
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENTRYPOINT ["air", "-c", ".air.api.toml"]

FROM scratch AS runtime-base

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder --chown=65532:65532 /out/tmp /tmp

WORKDIR /tmp
USER 65532:65532

FROM runtime-base AS api
COPY --from=builder /out/cladflow-api /usr/local/bin/cladflow-api
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/cladflow-api"]

FROM runtime-base AS worker
COPY --from=builder /out/cladflow-worker /usr/local/bin/cladflow-worker
ENTRYPOINT ["/usr/local/bin/cladflow-worker"]
