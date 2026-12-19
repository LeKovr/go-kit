# Changelog

## [0.3.0] - 2026-12-20

- add: --http.max_body_bytes (0426c64)

## [0.2.1] - 2026-12-14

- При включённом ETag первая запись фиксирует заголовки. Трейлеры можно
  задать позднее. Попытка записать непустое тело после статуса 101, 204
  или 304 сразу возвращает `http.ErrBodyNotAllowed` (bf8fa45).

## [0.2.0] - 2026-12-14

- При включённом ETag первый `Write` фиксирует статус 200, если обработчик ещё не задал итоговый статус (d0ed876).
- Добавлен метод `WithTLSConfig` для настройки HTTPS и mTLS через `*tls.Config`.
  Удалены поле `TLSConfig.NoCheckCertificate` и флаг `--http.tls.no-check` (ea5ed47).

## [0.1.1] - 2026-11-27

- upd: goreportcard.com retired (5694f0d)
- add: Makefile, CHANGELOG.md (b08808a)

## [0.1.0] - 2026-11-26

- fix: security fixes (f505dc7)
- upd: go mod tidy (679c669)
- upd: transport/http -> server/http (303e167)
- server: единый запуск и остановка воркеров (#17) (5fb7f42)
- server: разделить запуск воркеров и HTTP/gRPC-транспорты (#16) (0d9837b)
