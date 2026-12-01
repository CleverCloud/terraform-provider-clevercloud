package configprovider

import (
	"context"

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
func (r *ResourceConfigProvider) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	addonConfigProvider := helper.PlanFrom[ConfigProvider](ctx, req.Plan, &res.Diagnostics)

	addonsProvidersRes := pkg.AddonProviders(ctx, r.Client())
	if addonsProvidersRes.HasError() {
		res.Diagnostics.AddError("failed to get addon providers", addonsProvidersRes.Error().Error())
		return
	}

	addonsProviders := addonsProvidersRes.Payload()

	provider := pkg.LookupAddonProvider(*addonsProviders, "config-provider")

	// The add-on has no region of its own, but the create API wants one the
	// provider and its plan are offered in.
	var plan *models.AddonPlanView
	region := ""
	if provider != nil {
		for _, candidate := range provider.Regions {
			if plan = pkg.FirstPlan(provider, candidate); plan != nil {
				region = candidate
				break
			}
		}
	}
	if plan == nil {
		res.Diagnostics.AddError("no plan available for this add-on", "the add-on provider has no plan offered in one of its regions")
		return
	}

	addonReq := models.WannabeAddonProvision{
		Name:       addonConfigProvider.Name.ValueString(),
		Plan:       plan.ID,
		Region:     region,
		ProviderID: "config-provider",
	}

	createAddonRes := resources.CreateAddon(ctx, r.Client(), r.Organization(), addonReq)
	if createAddonRes.HasError() {
		res.Diagnostics.AddError("failed to create ConfigProvider", createAddonRes.Error().Error())
		return
	}
	createdAddon := createAddonRes.Payload()

	addonConfigProvider.ID = pkg.FromStr(pkg.Deref(createdAddon.RealID))

	// Set the state before updating environment variables
	res.Diagnostics.Append(res.State.Set(ctx, addonConfigProvider)...)
	if res.Diagnostics.HasError() {
		return
	}

	envVars := addonConfigProvider.toEnv(ctx, &res.Diagnostics)
	if res.Diagnostics.HasError() {
		return
	}

	// Always initialize an empty slice, even if there are no environment variables
	envVarsArray := []*models.WannabeEnvVar{}

	// Convert the map to the expected format: []*models.WannabeEnvVar
	for k, v := range envVars {
		envVarsArray = append(envVarsArray, &models.WannabeEnvVar{Name: k, Value: v})
	}

	tflog.Debug(ctx, "Setting environment variables on create", map[string]interface{}{"count": len(envVarsArray)})
	envRes := r.SDK.V4().AddonProviders().ConfigProvider().Addons().Addonid(addonConfigProvider.ID.ValueString()).Env().Replaceconfigurationproviderenv(ctx, envVarsArray)
	if envRes.HasError() {
		res.Diagnostics.AddError("failed to configure application environment", envRes.Error().Error())
		return
	}

	addonConfigProvider.Tags = resources.SyncAddonTags(ctx, r, createdAddon.ID, addonConfigProvider.Tags, resources.NullTags, &res.Diagnostics)

	res.Diagnostics.Append(res.State.Set(ctx, addonConfigProvider)...)
}

// Read resource information
func (r *ResourceConfigProvider) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Debug(ctx, "ConfigProvider READ", map[string]any{"request": req})

	addonConfigProvider := helper.StateFrom[ConfigProvider](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if addonConfigProvider.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	// The env endpoint says nothing about the add-on itself. Without this an
	// import leaves name null, and the required attribute makes the plan fail.
	// The v2 add-on endpoint takes a real ID as readily as an add-on ID, so no
	// lookup is needed here.
	addonRes := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(addonConfigProvider.ID.ValueString()).Getaddonbyorgaandaddonid(ctx)
	if addonRes.IsNotFoundError() {
		resp.State.RemoveResource(ctx)
		return
	}
	if addonRes.HasError() {
		resp.Diagnostics.AddError("failed to get config provider addon", addonRes.Error().Error())
		return
	}

	addonConfigProvider.Name = pkg.FromStr(pkg.Deref(addonRes.Payload().Name))

	addonEnvRes := r.SDK.V4().AddonProviders().ConfigProvider().Addons().Addonid(addonConfigProvider.ID.ValueString()).Env().Listconfigurationproviderenv(ctx)
	if addonEnvRes.HasError() {
		resp.Diagnostics.AddError("failed to get add-on env", addonEnvRes.Error().Error())
		return
	}

	// Convert the environment variables to a map
	envVars := pkg.Reduce(*addonEnvRes.Payload(), map[string]string{}, func(acc map[string]string, envVar models.WannabeEnvVar) map[string]string {
		acc[envVar.Name] = envVar.Value
		return acc
	})

	// Update the environment in the state
	addonConfigProvider.fromEnv(ctx, envVars, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Update the state
	addonConfigProvider.Tags = resources.ReadAddonTags(ctx, r, addonConfigProvider.ID.ValueString(), addonConfigProvider.Tags, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, addonConfigProvider)...)
}

// Update resource
func (r *ResourceConfigProvider) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	plan := helper.PlanFrom[ConfigProvider](ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	state := helper.StateFrom[ConfigProvider](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.ID.ValueString() != state.ID.ValueString() {
		resp.Diagnostics.AddError("configProvider cannot be updated", "mismatched IDs")
		return
	}

	// Only name can be edited
	addonRes := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(plan.ID.ValueString()).Updateaddoninfo(ctx, addons.UpdateaddoninfoBody{
		Name: plan.Name.ValueString(),
	})
	if addonRes.HasError() {
		resp.Diagnostics.AddError("failed to update ConfigProvider", addonRes.Error().Error())
		return
	}
	state.Name = pkg.FromStr(pkg.Deref(addonRes.Payload().Name))

	tflog.Debug(ctx, "Updating environment variables")
	envVars := plan.toEnv(ctx, &resp.Diagnostics)

	// Always initialize an empty slice, even if there are no environment variables
	envVarsArray := []*models.WannabeEnvVar{}

	// Convert the map to the expected format: []*models.WannabeEnvVar
	for k, v := range envVars {
		envVarsArray = append(envVarsArray, &models.WannabeEnvVar{Name: k, Value: v})
	}

	tflog.Debug(ctx, "Environment variables to update", map[string]any{"count": len(envVarsArray)})
	envRes := r.SDK.V4().AddonProviders().ConfigProvider().Addons().Addonid(plan.ID.ValueString()).Env().Replaceconfigurationproviderenv(ctx, envVarsArray)
	if envRes.HasError() {
		resp.Diagnostics.AddError("failed to configure application environment", envRes.Error().Error())
		return
	}

	envVarsFromAPI := pkg.Reduce(*envRes.Payload(), map[string]string{}, func(acc map[string]string, envVar models.WannabeEnvVar) map[string]string {
		acc[envVar.Name] = envVar.Value
		return acc
	})
	m, d := types.MapValueFrom(ctx, types.StringType, envVarsFromAPI)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.Environment = m

	if !plan.Tags.Equal(state.Tags) {
		state.Tags = resources.SyncAddonTags(ctx, r, state.ID.ValueString(), plan.Tags, state.Tags, &resp.Diagnostics)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Delete resource
func (r *ResourceConfigProvider) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	addonConfigProvider := helper.StateFrom[ConfigProvider](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "ConfigProvider DELETE", map[string]any{"configProvider": addonConfigProvider})

	res := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(addonConfigProvider.ID.ValueString()).Deprovisionaddonbyorgaandaddonid(ctx)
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
