package publiccloud

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"terraform-provider-infomaniak/internal/apis"
	"terraform-provider-infomaniak/internal/apis/publiccloud"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &publicCloudProjectResource{}
	_ resource.ResourceWithConfigure   = &publicCloudProjectResource{}
	_ resource.ResourceWithImportState = &publicCloudProjectResource{}
	_ resource.ResourceWithModifyPlan  = &publicCloudProjectResource{}
)

const projectCreateTimeout = 10 * time.Minute

type publicCloudProjectResource struct {
	client *apis.Client
}

func NewPublicCloudProjectResource() resource.Resource {
	return &publicCloudProjectResource{}
}

type PublicCloudProjectResourceModel struct {
	PublicCloudId types.Int64  `tfsdk:"public_cloud_id"`
	Id            types.Int64  `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`

	Invite          types.Bool   `tfsdk:"invite"`
	UserEmail       types.String `tfsdk:"user_email"`
	UserPassword    types.String `tfsdk:"user_password"`
	UserDescription types.String `tfsdk:"user_description"`

	OpenStackName  types.String  `tfsdk:"open_stack_name"`
	Status         types.String  `tfsdk:"status"`
	Price          types.Float64 `tfsdk:"price"`
	ResourceLevel  types.Int64   `tfsdk:"resource_level"`
	UserCount      types.Int64   `tfsdk:"user_count"`
	CreatedAt      types.Int64   `tfsdk:"created_at"`
	UpdatedAt      types.Int64   `tfsdk:"updated_at"`
	BillingStartAt types.Int64   `tfsdk:"billing_start_at"`
	BillingEndAt   types.Int64   `tfsdk:"billing_end_at"`
	PriceUpdatedAt types.Int64   `tfsdk:"price_updated_at"`
}

func (r *publicCloudProjectResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_public_cloud_project"
}

func (r *publicCloudProjectResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*apis.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *apis.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = client
}

func (r *publicCloudProjectResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = getPublicCloudProjectResourceSchema()
}

// ModifyPlan enforces the invite-vs-direct invariant when the project is
// about to be created: invite=true requires user_email and forbids
// user_password; invite=false requires user_password. The bootstrap user fields
// are only sent on creation, so nothing is required from an existing (e.g.
// imported) project.
func (r *publicCloudProjectResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Only validate on creation: skip destroy plans and existing resources.
	if req.Plan.Raw.IsNull() || !req.State.Raw.IsNull() {
		return
	}

	var plan PublicCloudProjectResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Unknown values mean a referenced input — defer to apply.
	if plan.Invite.IsUnknown() || plan.UserEmail.IsUnknown() || plan.UserPassword.IsUnknown() {
		return
	}

	invite := plan.Invite.ValueBool()
	emailSet := plan.UserEmail.ValueString() != ""
	passwordSet := plan.UserPassword.ValueString() != ""

	if invite {
		if !emailSet {
			resp.Diagnostics.AddAttributeError(path.Root("user_email"),
				"Missing user_email",
				"`user_email` is required when `invite = true` so Infomaniak can send the invitation.")
		}
		if passwordSet {
			resp.Diagnostics.AddAttributeError(path.Root("user_password"),
				"Unexpected user_password",
				"`user_password` must not be set when `invite = true`; the invited user picks their own password.")
		}
	} else if !passwordSet {
		resp.Diagnostics.AddAttributeError(path.Root("user_password"),
			"Missing user_password",
			"`user_password` is required when `invite = false` (direct creation of the bootstrap user).")
	}
}

