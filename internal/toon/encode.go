package toon

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

type Builder struct {
	lines []string
}

func New() *Builder {
	return &Builder{}
}

func (b *Builder) Scalar(key string, value any) {
	b.lines = append(b.lines, fmt.Sprintf("%s: %s", key, Value(value)))
}

func (b *Builder) Raw(line string) {
	b.lines = append(b.lines, line)
}

func (b *Builder) Object(key string, fn func(*Builder)) {
	b.lines = append(b.lines, key+":")
	child := &Builder{}
	fn(child)
	for _, line := range child.lines {
		b.lines = append(b.lines, "  "+line)
	}
}

func (b *Builder) List(key string, values []string) {
	b.lines = append(b.lines, fmt.Sprintf("%s[%d]:", key, len(values)))
	for _, value := range values {
		b.lines = append(b.lines, "  - "+Value(value))
	}
}

func (b *Builder) Help(commands []string) {
	if len(commands) == 0 {
		return
	}
	b.lines = append(b.lines, fmt.Sprintf("help[%d]:", len(commands)))
	for _, command := range commands {
		b.lines = append(b.lines, "  "+command)
	}
}

func (b *Builder) Table(key string, columns []string, rows [][]string) {
	b.lines = append(b.lines, fmt.Sprintf("%s[%d]{%s}:", key, len(rows), strings.Join(columns, ",")))
	for _, row := range rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = Value(cell)
		}
		b.lines = append(b.lines, "  "+strings.Join(cells, ","))
	}
}

func (b *Builder) String() string {
	return strings.Join(b.lines, "\n")
}

func Value(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case bool:
		if v {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case fmt.Stringer:
		return quoteString(v.String())
	default:
		return quoteString(fmt.Sprint(v))
	}
}

var numericPattern = regexp.MustCompile(`^[+-]?(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?$`)

func quoteString(value string) string {
	if !mustQuote(value) {
		return value
	}
	var out strings.Builder
	out.WriteByte('"')
	for _, r := range value {
		switch r {
		case '\\':
			out.WriteString(`\\`)
		case '"':
			out.WriteString(`\"`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		default:
			if r < 0x20 {
				out.WriteString(fmt.Sprintf(`\u%04x`, r))
			} else {
				out.WriteRune(r)
			}
		}
	}
	out.WriteByte('"')
	return out.String()
}

func mustQuote(value string) bool {
	if value == "" {
		return true
	}
	if strings.TrimSpace(value) != value {
		return true
	}
	switch value {
	case "true", "false", "null", "-":
		return true
	}
	if strings.HasPrefix(value, "-") {
		return true
	}
	if numericPattern.MatchString(value) {
		return true
	}
	for _, r := range value {
		if r < 0x20 || strings.ContainsRune(`:,"\[]{}`, r) {
			return true
		}
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}
