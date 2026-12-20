package kaas

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"terraform-provider-infomaniak/internal/apis"
	"terraform-provider-infomaniak/internal/apis/kaas"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &kaasResource{}
	_ resource.ResourceWithConfigure   = &kaasResource{}
	_ resource.ResourceWithImportState = &kaasResource{}
)

func NewKaasResource() resource.Resource {
	return &kaasResource{}
}

type kaasResource struct {
	client *apis.Client
}

type KaasModel struct {
	PublicCloudId        types.Int64 `tfsdk:"public_cloud_id"`
	PublicCloudProjectId types.Int64 `tfsdk:"public_cloud_project_id"`
	Id                   types.Int64 `tfsdk:"id"`

	Name              types.String    `tfsdk:"name"`
	PackName          types.String    `tfsdk:"pack_name"`
	Region            types.String    `tfsdk:"region"`
	Kubeconfig        types.String    `tfsdk:"kubeconfig"`
	KubernetesVersion types.String    `tfsdk:"kubernetes_version"`
	Apiserver         *ApiserverModel `tfsdk:"apiserver"`
}

type ApiserverModel struct {
	IpFilters types.List `tfsdk:"ip_filters"`
	Params    types.Map  `tfsdk:"params"`
	Oidc      *OidcModel `tfsdk:"oidc"`
	Audit     *Audit     `tfsdk:"audit"`
}

type OidcModel struct {
	IssuerUrl      types.String `tfsdk:"issuer_url"`
	ClientId       types.String `tfsdk:"client_id"`
	UsernameClaim  types.String `tfsdk:"username_claim"`
	UsernamePrefix types.String `tfsdk:"username_prefix"`
	SigningAlgs    types.String `tfsdk:"signing_algs"`
	GroupsClaim    types.String `tfsdk:"groups_claim"`
	GroupsPrefix   types.String `tfsdk:"groups_prefix"`
	RequiredClaim  types.String `tfsdk:"required_claim"`
	Ca             types.String `tfsdk:"ca"`
}

type Audit struct {
	WebhookConfig types.String `tfsdk:"webhook_config"`
	Policy        types.String `tfsdk:"policy"`
}

func (r *kaasResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kaas"
}

// Configure adds the provider configured client to the data source.
func (r *kaasResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Add a nil check when handling ProviderData because Terraform
	// sets that data after it calls the ConfigureProvider RPC.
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

func (r *kaasResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = getKaasResourceSchema()
}

func (r *kaasResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data KaasModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	chosenPack, err := r.getPackId(data, &resp.Diagnostics)
	if err != nil {
		return
	}

	input := kaasToApi(data, chosenPack.Id)

	// CreateKaas API call logic
	kaasId, err := r.client.Kaas.CreateKaas(&input)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error when creating KaaS",
			err.Error(),
		)
		return
	}

	data.Id = types.Int64Value(kaasId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

	kaasObject, err := r.waitUntilActive(ctx, &input, kaasId)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error when waiting for KaaS to be Active",
			err.Error(),
		)
		return
	}

	if kaasObject == nil {
		return
	}

	kubeconfig, err := r.client.Kaas.GetKubeconfig(kaasObject.Project.PublicCloudId, kaasObject.Project.ProjectId, kaasObject.Id)
	if err != nil {
		resp.Diagnostics.AddWarning("could not fetch and set kubeconfig", err.Error())
	} else {
		data.Kubeconfig = types.StringValue(kubeconfig)
	}

	data = kaasFromApi(kaasObject, data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

	if data.Apiserver != nil {
		apiserverParamsInput := apiserverToApi(data.Apiserver)
		created, err := r.client.Kaas.PatchApiserverParams(apiserverParamsInput, input.Project.PublicCloudId, input.Project.ProjectId, kaasId)
		if !created || err != nil {
			resp.Diagnostics.AddError(
				"Error when creating Oidc",
				apiErrMessage(err, "PatchApiserverParams returned false but no error was provided"),
			)
			return
		}

		applyFiltersDiags := r.applyIPFilters(ctx, data.Apiserver.IpFilters, input.Project.PublicCloudId, input.Project.ProjectId, kaasId)
		resp.Diagnostics.Append(applyFiltersDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		var diags diag.Diagnostics
		data.Apiserver, diags = apiserverFromApi(ctx, apiserverParamsInput, nil, data.Apiserver)
		resp.Diagnostics.Append(diags...)
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *kaasResource) waitUntilActive(ctx context.Context, kaas *kaas.Kaas, id int64) (*kaas.Kaas, error) {
	t := time.NewTicker(5 * time.Second)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-t.C:
			found, err := r.client.Kaas.GetKaas(kaas.Project.PublicCloudId, kaas.Project.ProjectId, id)
			if err != nil {
				return nil, err
			}

			if found.Status == "Active" {
				return found, nil
			}
		}
	}
}

