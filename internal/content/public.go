package content

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/pocketpress/pocketpress/internal/discovery"
	"github.com/pocketpress/pocketpress/internal/store"
)

// ListPublications lists bounded public metadata without hydrating entire
// posts. One extra row lets the sitemap reject overflow without truncation.
func (s *Service) ListPublications(ctx context.Context, limit int, includePosts, includePages, indexableOnly bool) ([]store.Publication, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > discovery.MaxSitemapPosts+1 {
		limit = discovery.MaxSitemapPosts + 1
	}
	return store.ListPublications(ctx, s.db, time.Now().UTC(), limit, includePosts, includePages, indexableOnly)
}

// PublicPostListQuery is the resolved (already clamped/normalized by the
// handler) query for ListPublicPosts. CategoryID/TagID are resolved from
// the request's category/tag slugs by the caller (empty = no filter);
// Featured nil means "any"; AuthorID is a user id ("" = any).
// Search is the public `q` full-text query ("" = no FTS filter).
type PublicPostListQuery struct {
	Summary    bool
	Kind       string
	Page       int
	PerPage    int
	CategoryID string
	TagID      string
	Featured   *bool
	AuthorID   string
	Locale     string
	Search     string
	Sort       store.PostSortField
	SortDesc   bool
}

// ListPublicPosts returns one page of publicly-visible posts — status
// PostStatusPublished, published_at set and not in the future — hydrated
// with their author, categories, tags and cover/OG media. now is pinned
// once per call so the count and the page of rows it returns agree even as
// time advances during the request.
//
// This is the public API's own query path: it never accepts a Status
// filter from the caller (unlike the admin ListPosts), so a public request
// can never surface a draft, scheduled or archived post.
func (s *Service) ListPublicPosts(ctx context.Context, q PublicPostListQuery) (PostListResult, error) {
	now := time.Now().UTC()
	kind := q.Kind
	if kind == "" {
		kind = store.PostKindPost
	}
	filter := store.PostFilter{
		Kind:            kind,
		Status:          store.PostStatusPublished,
		PublishedBefore: &now,
		CategoryID:      q.CategoryID,
		TagID:           q.TagID,
		Featured:        q.Featured,
		AuthorID:        q.AuthorID,
		Locale:          q.Locale,
		Search:          q.Search,
	}

	total, err := store.CountPosts(ctx, s.db, filter)
	if err != nil {
		return PostListResult{}, err
	}

	if q.Page > 0 && q.PerPage > 0 && (total == 0 || q.Page-1 > (total-1)/q.PerPage) {
		pages := 0
		if total > 0 {
			pages = 1 + (total-1)/q.PerPage
		}
		return PostListResult{Posts: []Post{}, Page: q.Page, PerPage: q.PerPage, TotalItems: total, TotalPages: pages}, nil
	}
	offset := (q.Page - 1) * q.PerPage
	list := store.ListPosts
	if q.Summary {
		list = store.ListPostSummaries
	}
	rows, err := list(ctx, s.db, filter, q.Sort, q.SortDesc, q.PerPage, offset)
	if err != nil {
		return PostListResult{}, err
	}

	authorCache := map[string]store.User{}
	posts := make([]Post, 0, len(rows))
	for _, row := range rows {
		if err := s.applyPublishedLanguage(ctx, &row); err != nil {
			return PostListResult{}, err
		}
		if q.Summary {
			p := Post{Row: row}
			p.CoverImage, err = s.lookupMedia(ctx, row.CoverImage)
			if err != nil {
				return PostListResult{}, err
			}
			posts = append(posts, p)
			continue
		}
		p, err := hydratePost(ctx, s.db, row, authorCache)
		if err != nil {
			return PostListResult{}, err
		}
		posts = append(posts, p)
	}

	totalPages := 0
	if q.PerPage > 0 {
		totalPages = (total + q.PerPage - 1) / q.PerPage
	}

	return PostListResult{
		Posts:      posts,
		Page:       q.Page,
		PerPage:    q.PerPage,
		TotalItems: total,
		TotalPages: totalPages,
	}, nil
}

// GetPublicContentBySlug returns a publicly visible entry of the requested kind.
func (s *Service) GetPublicContentBySlug(ctx context.Context, slug, kind string) (Post, error) {
	row, err := store.GetPostBySlug(ctx, s.db, slug)
	if err != nil {
		return Post{}, err
	}
	if row.Kind != kind || !isPubliclyVisible(row, time.Now().UTC()) {
		return Post{}, store.ErrNotFound
	}
	if err := s.applyPublishedLanguage(ctx, &row); err != nil {
		return Post{}, err
	}
	return hydratePost(ctx, s.db, row, nil)
}

