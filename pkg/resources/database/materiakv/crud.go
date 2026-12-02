package materiakv

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
	"go.clever-cloud.com/terraform-provider/pkg/resources"
	"go.clever-cloud.dev/sdk/models"
	"go.clever-cloud.dev/sdk/services/addons"
)

// Create a new resource
func (r *ResourceMateriaKV) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	kv := helper.PlanFrom[MateriaKV](ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	addonsProvidersRes := pkg.AddonProviders(ctx, r.Client())
	if addonsProvidersRes.HasError() {
		resp.Diagnostics.AddError("failed to get addon providers", addonsProvidersRes.Error().Error())
		return
	}

	addonsProviders := addonsProvidersRes.Payload()
	provider := pkg.LookupAddonProvider(*addonsProviders, "kv")

	plan := pkg.FirstPlan(provider, kv.Region.ValueString())
	if plan == nil {
		resp.Diagnostics.AddError("no plan available for this add-on", pkg.NoPlanInRegion(provider, kv.Region.ValueString()))
		return
	}

	addonReq := models.WannabeAddonProvision{
		Name:       kv.Name.ValueString(),
		Plan:       plan.ID,
		ProviderID: "kv",
		Region:     kv.Region.ValueString(),
	}

	res := resources.CreateAddon(ctx, r.Client(), r.Organization(), addonReq)
	if res.HasError() {
		resp.Diagnostics.AddError("failed to create addon", res.Error().Error())
		return
	}

	kv.ID = pkg.FromStr(pkg.Deref(res.Payload().RealID))
	kv.CreationDate = pkg.FromI(pkg.Deref(res.Payload().CreationDate))

	resp.Diagnostics.Append(resp.State.Set(ctx, kv)...)

	kvInfoRes := r.SDK.V4().Materia().Organisations().Ownerid(r.Organization()).Materia().Databases().Kvid(kv.ID.ValueString()).Getmateriakv(ctx)
	if kvInfoRes.HasError() {
		resp.Diagnostics.AddError("failed to get materia kv connection infos", kvInfoRes.Error().Error())
		return
	}

	kvInfo := kvInfoRes.Payload()
	tflog.Debug(ctx, "API response", map[string]any{
		"payload": fmt.Sprintf("%+v", kvInfo),
	})
	kv.Host = pkg.FromStr(kvInfo.Host)
	kv.Port = pkg.FromI(int64(kvInfo.Port))
	kv.Token = pkg.FromStr(kvInfo.Token)

	kv.Tags = resources.SyncAddonTags(ctx, r, res.Payload().ID, kv.Tags, resources.NullTags, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, kv)...)
}

// Read resource information
func (r *ResourceMateriaKV) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Debug(ctx, "MateriaKV READ", map[string]any{"request": req})

	var kv MateriaKV
	diags := req.State.Get(ctx, &kv)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if kv.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	addonKVRes := r.SDK.V4().Materia().Organisations().Ownerid(r.Organization()).Materia().Databases().Kvid(kv.ID.ValueString()).Getmateriakv(ctx)
	if addonKVRes.IsNotFoundError() {
		diags = resp.State.SetAttribute(ctx, path.Root("id"), types.StringUnknown())
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	if addonKVRes.IsNotFoundError() {
		resp.State.RemoveResource(ctx)
		return
	}
	if addonKVRes.HasError() {
		resp.Diagnostics.AddError("failed to get materiakv resource", addonKVRes.Error().Error())
	}

	addonKV := addonKVRes.Payload()

	if addonKV.Status == "TO_DELETE" {
		resp.State.RemoveResource(ctx)
		return
	}

	// The Materia payload carries neither name nor region: they live on the
	// add-on itself. Without this an import leaves name null, and the required
	// attribute makes the plan fail.
	// The v2 add-on endpoint takes a real ID as readily as an add-on ID, so no
	// lookup is needed here.
	addonRes := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(kv.ID.ValueString()).Getaddonbyorgaandaddonid(ctx)
	if addonRes.IsNotFoundError() {
		resp.State.RemoveResource(ctx)
		return
	}
	if addonRes.HasError() {
		resp.Diagnostics.AddError("failed to get materiakv addon", addonRes.Error().Error())
		return
	}

	addon := addonRes.Payload()
	kv.Name = pkg.FromStr(pkg.Deref(addon.Name))
	kv.Region = pkg.FromStr(addon.Region)
	kv.CreationDate = pkg.FromI(pkg.Deref(addon.CreationDate))

	tflog.Debug(ctx, "STATE", map[string]any{"kv": kv})
	tflog.Debug(ctx, "API", map[string]any{"kv": addonKV})
	kv.Host = pkg.FromStr(addonKV.Host)
	kv.Port = pkg.FromI(int64(addonKV.Port))
	kv.Token = pkg.FromStr(addonKV.Token)

	kv.Tags = resources.ReadAddonTags(ctx, r, kv.ID.ValueString(), kv.Tags, &resp.Diagnostics)

	diags = resp.State.Set(ctx, kv)
	resp.Diagnostics.Append(diags...)
}

// Update resource
func (r *ResourceMateriaKV) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	plan := helper.PlanFrom[MateriaKV](ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	state := helper.StateFrom[MateriaKV](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	// Only name can be edited
	addonRes := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(state.ID.ValueString()).Updateaddoninfo(ctx, addons.UpdateaddoninfoBody{
		Name: plan.Name.ValueString(),
	})
	if addonRes.HasError() {
		resp.Diagnostics.AddError("failed to update MateriaKV", addonRes.Error().Error())
		return
	}
	state.Name = pkg.FromStr(pkg.Deref(addonRes.Payload().Name))
	if !plan.Tags.Equal(state.Tags) {
		state.Tags = resources.SyncAddonTags(ctx, r, state.ID.ValueString(), plan.Tags, state.Tags, &resp.Diagnostics)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Delete resource
func (r *ResourceMateriaKV) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	kv := helper.StateFrom[MateriaKV](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Debug(ctx, "MateriaKV DELETE", map[string]any{"kv": kv})

	res := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(kv.ID.ValueString()).Deprovisionaddonbyorgaandaddonid(ctx)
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