func (r *kaasResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state KaasModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Read API call logic
	kaasObject, err := r.client.Kaas.GetKaas(
		state.PublicCloudId.ValueInt64(),
		state.PublicCloudProjectId.ValueInt64(),
		state.Id.ValueInt64(),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error when reading KaaS",
			err.Error(),
		)
		return
	}

	state = kaasFromApi(kaasObject, state)

	kubeconfig, err := r.client.Kaas.GetKubeconfig(kaasObject.Project.PublicCloudId, kaasObject.Project.ProjectId, kaasObject.Id)
	if err != nil {
		resp.Diagnostics.AddWarning("could not fetch and set kubeconfig", err.Error())
	} else {
		state.Kubeconfig = types.StringValue(kubeconfig)
	}

	apiserverParams, err := r.client.Kaas.GetApiserverParams(state.PublicCloudId.ValueInt64(), state.PublicCloudProjectId.ValueInt64(), kaasObject.Id)
	if err != nil {
		resp.Diagnostics.AddWarning(
			"Could not get Oidc",
			err.Error(),
		)
	}

	if state.Apiserver != nil {
		ipFilters, err := r.client.Kaas.GetIPFilters(state.PublicCloudId.ValueInt64(), state.PublicCloudProjectId.ValueInt64(), kaasObject.Id)
		if err != nil {
			resp.Diagnostics.AddError(
				"Could not get IP filter",
				err.Error(),
			)
			return
		}

		var diags diag.Diagnostics
		state.Apiserver, diags = apiserverFromApi(ctx, apiserverParams, ipFilters, state.Apiserver)
		resp.Diagnostics.Append(diags...)
	}
	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *kaasResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state KaasModel
	var data KaasModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	chosenPackState, err := r.getPackId(state, &resp.Diagnostics)
	if err != nil {
		return
	}

	input := r.prepareUpdateInput(state, data, chosenPackState.Id)

	if _, err := r.client.Kaas.UpdateKaas(input); err != nil {
		resp.Diagnostics.AddError("Error when updating KaaS", err.Error())
		return
	}

	kaasObject, err := r.waitUntilActive(ctx, input, input.Id)
	if err != nil || kaasObject == nil {
		resp.Diagnostics.AddError("Error waiting for KaaS activation", apiErrMessage(err, "waitUntilActive returned nil object but no error was provided"))
		return
	}

	kubeconfig, err := r.client.Kaas.GetKubeconfig(kaasObject.Project.PublicCloudId, kaasObject.Project.ProjectId, kaasObject.Id)
	if err != nil {
		resp.Diagnostics.AddWarning("could not fetch and set kubeconfig", err.Error())
	} else {
		data.Kubeconfig = types.StringValue(kubeconfig)
	}

	data = kaasFromApi(kaasObject, data)

	if data.Apiserver != nil {
		r.handleApiserverConfig(ctx, &data, input, resp)

		applyFiltersDiags := r.applyIPFilters(ctx, data.Apiserver.IpFilters, input.Project.PublicCloudId, input.Project.ProjectId, input.Id)
		resp.Diagnostics.Append(applyFiltersDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *kaasResource) prepareUpdateInput(state, data KaasModel, packID int64) *kaas.Kaas {
	input := kaasToApi(data, packID)
	input.Id = state.Id.ValueInt64()
	input.Region = state.Region.ValueString()

	if state.KubernetesVersion.ValueString() == data.KubernetesVersion.ValueString() {
		input.KubernetesVersion = ""
	}

	return &input
}

func (r *kaasResource) handleApiserverConfig(ctx context.Context, data *KaasModel, input *kaas.Kaas, resp *resource.UpdateResponse) {
	apiserverParamsInput := apiserverToApi(data.Apiserver)
	patched, err := r.client.Kaas.PatchApiserverParams(apiserverParamsInput, input.Project.PublicCloudId, input.Project.ProjectId, input.Id)
	if !patched || err != nil {
		resp.Diagnostics.AddError("Error when patching Apiserver params", apiErrMessage(err, "PatchApiserverParams returned false but no error was provided"))
		return
	}

	var diags diag.Diagnostics
	data.Apiserver, diags = apiserverFromApi(ctx, apiserverParamsInput, nil, data.Apiserver)
	resp.Diagnostics.Append(diags...)
}

func (r *kaasResource) applyIPFilters(ctx context.Context, terraformIpFilters types.List, publicCloudId, projectId, kaasId int64) diag.Diagnostics {
	var diags diag.Diagnostics
	ipFilters := make([]string, 0, len(terraformIpFilters.Elements()))
	diags.Append(terraformIpFilters.ElementsAs(ctx, &ipFilters, true)...)
	if diags.HasError() {
		return diags
	}

	convertedIpFilters := make([]netip.Prefix, len(ipFilters))
	for i, cidr := range ipFilters {
		prefix, err := netip.ParsePrefix(cidr)
		if err != nil {
			diags.AddError("invalid cidr format", err.Error())
			return diags
		}

		convertedIpFilters[i] = prefix
	}

	ok, err := r.client.Kaas.PutIPFilters(convertedIpFilters, publicCloudId, projectId, kaasId)
	if !ok || err != nil {
		diags.AddError("Error when applying ip filters", apiErrMessage(err, "PutIPFilters returned false but no error was provided"))
	}

	return diags
}

func apiErrMessage(err error, fallback string) string {
	if err != nil {
		return err.Error()
	}
	return fallback
}

func (r *kaasResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data KaasModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// DeleteKaas API call logic
	_, err := r.client.Kaas.DeleteKaas(
		data.PublicCloudId.ValueInt64(),
		data.PublicCloudProjectId.ValueInt64(),
		data.Id.ValueInt64(),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error when deleting KaaS",
			err.Error(),
		)
		return
	}
}

