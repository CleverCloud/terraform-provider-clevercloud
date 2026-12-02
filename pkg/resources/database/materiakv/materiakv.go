package materiakv

import (
	"context"

	"go.clever-cloud.com/terraform-provider/pkg/resources"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
)

type ResourceMateriaKV struct {
	helper.AddonConfigurer
}

func NewResourceMateriaKV() resource.Resource {
	return &ResourceMateriaKV{}
}

func (r *ResourceMateriaKV) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_materia_kv"
}

// ModifyPlan refuses a region the add-on is not offered in.
func (r *ResourceMateriaKV) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	resources.ValidateAddonZone(ctx, r.Provider, "kv", req, res)
}
