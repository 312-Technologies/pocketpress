package content

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/pocketpress/pocketpress/internal/store"
)

type CustomFields map[string]json.RawMessage

var customFieldKey = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func (s *Service) ListCustomFieldGroups(ctx context.Context, kind string) ([]store.CustomFieldGroup, error) {
	if kind != "" && kind != store.PostKindPost && kind != store.PostKindPage && kind != store.CustomFieldGroupKindBoth {
		return nil, &ValidationError{Fields: map[string]string{"kind": "Choose posts, pages or both."}}
	}
	return store.ListCustomFieldGroups(ctx, s.db, kind)
}

func (s *Service) SaveCustomFieldGroup(ctx context.Context, group store.CustomFieldGroup) (store.CustomFieldGroup, error) {
	var saved store.CustomFieldGroup
	err := s.inTx(ctx, func(tx *sql.Tx) error { var err error; saved, err = saveFieldGroup(ctx, tx, group); return err })
	return saved, err
}

func saveFieldGroup(ctx context.Context, tx *sql.Tx, group store.CustomFieldGroup) (store.CustomFieldGroup, error) {
	fields := fieldErrors{}
	if group.Fields == nil {
		group.Fields = []store.CustomField{}
	}
	group.Name = strings.TrimSpace(group.Name)
	if group.Kind != store.PostKindPost && group.Kind != store.PostKindPage && group.Kind != store.CustomFieldGroupKindBoth {
		fields.set("kind", "Choose posts, pages or both.")
	}
	if group.Name == "" || runeLen(group.Name) > 100 {
		fields.set("name", "Enter a name of up to 100 characters.")
	}
	if (len(group.Fields) == 0 && group.TemplateID == "") || len(group.Fields) > 32 {
		fields.set("fields", "Add between 1 and 32 fields.")
	}
	byKey := normalizeFieldDefinitions(group.Fields, 0, fields)
	if err := fields.orNil(); err != nil {
		return store.CustomFieldGroup{}, err
	}

	if group.TemplateID != "" {
		template, err := store.GetPostTemplateByID(ctx, tx, group.TemplateID)
		if err != nil {
			return store.CustomFieldGroup{}, err
		}
		if group.Kind != template.Kind {
			fields.set("kind", "Field group and template types must match.")
		}
		if template.Kind == store.PostKindPage && len(group.CategoryIDs) > 0 {
			fields.set("category_ids", "Pages cannot use category rules.")
		}
		if err := checkCategories(ctx, tx, group.CategoryIDs, fields); err != nil {
			return store.CustomFieldGroup{}, err
		}
	} else if len(group.CategoryIDs) > 0 {
		fields.set("category_ids", "Choose a template first.")
	}
	groups, err := store.ListCustomFieldGroups(ctx, tx, "")
	if err != nil {
		return store.CustomFieldGroup{}, err
	}
	var postCount, pageCount int
	for _, old := range groups {
		if old.TemplateID != "" && group.TemplateID != "" && old.ID != group.ID {
			if old.TemplateID == group.TemplateID {
				fields.set("template_id", "This template already has field settings.")
			}
			for _, c := range group.CategoryIDs {
				if slices.Contains(old.CategoryIDs, c) {
					fields.set("category_ids", "A selected category already uses another template.")
				}
			}
		}
		if old.ID == group.ID {
			if old.TemplateID != group.TemplateID {
				fields.set("template_id", "The field group scope cannot be changed.")
			}
			if old.Kind != group.Kind && group.Kind != store.CustomFieldGroupKindBoth {
				fields.set("kind", "An existing group can only be expanded to posts and pages.")
			}
			retainFieldDefinitions(old.Fields, byKey, fields)
			continue
		}
		if group.Kind != store.CustomFieldGroupKindBoth && old.Kind != store.CustomFieldGroupKindBoth && old.Kind != group.Kind {
			continue
		}
		if old.Kind != store.PostKindPage {
			postCount += len(old.Fields)
		}
		if old.Kind != store.PostKindPost {
			pageCount += len(old.Fields)
		}
		for _, previous := range old.Fields {
			if _, exists := byKey[previous.Key]; exists {
				fields.set("fields", "Field key already exists: "+previous.Key)
			}
		}
	}
	if (group.Kind != store.PostKindPage && postCount+len(group.Fields) > 128) ||
		(group.Kind != store.PostKindPost && pageCount+len(group.Fields) > 128) {
		fields.set("fields", "A content type can have up to 128 custom fields.")
	}
	for i := range group.Fields {
		if err := normalizeFieldDefaults(ctx, tx, &group.Fields[i], fields); err != nil {
			return store.CustomFieldGroup{}, err
		}
	}
	if err := fields.orNil(); err != nil {
		return store.CustomFieldGroup{}, err
	}
	saved, err := store.SaveCustomFieldGroup(ctx, tx, group)
	if err != nil || group.TemplateID == "" {
		return saved, err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM category_template_rules WHERE template_id=?", group.TemplateID); err != nil {
		return saved, err
	}
	for _, id := range uniqueDraftIDs(group.CategoryIDs) {
		if _, err = tx.ExecContext(ctx, "INSERT INTO category_template_rules(category_id,template_id) VALUES(?,?)", id, group.TemplateID); err != nil {
			return saved, err
		}
	}
	return saved, nil
}

