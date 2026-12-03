FROM golang:1.26.10-alpine AS build

WORKDIR /src
COPY config/*.go config/go.mod config/go.sum ./config/
COPY postgres/*.go postgres/go.mod postgres/go.sum ./postgres/
COPY server/*.go server/go.mod ./server/
COPY server/http/*.go server/http/go.mod server/http/go.sum ./server/http/
COPY server/grpc/*.go server/grpc/go.mod server/grpc/go.sum ./server/grpc/
COPY slogger/*.go slogger/go.mod slogger/go.sum ./slogger/
COPY observability/*.go observability/go.mod observability/go.sum ./observability/
COPY observability/example/*.go observability/example/go.mod observability/example/go.sum ./observability/example/
COPY observability/example/api/*.go ./observability/example/api/

WORKDIR /src/observability/example
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOWORK=off go build -mod=readonly -trimpath -o /out/example .

FROM alpine:3.22
WORKDIR /app
COPY --from=build /out/example /usr/local/bin/example
ENTRYPOINT ["example"]
