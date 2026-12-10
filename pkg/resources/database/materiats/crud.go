package materiats

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
	"go.clever-cloud.com/terraform-provider/pkg/resources"
	"go.clever-cloud.dev/sdk/models"
	"go.clever-cloud.dev/sdk/services/addons"
	"go.clever-cloud.dev/sdk/services/materia_timeseries"
)

// Create a new resource
func (r *ResourceMateriaTS) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// remove when going to beta public
	resp.Diagnostics.AddWarning(
		"Did you request product activation ?",
		"this product is not yet public and you need a support ticket to enable it on your organisation",
	)

	// remove when GA
	resp.Diagnostics.AddWarning(
		"Materia TS product support is in beta",
		"It can break at any time, use it at your own risks",
	)

	ts := helper.PlanFrom[MateriaTS](ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	addonsProvidersRes := pkg.AddonProviders(ctx, r.Client())
	if addonsProvidersRes.HasError() {
		resp.Diagnostics.AddError("failed to get addon providers", addonsProvidersRes.Error().Error())
		return
	}

	provider := pkg.LookupAddonProvider(*addonsProvidersRes.Payload(), providerID)
	plan := pkg.FirstPlan(provider)
	if plan == nil {
		resp.Diagnostics.AddError("Materia TS is not available", "the add-on catalogue has no Materia TS plan for this account")
		return
	}

	options := map[string]string{}
	if !ts.MaxActiveSeries.IsNull() && !ts.MaxActiveSeries.IsUnknown() {
		options["maxActiveSeries"] = strconv.FormatInt(ts.MaxActiveSeries.ValueInt64(), 10)
	}
	if !ts.MaxPointsPerDay.IsNull() && !ts.MaxPointsPerDay.IsUnknown() {
		options["maxPointsPerDay"] = strconv.FormatInt(ts.MaxPointsPerDay.ValueInt64(), 10)
	}

	addonReq := models.WannabeAddonProvision{
		Name:       ts.Name.ValueString(),
		Plan:       plan.ID,
		ProviderID: providerID,
		Region:     ts.Region.ValueString(),
		Options:    options,
	}

	res := resources.CreateAddon(ctx, r.Client(), r.Organization(), addonReq)
	if res.HasError() {
		resp.Diagnostics.AddError("failed to create addon", res.Error().Error())
		return
	}

	configured := ts.Tokens
	ts.ID = pkg.FromStr(pkg.Deref(res.Payload().RealID))
	ts.CreationDate = pkg.FromI(pkg.Deref(res.Payload().CreationDate))
	ts.Tokens = []Token{}

	resp.Diagnostics.Append(resp.State.Set(ctx, ts)...)

	period := ts.TokenRenewalPeriod
	r.readAddon(ctx, &ts, &resp.Diagnostics)

	// the period is not a creation option: it is changed once the add-on exists
	if known(period) && !period.Equal(ts.TokenRenewalPeriod) && !resp.Diagnostics.HasError() {
		current := ts
		ts.TokenRenewalPeriod = period
		r.patchAddon(ctx, &ts, current, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			ts.TokenRenewalPeriod = current.TokenRenewalPeriod
		}
	}

	ops := r.tokens(ts.ID.ValueString())
	for _, token := range configured {
		created, ok := ops.create(ctx, token, &resp.Diagnostics)
		if !ok {
			break
		}
		ts.Tokens = append(ts.Tokens, created)
	}

	ts.Tags = resources.SyncAddonTags(ctx, r, res.Payload().ID, ts.Tags, resources.NullTags, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, ts)...)
}