func (r *kaasResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, ",")

	if len(idParts) != 3 || idParts[0] == "" || idParts[1] == "" || idParts[2] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: public_cloud_id,public_cloud_project_id,id. Got: %q", req.ID),
		)
		return
	}

	var errorList error

	publicCloudId, err := strconv.ParseInt(idParts[0], 10, 64)
	errorList = errors.Join(errorList, err)
	publicCloudProjectId, err := strconv.ParseInt(idParts[1], 10, 64)
	errorList = errors.Join(errorList, err)
	kaasId, err := strconv.ParseInt(idParts[2], 10, 64)
	errorList = errors.Join(errorList, err)

	if errorList != nil {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: public_cloud_id,public_cloud_project_id,id. Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("public_cloud_id"), publicCloudId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("public_cloud_project_id"), publicCloudProjectId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), kaasId)...)
}

func (r *kaasResource) getPackId(data KaasModel, diagnostic *diag.Diagnostics) (*kaas.KaasPack, error) {
	packs, err := r.client.Kaas.GetPacks()
	if err != nil {
		diagnostic.AddError(
			"Could not get KaaS Packs",
			err.Error(),
		)
		return nil, err
	}

	var chosenPack *kaas.KaasPack
	for _, pack := range packs {
		if pack.Name == data.PackName.ValueString() {
			chosenPack = pack
			break
		}
	}

	if chosenPack == nil {
		var packNames []string
		for _, pack := range packs {
			packNames = append(packNames, pack.Name)
		}

		diagnostic.AddError(
			"Unknown KaaS Pack",
			fmt.Sprintf("pack_name must be one of : %v", packNames),
		)
		return nil, fmt.Errorf("pack name has not been found")
	}

	return chosenPack, nil
}
