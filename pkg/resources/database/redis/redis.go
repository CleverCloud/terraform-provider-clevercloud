package redis

import (
	"context"

	"go.clever-cloud.com/terraform-provider/pkg/resources"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
)

type ResourceRedis struct {
	helper.AddonConfigurer
}

func NewResourceRedis() resource.Resource {
	return &ResourceRedis{}
}

func (r *ResourceRedis) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_redis"
}

// ModifyPlan refuses a region the add-on is not offered in.
func (r *ResourceRedis) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	resources.ValidateAddonZone(ctx, r.Provider, "redis-addon", req, res)
}
