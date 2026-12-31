package application

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"go.clever-cloud.dev/sdk/app"
)

func TestDependenciesNeedRestart(t *testing.T) {
	deps := func(ids ...string) types.Set {
		values := make([]attr.Value, 0, len(ids))
		for _, id := range ids {
			values = append(values, types.StringValue(id))
		}
		return types.SetValueMust(types.StringType, values)
	}
	null := types.SetNull(types.StringType)

	tests := []struct {
		name     string
		plan     types.Set
		state    types.Set
		redeploy types.Bool
		want     bool
	}{
		{name: "unchanged", plan: deps("app_1", "postgresql_1"), state: deps("postgresql_1", "app_1"), want: false},
		{name: "linked", plan: deps("app_1", "postgresql_1"), state: deps("app_1"), want: true},
		{name: "unlinked", plan: deps(), state: deps("app_1"), want: true},
		{name: "replaced", plan: deps("postgresql_2"), state: deps("postgresql_1"), want: true},
		{name: "first dependency", plan: deps("app_1"), state: null, want: true},
		{name: "empty over none", plan: deps(), state: null, want: false},
		{name: "not managed", plan: null, state: deps("app_1"), want: false},
		{name: "unknown", plan: types.SetUnknown(types.StringType), state: deps("app_1"), want: false},
		// redeploy_on_linked_env_change is about the environment of a dependency changing
		{name: "redeploy on linked env change disabled", plan: deps("app_1"), state: deps(), redeploy: types.BoolValue(false), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := &Runtime{Dependencies: tt.plan, RedeployOnLinkedEnvChange: tt.redeploy}
			state := &Runtime{Dependencies: tt.state}

			if got := dependenciesNeedRestart(plan, state); got != tt.want {
				t.Errorf("dependenciesNeedRestart() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEnvKeysDiffer(t *testing.T) {
	keys := []string{app.CC_RUST_FEATURES}

	tests := []struct {
		name     string
		planEnv  map[string]string
		stateEnv map[string]string
		want     bool
	}{
		{
			name:     "unchanged",
			planEnv:  map[string]string{app.CC_RUST_FEATURES: "tls", "OTHER": "a"},
			stateEnv: map[string]string{app.CC_RUST_FEATURES: "tls", "OTHER": "b"},
			want:     false,
		},
		{
			name:     "absent on both sides",
			planEnv:  map[string]string{"OTHER": "a"},
			stateEnv: map[string]string{},
			want:     false,
		},
		{
			name:     "changed",
			planEnv:  map[string]string{app.CC_RUST_FEATURES: "tls,json"},
			stateEnv: map[string]string{app.CC_RUST_FEATURES: "tls"},
			want:     true,
		},
		{
			name:     "added",
			planEnv:  map[string]string{app.CC_RUST_FEATURES: "tls"},
			stateEnv: map[string]string{},
			want:     true,
		},
		{
			name:     "removed",
			planEnv:  map[string]string{},
			stateEnv: map[string]string{app.CC_RUST_FEATURES: "tls"},
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := envKeysDiffer(tt.planEnv, tt.stateEnv, keys); got != tt.want {
				t.Errorf("envKeysDiffer() = %v, want %v", got, tt.want)
			}
		})
	}
}
