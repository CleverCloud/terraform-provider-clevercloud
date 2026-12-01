package mongodb

import (
	"context"

	"go.clever-cloud.com/terraform-provider/pkg/resources"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
)

type ResourceMongoDB struct {
	helper.AddonConfigurer
}

func NewResourceMongoDB() resource.Resource {
	return &ResourceMongoDB{}
}

func (r *ResourceMongoDB) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_mongodb"
}

// ModifyPlan refuses a region the add-on is not offered in.
func (r *ResourceMongoDB) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	resources.ValidateAddonZone(ctx, r.Provider, "mongodb-addon", req, res)
}
