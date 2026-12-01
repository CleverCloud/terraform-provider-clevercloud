package fsbucket

import (
	"context"

	"go.clever-cloud.com/terraform-provider/pkg/resources"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
)

type ResourceFSBucket struct {
	helper.AddonConfigurer
}

func NewResourceFSBucket() resource.Resource {
	return &ResourceFSBucket{}
}

func (r *ResourceFSBucket) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_fsbucket"
}

// ModifyPlan refuses a region the add-on is not offered in.
func (r *ResourceFSBucket) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	resources.ValidateAddonZone(ctx, r.Provider, "fs-bucket", req, res)
}
