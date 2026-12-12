package markdown

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// Use Goldmark's code-span renderer to preserve and HTML-escape TeX. Delimiters
// inside backticks or fenced code never reach this inline parser.
type mathParser struct{}

func (mathParser) Trigger() []byte { return []byte{'$'} }

func (mathParser) Parse(_ ast.Node, reader text.Reader, _ parser.Context) ast.Node {
	line, _ := reader.PeekLine()
	if len(line) < 2 || line[1] == ' ' || line[1] == '\t' || line[1] == '\n' {
		return nil
	}
	start, pos := reader.Position()
	display := line[1] == '$'
	width := 1
	class := "language-math"
	if display {
		width = 2
		class = "language-math-display"
	}
	reader.Advance(width)
	span := ast.NewCodeSpan()
	span.SetAttributeString("class", []byte(class))
	for {
		line, seg := reader.PeekLine()
		if len(line) == 0 {
			break
		}
		for i := 0; i < len(line); i++ {
			if line[i] == '\\' {
				i++
				continue
			}
			if !display && line[i] == '`' {
				break
			}
			if line[i] != '$' {
				continue
			}
			if display {
				if !bytes.HasPrefix(line[i:], []byte("$$")) {
					continue
				}
			} else if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' ||
				(i+1 < len(line) && (line[i+1] == '$' || (line[i+1] >= '0' && line[i+1] <= '9'))) {
				break
			}
			if i > 0 {
				span.AppendChild(span, ast.NewRawTextSegment(seg.WithStop(seg.Start+i)))
			}
			reader.Advance(i + width)
			return span
		}
		if !display {
			break
		}
		span.AppendChild(span, ast.NewRawTextSegment(seg))
		reader.AdvanceLine()
	}
	reader.SetPosition(start, pos)
	return nil
}
