package store

import (
	"context"
	"database/sql"
	"encoding/json"
)

type CustomField struct {
	Key          string              `json:"key"`
	Label        string              `json:"label"`
	Type         string              `json:"type"`
	Required     bool                `json:"required"`
	Options      []string            `json:"options,omitempty"`
	Default      json.RawMessage     `json:"default,omitempty"`
	Instructions string              `json:"instructions,omitempty"`
	Fields       []CustomField       `json:"fields,omitempty"`
	Layouts      []CustomFieldLayout `json:"layouts,omitempty"`
	Min          *float64            `json:"min,omitempty"`
	Max          *float64            `json:"max,omitempty"`
	Step         *float64            `json:"step,omitempty"`
}

type CustomFieldLayout struct {
	Key    string        `json:"key"`
	Label  string        `json:"label"`
	Fields []CustomField `json:"fields"`
}

type CustomFieldGroup struct {
	TemplateID  string        `json:"template_id,omitempty"`
	CategoryIDs []string      `json:"category_ids,omitempty"`
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Kind        string        `json:"kind"`
	Fields      []CustomField `json:"fields"`
}

const CustomFieldGroupKindBoth = "both"

func ListCustomFieldGroups(ctx context.Context, db DBTX, kind string) ([]CustomFieldGroup, error) {
	rows, err := db.QueryContext(ctx, `SELECT g.id, g.name, g.kind, g.fields, COALESCE(g.template_id,''), COALESCE(r.category_id,'') FROM custom_field_groups g LEFT JOIN category_template_rules r ON r.template_id = g.template_id
		WHERE (? = '' OR g.kind IN (?, 'both')) ORDER BY g.name, g.id, r.category_id`, kind, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := make([]CustomFieldGroup, 0)
	for rows.Next() {
		var group CustomFieldGroup
		var definitions, category string
		if err := rows.Scan(&group.ID, &group.Name, &group.Kind, &definitions, &group.TemplateID, &category); err != nil {
			return nil, err
		}
		if len(groups) > 0 && groups[len(groups)-1].ID == group.ID {
			groups[len(groups)-1].CategoryIDs = append(groups[len(groups)-1].CategoryIDs, category)
			continue
		}
		if category != "" {
			group.CategoryIDs = []string{category}
		}
		if err := json.Unmarshal([]byte(definitions), &group.Fields); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

func SaveCustomFieldGroup(ctx context.Context, db DBTX, group CustomFieldGroup) (CustomFieldGroup, error) {
	definitions, err := json.Marshal(group.Fields)
	if err != nil {
		return CustomFieldGroup{}, err
	}
	if group.ID == "" {
		group.ID, err = NewID()
		if err != nil {
			return CustomFieldGroup{}, err
		}
		_, err = db.ExecContext(ctx, `INSERT INTO custom_field_groups (id, name, kind, fields, template_id) VALUES (?, ?, ?, ?, NULLIF(?, ''))`,
			group.ID, group.Name, group.Kind, string(definitions), group.TemplateID)
		return group, err
	}
	var result sql.Result
	result, err = db.ExecContext(ctx, `UPDATE custom_field_groups SET name = ?, kind = ?, fields = ? WHERE id = ?`,
		group.Name, group.Kind, string(definitions), group.ID)
	if err != nil {
		return CustomFieldGroup{}, err
	}
	return group, requireRowsAffected(result)
}
