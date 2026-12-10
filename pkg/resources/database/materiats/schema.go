package materiats

import (
	"context"
	_ "embed"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"go.clever-cloud.com/terraform-provider/pkg/resources"
)

type MateriaTS struct {
	ID                 types.String `tfsdk:"id"`
	Tags               types.Set    `tfsdk:"tags"`
	Name               types.String `tfsdk:"name"`
	Region             types.String `tfsdk:"region"`
	CreationDate       types.Int64  `tfsdk:"creation_date"`
	MaxActiveSeries    types.Int64  `tfsdk:"max_active_series"`
	MaxPointsPerDay    types.Int64  `tfsdk:"max_points_per_day"`
	TokenRenewalPeriod types.String `tfsdk:"token_renewal_period"`
	Host               types.String `tfsdk:"host"`
	URL                types.String `tfsdk:"url"`
	ReadToken          types.String `tfsdk:"read_token"`
	WriteToken         types.String `tfsdk:"write_token"`
	Tokens             []Token      `tfsdk:"token"`
}

// Token is a token the customer creates on the add-on, besides the read and
// write pair the platform manages
type Token struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Kind        types.String `tfsdk:"kind"`
	Description types.String `tfsdk:"description"`
	Labels      types.Map    `tfsdk:"labels"`
	Tags        types.Set    `tfsdk:"tags"`
	ExpiresAt   types.String `tfsdk:"expires_at"`
	CreatedAt   types.String `tfsdk:"created_at"`
	Token       types.String `tfsdk:"token"`
}

//go:embed doc.md
var resourceMateriaTSDoc string

// maxTokens is how many tokens an add-on holds at once, neither revoked nor
// expired, its managed pair aside
const maxTokens = 20

var keepState = []planmodifier.String{stringplanmodifier.UseStateForUnknown()}

func (r ResourceMateriaTS) Schema(_ context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:             0,
		MarkdownDescription: resourceMateriaTSDoc,
		Attributes: map[string]schema.Attribute{
			"tags": resources.TagsAttribute,
			// customer provided
			"name": schema.StringAttribute{Required: true, MarkdownDescription: "Name of the service"},
			"region": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("par"),
				MarkdownDescription: "Geographical region where the data will be stored",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"max_active_series": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Maximum number of distinct series the add-on can write to in a calendar month (UTC). The count restarts on the 1st of each month; once it is reached, a write to a new series is refused. Checked against the bounds the API publishes, the platform default when unset",
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"max_points_per_day": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Maximum number of data points per day, enforced as a sustained rate of this value divided by 86,400 points per second: it is not a daily budget. Checked against the bounds the API publishes, the platform default when unset",
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"token_renewal_period": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "How long before they expire the platform renews `read_token` and `write_token`, an ISO 8601 duration (`P1D` by default)",
				PlanModifiers:       keepState,
			},
			// provider
			"id":            schema.StringAttribute{Computed: true, MarkdownDescription: "Generated unique identifier", PlanModifiers: keepState},
			"creation_date": schema.Int64Attribute{Computed: true, MarkdownDescription: "Date of the add-on creation", PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}},
			"host":          schema.StringAttribute{Computed: true, MarkdownDescription: "Warp 10 host to send the queries to", PlanModifiers: keepState},
			"url":           schema.StringAttribute{Computed: true, MarkdownDescription: "Warp 10 URL to send the queries to", PlanModifiers: keepState},
			"read_token":    schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Read token the platform manages and renews"},
			"write_token":   schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Write token the platform manages and renews"},
		},
		Blocks: map[string]schema.Block{
			"token": schema.ListNestedBlock{
				MarkdownDescription: "A Warp 10 token on the add-on's series. A token is known by its `name`: changing anything but its `tags` revokes it and creates a new one. A token that expires or is revoked outside of Terraform is created again on the next apply",
				Validators:          []validator.List{listvalidator.SizeAtMost(maxTokens)},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Name of the token, unique on the add-on",
							Validators:          []validator.String{stringvalidator.LengthBetween(1, 64)},
						},
						"kind": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "`READ` or `WRITE`",
							Validators:          []validator.String{stringvalidator.OneOf("READ", "WRITE")},
						},
						"description": schema.StringAttribute{
							Optional:            true,
							MarkdownDescription: "What the token is for",
							Validators:          []validator.String{stringvalidator.LengthBetween(1, 256)},
						},
						"labels": schema.MapAttribute{
							ElementType:         types.StringType,
							Optional:            true,
							MarkdownDescription: "Label filters, name to value: a `READ` token reads only the series carrying every one of them, a `WRITE` token sets them on every series it writes. A name cannot start with `.`",
							Validators: []validator.Map{
								mapvalidator.SizeAtMost(10),
								mapvalidator.KeysAre(stringvalidator.LengthBetween(1, 64)),
								mapvalidator.ValueStringsAre(stringvalidator.LengthBetween(1, 128)),
							},
						},
						"tags": schema.SetAttribute{
							ElementType:         types.StringType,
							Optional:            true,
							MarkdownDescription: "Tags to sort the token by, the only attribute changed in place",
							Validators: []validator.Set{
								setvalidator.SizeAtMost(20),
								setvalidator.ValueStringsAre(stringvalidator.LengthBetween(1, 64)),
							},
						},
						"expires_at": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "Expiration date (RFC 3339), one month after the creation when unset. The token is created again once it expired",
						},
						"id":         schema.StringAttribute{Computed: true, MarkdownDescription: "Token identifier"},
						"created_at": schema.StringAttribute{Computed: true, MarkdownDescription: "Creation date (RFC 3339)"},
						"token":      schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "The token to send to Warp 10"},
					},
				},
			},
		},
	}
}
