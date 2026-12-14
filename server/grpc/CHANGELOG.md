# Changelog

## [Unreleased] - 2026-12-14

- Обновлены `golang.org/x/net` до `v0.64.0`, `x/sys` до `v0.50.0` и
  `x/text` до `v0.44.0` (64bdb7d).

## [0.1.1] - 2026-11-27

- upd: bump deps (ae9de9e)
- upd: goreportcard.com retired (5694f0d)
- add: Makefile (9ada444)

## [0.1.0] - 2026-11-26

- fix: security fixes (f505dc7)
- upd: go mod tidy (679c669)
- upd: transport/grpc -> server/grpc (303e167)
- server: единый запуск и остановка воркеров (#17) (5fb7f42)
- server: разделить запуск воркеров и HTTP/gRPC-транспорты (#16) (0d9837b)
