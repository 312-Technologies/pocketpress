package markdown

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
)

// Preserve the complete source when splitting into basic Lexical nodes would
// lose formatting, reference definitions or nested Markdown.
func prepareGFM(doc ast.Node, source []byte) bool {
	extended := false
	var tasks []*east.TaskCheckBox
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch t := n.(type) {
			case *east.Table, *ast.AutoLink, *east.Strikethrough:
				extended = true
			case *east.TaskCheckBox:
				extended = true
				tasks = append(tasks, t)
			case *ast.CodeSpan:
				if _, math := t.AttributeString("class"); math {
					extended = true
				}
			case *ast.FencedCodeBlock:
				switch strings.ToLower(string(t.Language(source))) {
				case "mermaid", "math", "katex":
					extended = true
				}
			case *ast.Blockquote:
				if markCallout(t, source) {
					extended = true
				}
			}
		}
		return ast.WalkContinue, nil
	})
	// Replace after traversal so siblings aren't skipped. Use the same
	// read-only symbols as the browser without allowing input elements.
	for _, task := range tasks {
		label := "☐ "
		if task.IsChecked {
			label = "☑ "
		}
		parent := task.Parent()
		parent.ReplaceChild(parent, task, ast.NewString([]byte(label)))
	}
	return extended
}

func markCallout(quote *ast.Blockquote, source []byte) bool {
	p, ok := quote.FirstChild().(*ast.Paragraph)
	if !ok || p.Lines().Len() == 0 {
		return false
	}
	line := p.Lines().At(0)
	marker := strings.ToLower(strings.TrimSpace(string(line.Value(source))))
	switch marker {
	case "[!note]", "[!tip]", "[!important]", "[!warning]", "[!caution]":
	default:
		return false
	}
	kind := marker[2 : len(marker)-1]
	quote.SetAttributeString("class", []byte("pp-callout-"+kind))
	// The parser may split the marker into several inline text nodes.
	for c := p.FirstChild(); c != nil; c = p.FirstChild() {
		text, ok := c.(*ast.Text)
		if !ok || text.Segment.Start >= line.Stop {
			break
		}
		p.RemoveChild(p, c)
	}
	label := ast.NewParagraph()
	strong := ast.NewEmphasis(2)
	strong.AppendChild(strong, ast.NewString([]byte(strings.ToUpper(kind[:1])+kind[1:])))
	label.AppendChild(label, strong)
	quote.InsertBefore(quote, p, label)
	if !p.HasChildren() {
		quote.RemoveChild(quote, p)
	}
	return true
}
