package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var (

	// Values might be set from caller in SetApplicationVersion function.
	application = "app"
	version     = "0.0-dev"
)

// EnableShowVersion при включении в Config добавляет поддержку `--version`.
type EnableShowVersion struct {
	// GoKitConfigShowVersionOption - флаг для вывода версии приложения.
	GoKitConfigShowVersionOption bool `description:"Show version and exit" long:"version"`
}

// IsShowVersionRequested доступен, если в структуру встроен `EnableShowVersion`.
type IsShowVersionRequested interface {
	GoKitConfigShowVersionRequested() error
}

// Проверяем, что EnableShowVersion implements IsShowVersionRequested.
var _ IsShowVersionRequested = (*EnableShowVersion)(nil)

func (opt EnableShowVersion) GoKitConfigShowVersionRequested() error {
	if opt.GoKitConfigShowVersionOption {
		fmt.Println(application, version)
		return ErrVersion
	}
	return nil
}

func SetApplicationVersion(app, ver string) {
	application = app
	version = ver
}

// EnableConfigDefGen содержит настройки для поддержки `config_gen`.
type EnableConfigDefGen struct {
	GoKitConfigDefGenOption string `description:"Generate and print config definition in given format and exit (default: '', means skip)" long:"config_gen" env:"CONFIG_GEN" choice:"" choice:"json" choice:"md" choice:"mk"`
}

type IsDefGenRequested interface {
	GoKitConfigDefGenRequested(cfg any) error
}

var _ IsDefGenRequested = (*EnableConfigDefGen)(nil)

func (opt EnableConfigDefGen) GoKitConfigDefGenRequested(cfg any) error {
	if opt.GoKitConfigDefGenOption != "" {
		PrintConfig(cfg, opt.GoKitConfigDefGenOption)
		return ErrConfGen
	}
	return nil
}

// Generate содержит настройки для поддержки `config_gen`.
type EnableConfigDump struct {
	// GoKitConfigRequestForConfGen
	GoKitConfigDumpOption string `description:"Dump config dest filename" long:"config_dump" env:"CONFIG_DUMP"`
}

type IsDumpRequested interface {
	GoKitConfigDumpRequested(cfg any) error
}

var _ IsDumpRequested = (*EnableConfigDump)(nil)

func (opt EnableConfigDump) GoKitConfigDumpRequested(cfg any) error {
	if opt.GoKitConfigDumpOption != "" {
		if err := SaveJSON(opt.GoKitConfigDumpOption, cfg); err != nil {
			return err
		}
	}
	return nil
}

func ProcessOptions(cfg any) error {

	if v, ok := cfg.(IsShowVersionRequested); ok {
		if err := v.GoKitConfigShowVersionRequested(); err != nil {
			return err
		}
	}
	if v, ok := cfg.(IsDefGenRequested); ok {
		if err := v.GoKitConfigDefGenRequested(cfg); err != nil {
			return err
		}
	}
	if v, ok := cfg.(IsDumpRequested); ok {
		if err := v.GoKitConfigDumpRequested(cfg); err != nil {
			return err
		}
	}
	return nil
}

// SaveJSON заменяет файл только после успешной записи и закрытия временного
// файла в том же каталоге. Новый файл создаётся с правами 0600 до применения umask.
func SaveJSON(fileName string, data any) error {
	val, err := json.MarshalIndent(data, "", "    ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	file, err := os.CreateTemp(filepath.Dir(fileName), ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary file for %s: %w", fileName, err)
	}

	_, writeErr := file.Write(val)
	err = errors.Join(writeErr, file.Close())
	if err == nil {
		err = os.Rename(file.Name(), fileName)
	}
	if err != nil {
		removeErr := os.Remove(file.Name())
		return fmt.Errorf("failed to save JSON to %s: %w", fileName, errors.Join(err, removeErr))
	}

	return nil
}
