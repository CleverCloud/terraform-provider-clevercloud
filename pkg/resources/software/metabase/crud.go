package metabase

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.com/terraform-provider/pkg/addonid"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
	"go.clever-cloud.com/terraform-provider/pkg/resources"
	"go.clever-cloud.dev/sdk/models"
	"go.clever-cloud.dev/sdk/services/addons"
)

// Create a new resource
func (r *ResourceMetabase) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	mb := helper.PlanFrom[Metabase](ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	addonsProvidersRes := pkg.AddonProviders(ctx, r.Client())
	if addonsProvidersRes.HasError() {
		resp.Diagnostics.AddError("failed to get addon providers", addonsProvidersRes.Error().Error())
		return
	}
	addonsProviders := addonsProvidersRes.Payload()

	prov := pkg.LookupAddonProvider(*addonsProviders, "metabase")
	plan := pkg.FirstPlan(prov, mb.Region.ValueString())
	if plan == nil {
		resp.Diagnostics.AddError("no plan available for this add-on", pkg.NoPlanInRegion(prov, mb.Region.ValueString()))
		return
	}

	addonReq := models.WannabeAddonProvision{
		Name:       mb.Name.ValueString(),
		Plan:       plan.ID,
		ProviderID: "metabase",
		Region:     mb.Region.ValueString(),
	}

	res := resources.CreateAddon(ctx, r.Client(), r.Organization(), addonReq)
	if res.HasError() {
		resp.Diagnostics.AddError("failed to create addon", res.Error().Error())
		return
	}
	addon := res.Payload()

	mb.ID = pkg.FromStr(pkg.Deref(addon.RealID))
	mb.Region = pkg.FromStr(addon.Region)
	resp.Diagnostics.Append(resp.State.Set(ctx, mb)...)

	metabaseRes := r.SDK.V4().AddonProviders().AddonMetabase().Addons().Addonmetabaseid(pkg.Deref(addon.RealID)).Getmetabase(ctx)
	if metabaseRes.HasError() {
		resp.Diagnostics.AddError("failed to get Metabase", metabaseRes.Error().Error())
	} else {
		metabase := metabaseRes.Payload()
		mb.Host = pkg.FromStr(metabase.AccessURL)
	}

	mb.Tags = resources.SyncAddonTags(ctx, r, addon.ID, mb.Tags, resources.NullTags, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, mb)...)
}

// Read resource information
func (r *ResourceMetabase) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	state := helper.StateFrom[Metabase](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	addonMBRes := r.SDK.V4().AddonProviders().AddonMetabase().Addons().Addonmetabaseid(state.ID.ValueString()).Getmetabase(ctx)
	if addonMBRes.IsNotFoundError() {
		resp.State.RemoveResource(ctx)
		return
	} else if addonMBRes.HasError() {
		resp.Diagnostics.AddError("failed to get Metabase resource", addonMBRes.Error().Error())
	} else {
		metabase := addonMBRes.Payload()
		state.Name = pkg.FromStr(metabase.Name)
		state.Host = pkg.FromStr(metabase.AccessURL)
	}

	addonId, err := addonid.FromRealID(ctx, r.Client(), r.Organization(), state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("failed to get addon ID", err.Error())
		return
	}

	addonRes := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(addonId).Getaddonbyorgaandaddonid(ctx)
	if addonRes.HasError() {
		resp.Diagnostics.AddError("failed to get Metabase addon", addonRes.Error().Error())
	} else {
		addon := addonRes.Payload()
		state.Region = pkg.FromStr(addon.Region)
	}

	state.Tags = resources.ReadAddonTags(ctx, r, addonId, state.Tags, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Update resource
func (r *ResourceMetabase) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	plan := helper.PlanFrom[Metabase](ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	state := helper.StateFrom[Metabase](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.ID.ValueString() != state.ID.ValueString() {
		resp.Diagnostics.AddError("metabase cannot be updated", "mismatched IDs")
		return
	}

	// Only name can be edited
	addonRes := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(plan.ID.ValueString()).Updateaddoninfo(ctx, addons.UpdateaddoninfoBody{
		Name: plan.Name.ValueString(),
	})
	if addonRes.HasError() {
		resp.Diagnostics.AddError("failed to update Metabase", addonRes.Error().Error())
	} else {
		state.Name = pkg.FromStr(pkg.Deref(addonRes.Payload().Name))
	}

	if !plan.Tags.Equal(state.Tags) {
		state.Tags = resources.SyncAddonTags(ctx, r, state.ID.ValueString(), plan.Tags, state.Tags, &resp.Diagnostics)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Delete resource
func (r *ResourceMetabase) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	mb := helper.StateFrom[Metabase](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Metabase DELETE", map[string]any{"mb": mb})

	addonId, err := addonid.FromRealID(ctx, r.Client(), r.Organization(), mb.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("failed to get addon ID", err.Error())
		return
	}

	res := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(addonId).Deprovisionaddonbyorgaandaddonid(ctx)
	if res.IsNotFoundError() {
		resp.State.RemoveResource(ctx)
		return
	}
	if res.HasError() {
		resp.Diagnostics.AddError("failed to delete addon", res.Error().Error())
		return
	}

	resp.State.RemoveResource(ctx)
}
