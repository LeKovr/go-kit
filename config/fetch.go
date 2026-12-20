package config

// Часть кода в этом файле написана ИИ:
// Запрос: Имеется вложенная golang структура, каждом полю задан тег. Как посмотреть теги всех полей?
// https://chat.deepseek.com/a/chat/s/4d8221f2-fd41-4ad7-b1e6-d52ca5887fb5

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// GroupDef - атрибуты группы параметров.
type GroupDef struct {
	Items []Def `json:"items"`
}

// ItemDef - атрибуты параметра конфигурации.
type ItemDef struct {
	Type    string   `json:"type"`
	Default string   `json:"default,omitempty"`
	Options []string `json:"options,omitempty"`
	// Repeated defaults retain their order. Default remains the first value.
	Defaults []string `json:"defaults,omitempty"`
	EnvDelim string   `json:"env_delim,omitempty"`
	numeric  bool
}

// Def - атрибуты группы/параметра конфигурации.
type Def struct {
	Name        string    `json:"name"`
	Env         string    `json:"env,omitempty"`
	Description string    `json:"description,omitempty"`
	IsGroup     bool      `json:"is_group,omitempty"`
	Group       *GroupDef `json:"group,omitempty"`
	Item        *ItemDef  `json:"item,omitempty"`
}

var (
	// LineFormatMk - формат строк параметра для Makefile.
	LineFormatMk = "#- %s (%s) [%s]\n%-20s ?=%s\n"
	// HeaderFormatMk - формат строки названия группы параметров для Makefile.
	HeaderFormatMk = "\n# %s\n\n"

	// LineFormatMD - формат строки параметра для Markdown.
	LineFormatMD = "| %-20s | %-20s | %s | %s | %s |\n"
	// HeaderFormatMD - формат строки названия группы параметров для Markdown.
	HeaderFormatMD = "\n### %s%s\n\n"
	// TableHeaderMD - шапка таблицы группы параметров для Markdown.
	TableHeaderMD = `| Name | ENV | Type | Default | Description |` + "\n|------|-----|------|---------|-------------|"
)

// PrintConfig fetches config tags from obj struct and prints them in given format.
func PrintConfig(obj any, format string) {
	defs := FetchDefs(obj)
	// .md .mk .json
	if defs == nil {
		return
	}
	switch format {
	case "json":
		val, err := json.MarshalIndent(defs, "", "    ")
		if err != nil {
			//fmt.Errorf("failed to marshal JSON: %w", err)
		}
		fmt.Println(string(val))
	case "md":
		PrintConfigM(defs, false, "", "", "Main Options")
	case "mk":
		PrintConfigM(defs, true, "", "", "Main Options")
	}

}

// PrintConfigM выводит конфиг в формате Makefile (onlyEnv) или MarkDown.
func PrintConfigM(defs []Def, onlyEnv bool, namePrefix, envPrefix, title string) {

	var fieldsFound bool
	childs := []Def{}
	for _, def := range defs {
		if def.IsGroup {
			// Вложенные группы подключим позже (рекурсивно), в т.ч. без env-namespace
			childs = append(childs, def)
			continue
		}
		if onlyEnv && def.Env == "" {
			// В Makefile-формате выводим только параметры с ENV
			continue
		}
		if !fieldsFound {
			// Время вывести заголовок группы
			fieldsFound = true
			if !onlyEnv {
				np := namePrefix
				if np != "" {
					np = " {#" + np + "}"
				}
				fmt.Printf(HeaderFormatMD, title, np)
				fmt.Println(TableHeaderMD)
			} else {
				fmt.Printf(HeaderFormatMk, singleLine(title))
			}
		}
		typ := def.Item.Type
		d := def.Item.Default
		if def.Item.Options != nil {
			// заменим тип на список допустимых вариантов
			typ = strings.Join(def.Item.Options, ",")
		} else if typ == "bool" && d == "" {
			// у bool по умолчанию - false
			d = "false"
		}
		n := joinNamespace(namePrefix, def.Name, ".")
		e := joinNamespace(envPrefix, def.Env, "_")
		if onlyEnv {
			// Without env-delim go-flags would read a list as a single value.
			if len(def.Item.Defaults) > 1 {
				if def.Item.EnvDelim == "" {
					fmt.Printf("# %s (%s) %s: %s\n", singleLine(def.Description), typ, e, singleLine(strings.Join(def.Item.Defaults, ", ")))
					continue
				}
				d = strings.Join(def.Item.Defaults, def.Item.EnvDelim)
			}
			d = singleLine(d)
			value := ""
			if d != "" {
				value = " " + makeValue(d)
			} else if def.Item.numeric {
				// Exporting an empty number makes go-flags fail during parsing.
				e = "# " + e
			}
			fmt.Printf(LineFormatMk, singleLine(def.Description), singleLine(typ), d, e, value)
			continue
		}
		if def.Env == "" {
			e = "-"
		}
		if len(def.Item.Defaults) > 1 {
			values := make([]string, len(def.Item.Defaults))
			for i, value := range def.Item.Defaults {
				values[i] = markdownCode(value)
			}
			d = strings.Join(values, ", ")
		} else if d != "" {
			d = markdownCode(d)
		}
		fmt.Printf(LineFormatMD, markdownCell(n), markdownCell(e), markdownCell(typ), d, markdownCell(def.Description))
	}
	for _, def := range childs {
		// Подключаем вложенные группы
		np := joinNamespace(namePrefix, def.Name, ".")
		ep := joinNamespace(envPrefix, def.Env, "_")
		PrintConfigM(def.Group.Items, onlyEnv, np, ep, def.Description)
	}
}

