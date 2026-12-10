package materiats

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"go.clever-cloud.dev/sdk/models"
)

func configured(name, kind string) Token {
	return Token{
		ID:          types.StringNull(),
		Name:        types.StringValue(name),
		Kind:        types.StringValue(kind),
		Description: types.StringNull(),
		Labels:      types.MapNull(types.StringType),
		Tags:        types.SetNull(types.StringType),
		ExpiresAt:   types.StringNull(),
		CreatedAt:   types.StringNull(),
		Token:       types.StringNull(),
	}
}

func existing(name, kind string) Token {
	token := configured(name, kind)
	token.ID = types.StringValue("tsToken_" + name)
	token.ExpiresAt = types.StringValue("2027-01-10T10:00:00Z")
	token.CreatedAt = types.StringValue("2026-12-10T10:00:00Z")
	token.Token = types.StringValue("secret-" + name)
	return token
}

func labels(kv ...string) types.Map {
	values := map[string]attr.Value{}
	for i := 0; i < len(kv); i += 2 {
		values[kv[i]] = types.StringValue(kv[i+1])
	}
	return types.MapValueMust(types.StringType, values)
}

func TestPlanTokens(t *testing.T) {
	withTags := configured("a", "READ")
	withTags.Tags = types.SetValueMust(types.StringType, []attr.Value{types.StringValue("new")})

	sameInstant := configured("a", "READ")
	sameInstant.ExpiresAt = types.StringValue("2027-01-10T11:00:00+01:00")

	otherInstant := configured("a", "READ")
	otherInstant.ExpiresAt = types.StringValue("2027-02-10T10:00:00Z")

	withLabels := configured("a", "READ")
	withLabels.Labels = labels("env", "prod")

	emptyLabels := configured("a", "READ")
	emptyLabels.Labels = labels()

	tests := []struct {
		name       string
		configured Token
		state      []Token
		kept       bool
	}{
		{"new token", configured("a", "READ"), nil, false},
		{"unchanged", configured("a", "READ"), []Token{existing("a", "READ")}, true},
		{"tags only", withTags, []Token{existing("a", "READ")}, true},
		{"kind changed", configured("a", "WRITE"), []Token{existing("a", "READ")}, false},
		{"labels changed", withLabels, []Token{existing("a", "READ")}, false},
		{"empty labels", emptyLabels, []Token{existing("a", "READ")}, true},
		{"same expiration in another zone", sameInstant, []Token{existing("a", "READ")}, true},
		{"expiration changed", otherInstant, []Token{existing("a", "READ")}, false},
		{"another name", configured("b", "READ"), []Token{existing("a", "READ")}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			planned := planTokens([]Token{test.configured}, test.state)
			if len(planned) != 1 {
				t.Fatalf("expected 1 token, got %d", len(planned))
			}
			token := planned[0]

			if test.kept {
				if token.ID.ValueString() != "tsToken_a" || token.Token.ValueString() != "secret-a" {
					t.Fatalf("expected the token of the state to be kept, got %+v", token)
				}
				if !token.Tags.Equal(test.configured.Tags) {
					t.Fatalf("expected the configured tags, got %s", token.Tags)
				}
				if test.configured.ExpiresAt.IsNull() && token.ExpiresAt.ValueString() != "2027-01-10T10:00:00Z" {
					t.Fatalf("expected the expiration of the state, got %s", token.ExpiresAt)
				}
				if !test.configured.ExpiresAt.IsNull() && !token.ExpiresAt.Equal(test.configured.ExpiresAt) {
					t.Fatalf("expected the configured expiration, got %s", token.ExpiresAt)
				}
				return
			}

			if !token.ID.IsUnknown() || !token.Token.IsUnknown() || !token.CreatedAt.IsUnknown() {
				t.Fatalf("expected a token to create, got %+v", token)
			}
			if test.configured.ExpiresAt.IsNull() != token.ExpiresAt.IsUnknown() {
				t.Fatalf("expected the expiration unknown only when unset, got %s", token.ExpiresAt)
			}
		})
	}
}

func TestPlanTokensKeepsTheConfiguredOrder(t *testing.T) {
	planned := planTokens(
		[]Token{configured("b", "WRITE"), configured("a", "READ")},
		[]Token{existing("a", "READ"), existing("b", "WRITE")},
	)
	if planned[0].ID.ValueString() != "tsToken_b" || planned[1].ID.ValueString() != "tsToken_a" {
		t.Fatalf("expected b then a, got %s then %s", planned[0].ID, planned[1].ID)
	}
}

func TestCheckQuota(t *testing.T) {
	bounds := models.MateriaTsOptionBounds{Min: 100, Max: 1000, Default: 500}
	for value, accepted := range map[int64]bool{99: false, 100: true, 1000: true, 1001: false} {
		if got := checkQuota(value, bounds) == ""; got != accepted {
			t.Errorf("checkQuota(%d) accepted=%v, expected %v", value, got, accepted)
		}
	}
}

func TestFromAPIKeepsUnsetLabelsAndTags(t *testing.T) {
	token := fromAPI(configured("a", "READ"), models.MateriaTsToken{
		ID:     "tsToken_a",
		Kind:   models.MateriaTsTokenKindREAD,
		Labels: map[string]string{},
		Tags:   []string{},
		Token:  "secret",
	})
	if !token.Labels.IsNull() || !token.Tags.IsNull() {
		t.Fatalf("expected unset labels and tags to stay null, got %s and %s", token.Labels, token.Tags)
	}
	if !token.ExpiresAt.IsNull() {
		t.Fatalf("expected no expiration, got %s", token.ExpiresAt)
	}
}
