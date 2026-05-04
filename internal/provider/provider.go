package provider

import (
"context"

"github.com/hashicorp/terraform-plugin-framework/datasource"
"github.com/hashicorp/terraform-plugin-framework/provider"
"github.com/hashicorp/terraform-plugin-framework/provider/schema"
"github.com/hashicorp/terraform-plugin-framework/resource"
"github.com/hashicorp/terraform-plugin-framework/types"
)

// hypervProviderModel maps provider schema data.
type hypervProviderModel struct {
User     types.String `tfsdk:"user"`
Password types.String `tfsdk:"password"`
Host     types.String `tfsdk:"host"`
Port     types.Int64  `tfsdk:"port"`
HTTPS    types.Bool   `tfsdk:"https"`
Insecure types.Bool   `tfsdk:"insecure"`
}

// hypervProvider is the provider implementation.
type hypervProvider struct {
version string
commit  string
}

// New is a helper function to simplify provider server implementations.
func New(version string, commit string) func() provider.Provider {
return func() provider.Provider {
return &hypervProvider{
version: version,
commit:  commit,
}
}
}

// Metadata returns the provider type name.
func (p *hypervProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
resp.TypeName = "hyperv"
resp.Version = p.version
}

// Schema defines the provider-level schema for configuration data.
func (p *hypervProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
resp.Schema = schema.Schema{
Description: "Interact with Hyper-V.",
Attributes: map[string]schema.Attribute{
"user": schema.StringAttribute{
Description: "The username to use when HyperV api calls are made.",
Optional:    true,
},
"password": schema.StringAttribute{
Description: "The password associated with the username to use for HyperV api calls.",
Optional:    true,
Sensitive:   true,
},
"host": schema.StringAttribute{
Description: "The host to run HyperV api calls against.",
Optional:    true,
},
"port": schema.Int64Attribute{
Description: "The port to run HyperV api calls against.",
Optional:    true,
},
"https": schema.BoolAttribute{
Description: "Should https be used for HyperV api calls.",
Optional:    true,
},
"insecure": schema.BoolAttribute{
Description: "Skips TLS Verification for HyperV api calls.",
Optional:    true,
},
},
}
}

// Configure prepares a Hyper-V API client for data sources and resources.
func (p *hypervProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
// TODO: Implement configuration
resp.DataSourceData = nil
resp.ResourceData = nil
}

// DataSources defines the data sources implemented in the provider.
func (p *hypervProvider) DataSources(_ context.Context) []func() datasource.DataSource {
return []func() datasource.DataSource{
// TODO: Migrate to framework
}
}

// Resources defines the resources implemented in the provider.
func (p *hypervProvider) Resources(_ context.Context) []func() resource.Resource {
return []func() resource.Resource{
// TODO: Migrate to framework
}
}
