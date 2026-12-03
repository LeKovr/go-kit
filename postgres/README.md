# go-kit/postgres

`postgres.Open(ctx, cfg, opts...)` создаёт `*pgxpool.Pool` и возвращает его после успешного `Ping`. При ошибке проверки модуль закрывает созданный пул. После успешного открытия пул закрывает приложение.

## Подключение из main

Пример читает настройки через `go-kit/config`, подключается и выполняет запрос.

```go
package main

import (
	"context"
	"os"

	"github.com/LeKovr/go-kit/config"
	"github.com/LeKovr/go-kit/postgres"
)

func main() {
	config.Close(run(context.Background()), os.Exit)
}

func run(ctx context.Context) error {
	var cfg struct {
		DB postgres.Config `group:"PostgreSQL" namespace:"db" env-namespace:"DB"`
	}
	if err := config.Open(&cfg); err != nil {
		return err
	}

	pool, err := postgres.Open(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, "SELECT 1")
	return err
}
```

## Подключение из main с трассировкой и метриками

Для экспорта включите `OTEL_ENABLE_TRACES=true` и `OTEL_ENABLE_METRICS=true`.
Адрес OTLP/gRPC Collector задаётся через `OTEL_EXPORTER_OTLP_ENDPOINT`, по умолчанию `http://localhost:4317`.

```go
package main

import (
	"context"
	"errors"
	"os"

	"github.com/LeKovr/go-kit/config"
	"github.com/LeKovr/go-kit/observability"
	"github.com/LeKovr/go-kit/postgres"
	"github.com/exaring/otelpgx"
)

func main() {
	config.Close(run(context.Background()), os.Exit)
}

func run(ctx context.Context) (err error) {
	var cfg struct {
		DB   postgres.Config      `group:"PostgreSQL" namespace:"db" env-namespace:"DB"`
		OTel observability.Config `group:"OpenTelemetry" namespace:"otel" env-namespace:"OTEL"`
	}
	if err := config.Open(&cfg); err != nil {
		return err
	}

	obs, err := observability.New(ctx, cfg.OTel, "reports", "dev")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, obs.Shutdown(context.WithoutCancel(ctx))) }()

	pool, err := postgres.Open(ctx, cfg.DB,
		postgres.WithTracer(obs.PGXTracer(otelpgx.WithDisableSQLStatementInAttributes())),
	)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := obs.RecordPGXPoolStats(pool); err != nil {
		return err
	}
	ctx, span := obs.Tracer("reports").Start(ctx, "check database")
	defer span.End()
	_, err = pool.Exec(ctx, "SELECT 1")
	return err
}
```

`WithTracer` устанавливает tracer до открытия первого соединения. Метрики регистрируются один раз для уже открытого пула. В самостоятельном `main` вызов `Start` создаёт родительский span для SQL-запроса. В обработчике HTTP или NATS ту же роль выполняет контекст входящего запроса. Возвращаемый пул можно передать в сгенерированный sqlc конструктор `db.New(pool)` при `sql_package: pgx/v5`. Контекст обработчика передаётся в методы запросов, чтобы SQL-операция попала в трассу запроса.

## Настройки

В примерах `DB_DSN` и `--db.dsn` задают строку подключения. Для каждого параметра pgx использует явное значение из DSN, затем переменную окружения процесса, затем значение по умолчанию.

```dotenv
DB_DSN="dbname=reports"
PGDATABASE=main
PGHOST=postgres-a
PGUSER=worker
```

Приложение подключится к базе `reports` на `postgres-a` от имени `worker`.
При пустом `DB_DSN` будет выбрана база `main`. Параметры пула также можно указать в DSN, например `pool_max_conns=10`.

`DB_STARTUP_TIMEOUT` или `--db.startup_timeout` задаёт время ожидания при открытии пула. Значение по умолчанию и явный ноль дают 5 секунд. Отрицательное значение вызывает ошибку. Более ранний deadline родительского контекста имеет приоритет. Для рабочих запросов приложение передаёт собственный контекст.

### Параметры пула

После разбора DSN `Open` применяет явно заданные поля `postgres.Config`, затем выполняет переданные `postgres.Option` по порядку. Восемь полей ниже необязательны. Значение `nil` сохраняет результат разбора DSN для каждого из них. В окружении для этого достаточно пропустить переменную или закомментировать её в `.env`. Пустая строка не является числом или длительностью.

| Поле Go | ENV при группе `DB` | Что задаёт | По умолчанию в pgx v5.13.0 |
|---|---|---|---|
| `MaxConns` | `DB_MAX_CONNS` | Максимум соединений в одном пуле | `max(4, runtime.NumCPU())` |
| `MinConns` | `DB_MIN_CONNS` | Минимальный размер пула, который он старается поддерживать | `0` |
| `MinIdleConns` | `DB_MIN_IDLE_CONNS` | Сколько свободных соединений пул старается держать для новых запросов | `0` |
| `MaxConnLifetime` | `DB_MAX_CONN_LIFETIME` | Срок жизни соединения | `1h` |
| `MaxConnLifetimeJitter` | `DB_MAX_CONN_LIFETIME_JITTER` | Максимальная случайная добавка к сроку жизни, чтобы разнести переподключения по времени | `0s` |
| `MaxConnIdleTime` | `DB_MAX_CONN_IDLE_TIME` | После какого времени простоя соединение можно закрыть при проверке пула | `30m` |
| `HealthCheckPeriod` | `DB_HEALTH_CHECK_PERIOD` | Интервал фоновых проверок пула | `1m` |
| `PingTimeout` | `DB_PING_TIMEOUT` | Лимит проверки живости соединения при его выдаче из пула | `0s` (только deadline контекста) |

У этих полей нет стандартных переменных `PG*`. Все восемь также доступны в DSN через ключи с префиксом `pool_`. Например, `pool_ping_timeout=500ms` задаёт лимит проверки соединения. Явный `DB_PING_TIMEOUT=0s` снимает этот дополнительный лимит.

```dotenv
DB_DSN="dbname=reports pool_min_conns=4 pool_max_conns=20"
DB_MIN_CONNS=0
DB_PING_TIMEOUT=500ms
```

При запуске с `--db.max_conns=8` размер пула ограничен восемью соединениями, минимум равен нулю, проверка живости ограничена 500 мс. Если убрать `DB_MIN_CONNS`, минимум снова будет равен четырём. CLI имеет приоритет над ENV для того же поля.

`MaxConns` и `HealthCheckPeriod` должны быть положительными. Оба минимума соединений задаются в пределах от нуля до `MaxConns`. Остальные длительности допускают ноль. Указатель на ноль применяет явное значение. В частности, при нулевом сроке жизни без jitter соединение сразу достигает предельного возраста, а нулевой `PingTimeout` снимает дополнительный лимит времени проверки.

[Полный пример сервиса с трассировкой и метриками](../observability/example/main.go)
