package publicapi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pocketpress/pocketpress/internal/content"
)

func TestDetailBlockProjection(t *testing.T) {
	var post content.Post
	post.Row.ContentJSON = `{"root":{"type":"root","children":[{"type":"heading","tag":"h2","private":"hidden","children":[{"type":"text","format":1,"text":"First"}]},{"type":"list","children":[{"type":"listitem","children":[{"type":"link","url":"https://example.com","children":[{"type":"text","text":"Second"}]}]}]},{"type":"image","src":"/media/a","altText":"Cover"}]}}`
	plain := detailDTO(httptest.NewRequest("GET", "/posts/story", nil), post)
	full := detailDTO(httptest.NewRequest("GET", "/posts/story?include=blocks", nil), post)
	if plain.Blocks != nil || full.Blocks == nil || len(*full.Blocks) != 3 || postETag(plain) == postETag(full) {
		t.Fatal("wrong representation or ETag")
	}
	b, _ := json.Marshal(full.Blocks)
	for _, want := range []string{`"tag":"h2"`, `"format":1`, `"text":"Second"`, `"altText":"Cover"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(string(b), "hidden") {
		t.Fatal("exposed editor-only field")
	}
	if (*full.Blocks)[0]["type"] != "heading" || (*full.Blocks)[1]["type"] != "list" {
		t.Fatal("incorrect block order")
	}
}

func TestBlocksFromLegacyContent(t *testing.T) {
	for _, raw := range []string{"{}", "invalid"} {
		b := publishedBlocks(raw, "<h2>Legacy</h2><p>Body</p>")
		if len(b) != 2 || b[0]["tag"] != "h2" || b[1]["type"] != "paragraph" {
			t.Fatalf("bad fallback: %v", b)
		}
	}
	if b := publishedBlocks("{}", ""); b == nil || len(b) != 0 {
		t.Fatal("expected empty array")
	}
}

func TestFullTextFromNativeOnlyDocument(t *testing.T) {
	var post content.Post
	post.Row.ContentJSON = `{"root":{"type":"root","children":[{"type":"paragraph","children":[{"type":"text","text":"Read "},{"type":"link","children":[{"type":"text","text":"more"}]}]},{"type":"list","children":[{"type":"listitem","children":[{"type":"text","text":"First"}]},{"type":"listitem","children":[{"type":"text","text":"Last"}]}]}]}}`
	d := detailDTO(httptest.NewRequest("GET", "/posts/text", nil), post)
	if d.ContentText == nil || *d.ContentText != "Read more\n\nFirst\nLast" || d.Blocks != nil {
		t.Fatalf("unexpected detail: %+v", d)
	}
}

func TestBookmarkCard(t *testing.T) {
	body := content.Sanitize(`<aside class="pp-bookmark" style="border: 1px solid currentcolor; border-radius: 10px; padding: 16px; margin: 20px 0px; position:fixed"><a href="/blog/2"><em>Next part</em><br><strong>Part 2</strong><p>More</p></a></aside>`)
	if !strings.Contains(body, "pp-bookmark") || !strings.Contains(body, "border:") || strings.Contains(body, "position") {
		t.Fatalf("bad bookmark markup %s", body)
	}
	for _, state := range []string{"{}", `{"root":{"type":"root","children":[{"type":"bookmark","label":"Next part","title":"Part 2","description":"More","url":"/blog/2","private":"staff"}]}}`} {
		blocks := publishedBlocks(state, body)
		if len(blocks) != 1 || blocks[0]["type"] != "bookmark" || blocks[0]["url"] != "/blog/2" || blocks[0]["private"] != nil || blockText(blocks[0]) != "Next part\nPart 2\nMore" {
			t.Fatalf("bad card %#v", blocks)
		}
	}
	for _, s := range []string{"javascript:alert(1)", "//outside.test", "https://user:pass@example.org", "mailto:admin@example.com"} {
		if _, ok := publicField("bookmark", "url", s); ok {
			t.Errorf("unsafe bookmark %s", s)
		}
	}
}
