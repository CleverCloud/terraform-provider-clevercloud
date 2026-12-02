package pulsar

import (
	"context"

	"go.clever-cloud.com/terraform-provider/pkg/resources"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
)

type ResourcePulsar struct {
	helper.AddonConfigurer
}

func NewResourcePulsar() resource.Resource {
	return &ResourcePulsar{}
}

func (r *ResourcePulsar) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_pulsar"
}

// ModifyPlan refuses a region the add-on is not offered in.
func (r *ResourcePulsar) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	resources.ValidateAddonZone(ctx, r.Provider, "addon-pulsar", req, res)
}
