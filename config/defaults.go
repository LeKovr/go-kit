package config

// Code from Sonnet-4.6

import (
	"fmt"
	"reflect"

	flags "github.com/jessevdk/go-flags"
)

// Defaults returns a copy of src with zero-value fields filled from default
// tags. It ignores environment variables, command-line arguments and required
// flags. Use Open to load configuration from the environment and command line.
func Defaults[T any](src T) (T, error) {
	var defaults, zero T
	p := flags.NewNamedParser("", flags.None)
	if _, err := p.AddGroup("Application Options", "", &defaults); err != nil {
		return zero, err
	}
	if err := applyCommandDefaults(p.Command); err != nil {
		return zero, err
	}

	fillDefaults(reflect.ValueOf(&src).Elem(), reflect.ValueOf(defaults))
	return src, nil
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

// Start with the caller's value copy so private fields remain intact.
// A struct used as a single option (e.g. netip.Addr) is an atomic value.
func fillDefaults(dst, defaults reflect.Value) {
	for i := range dst.NumField() {
		field := dst.Field(i)
		if !field.CanSet() {
			continue
		}
		tag := dst.Type().Field(i).Tag
		if tag.Get("no-flag") != "" {
			continue
		}
		def := defaults.Field(i)
		option := tag.Get("long") != "" || tag.Get("short") != "" || tag.Get("ini-name") != ""
		if !option {
			switch field.Kind() {
			case reflect.Struct:
				fillDefaults(field, def)
				continue
			case reflect.Pointer:
				// go-flags allocated a struct for a nested group. Merge into
				// a fresh copy, never through the caller's pointer.
				if field.Type().Elem().Kind() == reflect.Struct && !def.IsNil() {
					group := reflect.New(field.Type().Elem())
					if !field.IsNil() {
						group.Elem().Set(field.Elem())
					}
					fillDefaults(group.Elem(), def.Elem())
					field.Set(group)
					continue
				}
			}
		}
		if field.IsZero() {
			field.Set(def)
			// Match go-flags for map options without a default tag.
			if option && field.Kind() == reflect.Map && field.IsNil() {
				field.Set(reflect.MakeMap(field.Type()))
			}
		}
	}
}
