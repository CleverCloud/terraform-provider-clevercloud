package otoroshi

import (
	"context"

	"go.clever-cloud.com/terraform-provider/pkg/resources"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
)

type ResourceOtoroshi struct {
	helper.AddonConfigurer
}

func NewResourceOtoroshi() resource.Resource {
	return &ResourceOtoroshi{}
}

func (r *ResourceOtoroshi) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_otoroshi"
}

// ModifyPlan refuses a region the add-on is not offered in.
func (r *ResourceOtoroshi) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	resources.ValidateAddonZone(ctx, r.Provider, "otoroshi", req, res)
}
