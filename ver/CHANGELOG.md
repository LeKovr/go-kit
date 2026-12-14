# Changelog

## [Unreleased] - 2026-12-14

- `CheckContext` и `CheckWithClient` позволяют передать контекст и HTTP-клиент.
  Если у клиента не задан таймаут, проверка ограничена 10 секундами.
  При HTTP-статусе, отличном от 200, проверка возвращает ошибку (fd0cf62).

## [0.10.3] - 2026-11-27

- upd: slogger 0.17.1 (2653902)
- upd: goreportcard.com retired (5694f0d)
- upd: bump deps (616557d)

## [0.10.2] - 2026-11-26

- fix: security fixes (f505dc7)
- upd: slogger v0.17.0

## [0.10.1] - 2026-06-19

- sync and update module dependencies (af34cc6)
- upd: set go ver 1.25 (632d2c1)
- upd: set go ver 1.23 (e07ccd0)
- upd: deps versions (f721be3)

## [0.10.0] - 2024-01-02

- upd: move logr -> slog, testify -> alecthomas (196e3d3)
- upd: badges (c119eb4)
- golang v1.21 (689319b)
- add: badges (2c46653)
- fix: typo (6157815)

## [0.1.0] - 2023-07-12

- add ver package (cf9a11b)
