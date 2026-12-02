package resources

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.com/terraform-provider/pkg/provider"
)

// ValidateAddonZone refuses, at plan time, an add-on in a region its plan is not
// offered in, according to the catalogue. Call it from ModifyPlan.
//
// The plan is the one named by the resource's `plan` attribute or, for a
// resource without one, any plan of the add-on provider. Only a region or a
// plan the practitioner is introducing is checked: an add-on that already runs
// outside the catalogue stays manageable. When the catalogue cannot be read, or
// does not know the provider or the plan, nothing is refused here: creation
// reports it.
func ValidateAddonZone(ctx context.Context, p provider.Provider, providerID string, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || p == nil || p.Client() == nil { // deletion, or provider not configured yet
		return
	}

	_, hasPlan := req.Plan.Schema.GetAttributes()["plan"]
	attributes := []string{"region"}
	if hasPlan {
		attributes = append(attributes, "plan")
	}

	planned := map[string]types.String{}
	changed := req.State.Raw.IsNull()
	for _, name := range attributes {
		var value types.String
		res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root(name), &value)...)
		if res.Diagnostics.HasError() || value.IsNull() || value.IsUnknown() {
			return
		}
		planned[name] = value

		if !req.State.Raw.IsNull() {
			var current types.String
			res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(name), &current)...)
			if res.Diagnostics.HasError() {
				return
			}
			changed = changed || !current.Equal(value)
		}
	}
	if !changed {
		return
	}
	region := planned["region"].ValueString()

	providersRes := pkg.AddonProviders(ctx, p.Client())
	if providersRes.HasError() {
		tflog.Warn(ctx, "Skipping add-on region validation", map[string]any{"error": providersRes.Error().Error()})
		return
	}

	addonProvider := pkg.LookupAddonProvider(*providersRes.Payload(), providerID)
	if addonProvider == nil || len(addonProvider.Plans) == 0 {
		return
	}

	if !hasPlan {
		if pkg.FirstPlan(addonProvider, region) == nil {
			res.Diagnostics.AddAttributeError(
				path.Root("region"),
				"Region not available for this add-on",
				fmt.Sprintf("%s is not offered in region %s, available regions: %s", providerID, region, strings.Join(pkg.ProviderZones(addonProvider), ", ")),
			)
		}
		return
	}

	slug := planned["plan"].ValueString()
	plan := pkg.LookupProviderPlan(addonProvider, slug)
	if plan == nil || pkg.PlanOffersZone(plan, region) {
		return
	}

	res.Diagnostics.AddAttributeError(
		path.Root("region"),
		"Region not available for this plan",
		fmt.Sprintf("plan %s of %s is not offered in region %s, available regions: %s", slug, providerID, region, strings.Join(slices.Sorted(slices.Values(plan.Zones)), ", ")),
	)
}