// Keep the stored editor document sparse. Resolve only published source values
// when delivering a translation to visitors, including previews and feeds.
func (s *Service) applyPublishedLanguage(ctx context.Context, row *store.Post) error {
	if row.TranslationGroup == "" {
		return nil
	}
	base, err := store.DefaultTranslation(ctx, s.db, *row, true)
	if errors.Is(err, store.ErrNotFound) {
		if row.Title == "" {
			row.Title = row.Slug
		}
		return nil
	}
	if err != nil {
		return err
	}
	if row.Title == "" {
		row.Title = base.Title
	}
	if row.Excerpt == "" {
		row.Excerpt = base.Excerpt
	}
	if row.SEOTitle == "" {
		row.SEOTitle = base.SEOTitle
	}
	if row.SEODescription == "" {
		row.SEODescription = base.SEODescription
	}
	if row.CoverImage == "" {
		row.CoverImage = base.CoverImage
	}
	if row.OGImage == "" {
		row.OGImage = base.OGImage
	}
	if emptyTranslationBody(row.ContentJSON, row.ContentHTML) {
		row.ContentJSON, row.ContentHTML, row.ContentText = base.ContentJSON, base.ContentHTML, base.ContentText
	}
	row.Metadata = mergeLanguageFields(base.Metadata, row.Metadata)
	row.CustomFields = mergeLanguageFields(base.CustomFields, row.CustomFields)
	return nil
}

func mergeLanguageFields(base, localized string) string {
	if base == "" || base == "{}" {
		return localized
	}
	var inherited, overrides map[string]json.RawMessage
	if json.Unmarshal([]byte(base), &inherited) != nil || inherited == nil {
		return localized
	}
	if localized != "" && json.Unmarshal([]byte(localized), &overrides) != nil {
		return localized
	}
	for k, v := range overrides {
		inherited[k] = v
	}
	value, _ := json.Marshal(inherited)
	return string(value)
}

func emptyTranslationBody(doc, html string) bool {
	switch strings.TrimSpace(html) {
	case "", "<p></p>", "<p><br></p>", "<p><br/></p>", "<p><br /></p>":
	default:
		return false
	}
	if doc == "" || doc == "{}" {
		return true
	}
	var state struct {
		Root *struct {
			Children []struct {
				Type     string
				Children []json.RawMessage
			}
		}
	}
	if json.Unmarshal([]byte(doc), &state) != nil || state.Root == nil {
		return false
	}
	nodes := state.Root.Children
	return len(nodes) == 0 || len(nodes) == 1 && nodes[0].Type == "paragraph" && len(nodes[0].Children) == 0
}

// PreviewLanguage applies the same published-source boundary to a preview token.
func (s *Service) PreviewLanguage(ctx context.Context, p Post) (Post, error) {
	if p.Row.TranslationGroup == "" {
		return p, nil
	}
	if err := s.applyPublishedLanguage(ctx, &p.Row); err != nil {
		return Post{}, err
	}
	return hydratePostRelations(ctx, s.db, p.Row, p.Categories, p.Tags, nil)
}

// isPubliclyVisible implements the public API's hard visibility rule:
// status must be published, published_at must be set, and published_at
// must not be in the future.
func isPubliclyVisible(p store.Post, now time.Time) bool {
	return p.Status == store.PostStatusPublished && p.PublishedAt != nil && !p.PublishedAt.After(now)
}

// GetCategoryBySlug and GetTagBySlug resolve a slug to a category/tag, for
// the public API's category/tag detail and category/tag-scoped post-list
// endpoints. There is no visibility rule for categories or tags themselves
// — only posts carry draft/scheduled/archived states.
func (s *Service) GetCategoryBySlug(ctx context.Context, slug string) (store.Category, error) {
	return store.GetCategoryBySlug(ctx, s.db, slug)
}

func (s *Service) GetTagBySlug(ctx context.Context, slug string) (store.Tag, error) {
	return store.GetTagBySlug(ctx, s.db, slug)
}

func (s *Service) ListAuthorPage(ctx context.Context, page, size int) ([]Author, int, error) {
	users, total, err := store.ListActiveUserPage(ctx, s.db, page, size)
	if err != nil {
		return nil, 0, err
	}
	authors := make([]Author, 0, len(users))
	for _, u := range users {
		authors = append(authors, s.toAuthor(ctx, u))
	}
	return authors, total, nil
}