func (r *publicCloudProjectResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan PublicCloudProjectResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := &publiccloud.ProjectCreate{
		Name:            plan.Name.ValueString(),
		UserEmail:       plan.UserEmail.ValueString(),
		UserPassword:    plan.UserPassword.ValueString(),
		UserDescription: plan.UserDescription.ValueString(),
		Invite:          plan.Invite.ValueBool(),
	}

	publicCloudId := plan.PublicCloudId.ValueInt64()

	id, err := r.client.PublicCloud.CreateProject(ctx, publicCloudId, input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Public Cloud project", err.Error())
		return
	}

	// Persist the id before waiting: if the wait fails or times out, the
	// project exists server-side and must stay tracked in state.
	plan.Id = types.Int64Value(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := publiccloud.WaitForStatusOk(ctx, func() (string, error) {
		p, e := r.client.PublicCloud.GetProject(publicCloudId, id)
		if e != nil {
			return "", e
		}
		return p.Status, nil
	}, projectCreateTimeout); err != nil {
		resp.Diagnostics.AddError(
			"Project did not reach ok status",
			fmt.Sprintf("Project %d was created in Public Cloud %d but did not become ready: %s", id, publicCloudId, err),
		)
		return
	}

	obj, err := r.client.PublicCloud.GetProject(publicCloudId, id)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to refresh project after create",
			fmt.Sprintf("Project %d was created in Public Cloud %d but could not be read back: %s", id, publicCloudId, err),
		)
		return
	}

	fillProjectResourceModel(&plan, obj)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *publicCloudProjectResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data PublicCloudProjectResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	obj, err := r.client.PublicCloud.GetProject(data.PublicCloudId.ValueInt64(), data.Id.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Public Cloud project", err.Error())
		return
	}

	fillProjectResourceModel(&data, obj)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *publicCloudProjectResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state PublicCloudProjectResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only `name` is PATCH-able. Other in-place changes (e.g. `invite` set on
	// an imported project) are state-only and need no API call.
	if !plan.Name.Equal(state.Name) {
		input := &publiccloud.Project{
			Id:            plan.Id.ValueInt64(),
			PublicCloudId: plan.PublicCloudId.ValueInt64(),
			Name:          plan.Name.ValueString(),
		}
		if err := r.client.PublicCloud.UpdateProject(ctx, input); err != nil {
			resp.Diagnostics.AddError("Unable to update Public Cloud project", err.Error())
			return
		}
	}

	obj, err := r.client.PublicCloud.GetProject(plan.PublicCloudId.ValueInt64(), plan.Id.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Unable to refresh project after update", err.Error())
		return
	}

	fillProjectResourceModel(&plan, obj)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *publicCloudProjectResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state PublicCloudProjectResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.PublicCloud.DeleteProject(ctx, state.PublicCloudId.ValueInt64(), state.Id.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Unable to delete Public Cloud project", err.Error())
		return
	}
}

// ImportState expects "<public_cloud_id>,<project_id>".
func (r *publicCloudProjectResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ",")
	if len(parts) != 2 {
		resp.Diagnostics.AddError(
			errInvalidImportID,
			fmt.Sprintf("Expected `<public_cloud_id>,<project_id>`; got: %q", req.ID),
		)
		return
	}
	publicCloudId, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(errInvalidImportID, "public_cloud_id must be numeric: "+parts[0])
		return
	}
	projectId, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(errInvalidImportID, "project_id must be numeric: "+parts[1])
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("public_cloud_id"), types.Int64Value(publicCloudId))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.Int64Value(projectId))...)
}

func fillProjectResourceModel(m *PublicCloudProjectResourceModel, obj *publiccloud.Project) {
	m.PublicCloudId = types.Int64Value(obj.PublicCloudId)
	m.Id = types.Int64Value(obj.Id)
	m.Name = types.StringValue(obj.Name)
	m.OpenStackName = types.StringValue(obj.OpenStackName)
	m.Status = types.StringValue(obj.Status)
	m.Price = types.Float64Value(obj.Price)
	m.ResourceLevel = types.Int64Value(obj.ResourceLevel)
	m.UserCount = types.Int64Value(obj.UserCount)
	m.CreatedAt = types.Int64Value(obj.CreatedAt)
	m.UpdatedAt = types.Int64Value(obj.UpdatedAt)
	m.BillingStartAt = types.Int64Value(obj.BillingStartAt)
	m.BillingEndAt = types.Int64Value(obj.BillingEndAt)
	m.PriceUpdatedAt = types.Int64Value(obj.PriceUpdatedAt)
}
