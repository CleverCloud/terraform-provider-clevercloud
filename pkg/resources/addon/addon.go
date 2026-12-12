package addon

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"go.clever-cloud.com/terraform-provider/pkg/resources"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
)

type ResourceAddon struct {
	helper.Configurer
}

func NewResourceAddon() resource.Resource {
	return &ResourceAddon{}
}

func (r *ResourceAddon) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_addon"
}

// ModifyPlan refuses a region the plan is not offered in.
func (r *ResourceAddon) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var providerID types.String
	res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("third_party_provider"), &providerID)...)
	if res.Diagnostics.HasError() || providerID.IsNull() || providerID.IsUnknown() {
		return
	}

	resources.ValidateAddonZone(ctx, r.Provider, providerID.ValueString(), req, res)
}
