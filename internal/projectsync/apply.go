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
// first error. It returns what succeeded; on error the ones already applied
// stay applied (reported in the result).
func Apply(ctx context.Context, c *Client, v *ProjectView, sp *SyncPlan) (ApplyResult, error) {
	var res ApplyResult
	if c == nil || v == nil || sp == nil {
		return res, errors.New("Apply needs a client, a project view and a plan")
	}
	if v.ID == "" {
		return res, errors.New("Apply: the project view has no id")
	}
	// A create is a draft issue whose identity is a TASK ID. Refuse anything
	// else here too, before the first mutation, whatever the plan says, and
	// refuse two creates for the same ID: the second would duplicate the first.
	seen := map[string]bool{}
	for _, ch := range sp.Creates() {
		if ch.ID == "" || !taskIDRe.MatchString(ch.ID) {
			return res, fmt.Errorf("refusing to create %q: a create must be a TASK-#### item", ch.Title)
		}
		if seen[ch.ID] {
			return res, fmt.Errorf("refusing to create %s twice: the plan holds duplicate creates for it", ch.ID)
		}
		seen[ch.ID] = true
	}
	// Every mutation is one GraphQL call. Refuse a plan the remaining ceiling
	// cannot finish before the first write, never half-way through it.
	required := len(sp.Updates()) + len(sp.Creates())
	for _, ch := range sp.Creates() {
		required += len(ch.Fields)
	}
	if required > c.Remaining() {
		return res, fmt.Errorf("apply needs %d GraphQL call(s) but only %d remain under the ceiling of %d; refusing before the first mutation (raise -max-calls deliberately)",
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
			return res, fmt.Errorf("%s: update without an item id", ch.Title)
		}
		fieldID, optionID, err := option(ch.Field, ch.To)
		if err != nil {
			return res, fmt.Errorf("%s: %w", ch.Title, err)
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
			return res, fmt.Errorf("%s %s: %w", ch.Title, ch.Field, err)
		}
		if out.Update.Item.ID != ch.ItemID {
			return res, fmt.Errorf("%s: the mutation returned item %q, expected %q", ch.Title, out.Update.Item.ID, ch.ItemID)
		}
		res.Mutations++
		res.Applied = append(res.Applied, AppliedChange{Kind: ChangeUpdate, ID: ch.ID, Field: ch.Field, From: ch.From, To: ch.To, ItemID: ch.ItemID})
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
			res.Unconfirmed = append(res.Unconfirmed, ch.ID)
			return res, fmt.Errorf("create %q: %w", ch.Title, err)
		}
		newID := out.Add.Item.ID
		if newID == "" {
			res.Unconfirmed = append(res.Unconfirmed, ch.ID)
			return res, fmt.Errorf("create %q: no item id returned", ch.Title)
		}
		res.Mutations++
		res.Applied = append(res.Applied, AppliedChange{Kind: ChangeCreate, ID: ch.ID, ItemID: newID})
		// Fields of a new draft item are set one by one, in sorted order.
		var names []string
		for f := range ch.Fields {
			names = append(names, f)
		}
		sort.Strings(names)
		set := 0
		for _, f := range names {
			fieldID, optionID, err := option(f, ch.Fields[f])
			if err != nil {
				res.Incomplete = append(res.Incomplete, ch.ID)
				return res, fmt.Errorf("%s: %w", ch.Title, err)
			}
			var got struct {
				Update struct {
					Item struct {
						ID string `json:"id"`
					} `json:"projectV2Item"`
				} `json:"updateProjectV2ItemFieldValue"`
			}
			vars := map[string]any{"project": v.ID, "itemId": newID, "fieldId": fieldID, "optionId": optionID}
			if err := c.Do(ctx, updateFieldMutation, vars, &got); err != nil {
				res.Incomplete = append(res.Incomplete, ch.ID)
				return res, fmt.Errorf("%s %s: %w", ch.Title, f, err)
			}
			if got.Update.Item.ID != newID {
				res.Incomplete = append(res.Incomplete, ch.ID)
				return res, fmt.Errorf("%s %s: the mutation returned item %q, expected %q", ch.Title, f, got.Update.Item.ID, newID)
			}
			res.Mutations++
			set++
			res.Applied = append(res.Applied, AppliedChange{Kind: ChangeUpdate, ID: ch.ID, Field: f, From: "", To: ch.Fields[f], ItemID: newID})
		}
		if set != len(names) {
			res.Incomplete = append(res.Incomplete, ch.ID)
		}
	}
	return res, nil
}
