package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
	flags "github.com/jessevdk/go-flags"
)

const (
	// ExitNormal means there is no errors
	ExitNormal = iota
	// ExitError returned on application error
	ExitError
	// ExitBadArgs returned on config parse error
	ExitBadArgs
	// ExitHelp returned when help was requested
	ExitHelp
)

var validate = validator.New(validator.WithRequiredStructEnabled())

var (
	// ErrHelpRequest returned when help requested
	ErrHelpRequest = errors.New("help requested")
	// ErrPrinted returned after showing error message
	ErrPrinted = errors.New("error printed")
	// ErrVersion returned after showing app version
	ErrVersion = errors.New("version printed")
	// ErrConfGen returned after config generation
	ErrConfGen = errors.New("config printed")
)

// ErrBadArgsContainer holds config parse error
type ErrBadArgsContainer struct {
	err error
}

// Error returns inner Error()
func (e ErrBadArgsContainer) Error() string {
	return e.err.Error()
}

func addValidationHelp(cmd *flags.Command) {
	addGroupValidationHelp(cmd.Group)
	for _, sub := range cmd.Commands() {
		addValidationHelp(sub)
	}
}

func addGroupValidationHelp(group *flags.Group) {
	for _, opt := range group.Options() {
		rule := opt.Field().Tag.Get("validate")
		if rule != "" && rule != "-" {
			opt.Description = strings.TrimSpace(opt.Description + " (validate: " + rule + ")")
		}
	}
	for _, sub := range group.Groups() {
		addGroupValidationHelp(sub)
	}
}

// go-flags exposes option tags but not the field tags of its groups.
func printGroupValidationHelp(defs []Def, parent string) {
	for _, def := range defs {
		if def.Group == nil {
			continue
		}
		path := def.Description
		if parent != "" {
			path = parent + " / " + path
		}
		if rule := def.Group.Validate; rule != "" {
			fmt.Printf("%s (validate: %s)\n", path, rule)
		}
		printGroupValidationHelp(def.Group.Items, path)
	}
}

type validationError string

func (e validationError) Error() string { return string(e) }

// Validate checks the validate tags of cfg and its nested fields.
func Validate(cfg any) error {
	err := validate.Struct(cfg)
	fields, ok := err.(validator.ValidationErrors)
	if !ok {
		return err
	}
	messages := make([]string, 0, len(fields))
	for _, field := range fields {
		rule := field.Tag()
		// For alternatives validator already includes each parameter in Tag().
		if param := field.Param(); param != "" && !strings.Contains(rule, "|") {
			rule += "=" + param
		}
		messages = append(messages, fmt.Sprintf("%s: failed validation rule '%s'", field.Namespace(), rule))
	}
	return validationError(strings.Join(messages, "\n"))
}

// Open loads flags from args (if given) or command flags and ENV otherwise
func Open(cfg any, args ...string) (err error) {
	p := flags.NewParser(cfg, flags.Default) //  HelpFlag | PrintErrors | PassDoubleDash
	addValidationHelp(p.Command)
	var displayErr error
	p.CommandHandler = func(cmd flags.Commander, args []string) error {
		displayErr = processDisplayOptions(cfg)
		if displayErr != nil || cmd == nil {
			return nil
		}
		return cmd.Execute(args)
	}
	if len(args) == 0 {
		_, err = p.Parse()
	} else {
		_, err = p.ParseArgs(args)
	}
	if err != nil {
		if e, ok := err.(*flags.Error); ok && e.Type == flags.ErrHelp {
			printGroupValidationHelp(FetchDefs(cfg), "")
			return ErrHelpRequest
		}
		return ErrBadArgsContainer{err}
	}
	if displayErr != nil {
		return displayErr
	}
	if len(p.Commands()) == 0 {
		if err := Validate(cfg); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return ErrBadArgsContainer{err}
		}
	}
	return processDumpOption(cfg)
}

// Close runs exit after deferred cleanups have run
func Close(e error, exitFunc func(code int)) {
	if e == nil {
		exitFunc(ExitNormal)
		return
	}
	code := ExitError
	switch {
	case errors.Is(e, ErrHelpRequest):
		code = ExitHelp
	case errors.Is(e, ErrVersion), errors.Is(e, ErrConfGen):
		code = ExitNormal
	case errors.Is(e, ErrPrinted):
		// error was already printed
	case errors.As(e, new(validationError)):
		fmt.Fprintln(os.Stderr, e)
		code = ExitBadArgs
	case errors.As(e, &ErrBadArgsContainer{}):
		code = ExitBadArgs
	default:
		slog.Error("Application error", "err", e)
	}

	exitFunc(code)
}
