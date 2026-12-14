# Changelog

## [Unreleased] - 2026-12-14

- fix(server/http): сохранять первый итоговый статус ответа при включённом ETag (a85792f)

## [0.1.1] - 2026-11-27

- upd: goreportcard.com retired (5694f0d)
- add: Makefile, CHANGELOG.md (b08808a)

## [0.1.0] - 2026-11-26

- fix: security fixes (f505dc7)
- upd: go mod tidy (679c669)
- upd: transport/http -> server/http (303e167)
- server: единый запуск и остановка воркеров (#17) (5fb7f42)
- server: разделить запуск воркеров и HTTP/gRPC-транспорты (#16) (0d9837b)