// Read resource information
func (r *ResourceMateriaTS) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	ts := helper.StateFrom[MateriaTS](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if ts.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	tsRes := materia_timeseries.GetMateriaTs(ctx, r.Client(), pkg.Tracer, r.Organization(), ts.ID.ValueString())
	if tsRes.IsNotFoundError() {
		// unknown, or being deleted
		resp.State.RemoveResource(ctx)
		return
	}
	if tsRes.HasError() {
		resp.Diagnostics.AddError("failed to get Materia TS", tsRes.Error().Error())
		return
	}
	fromTS(&ts, *tsRes.Payload())

	// The Materia TS payload carries neither name nor region: they live on the add-on
	addonRes := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(ts.ID.ValueString()).GetAddon(ctx)
	if addonRes.IsNotFoundError() {
		resp.State.RemoveResource(ctx)
		return
	}
	if addonRes.HasError() {
		resp.Diagnostics.AddError("failed to get Materia TS addon", addonRes.Error().Error())
		return
	}
	addon := addonRes.Payload()
	ts.Name = pkg.FromStr(pkg.Deref(addon.Name))
	ts.Region = pkg.FromStr(addon.Region)
	ts.CreationDate = pkg.FromI(pkg.Deref(addon.CreationDate))

	r.readEnvironment(ctx, &ts, &resp.Diagnostics)

	// a token gone (revoked, expired) leaves the state, the next apply creates it again
	ops := r.tokens(ts.ID.ValueString())
	tokens := []Token{}
	for _, token := range ts.Tokens {
		refreshed, exists := ops.read(ctx, token, &resp.Diagnostics)
		if exists {
			tokens = append(tokens, refreshed)
		}
	}
	ts.Tokens = tokens

	ts.Tags = resources.ReadAddonTags(ctx, r, ts.ID.ValueString(), ts.Tags, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, ts)...)
}

