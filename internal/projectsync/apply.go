package projectsync

// The only mutations this tool can send: add a draft issue (title only) and set
// one single-select field value. There is no delete, archive, reorder,
// convert-to-issue, field-schema or visibility operation anywhere in the tool.

import (
	"context"
	"errors"
	"fmt"
	"sort"
)

const addDraftIssueMutation = `mutation($project: ID!, $title: String!) {
  addProjectV2DraftIssue(input: {projectId: $project, title: $title}) {
    projectItem { id }
  }
}`

const updateFieldMutation = `mutation($project: ID!, $itemId: ID!, $fieldId: ID!, $optionId: String!) {
  updateProjectV2ItemFieldValue(input: {projectId: $project, itemId: $itemId, fieldId: $fieldId, value: {singleSelectOptionId: $optionId}}) {
    projectV2Item { id }
  }
}`

// Apply performs the plan's updates and then its creates, stopping at the
// first error. It returns how many mutations succeeded; on error the ones
// already applied stay applied (reported by the caller).
func Apply(ctx context.Context, c *Client, v *ProjectView, sp *SyncPlan) (int, error) {
	applied := 0
	if c == nil || v == nil || sp == nil {
		return 0, errors.New("Apply needs a client, a project view and a plan")
	}
	if v.ID == "" {
		return 0, errors.New("Apply: the project view has no id")
	}
	// Every mutation is one GraphQL call. Refuse a plan the remaining ceiling
	// cannot finish before the first write, never half-way through it.
	required := len(sp.Updates()) + len(sp.Creates())
	for _, ch := range sp.Creates() {
		required += len(ch.Fields)
	}
	if required > c.Remaining() {
		return 0, fmt.Errorf("apply needs %d GraphQL call(s) but only %d remain under the ceiling of %d; refusing before the first mutation (raise -max-calls deliberately)",
			required, c.Remaining(), c.max)
	}
	option := func(field, value string) (string, string, error) {
		f, ok := v.Fields[field]
		if !ok || f.ID == "" {
			return "", "", fmt.Errorf("field %q is missing from the project", field)
		}
		o, ok := f.Options[value]
		if !ok {
			return "", "", fmt.Errorf("field %q has no option %q", field, value)
		}
		return f.ID, o, nil
	}
	for _, ch := range sp.Updates() {
		if ch.ItemID == "" {
			return applied, fmt.Errorf("%s: update without an item id", ch.Title)
		}
		fieldID, optionID, err := option(ch.Field, ch.To)
		if err != nil {
			return applied, fmt.Errorf("%s: %w", ch.Title, err)
		}
		var out struct {
			Update struct {
				Item struct {
					ID string `json:"id"`
				} `json:"projectV2Item"`
			} `json:"updateProjectV2ItemFieldValue"`
		}
		vars := map[string]any{"project": v.ID, "itemId": ch.ItemID, "fieldId": fieldID, "optionId": optionID}
		if err := c.Do(ctx, updateFieldMutation, vars, &out); err != nil {
			return applied, fmt.Errorf("%s %s: %w", ch.Title, ch.Field, err)
		}
		if out.Update.Item.ID != ch.ItemID {
			return applied, fmt.Errorf("%s: the mutation returned item %q, expected %q", ch.Title, out.Update.Item.ID, ch.ItemID)
		}
		applied++
	}
	for _, ch := range sp.Creates() {
		var out struct {
			Add struct {
				Item struct {
					ID string `json:"id"`
				} `json:"projectItem"`
			} `json:"addProjectV2DraftIssue"`
		}
		if err := c.Do(ctx, addDraftIssueMutation, map[string]any{"project": v.ID, "title": ch.Title}, &out); err != nil {
			return applied, fmt.Errorf("create %q: %w", ch.Title, err)
		}
		newID := out.Add.Item.ID
		if newID == "" {
			return applied, fmt.Errorf("create %q: no item id returned", ch.Title)
		}
		applied++
		// Fields of a new draft item are set one by one, in sorted order.
		var names []string
		for f := range ch.Fields {
			names = append(names, f)
		}
		sort.Strings(names)
		for _, f := range names {
			fieldID, optionID, err := option(f, ch.Fields[f])
			if err != nil {
				return applied, fmt.Errorf("%s: %w", ch.Title, err)
			}
			var set struct {
				Update struct {
					Item struct {
						ID string `json:"id"`
					} `json:"projectV2Item"`
				} `json:"updateProjectV2ItemFieldValue"`
			}
			vars := map[string]any{"project": v.ID, "itemId": newID, "fieldId": fieldID, "optionId": optionID}
			if err := c.Do(ctx, updateFieldMutation, vars, &set); err != nil {
				return applied, fmt.Errorf("%s %s: %w", ch.Title, f, err)
			}
			applied++
		}
	}
	return applied, nil
}