func activeTemplate(groups []store.CustomFieldGroup, metadata string, cats []string) (string, bool) {
	var meta struct {
		TemplateID string `json:"pocketpress_template_id"`
	}
	_ = json.Unmarshal([]byte(metadata), &meta)
	matches := map[string]bool{}
	for _, g := range groups {
		if g.TemplateID == "" {
			continue
		}
		if g.TemplateID == meta.TemplateID {
			return g.TemplateID, false
		}
		for _, id := range cats {
			if slices.Contains(g.CategoryIDs, id) {
				matches[g.TemplateID] = true
				break
			}
		}
	}
	if len(matches) == 1 {
		for id := range matches {
			return id, false
		}
	}
	return "", len(matches) > 1
}

// reconcileCustomFields applies a key-based patch, validates stored values
// against their definitions and fills unset defaults.
// Validate the inherited values when publishing, but persist only local overrides.
func entryCustomFields(ctx context.Context, db store.DBTX, row store.Post, patch CustomFields, required bool, categoryOverride ...[]string) (string, error) {
	var cats []string
	if len(categoryOverride) > 0 {
		cats = categoryOverride[0]
	} else if row.ID != "" && row.Kind != "page" {
		loaded, err := store.GetPostCategories(ctx, db, row.ID)
		if err != nil {
			return "", err
		}
		cats = categoryIDs(loaded)
	}
	groups, err := store.ListCustomFieldGroups(ctx, db, row.Kind)
	if err != nil {
		return "", err
	}
	active, ambiguous := activeTemplate(groups, row.Metadata, cats)
	if ambiguous && required {
		return "", &ValidationError{Fields: map[string]string{"template_id": "Choose a template for the selected categories."}}
	}
	if row.TranslationGroup == "" {
		return reconcileCustomFields(ctx, db, groups, active, row.CustomFields, patch, required)
	}
	base, err := store.TranslationSource(ctx, db, row, required)
	if errors.Is(err, store.ErrNotFound) {
		return reconcileCustomFields(ctx, db, groups, active, row.CustomFields, patch, required)
	}
	if err != nil {
		return "", err
	}
	own, err := reconcileCustomFields(ctx, db, groups, active, row.CustomFields, patch, false)
	if err != nil {
		return "", err
	}
	var explicit, normalized CustomFields
	if err := json.Unmarshal([]byte(MetadataOrEmpty(row.CustomFields)), &explicit); err != nil {
		return "", err
	}
	if err := json.Unmarshal([]byte(own), &normalized); err != nil {
		return "", err
	}
	for key := range normalized {
		value, edited := patch[key]
		if edited && string(value) == "null" || !edited && explicit[key] == nil {
			delete(normalized, key)
		}
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return "", err
	}
	if required {
		_, err = reconcileCustomFields(ctx, db, groups, active, mergeLanguageFields(base.CustomFields, string(raw)), nil, true)
	}
	return string(raw), err
}

func reconcileCustomFields(ctx context.Context, db store.DBTX, groups []store.CustomFieldGroup, active, current string, patch CustomFields, required bool) (string, error) {
	values := CustomFields{}
	if current != "" {
		if err := json.Unmarshal([]byte(current), &values); err != nil {
			return "", err
		}
	}
	var definitions []store.CustomField
	dormant := CustomFields{}
	inactiveKeys := map[string]bool{}
	for _, group := range groups {
		if group.TemplateID == "" || group.TemplateID == active {
			definitions = append(definitions, group.Fields...)
			continue
		}
		for _, f := range group.Fields {
			inactiveKeys[f.Key] = true
			if v, ok := values[f.Key]; ok {
				dormant[f.Key] = v
				delete(values, f.Key)
			}
			if v, ok := patch[f.Key]; ok && string(v) != "null" {
				// Retain already entered fields when a draft switches category. Validate even inactive input.
				validated := CustomFields{f.Key: v}
				errs := fieldErrors{}
				if err := reconcileFieldValues(ctx, db, []store.CustomField{f}, validated, "custom_fields.", false, errs); err != nil {
					return "", err
				}
				if err := errs.orNil(); err != nil {
					return "", err
				}
				if value, ok := validated[f.Key]; ok {
					dormant[f.Key] = value
				}
			} else if ok {
				delete(dormant, f.Key)
			}
		}
	}
	fields := fieldErrors{}
	byKey := fieldsByKey(definitions)
	for key := range values {
		if _, ok := byKey[key]; !ok {
			delete(values, key)
		}
	}
	for key, value := range patch {
		if inactiveKeys[key] {
			continue
		}
		values[key] = value
	}
	if err := reconcileFieldValues(ctx, db, definitions, values, "custom_fields.", required, fields); err != nil {
		return "", err
	}
	if err := fields.orNil(); err != nil {
		return "", err
	}
	for key, v := range dormant {
		values[key] = v
	}
	data, err := json.Marshal(values)
	return string(data), err
}

func contentJSONOrLegacyFields(raw string) string {
	if raw == "" {
		return "{}"
	}
	return raw
}

var ErrDraftOnly = errors.New("operation requires a draft")