// Update resource
func (r *ResourceMateriaTS) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	plan := helper.PlanFrom[MateriaTS](ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	state := helper.StateFrom[MateriaTS](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if !plan.Name.Equal(state.Name) {
		addonRes := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(state.ID.ValueString()).UpdateAddon(ctx, addons.UpdateAddonBody{
			Name: plan.Name.ValueString(),
		})
		if addonRes.HasError() {
			resp.Diagnostics.AddError("failed to update Materia TS", addonRes.Error().Error())
			return
		}
		state.Name = pkg.FromStr(pkg.Deref(addonRes.Payload().Name))
	}

	current := state
	state.MaxActiveSeries = plan.MaxActiveSeries
	state.MaxPointsPerDay = plan.MaxPointsPerDay
	state.TokenRenewalPeriod = plan.TokenRenewalPeriod
	r.patchAddon(ctx, &state, current, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, current)...)
		return
	}

	state.Tokens = r.updateTokens(ctx, state.ID.ValueString(), plan.Tokens, state.Tokens, &resp.Diagnostics)

	if !plan.Tags.Equal(state.Tags) {
		state.Tags = resources.SyncAddonTags(ctx, r, state.ID.ValueString(), plan.Tags, state.Tags, &resp.Diagnostics)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// updateTokens revokes the tokens planned away or replaced, then creates the
// new ones: the revocations free room under the add-on's token limit. It
// returns the tokens that exist once done, those that failed left out
func (r *ResourceMateriaTS) updateTokens(ctx context.Context, id string, planned, current []Token, diags *diag.Diagnostics) []Token {
	ops := r.tokens(id)

	kept := map[string]bool{}
	for _, token := range planned {
		if !token.ID.IsUnknown() {
			kept[token.ID.ValueString()] = true
		}
	}
	byID := map[string]Token{}
	for _, token := range current {
		byID[token.ID.ValueString()] = token
		if !kept[token.ID.ValueString()] {
			ops.revoke(ctx, token, diags)
		}
	}

	tokens := []Token{}
	for _, token := range planned {
		if token.ID.IsUnknown() {
			if diags.HasError() {
				continue
			}
			if created, ok := ops.create(ctx, token, diags); ok {
				tokens = append(tokens, created)
			}
			continue
		}

		existing := byID[token.ID.ValueString()]
		if !sameTags(token.Tags, existing.Tags) {
			if updated, ok := ops.setTags(ctx, token, diags); ok {
				tokens = append(tokens, updated)
				continue
			}
		} else {
			existing.Tags = token.Tags
		}
		tokens = append(tokens, existing)
	}
	return tokens
}

// Delete resource
func (r *ResourceMateriaTS) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ts := helper.StateFrom[MateriaTS](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Debug(ctx, "MateriaTS DELETE", map[string]any{"id": ts.ID.ValueString()})

	// its tokens go with it
	res := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(ts.ID.ValueString()).DeleteAddon(ctx)
	if res.HasError() && !res.IsNotFoundError() {
		resp.Diagnostics.AddError("failed to delete addon", res.Error().Error())
		return
	}

	resp.State.RemoveResource(ctx)
}

func (r *ResourceMateriaTS) tokens(id string) tokens {
	return tokens{client: r.Client(), owner: r.Organization(), id: id}
}

// readAddon fills what the creation does not answer: the quotas, the renewal
// period and the connection variables
func (r *ResourceMateriaTS) readAddon(ctx context.Context, ts *MateriaTS, diags *diag.Diagnostics) {
	res := materia_timeseries.GetMateriaTs(ctx, r.Client(), pkg.Tracer, r.Organization(), ts.ID.ValueString())
	if res.HasError() {
		diags.AddError("failed to get Materia TS", res.Error().Error())
		return
	}
	fromTS(ts, *res.Payload())
	r.readEnvironment(ctx, ts, diags)
}

// patchAddon applies the quotas and the renewal period of ts that differ from
// current, and reads the add-on back
func (r *ResourceMateriaTS) patchAddon(ctx context.Context, ts *MateriaTS, current MateriaTS, diags *diag.Diagnostics) {
	patch := models.JsonPatch{}
	replace := func(path string, value any) {
		patch = append(patch, models.JsonPatchOperation{Op: models.JsonPatchOpReplace, Path: path, Value: &value})
	}
	if known(ts.MaxActiveSeries) && !ts.MaxActiveSeries.Equal(current.MaxActiveSeries) {
		replace("/maxActiveSeries", ts.MaxActiveSeries.ValueInt64())
	}
	if known(ts.MaxPointsPerDay) && !ts.MaxPointsPerDay.Equal(current.MaxPointsPerDay) {
		replace("/maxPointsPerDay", ts.MaxPointsPerDay.ValueInt64())
	}
	if known(ts.TokenRenewalPeriod) && !ts.TokenRenewalPeriod.Equal(current.TokenRenewalPeriod) {
		replace("/tokenRenewalPeriod", ts.TokenRenewalPeriod.ValueString())
	}
	if len(patch) == 0 {
		return
	}

	res := materia_timeseries.UpdateMateriaTs(ctx, r.Client(), pkg.Tracer, r.Organization(), ts.ID.ValueString(), &patch)
	if res.HasError() {
		diags.AddError("failed to update Materia TS", res.Error().Error())
		return
	}
	var updated models.TS
	if err := res.Payload().Decode(&updated); err != nil {
		diags.AddError("failed to read the updated Materia TS", err.Error())
		return
	}
	fromTS(ts, updated)
}

func (r *ResourceMateriaTS) readEnvironment(ctx context.Context, ts *MateriaTS, diags *diag.Diagnostics) {
	envRes := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(ts.ID.ValueString()).Env().GetAddonEnvironment(ctx)
	if envRes.HasError() {
		diags.AddError("failed to get Materia TS connection infos", envRes.Error().Error())
		return
	}

	env := map[string]string{}
	for _, v := range *envRes.Payload() {
		env[v.Name] = v.Value
	}
	ts.Host = pkg.FromStr(env["TS_HOST"])
	ts.URL = pkg.FromStr(env["TS_URL"])
	ts.ReadToken = pkg.FromStr(env["TS_READ_TOKEN"])
	ts.WriteToken = pkg.FromStr(env["TS_WRITE_TOKEN"])
}

func fromTS(ts *MateriaTS, api models.TS) {
	ts.MaxActiveSeries = pkg.FromI(api.MaxActiveSeries)
	ts.MaxPointsPerDay = pkg.FromI(api.MaxPointsPerDay)
	ts.TokenRenewalPeriod = pkg.FromStr(api.TokenRenewalPeriod)
}

func known[T interface {
	IsNull() bool
	IsUnknown() bool
}](v T) bool {
	return !v.IsNull() && !v.IsUnknown()
}
