package publicapi

import (
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/pocketpress/pocketpress/internal/content"
	"github.com/pocketpress/pocketpress/internal/content/htmlconv"
)

// Each editor node has a small public rendering contract. Editor/plugin state
// outside these fields stays private, including on nodes imported through the API.
var blockFields = map[string][]string{
	"paragraph": {}, "heading": {"tag"}, "quote": {}, "list": {"listType", "tag", "start"},
	"listitem": {"checked", "value"}, "link": {"url", "title"}, "text": {"text"},
	"code": {"language"}, "code-highlight": {"text", "highlightType"}, "tab": {"text"},
	"linebreak": {}, "image": {"src", "altText", "width", "height", "alignment"},
	"horizontalrule": {}, "form-embed": {"slug"},
}

type publicBlock map[string]any

func detailDTO(r *http.Request, p content.Post) postDTO {
	dto := toPostDTO(p)
	if r.URL.Query().Get("include") == "blocks" {
		blocks := publishedBlocks(p.Row.ContentJSON, p.Row.ContentHTML)
		dto.Blocks = &blocks
	}
	return dto
}

func publishedBlocks(state, body string) []publicBlock {
	if blocks, ok := readBlocks(state); ok {
		return blocks
	}
	if strings.TrimSpace(body) != "" {
		if converted, err := htmlconv.Convert(body); err == nil {
			if blocks, ok := readBlocks(converted.ContentJSON); ok {
				return blocks
			}
		}
	}
	return []publicBlock{}
}

func readBlocks(state string) ([]publicBlock, bool) {
	var doc struct {
		Root struct {
			Type     string
			Children []map[string]any
		}
	}
	if json.Unmarshal([]byte(state), &doc) != nil || doc.Root.Type != "root" || doc.Root.Children == nil {
		return nil, false
	}
	blocks := make([]publicBlock, 0, len(doc.Root.Children))
	for _, node := range doc.Root.Children {
		block, ok := projectBlock(node, 0)
		if !ok {
			return nil, false
		}
		blocks = append(blocks, block)
	}
	return blocks, true
}

func projectBlock(node map[string]any, depth int) (publicBlock, bool) {
	kind, _ := node["type"].(string)
	fields, known := blockFields[kind]
	if !known || depth > 128 {
		return nil, false
	}
	block := publicBlock{"type": kind}
	for _, key := range append([]string{"version", "format", "direction", "indent"}, fields...) {
		if v, ok := publicField(kind, key, node[key]); ok {
			block[key] = v
		}
	}
	if children, ok := node["children"].([]any); ok {
		out := make([]publicBlock, 0, len(children))
		for _, child := range children {
			next, _ := child.(map[string]any)
			projected, ok := projectBlock(next, depth+1)
			if !ok {
				return nil, false
			}
			out = append(out, projected)
		}
		block["children"] = out
	}
	return block, true
}

func publicField(kind, key string, value any) (any, bool) {
	switch key {
	case "version", "indent", "start", "value", "width", "height":
		n, ok := value.(float64)
		return n, ok && n == math.Trunc(n) && n >= 0
	case "checked":
		b, ok := value.(bool)
		return b, ok
	case "format":
		if kind == "text" || kind == "code-highlight" || kind == "tab" {
			n, ok := value.(float64)
			return n, ok && n == math.Trunc(n) && n >= 0
		}
	}
	s, ok := value.(string)
	if !ok {
		return nil, false
	}
	switch key {
	case "tag":
		if kind == "heading" {
			return s, slices.Contains([]string{"h1", "h2", "h3", "h4", "h5", "h6"}, s)
		}
		return s, s == "ol" || s == "ul"
	case "url", "src":
		return s, publicBlockURL(s, key == "src")
	}
	return s, true
}

func publicBlockURL(value string, image bool) bool {
	if strings.TrimSpace(value) != value || strings.Contains(value, "\\") {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || u.User != nil {
		return false
	}
	switch u.Scheme {
	case "", "https", "http":
		return true
	case "mailto", "tel":
		return !image
	}
	return false
}
