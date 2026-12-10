package materiats

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
)

// providerID is the add-on provider of Materia TS in the catalogue
const providerID = "ts"

type ResourceMateriaTS struct {
	helper.AddonConfigurer
}

func NewResourceMateriaTS() resource.Resource {
	return &ResourceMateriaTS{}
}

func (r *ResourceMateriaTS) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_materia_timeseries"
}
