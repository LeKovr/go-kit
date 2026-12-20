# Changelog

## [0.9.1] - 2026-12-20

- Генератор `mk` комментирует числовые параметры без значения по умолчанию.
  Теперь `make` с `export` не передаёт для них пустую строку, из-за которой
  `Open` завершался с ошибкой разбора. Явный `default:"0"` сохраняется.

## [0.9.0] - 2026-12-19

- `Open(&cfg, args...)` читает флаги процесса только при `args == nil`.
  Пустой срез `[]string{}` позволяет загрузить настройки из окружения
  и значений по умолчанию без разбора `os.Args`.
- Новая функция `ExitCode(err)` возвращает код завершения без записи в лог
  и вызова функции выхода.
- `Close` и `ExitCode` учитывают вложенные ошибки `errors.Join` и несколько
  `%w` в `fmt.Errorf`. Ошибка приложения имеет приоритет над ошибкой разбора
  аргументов, запросом справки и успешным выводом версии или конфигурации.
- В [примере](example/app.go) `Run` вызывает `Close` после возврата из `run`.
  Это позволяет освободить ресурсы до выхода и сохраняет панику приложения.

## [0.8.0] - 2026-12-14

- `Defaults` заполняет вложенные группы по указателю, сохраняя исходную
  структуру и значения полей вроде `netip.Addr` (6dcac72).
- Генератор учитывает группы с `nil`-указателем и повторные `default`,
  экранирует специальные символы в Markdown и Makefile (81a0c44).
  В `ItemDef` добавлены поля `Defaults` и `EnvDelim`. В литералах этой
  структуры указывайте имена полей.

## [0.7.0] - 2026-12-14

- `SaveJSON` атомарно заменяет файл после успешной записи. Новый файл создаётся с правами `0600` (d56a826).
- `Defaults` применяет теги `default` без чтения окружения (baf6953).
- Генератор Markdown и Makefile правильно разделяет имена вложенных параметров (9c42910).
- `config_gen=mk` сохраняет ENV-параметры групп без `env-namespace` (ba989bc).
- upd: go mod tidy (eb35bfe)

## [0.6.4] - 2026-11-27

- upd: goreportcard.com retired (5694f0d)
- upd: bump deps (62a228b)

## [0.6.3] - 2026-11-27

- upd: bump deps (62a228b)

## [0.6.2] - 2026-11-26

- fix: security (f505dc7)

## [0.6.1] - 2026-06-19

- sync and update module dependencies (af34cc6)
- upd: set go ver 1.25 (632d2c1)

## [0.6.0] - 2026-02-21

- add: Defaults() (b01ee3a)
- add: server tests & example (8100e89)
- add: test for bool ENV (c57f9db)

## [0.5.5] - 2025-05-19

- upd: makefile: print 'false' defaults, do not print backticks (1674a0c)

## [0.5.4] - 2025-04-11

- upd: remove EOL spaces in Makefile (cbe463e)

## [0.5.3] - 2025-04-11

- upd: escape defaults in .md, fix name types, interface{} -> any (7bf864c)

## [0.5.2] - 2025-04-10

- research: backticks for default value (664bd00)
- upd: deps (2e35ab1)

## [0.5.1] - 2025-02-13

- fix: support empty choice (ef54b27)

## [0.5.0] - 2025-02-13

- add embedded options (d63cde9)

## [0.4.0] - 2025-02-12

- add: config definition generator (96f47d5)
- add: version tests (d31e3fb)

## [0.3.0] - 2025-01-03

- add: --version support (a28eb35)
- add: See also block (1b64472)

## [0.2.2] - 2023-12-23

- upd: badges (c119eb4)
- golang v1.21 (689319b)
- add: badges (2c46653)

## [0.2.1] - 2023-07-12

- upd: dep versions (0d0afe5)
- revert to go-1.19 (as in alpine 3.17.2) (0cbd438)
- go 1.20; fix: Dependabot alerts #1 (b93a00f)

## [0.2.0] - 2022-12-04

- rm WithVersion logic (3a93048)
- fix: print config struct parse error (9711ba7)

## [0.1.0] - 2022-07-07

- Initial code state (5f331e3)
