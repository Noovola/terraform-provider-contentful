package tag

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/noovola/terraform-provider-contentful/internal/sdk"
	"github.com/noovola/terraform-provider-contentful/internal/utils"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &tagResource{}
	_ resource.ResourceWithConfigure   = &tagResource{}
	_ resource.ResourceWithImportState = &tagResource{}
)

func NewTagResource() resource.Resource {
	return &tagResource{}
}

// tagResource is the resource implementation.
type tagResource struct {
	client             *sdk.ClientWithResponses
	defaultEnvironment string
}

func (e *tagResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_tag"
}

func (e *tagResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "Tags are assigned to entries and assets to group them in your environment. Tags help you to easily search and organize content.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Tag ID",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"version": schema.Int64Attribute{
				Computed:    true,
				Description: "The current version of the tag",
			},
			"space_id": schema.StringAttribute{
				Required:    true,
				Description: "Space ID",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Environment ID. By default uses provider environment.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the tag",
			},
			"visibility": schema.StringAttribute{
				Description: "Determines if a tag is publicly accessible or not. List of visibility values: [\"public\", \"private\"].",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("public", "private"),
				},
			},
		},
	}
}

func (e *tagResource) Configure(_ context.Context, request resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if request.ProviderData == nil {
		return
	}

	data := request.ProviderData.(utils.ProviderData)
	e.client = data.Client
	e.defaultEnvironment = data.Environment
}

func (e *tagResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan Tag

	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := uuid.NewUUID()
	if err != nil {
		response.Diagnostics.AddError(
			"Error creating tag",
			"Could not generate tag id: "+err.Error(),
		)
	}

	plan.ID = types.StringValue(id.String())

	if plan.Environment.IsNull() || plan.Environment.IsUnknown() {
		plan.Environment = types.StringValue(e.defaultEnvironment)
	}

	draft := plan.DraftForUpsert()

	resp, err := e.client.UpsertTagWithResponse(
		ctx,
		plan.SpaceID.ValueString(),
		plan.Environment.ValueString(),
		plan.ID.ValueString(),
		nil,
		draft,
	)
	if err := utils.CheckClientResponse(resp, err, http.StatusCreated); err != nil {
		response.Diagnostics.AddError(
			"Error creating tag",
			"Could not create tag: "+err.Error(),
		)
		return
	}

	state := &Tag{}
	err = state.Import(resp.JSON201)
	if err != nil {
		response.Diagnostics.AddError(
			"Error creating tag",
			"Could not parse response: "+err.Error(),
		)
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, state)...)
}

func (e *tagResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state Tag

	diags := request.State.Get(ctx, &state)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	resp, err := e.client.GetTagWithResponse(
		ctx,
		state.SpaceID.ValueString(),
		state.Environment.ValueString(),
		state.ID.ValueString(),
	)
	if err := utils.CheckClientResponse(resp, err, http.StatusOK); err != nil {
		if resp.StatusCode() == 404 {
			response.State.RemoveResource(ctx)
			return
		}
		response.Diagnostics.AddError("Error reading tag", err.Error())
	}

	err = state.Import(resp.JSON200)
	if err != nil {
		response.Diagnostics.AddError(
			"Error reading tag",
			"Could not parse response: "+err.Error(),
		)
		return
	}

	response.Diagnostics.Append(request.State.Set(ctx, &state)...)
}

func (e *tagResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan Tag

	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	// Get current state
	var state Tag
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	if state.Visibility.ValueString() != plan.Visibility.ValueString() {
		response.Diagnostics.AddError(
			"Error updating tag",
			"The tag visibility cannot be changed.",
		)
		return
	}

	version := strconv.FormatInt(state.Version.ValueInt64(), 10)

	// Create update parameters with version
	params := &sdk.UpsertTagParams{
		XContentfulVersion: &version,
	}

	// Update the tag
	draft := plan.DraftForUpsert()
	resp, err := e.client.UpsertTagWithResponse(
		ctx,
		plan.SpaceID.ValueString(),
		plan.Environment.ValueString(),
		plan.ID.ValueString(),
		params,
		draft,
	)

	if err := utils.CheckClientResponse(resp, err, http.StatusOK); err != nil {
		response.Diagnostics.AddError(
			"Error updating tag",
			"Could not update tag: "+err.Error(),
		)
		return
	}

	err = state.Import(resp.JSON200)
	if err != nil {
		response.Diagnostics.AddError(
			"Error updating tag",
			"Could not parse response: "+err.Error(),
		)
		return
	}

	// Set state
	response.Diagnostics.Append(response.State.Set(ctx, state)...)
}

func (e *tagResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	// Get current state
	var state Tag
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	// Get latest version first to avoid conflicts
	resp, err := e.client.GetTagWithResponse(
		ctx,
		state.SpaceID.ValueString(),
		state.Environment.ValueString(),
		state.ID.ValueString(),
	)
	if err := utils.CheckClientResponse(resp, err, http.StatusOK); err != nil {
		if resp.StatusCode() == 404 {
			// Role already deleted, nothing to do
			return
		}

		response.Diagnostics.AddError(
			"Error deleting tag",
			"Could not get latest tag version: "+err.Error(),
		)
		return
	}

	err = state.Import(resp.JSON200)
	if err != nil {
		response.Diagnostics.AddError(
			"Error deleting tag",
			"Could not parse response: "+err.Error(),
		)
		return
	}

	// Create delete parameters with latest version
	params := &sdk.DeleteTagParams{
		XContentfulVersion: state.Version.ValueInt64(),
	}

	// Delete the tag
	deleteResp, err := e.client.DeleteTagWithResponse(
		ctx,
		state.SpaceID.ValueString(),
		state.Environment.ValueString(),
		state.ID.ValueString(),
		params,
	)

	if err != nil {
		response.Diagnostics.AddError(
			"Error deleting tag",
			"Could not delete tag: "+err.Error(),
		)
		return
	}

	if deleteResp.StatusCode() != 204 && deleteResp.StatusCode() != 404 {
		response.Diagnostics.AddError(
			"Error deleting tag",
			fmt.Sprintf("Received unexpected status code: %d", deleteResp.StatusCode()),
		)
		return
	}
}

func (e *tagResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	// Extract the tag ID, space ID and environment ID from the import
	idParts := strings.Split(request.ID, ":")
	if len(idParts) != 3 || idParts[0] == "" || idParts[1] == "" || idParts[2] == "" {
		response.Diagnostics.AddError(
			"Error importing tag",
			fmt.Sprintf("Expected import format: tag_id:space_id:environment_id, got: %s", request.ID),
		)
		return
	}

	tagID := idParts[0]
	spaceID := idParts[1]
	environmentID := idParts[2]

	resp, err := e.client.GetTagWithResponse(ctx, spaceID, environmentID, tagID)

	if err := utils.CheckClientResponse(resp, err, http.StatusOK); err != nil {
		response.Diagnostics.AddError(
			"Error importing asset",
			fmt.Sprintf("Could not import tag with ID %s:%s", tagID, err.Error()),
		)
		return
	}

	tag := Tag{}
	err = tag.Import(resp.JSON200)
	if err != nil {
		response.Diagnostics.AddError(
			"Error importing tag",
			"Could not parse response: "+err.Error(),
		)
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, tag)...)
}
