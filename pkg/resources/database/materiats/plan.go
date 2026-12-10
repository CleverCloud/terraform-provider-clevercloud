package materiats

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
	"go.clever-cloud.dev/sdk/models"
	"go.clever-cloud.dev/sdk/services/materia_timeseries"
)

// ValidateConfig refuses two tokens of the same name: the name is what ties a
// token block to the token it created
func (r *ResourceMateriaTS) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var tokens []Token
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("token"), &tokens)...)
	if resp.Diagnostics.HasError() {
		return
	}

	seen := map[string]bool{}
	for i, token := range tokens {
		if token.Name.IsNull() || token.Name.IsUnknown() {
			continue
		}
		name := token.Name.ValueString()
		if seen[name] {
			resp.Diagnostics.AddAttributeError(
				path.Root("token").AtListIndex(i).AtName("name"),
				"duplicate token name",
				fmt.Sprintf("another token is already named %q, each token needs its own name", name),
			)
		}
		seen[name] = true
	}
}

// ModifyPlan checks the quotas against the bounds the API publishes, and keeps
// the tokens that do not change
func (r *ResourceMateriaTS) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	plan := helper.PlanFrom[MateriaTS](ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	r.checkQuotas(ctx, plan, resp)

	var configured []Token
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("token"), &configured)...)
	var state []Token
	if !req.State.Raw.IsNull() {
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("token"), &state)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	tokens := planTokens(configured, state)
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("token"), tokens)...)
}

// checkQuotas refuses a quota out of the bounds of GET /materiats/quotas,
// before the API does it in the middle of an apply
func (r *ResourceMateriaTS) checkQuotas(ctx context.Context, plan MateriaTS, resp *resource.ModifyPlanResponse) {
	quotas := []struct {
		attribute string
		value     types.Int64
		bounds    func(models.MateriaTsQuotaBounds) models.MateriaTsOptionBounds
	}{
		{"max_active_series", plan.MaxActiveSeries, func(b models.MateriaTsQuotaBounds) models.MateriaTsOptionBounds { return b.MaxActiveSeries }},
		{"max_points_per_day", plan.MaxPointsPerDay, func(b models.MateriaTsQuotaBounds) models.MateriaTsOptionBounds { return b.MaxPointsPerDay }},
	}

	var bounds *models.MateriaTsQuotaBounds
	for _, quota := range quotas {
		if quota.value.IsNull() || quota.value.IsUnknown() {
			continue
		}
		if r.Provider == nil {
			// the provider is not configured yet, the API checks it at apply time
			return
		}
		if bounds == nil {
			res := materia_timeseries.GetMateriaTsQuotaBounds(ctx, r.Client(), pkg.Tracer)
			if res.HasError() {
				resp.Diagnostics.AddWarning("cannot check the Materia TS quotas", res.Error().Error())
				return
			}
			bounds = res.Payload()
		}

		if err := checkQuota(quota.value.ValueInt64(), quota.bounds(*bounds)); err != "" {
			resp.Diagnostics.AddAttributeError(path.Root(quota.attribute), "quota out of bounds", err)
		}
	}
}

func checkQuota(value int64, bounds models.MateriaTsOptionBounds) string {
	if value < int64(bounds.Min) || value > int64(bounds.Max) {
		return fmt.Sprintf("%d is not accepted, it must be between %d and %d (default %d)", value, bounds.Min, bounds.Max, bounds.Default)
	}
	return ""
}

// planTokens plans the tokens of the configuration. A token of the state of the
// same name, whose kind, description, labels and expiration are unchanged, stays
// as it is, only its tags can change. Any other token gets created, its computed
// attributes unknown until then
func planTokens(configured, state []Token) []Token {
	byName := map[string]Token{}
	for _, token := range state {
		byName[token.Name.ValueString()] = token
	}

	planned := make([]Token, 0, len(configured))
	for _, token := range configured {
		current, found := byName[token.Name.ValueString()]
		if found && sameToken(token, current) {
			token.ID = current.ID
			token.CreatedAt = current.CreatedAt
			token.Token = current.Token
			if token.ExpiresAt.IsNull() {
				// a configured value is kept as written, Terraform refuses another one
				token.ExpiresAt = current.ExpiresAt
			}
			planned = append(planned, token)
			continue
		}

		token.ID = types.StringUnknown()
		token.CreatedAt = types.StringUnknown()
		token.Token = types.StringUnknown()
		if token.ExpiresAt.IsNull() {
			token.ExpiresAt = types.StringUnknown()
		}
		planned = append(planned, token)
	}
	return planned
}

// sameToken tells whether the configured token is the one of the state: the
// attributes set at creation are the same
func sameToken(configured, current Token) bool {
	if current.ID.IsNull() || current.ID.IsUnknown() {
		return false
	}
	if !configured.Kind.Equal(current.Kind) ||
		!configured.Description.Equal(current.Description) ||
		!sameLabels(configured.Labels, current.Labels) {
		return false
	}
	if configured.ExpiresAt.IsUnknown() {
		return false
	}
	if configured.ExpiresAt.IsNull() {
		return true
	}
	return sameInstant(configured.ExpiresAt.ValueString(), current.ExpiresAt.ValueString())
}

// sameLabels takes no labels and an empty map as the same filters
func sameLabels(a, b types.Map) bool {
	if len(a.Elements()) == 0 && len(b.Elements()) == 0 {
		return !a.IsUnknown() && !b.IsUnknown()
	}
	return a.Equal(b)
}

// sameTags takes no tags and an empty set as the same
func sameTags(a, b types.Set) bool {
	if len(a.Elements()) == 0 && len(b.Elements()) == 0 {
		return true
	}
	return a.Equal(b)
}

func sameInstant(a, b string) bool {
	ta, errA := time.Parse(time.RFC3339, a)
	tb, errB := time.Parse(time.RFC3339, b)
	if errA != nil || errB != nil {
		return a == b
	}
	return ta.Equal(tb)
}