// Группа без собственного namespace наследует префикс родителя.
func joinNamespace(prefix, name, sep string) string {
	if prefix == "" || name == "" {
		return prefix + name
	}
	return prefix + sep + name
}

func singleLine(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r", `\r`), "\n", `\n`)
}

func markdownCell(s string) string {
	return strings.NewReplacer("|", `\|`, "`", "\\`").Replace(singleLine(s))
}

func markdownCode(s string) string {
	s = strings.ReplaceAll(singleLine(s), "|", `\|`)
	fence := "`"
	for strings.Contains(s, fence) {
		fence += "`"
	}
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		s = " " + s + " "
	}
	return fence + s + fence
}

// GNU Make consumes one backslash to quote # and halves the preceding pairs.
func makeValue(s string) string {
	var b strings.Builder
	slashes := 0
	for _, c := range s {
		switch c {
		case '#':
			b.WriteString(strings.Repeat(`\`, slashes+1))
		case '$':
			b.WriteByte('$')
		}
		b.WriteRune(c)
		if c == '\\' {
			slashes++
		} else {
			slashes = 0
		}
	}
	if slashes != 0 {
		b.WriteString("$()") // keep the newline from becoming a continuation
	}
	return b.String()
}

// FetchDefs reads tags from the type, including groups behind nil pointers.
func FetchDefs(obj any) []Def {
	return fetchDefs(reflect.TypeOf(obj), make(map[reflect.Type]bool))
}

func fetchDefs(t reflect.Type, path map[reflect.Type]bool) []Def {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct || path[t] {
		return nil
	}
	path[t] = true
	defer delete(path, t)

	defs := []Def{}
	for i := range t.NumField() {
		field := t.Field(i)
		if !field.IsExported() && !field.Anonymous {
			continue
		}
		def := fetchFields(field.Tag)
		if def == nil {
			continue
		}
		ft := field.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		switch {
		case def.IsGroup:
			items := fetchDefs(ft, path)
			if items == nil {
				continue
			}
			def.Group = &GroupDef{Items: items}
		case ft.Kind() == reflect.Struct && def.Name == "":
			defs = append(defs, fetchDefs(ft, path)...)
			continue
		default:
			def.Item.Type = ft.String()
			// Use the underlying kind for named numbers, including time.Duration.
			def.Item.numeric = ft.Kind() >= reflect.Int && ft.Kind() <= reflect.Float64
		}
		defs = append(defs, *def)
	}
	return defs
}

// StructTag.Get only returns the first occurrence of a key.
var repeatedTag = regexp.MustCompile(`(?:^| )(choice|default):("(?:\\.|[^"\\])*")`)

func fetchFields(tag reflect.StructTag) *Def {
	if tag.Get("hidden") != "" || tag.Get("no-flag") != "" {
		return nil
	}
	if group := tag.Get("group"); group != "" {
		return &Def{
			Name: tag.Get("namespace"), Env: tag.Get("env-namespace"),
			Description: group, IsGroup: true,
		}
	}
	item := &ItemDef{Default: tag.Get("default")}
	var defaults []string
	for _, match := range repeatedTag.FindAllStringSubmatch(string(tag), -1) {
		value, err := strconv.Unquote(match[2])
		if err != nil {
			continue
		}
		if match[1] == "choice" {
			item.Options = append(item.Options, value)
		} else {
			defaults = append(defaults, value)
		}
	}
	if len(defaults) > 1 {
		item.Defaults = defaults
		item.EnvDelim = tag.Get("env-delim")
	}
	name := tag.Get("long")
	if name == "" {
		name = tag.Get("positional-arg-name")
	}
	return &Def{Name: name, Env: tag.Get("env"), Description: tag.Get("description"), Item: item}
}
