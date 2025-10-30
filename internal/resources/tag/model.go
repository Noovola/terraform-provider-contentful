package tag

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/labd/terraform-provider-contentful/internal/sdk"
)

// Tag is the main resource schema data
type Tag struct {
	ID            types.String `tfsdk:"id"`
	TagID         types.String `tfsdk:"tag_id"`
	Version       types.Int64  `tfsdk:"version"`
	SpaceID       types.String `tfsdk:"space_id"`
	EnvironmentID types.String `tfsdk:"environment_id"`

	Name       types.String `tfsdk:"name"`
	Visibility types.String `tfsdk:"visibility"`
}

// Import populates the Tag struct from an sdk.Tag object
func (t *Tag) Import(tag *sdk.Tag) error {
	t.ID = types.StringValue(tag.Sys.Id)
	t.TagID = types.StringValue(tag.Sys.Id)
	t.Version = types.Int64Value(tag.Sys.Version)
	t.SpaceID = types.StringValue(tag.Sys.Space.Sys.Id)
	t.EnvironmentID = types.StringValue(tag.Sys.Environment.Sys.Id)

	t.Name = types.StringValue(tag.Name)
	t.Visibility = types.StringValue(string(*tag.Sys.Visibility))

	return nil
}

// DraftForUpsert creates a TagUpsert object for creating/updating a tag
func (t *Tag) DraftForUpsert() sdk.TagUpsert {
	return sdk.TagUpsert{
		Name: t.Name.ValueString(),
		Sys: sdk.SystemPropertiesTagUpsert{
			Id:         t.TagID.ValueString(),
			Type:       "Tag",
			Visibility: sdk.SystemPropertiesTagUpsertVisibility(t.Visibility.ValueString()),
		},
	}
}
