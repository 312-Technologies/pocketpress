package content

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/pocketpress/pocketpress/internal/store"
)

func TestCategoryTemplateFieldsFollowDraftAndPublish(t *testing.T) {
	ctx := context.Background()
	env := newServiceEnv(t)
	if _, err := store.CreateSettings(ctx, env.db, store.Settings{SiteName: "Test", SiteURL: "https://example.test", Locale: "en", Timezone: "UTC"}); err != nil {
		t.Fatal(err)
	}
	category, err := env.svc.CreateCategory(ctx, CategoryInput{Name: "Reviews"})
	if err != nil {
		t.Fatal(err)
	}
	template, err := env.svc.CreateTemplate(ctx, TemplateCreateInput{Name: "Review", CurrentUserID: env.authorID, FieldGroup: &store.CustomFieldGroup{
		CategoryIDs: []string{category.ID}, Fields: []store.CustomField{{Key: "rating", Label: "Rating", Type: "number", Required: true}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	create := func(title string, cats []string) Post {
		t.Helper()
		p, err := env.svc.CreatePost(ctx, PostCreateInput{Title: title, CategoryIDs: cats, CurrentUserID: env.authorID, ContentJSON: `{"root":{"type":"root","children":[{"type":"paragraph","children":[{"type":"text","text":"Hello"}]}]}}`, ContentHTML: "<p>Hello</p>"})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	regular := create("Ordinary", nil)
	if _, err := env.svc.PublishPost(ctx, regular.Row.ID); err != nil {
		t.Fatalf("unrelated field blocked ordinary post: %v", err)
	}
	post := create("Review one", []string{category.ID})
	if _, err = env.svc.PublishPost(ctx, post.Row.ID); err == nil {
		t.Fatal("missing required rating allowed")
	}
	if _, err = env.svc.UpdatePost(ctx, post.Row.ID, PostUpdateInput{CurrentUserID: env.authorID, CustomFields: CustomFields{"rating": json.RawMessage("4")}}); err != nil {
		t.Fatal(err)
	}
	none := []string{}
	hidden, err := env.svc.UpdatePost(ctx, post.Row.ID, PostUpdateInput{CurrentUserID: env.authorID, CategoryIDs: &none})
	if err != nil {
		t.Fatal(err)
	}
	if hidden.PublicCustomFields["rating"] != nil || hidden.Row.CustomFields != "{\"rating\":4}" {
		t.Fatalf("hidden group: raw=%s public=%+v", hidden.Row.CustomFields, hidden.PublicCustomFields)
	}
	cats := []string{category.ID}
	restored, err := env.svc.UpdatePost(ctx, post.Row.ID, PostUpdateInput{CurrentUserID: env.authorID, CategoryIDs: &cats})
	if err != nil || restored.PublicCustomFields["rating"] == nil {
		t.Fatalf("restored fields: %+v %v", restored.PublicCustomFields, err)
	}
	if _, err = env.svc.PublishPost(ctx, post.Row.ID); err != nil {
		t.Fatal(err)
	}
	if err = env.svc.SetCategoryTemplate(ctx, category.ID, ""); err != nil {
		t.Fatal(err)
	}
	draft, err := env.svc.CreatePostFromTemplate(ctx, template.Row.ID, env.authorID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = env.svc.PublishPost(ctx, draft.Row.ID); err == nil {
		t.Fatal("explicit template lost its required field")
	}
}

func TestPageTemplateLifecycle(t *testing.T) {
	ctx := context.Background()
	env := newServiceEnv(t)
	if _, err := store.CreateSettings(ctx, env.db, store.Settings{SiteName: "Test", SiteURL: "https://example.test", Locale: "en", Timezone: "UTC"}); err != nil {
		t.Fatal(err)
	}
	s := env.svc
	create := func(kind, name string) Template {
		t.Helper()
		tmpl, err := s.CreateTemplate(ctx, TemplateCreateInput{Kind: kind, Name: name, CurrentUserID: env.authorID})
		if err != nil {
			t.Fatal(err)
		}
		return tmpl
	}
	if create("", "Legacy").Row.Kind != "post" {
		t.Fatal("default template type")
	}
	tmpl := create("page", "About")
	title := "Our story"
	group := &store.CustomFieldGroup{Fields: []store.CustomField{{Key: "website", Label: "Website", Type: "url", Required: true}}}
	updated, err := s.UpdateTemplate(ctx, tmpl.Row.ID, TemplateUpdateInput{Title: &title, FieldGroup: group})
	if err != nil || updated.Row.Title != title {
		t.Fatalf("edit template: %v", err)
	}
	category, err := s.CreateCategory(ctx, CategoryInput{Name: "News"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetCategoryTemplate(ctx, category.ID, tmpl.Row.ID); err == nil {
		t.Fatal("page template accepted as category rule")
	}
	badTitle := "Should roll back"
	group.CategoryIDs = []string{category.ID}
	if _, err := s.UpdateTemplate(ctx, tmpl.Row.ID, TemplateUpdateInput{Title: &badTitle, FieldGroup: group}); err == nil {
		t.Fatal("accepted page category")
	}
	page, err := s.CreatePostFromTemplate(ctx, tmpl.Row.ID, env.authorID)
	if err != nil || page.Row.Kind != "page" || page.Row.Title != title || page.Row.Status != "draft" {
		t.Fatalf("page draft: %+v %v", page.Row, err)
	}
	groups, err := store.ListCustomFieldGroups(ctx, env.db, "page")
	if err != nil || len(groups) != 1 || groups[0].TemplateID != tmpl.Row.ID {
		t.Fatalf("page fields: %+v %v", groups, err)
	}
	copy, err := s.CreateTemplate(ctx, TemplateCreateInput{Name: "Copy", FromPostID: page.Row.ID, CurrentUserID: env.authorID})
	if err != nil || copy.Row.Kind != "page" {
		t.Fatalf("from page: %+v %v", copy.Row, err)
	}
}
