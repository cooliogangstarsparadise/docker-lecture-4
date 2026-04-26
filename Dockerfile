FROM golang:1.24.2-alpine AS builder

WORKDIR /src

COPY go.mod ./
COPY main.go ./

ARG VERSION=dev
ARG BUILD_TIME=unknown

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" \
    -o /out/registry-demo .

FROM scratch

COPY --from=builder /out/registry-demo /registry-demo

EXPOSE 8080

ENTRYPOINT ["/registry-demo"]
