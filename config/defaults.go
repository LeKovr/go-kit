package config

// Code from Sonnet-4.6

import (
	"fmt"
	"reflect"
	"time"

	flags "github.com/jessevdk/go-flags"
)

// Defaults returns a copy of src with zero-value fields filled from default
// tags. It ignores environment variables, command-line arguments and required
// flags. Use Open to load configuration from the environment and command line.
func Defaults[T any](src T) (T, error) {
	var result, zero T
	p := flags.NewNamedParser("", flags.None)
	if _, err := p.AddGroup("Application Options", "", &result); err != nil {
		return zero, err
	}
	if err := applyCommandDefaults(p.Command); err != nil {
		return zero, err
	}

	overrideNonZero(reflect.ValueOf(&result).Elem(), reflect.ValueOf(src))
	return result, nil
}

func applyCommandDefaults(cmd *flags.Command) error {
	if err := applyGroupDefaults(cmd.Group); err != nil {
		return err
	}
	for _, sub := range cmd.Commands() {
		if err := applyCommandDefaults(sub); err != nil {
			return err
		}
	}
	return nil
}

func applyGroupDefaults(group *flags.Group) error {
	// Option.Set uses go-flags conversions without ParseArgs' ENV and shell completion.
	for _, opt := range group.Options() {
		for _, value := range opt.Default {
			if err := opt.Set(&value); err != nil {
				if _, ok := err.(*flags.Error); ok {
					return err
				}
				return &flags.Error{
					Type:    flags.ErrMarshal,
					Message: fmt.Sprintf("invalid default for flag %s: %v", opt, err),
				}
			}
		}
	}
	for _, sub := range group.Groups() {
		if err := applyGroupDefaults(sub); err != nil {
			return err
		}
	}
	return nil
}

// overrideNonZero copies non-zero fields from src on top of dst so that
// explicit caller values always win over defaults.
// It recurses into struct fields so nested groups are handled transparently.
func overrideNonZero(dst, src reflect.Value) {
	t := src.Type()
	for i := 0; i < t.NumField(); i++ {
		sf := src.Field(i)
		df := dst.Field(i)

		if !df.CanSet() {
			continue
		}

		switch sf.Kind() {
		case reflect.Struct:
			// time.Time and similar leaf structs must be copied whole, not
			// recursed into field-by-field.
			if sf.Type() == reflect.TypeOf(time.Time{}) {
				if !sf.IsZero() {
					df.Set(sf)
				}
			} else {
				overrideNonZero(df, sf)
			}
		default:
			if !sf.IsZero() {
				df.Set(sf)
			} else if df.Kind() == reflect.Map && df.IsNil() {
				// go-flags initializes map options even without a default tag.
				tag := t.Field(i).Tag
				isOption := tag.Get("long") != "" || tag.Get("short") != "" || tag.Get("ini-name") != ""
				if isOption && tag.Get("no-flag") == "" {
					df.Set(reflect.MakeMap(df.Type()))
				}
			}
		}
	}
}
