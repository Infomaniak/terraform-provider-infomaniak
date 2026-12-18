package utils_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"

	"terraform-provider-infomaniak/internal/utils"
)

func TestWithDescription(t *testing.T) {
	const description = "A test description."

	testCases := map[string]struct {
		attr resourceschema.Attribute
	}{
		"resource bool attribute":          {attr: resourceschema.BoolAttribute{Optional: true}},
		"resource dynamic attribute":       {attr: resourceschema.DynamicAttribute{Computed: true}},
		"resource float32 attribute":       {attr: resourceschema.Float32Attribute{Computed: true}},
		"resource float64 attribute":       {attr: resourceschema.Float64Attribute{Computed: true}},
		"resource int32 attribute":         {attr: resourceschema.Int32Attribute{Required: true}},
		"resource int64 attribute":         {attr: resourceschema.Int64Attribute{Required: true}},
		"resource list attribute":          {attr: resourceschema.ListAttribute{Optional: true, ElementType: types.StringType}},
		"resource list nested attribute":   {attr: resourceschema.ListNestedAttribute{Computed: true}},
		"resource map attribute":           {attr: resourceschema.MapAttribute{Optional: true, ElementType: types.StringType}},
		"resource map nested attribute":    {attr: resourceschema.MapNestedAttribute{Computed: true}},
		"resource number attribute":        {attr: resourceschema.NumberAttribute{Computed: true}},
		"resource object attribute":        {attr: resourceschema.ObjectAttribute{Computed: true, AttributeTypes: map[string]attr.Type{}}},
		"resource set attribute":           {attr: resourceschema.SetAttribute{Optional: true, ElementType: types.StringType}},
		"resource set nested attribute":    {attr: resourceschema.SetNestedAttribute{Computed: true}},
		"resource single nested attribute": {attr: resourceschema.SingleNestedAttribute{Optional: true}},
		"resource string attribute":        {attr: resourceschema.StringAttribute{Required: true}},
		"data source bool attribute":       {attr: datasourceschema.BoolAttribute{Optional: true}},
		"data source dynamic attribute":    {attr: datasourceschema.DynamicAttribute{Computed: true}},
		"data source float32 attribute":    {attr: datasourceschema.Float32Attribute{Computed: true}},
		"data source float64 attribute":    {attr: datasourceschema.Float64Attribute{Computed: true}},
		"data source int32 attribute":      {attr: datasourceschema.Int32Attribute{Required: true}},
		"data source int64 attribute":      {attr: datasourceschema.Int64Attribute{Required: true}},
		"data source list attribute":       {attr: datasourceschema.ListAttribute{Optional: true, ElementType: types.StringType}},
		"data source map nested attribute": {attr: datasourceschema.MapNestedAttribute{Computed: true}},
		"data source map attribute":        {attr: datasourceschema.MapAttribute{Optional: true, ElementType: types.StringType}},
		"data source number attribute":     {attr: datasourceschema.NumberAttribute{Computed: true}},
		"data source object attribute":     {attr: datasourceschema.ObjectAttribute{Computed: true, AttributeTypes: map[string]attr.Type{}}},
		"data source set attribute":        {attr: datasourceschema.SetAttribute{Optional: true, ElementType: types.StringType}},
		"data source string attribute":     {attr: datasourceschema.StringAttribute{Required: true}},
		"provider bool attribute":          {attr: providerschema.BoolAttribute{Optional: true}},
		"provider dynamic attribute":       {attr: providerschema.DynamicAttribute{Optional: true}},
		"provider float64 attribute":       {attr: providerschema.Float64Attribute{Required: true}},
		"provider int64 attribute":         {attr: providerschema.Int64Attribute{Required: true}},
		"provider list attribute":          {attr: providerschema.ListAttribute{Optional: true, ElementType: types.StringType}},
		"provider map attribute":           {attr: providerschema.MapAttribute{Optional: true, ElementType: types.StringType}},
		"provider number attribute":        {attr: providerschema.NumberAttribute{Required: true}},
		"provider set attribute":           {attr: providerschema.SetAttribute{Optional: true, ElementType: types.StringType}},
		"provider string attribute":        {attr: providerschema.StringAttribute{Required: true}},
		"provider single nested attribute": {attr: providerschema.SingleNestedAttribute{Optional: true}},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			got := utils.WithDescription(tc.attr, description)

			assert.Equal(t, description, got.GetDescription())
			assert.Equal(t, description, got.GetMarkdownDescription())
		})
	}
}
