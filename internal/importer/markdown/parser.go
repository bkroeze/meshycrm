package markdown

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type ParsedNote struct {
	Title string
	Text  string
}

func Parse(source []byte) (ParsedNote, error) {
	reader := text.NewReader(source)
	doc := goldmark.DefaultParser().Parse(reader)
	var title string
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || title != "" {
			return ast.WalkContinue, nil
		}
		heading, ok := node.(*ast.Heading)
		if !ok || heading.Level != 1 {
			return ast.WalkContinue, nil
		}
		var parts []string
		for child := heading.FirstChild(); child != nil; child = child.NextSibling() {
			if textNode, ok := child.(*ast.Text); ok {
				parts = append(parts, string(textNode.Segment.Value(source)))
			}
		}
		title = strings.TrimSpace(strings.Join(parts, " "))
		return ast.WalkStop, nil
	})
	if title == "" {
		title = firstNonEmptyLine(source)
	}
	return ParsedNote{Title: title, Text: plainText(source)}, nil
}

func firstNonEmptyLine(source []byte) string {
	for _, line := range bytes.Split(source, []byte("\n")) {
		value := strings.TrimSpace(strings.TrimPrefix(string(line), "#"))
		if value != "" {
			return value
		}
	}
	return "Untitled note"
}

func plainText(source []byte) string {
	lines := strings.Split(string(source), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(strings.TrimLeft(line, "#-* "))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
