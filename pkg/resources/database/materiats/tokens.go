package materiats

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.dev/client"
	"go.clever-cloud.dev/sdk/models"
	"go.clever-cloud.dev/sdk/services/materia_timeseries"
)

// tokens runs the token operations of one add-on
type tokens struct {
	client *client.Client
	owner  string
	id     string
}

func (t tokens) create(ctx context.Context, token Token, diags *diag.Diagnostics) (Token, bool) {
	body := &models.CreateMateriaTsToken{
		Kind:        models.MateriaTsTokenKind(token.Kind.ValueString()),
		Name:        token.Name.ValueStringPointer(),
		Description: token.Description.ValueStringPointer(),
		Labels:      pkg.Deref(stringMap(ctx, token.Labels, diags)),
		Tags:        stringSet(ctx, token.Tags, diags),
	}
	if !token.ExpiresAt.IsNull() && !token.ExpiresAt.IsUnknown() {
		expiresAt, err := time.Parse(time.RFC3339, token.ExpiresAt.ValueString())
		if err != nil {
			diags.AddError("invalid token expiration", fmt.Sprintf("token %q: expires_at must be an RFC 3339 date: %s", token.Name.ValueString(), err))
			return token, false
		}
		body.ExpiresAt = &expiresAt
	}
	if diags.HasError() {
		return token, false
	}

	res := materia_timeseries.CreateMateriaTsToken(ctx, t.client, pkg.Tracer, t.owner, t.id, body)
	if res.HasError() {
		diags.AddError(fmt.Sprintf("failed to create the Materia TS token %q", token.Name.ValueString()), res.Error().Error())
		return token, false
	}
	return fromAPI(token, *res.Payload()), true
}

// read refreshes a token, false when it is gone: unknown, revoked or expired
func (t tokens) read(ctx context.Context, token Token, diags *diag.Diagnostics) (Token, bool) {
	res := materia_timeseries.GetMateriaTsToken(ctx, t.client, pkg.Tracer, t.owner, t.id, token.ID.ValueString())
	if res.IsNotFoundError() {
		return token, false
	}
	if res.HasError() {
		diags.AddError(fmt.Sprintf("failed to read the Materia TS token %q", token.Name.ValueString()), res.Error().Error())
		return token, true
	}
	payload := res.Payload()
	if payload.Status != models.MateriaTsTokenStatusACTIVE {
		return token, false
	}
	return fromAPI(token, *payload), true
}

func (t tokens) revoke(ctx context.Context, token Token, diags *diag.Diagnostics) {
	res := materia_timeseries.RevokeMateriaTsToken(ctx, t.client, pkg.Tracer, t.owner, t.id, token.ID.ValueString())
	if res.HasError() && !res.IsNotFoundError() {
		diags.AddError(fmt.Sprintf("failed to revoke the Materia TS token %q", token.Name.ValueString()), res.Error().Error())
	}
}

func (t tokens) setTags(ctx context.Context, token Token, diags *diag.Diagnostics) (Token, bool) {
	tags := stringSet(ctx, token.Tags, diags)
	if tags == nil {
		tags = []string{}
	}
	var value any = tags
	patch := models.JsonPatch{{Op: models.JsonPatchOpReplace, Path: "/tags", Value: &value}}

	res := materia_timeseries.UpdateMateriaTsTokenTags(ctx, t.client, pkg.Tracer, t.owner, t.id, token.ID.ValueString(), &patch)
	if res.HasError() {
		diags.AddError(fmt.Sprintf("failed to change the tags of the Materia TS token %q", token.Name.ValueString()), res.Error().Error())
		return token, false
	}
	return fromAPI(token, *res.Payload()), true
}

// fromAPI fills the token from the API, keeping the values as the
// configuration writes them when they mean the same
func fromAPI(token Token, api models.MateriaTsToken) Token {
	token.ID = types.StringValue(api.ID)
	token.Kind = types.StringValue(string(api.Kind))
	token.Description = pkg.FromStrPtr(api.Description)
	token.Token = types.StringValue(api.Token)
	token.CreatedAt = fromTime(api.CreatedAt)

	expiresAt := fromTime(api.ExpiresAt)
	if token.ExpiresAt.IsNull() || token.ExpiresAt.IsUnknown() || !sameInstant(token.ExpiresAt.ValueString(), expiresAt.ValueString()) {
		token.ExpiresAt = expiresAt
	}

	// no labels or tags in the API leaves an unset attribute unset
	if len(api.Labels) > 0 || !token.Labels.IsNull() {
		labels := map[string]attr.Value{}
		for name, value := range api.Labels {
			labels[name] = types.StringValue(value)
		}
		token.Labels = types.MapValueMust(types.StringType, labels)
	}
	if len(api.Tags) > 0 || !token.Tags.IsNull() {
		tags := make([]attr.Value, 0, len(api.Tags))
		for _, tag := range api.Tags {
			tags = append(tags, types.StringValue(tag))
		}
		token.Tags = types.SetValueMust(types.StringType, tags)
	}
	return token
}

func fromTime(t *time.Time) types.String {
	if t == nil {
		return types.StringNull()
	}
	return types.StringValue(t.UTC().Format(time.RFC3339))
}

func stringMap(ctx context.Context, m types.Map, diags *diag.Diagnostics) *map[string]string {
	if m.IsNull() || m.IsUnknown() {
		return nil
	}
	values := map[string]string{}
	diags.Append(m.ElementsAs(ctx, &values, false)...)
	return &values
}

func stringSet(ctx context.Context, s types.Set, diags *diag.Diagnostics) []string {
	if s.IsNull() || s.IsUnknown() {
		return nil
	}
	values := []string{}
	diags.Append(s.ElementsAs(ctx, &values, false)...)
	return values
}
