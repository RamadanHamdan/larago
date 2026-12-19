package models

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

// TextArray reads and writes a PostgreSQL one-dimensional text[] column.
type TextArray []string

var arrayEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

func (a TextArray) Value() (driver.Value, error) {
	quoted := make([]string, len(a))
	for i, item := range a {
		quoted[i] = `"` + arrayEscaper.Replace(item) + `"`
	}

	return "{" + strings.Join(quoted, ",") + "}", nil
}

func (a *TextArray) Scan(src any) error {
	var text string
	switch src := src.(type) {
	case string:
		text = src
	case []byte:
		text = string(src)
	case nil:
		*a = nil

		return nil
	default:
		return fmt.Errorf("models: cannot scan %T into TextArray", src)
	}

	*a = TextArray{}
	var item strings.Builder
	quoted, wasQuoted, escaped := false, false, false
	body := strings.TrimSuffix(strings.TrimPrefix(text, "{"), "}")
	if body == "" {
		return nil
	}
	for _, r := range body + "," {
		switch {
		case escaped:
			item.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			quoted, wasQuoted = !quoted, true
		case r == ',' && !quoted:
			value := item.String()
			if value == "NULL" && !wasQuoted {
				value = ""
			}
			*a = append(*a, value)
			item.Reset()
			wasQuoted = false
		default:
			item.WriteRune(r)
		}
	}

	return nil
}
