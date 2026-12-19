# Changelog

## [0.18.0] - 2026-12-19

- `New` создаёт независимый логгер и возвращает функцию закрытия.
- `Close` и повторный `Setup` закрывают файлы, открытые через `Setup`.
  Переданные приложением потоки остаются открытыми.
- Строковый атрибут `source` и вызов `ErrAttr(nil)` больше не вызывают панику.
- `TimeFormat` применяется к текстовому выводу в файлы и буферы.
- `LogLevelSwitch` переключает уровень между DEBUG и INFO в том числе
  после вызовов `LogLevelSet` с другими уровнями.

## [0.17.1] - 2026-11-27

- upd: goreportcard.com retired (5694f0d)

## [0.17.0] - 2026-11-26

- fix: security fixes (f505dc7)

## [0.16.0] - 2026-08-27

- slogger: add OpenTelemetry scope to logs (#10) (05aac4a)

## [0.15.2] - 2026-06-19

- sync and update module dependencies (af34cc6)
- upd: set go ver 1.25 (632d2c1)
- upd: source paths are short now (7cb1bfe)

## [0.15.1] - 2025-04-22

- upd: Shorten source file path (b462779)
- upd: deps versions (f721be3)

## [0.15.0] - 2025-03-05

- upd: rm extra lines (b6babbe)
- add: NewContext, FromContext (305ef95)

## [0.14.1] - 2025-02-13

- fix: write to file; upd: default format (b4adaf2)

## [0.14.0] - 2024-07-04

- closes #1, add dynamic loglevel switching (17b45a9)

## [0.13.0] - 2024-04-23

- add: use slog-otel (2fd4a2f)

## [0.12.25] - 2024-03-18

- upd: use tty on testing (29cab46)

## [0.12.24] - 2024-01-02

- upd: non TTY debug logger; add ErrAttr (1789b83)

## [0.12.23] - 2023-12-23

- upd: badges (c119eb4)
- add MVP (d2ebca0)
