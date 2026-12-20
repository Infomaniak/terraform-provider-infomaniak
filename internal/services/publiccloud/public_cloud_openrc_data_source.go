package publiccloud

import (
	"context"
	"fmt"
	"terraform-provider-infomaniak/internal/apis"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &publicCloudOpenrcDataSource{}
	_ datasource.DataSourceWithConfigure = &publicCloudOpenrcDataSource{}
)

type publicCloudOpenrcDataSource struct {
	client *apis.Client
}

func NewPublicCloudOpenrcDataSource() datasource.DataSource {
	return &publicCloudOpenrcDataSource{}
}

func (d *publicCloudOpenrcDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_public_cloud_openrc"
}

func (d *publicCloudOpenrcDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*apis.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *apis.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	d.client = client
}

func (d *publicCloudOpenrcDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = getPublicCloudOpenrcDataSourceSchema()
}

func (d *publicCloudOpenrcDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data PublicCloudOpenrcModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	content, err := d.client.PublicCloud.GetOpenrc(
		data.PublicCloudId.ValueInt64(),
		data.PublicCloudProjectId.ValueInt64(),
		data.PublicCloudUserId.ValueInt64(),
		data.Region.ValueString(),
	)
	if err != nil {
		resp.Diagnostics.AddError("Unable to fetch openrc", err.Error())
		return
	}

	data.Content = types.StringValue(content)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
