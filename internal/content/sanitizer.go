package content

import (
	"regexp"

	"github.com/microcosm-cc/bluemonday"
)

// sanitizePolicy is PocketPress's frozen HTML allowlist. It is built once and
// is safe for concurrent Sanitize calls.
//
// The editor (Lexical, client side) exports HTML that the server never
// trusts: it is filtered here to a small, fixed set of formatting elements
// and attributes before it is stored or served. Everything not explicitly
// allowed — script/iframe/style/span/div, arbitrary styles, class/id/data-*
// attributes, dangerous URL schemes — is stripped.
var sanitizePolicy = buildSanitizePolicy()

// buildSanitizePolicy constructs the allowlist policy. See the package-level
// comment on sanitizePolicy for the contract.
func buildSanitizePolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()

	// Attribute-free formatting elements: paragraphs and breaks, headings,
	// lists, block quotes, code blocks, inline code, and inline emphasis.
	// A bare <span>/<div> is not allowed, so bluemonday unwraps it to its
	// text children; disallowed elements like <script>/<iframe> are removed
	// with their content.
	p.AllowElements(
		"p", "br", "hr",
		"h1", "h2", "h3", "h4", "h5", "h6",
		"ul", "ol", "li",
		"blockquote", "pre", "code",
		"table", "thead", "tbody", "tr", "th", "td", "del",
		"strong", "b", "em", "i", "u", "s", "sub", "sup",
	)

	// Bookmark cards use fixed presentation values, never author-defined styles.
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^pp-bookmark$`)).OnElements("aside")
	p.AllowStyles("border").MatchingEnum("1px solid currentcolor").OnElements("aside")
	p.AllowStyles("border-radius").MatchingEnum("10px").OnElements("aside")
	p.AllowStyles("padding").MatchingEnum("16px").OnElements("aside")
	p.AllowStyles("margin").MatchingEnum("20px 0", "20px 0px").OnElements("aside")

	// Markdown wrappers, known alerts and code-language hooks.
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^pp-markdown$`)).OnElements("section")
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^pp-callout-(note|tip|important|warning|caution)$`)).OnElements("blockquote")
	p.AllowAttrs("class").Matching(regexp.MustCompile(`^language-[a-zA-Z0-9_+#.-]{1,48}$`)).OnElements("code")
	p.AllowAttrs("align").Matching(regexp.MustCompile(`^(left|center|right)$`)).OnElements("th", "td")
	p.AllowAttrs("start").Matching(bluemonday.Integer).OnElements("ol")

	// Links carry href only. No target attribute is permitted (it is simply
	// not in the allowlist and is stripped), so links open in the same tab
	// and there is no window.opener tab-nabbing surface; consequently no rel
	// is forced. The URL policy below drops javascript:/data:/vbscript: hrefs.
	p.AllowAttrs("href").OnElements("a")

	// Images carry src/alt plus optional integer width/height. The URL policy
	// below constrains src to http(s) or a relative path (e.g. an uploaded
	// /api/files/... URL); data: URIs are rejected.
	p.AllowAttrs("src", "alt").OnElements("img")
	p.AllowAttrs("width", "height").Matching(bluemonday.Integer).OnElements("img")
	p.AllowStyles("display").MatchingEnum("block").OnElements("img")
	p.AllowStyles("margin-left", "margin-right").MatchingEnum("0", "0px", "auto").OnElements("img")
	p.AllowStyles("max-width").MatchingEnum("100%").OnElements("img")
	p.AllowStyles("height").MatchingEnum("auto").OnElements("img")

	// URL policy shared by <a href> and <img src>: only http, https and
	// mailto schemes, plus relative URLs. RequireParseableURLs drops anything
	// net/url cannot parse; the scheme allowlist drops javascript:, data: and
	// every other scheme. mailto on an <img src> is meaningless but harmless
	// (no browser will load it) and never emitted by the editor.
	p.AllowURLSchemes("http", "https", "mailto")
	p.AllowRelativeURLs(true)
	p.RequireParseableURLs(true)

	return p
}

// Sanitize filters raw HTML down to PocketPress's frozen allowlist (see
// sanitizePolicy). The result is safe to store as posts.content_html and to
// serve to clients. Empty input returns an empty string.
func Sanitize(raw string) string {
	if raw == "" {
		return ""
	}
	return sanitizePolicy.Sanitize(raw)
}
