# go-kit/config

[![Go Reference][ref1]][ref2]
 [![GitHub Release][gr1]][gr2]
 [![GitHub license][gl1]][gl2]

[ref1]: https://pkg.go.dev/badge/github.com/LeKovr/go-kit/config.svg
[ref2]: https://pkg.go.dev/github.com/LeKovr/go-kit/config
[gr1]: https://img.shields.io/github/v/tag/Lekovr/go-kit?filter=config/*
[gr2]: https://github.com/LeKovr/go-kit/releases?q=config&expanded=true
[gl1]: https://img.shields.io/github/license/LeKovr/go-kit.svg
[gl2]: https://github.com/LeKovr/go-kit/blob/master/LICENSE

Пакет для работы с конфигурацией приложения, основанный на [go-flags](https://github.com/jessevdk/go-flags).

## Использование

В минимальном примере [main.go](example/main.go) передаёт контекст и функцию
выхода в `Run`. Остальной код находится в [app.go](example/app.go).

```go
func Run(ctx context.Context, exitFunc func(int)) {
	config.Close(run(ctx, os.Args[1:]), exitFunc)
}

func run(ctx context.Context, args []string) error {
	config.SetApplicationVersion(application, version)
	var cfg Config
	if err := config.Open(&cfg, args...); err != nil {
		return err
	}

	// Здесь выполняется работа приложения.
	return ctx.Err()
}
```

`config.Open(&cfg)` и `config.Open(&cfg, args...)` при `args == nil` читают
флаги из `os.Args[1:]`. Явный пустой список `config.Open(&cfg, []string{}...)`
отключает чтение флагов процесса. Переменные окружения учитываются в обоих случаях.

Освобождайте ресурсы через `defer` внутри `run`. При необходимости добавляйте
ошибки завершения к именованному результату через `errors.Join`.
Вызывайте `config.Close` после возврата из `run`. Отложенный вызов
`config.Close` с `os.Exit` может скрыть панику.

`config.ExitCode(err)` возвращает код без записи в лог и завершения процесса.
`config.Close(err, exitFunc)` дополнительно сообщает о необработанных ошибках
и вызывает `exitFunc` один раз. Для объединённых ошибок приоритет у первой
подходящей строки таблицы.

| Результат | Код |
|---|---|
| Ошибка приложения или `ErrPrinted` | `ExitError` (1) |
| Ошибка разбора аргументов `ErrBadArgsContainer` | `ExitBadArgs` (2) |
| Запрос справки `ErrHelpRequest` | `ExitHelp` (3) |
| `nil`, `ErrVersion` или `ErrConfGen` | `ExitNormal` (0) |

## Функционал

### Defaults

`cfg, err := config.Defaults(Config{})` возвращает копию конфигурации, заполняя
нулевые поля из тегов `default`. Ненулевые значения сохраняются.
Функция не читает переменные окружения и аргументы командной строки, не проверяет
обязательные параметры. Для загрузки настроек из ENV и флагов используйте `config.Open`.

### Дополнительные опции

В дополнение к возможностям [go-flags](https://github.com/jessevdk/go-flags), добавлен функционал, который активируется при добавлении (embedding) соответствующей структуры в структуру Config, а выполняется в составе `config.Open`.

Доступный в конкретном приложении функционал можно увидеть, вызвав его с ключом `-h`, пример:

```sh
$ ./example -h
Usage:
  example [OPTIONS]

Application Options:
      --version                  Show version and exit
      --config_gen=[|json|md|mk] Generate and print config definition in given format and exit (default: '', means skip) [$CONFIG_GEN]
      --config_dump=             Dump config dest filename [$CONFIG_DUMP]

Help Options:
  -h, --help                     Show this help message

```

### EnableShowVersion

При вызове с ключом `--version`, происходит печать версии приложения и завершение работы

### EnableConfigDump

При вызове с ключом `--config_dump=config.json`, в файл `config.json` сохраняются все настройки приложения и работа продолжается

### EnableConfigDefGen

При вызове с ключом `--config_gen=X`, происходит печать описания параметров конфигурации в формате X и завершение работы.

Поддерживаемые форматы описания

* md - Markdown, для документирования
* mk - Makefile, для генерации первичных значений `.env`
* json - JSON, для внешних систем поддержки конфигураций

В форматах `md` и `mk` генератор учитывает все непустые `namespace` и
`env-namespace` по пути к параметру. Например, для групп `app` и `db`
с префиксами ENV `APP` и `DB` параметр `port` с тегом `env:"PORT"`
получает имя `--app.db.port` и переменную окружения `APP_DB_PORT`.

Генератор читает теги из типа конфигурации, поэтому показывает и группы
с `nil`-указателями. При нескольких тегах `default` Markdown перечисляет
все значения. В JSON поле `default` сохраняет первое значение, а `defaults`
содержит весь список. Для Makefile задайте разделитель, например
`env-delim:";"`. Без разделителя генератор оставляет список в комментарии,
чтобы переменная окружения не заменила его одной строкой.

В формате `mk` генератор комментирует числовые параметры без значения
по умолчанию, например `# HTTP_MAX_BODY_BYTES ?=`. Так при экспорте из
Makefile приложение сохраняет своё начальное значение. Если нужен ноль,
задайте `HTTP_MAX_BODY_BYTES=0`. Пустую строку `go-flags` не может
преобразовать в число.

## Почему github.com/jessevdk/go-flags ?

Как преимущества, были оценены возможности
1. инкапсулировать все настройки пакета в некую структуру, у которой есть значения по умолчанию и их изменения
пользователь может передать пакету минуя основное приложение (в т.ч. при изменении их списка код приложения менять не надо, достаточно перекомпилировать)
2. иметь удобный способ любую константу, которая в процессе эксплуатации может измениться, вынести в конфиг

### Минусы

Задача выбора из заданного списка вариантов решена Jesse van den Kieboom как перечисление нескольких `choice` в теге поля. Это расходится с `reflect.StructTag.Get`, который не может вернуть массив, и порождает оценки вроде [bad library design](https://github.com/dominikh/go-tools/issues/540).

Замечание линтера `duplicate struct tag "choice" (SA5008)` отключается директивой ` //lint:ignore SA5008 accepted as correct`.

## См также

* https://github.com/ilyakaznacheev/cleanenv
