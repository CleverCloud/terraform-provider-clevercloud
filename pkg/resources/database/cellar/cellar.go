package cellar

import (
	"context"

	"go.clever-cloud.com/terraform-provider/pkg/resources"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
)

type ResourceCellar struct {
	helper.AddonConfigurer
}

func NewResourceCellar() resource.Resource {
	return &ResourceCellar{}
}

func (r *ResourceCellar) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_cellar"
}

// ModifyPlan refuses a region the add-on is not offered in.
func (r *ResourceCellar) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	resources.ValidateAddonZone(ctx, r.Provider, "cellar-addon", req, res)
}
