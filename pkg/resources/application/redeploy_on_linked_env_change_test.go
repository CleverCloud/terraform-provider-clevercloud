package application_test

import (
	"context"
	"fmt"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
	"go.clever-cloud.com/terraform-provider/pkg/tests"
	"go.clever-cloud.dev/client"
	"go.clever-cloud.dev/sdk/models"
)

// TestAccApplication_redeployOnLinkedEnvChange checks the setting on an
// application: enabled by default, turned off, then back to the default when
// removed from the configuration. Each step checks the state and the API.
func TestAccApplication_redeployOnLinkedEnvChange(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	cc := client.New(client.WithAutoOauthConfig())
	rName := acctest.RandomWithPrefix("tf-test-redeploy")
	fullName := fmt.Sprintf("clevercloud_nodejs.%s", rName)

	providerBlock := helper.NewProvider("clevercloud").SetOrganisation(tests.ORGANISATION)
	appBlock := helper.NewRessource(
		"clevercloud_nodejs",
		rName,
		helper.SetKeyValues(map[string]any{
			"name":               rName,
			"region":             "par",
			"min_instance_count": 1,
			"max_instance_count": 1,
			"smallest_flavor":    "XS",
			"biggest_flavor":     "XS",
		}),
	)

	fetchApp := func(ctx context.Context, id string) (*models.ApplicationView, error) {
		res := pkg.SDK(cc).V2().Organisations().ID(tests.ORGANISATION).Applications().Appid(id).GetApplication(ctx)
		if res.HasError() {
			return nil, res.Error()
		}
		return res.Payload(), nil
	}
	expect := func(want bool) []statecheck.StateCheck {
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue(fullName, tfjsonpath.New("redeploy_on_linked_env_change"), knownvalue.Bool(want)),
			tests.NewCheckRemoteResource(fullName, fetchApp, func(ctx context.Context, id string, state *tfjson.State, app *models.ApplicationView) error {
				if app.RedeployOnLinkedEnvChange != want {
					return tests.AssertError("invalid redeployOnLinkedEnvChange", app.RedeployOnLinkedEnvChange, want)
				}
				return nil
			}),
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProtoV6Provider,
		PreCheck:                 tests.ExpectOrganisation(t),
		CheckDestroy:             tests.CheckDestroy(ctx),
		Steps: []resource.TestStep{{
			// Not set: the platform default, redeploy
			Config:            providerBlock.Append(appBlock).String(),
			ConfigStateChecks: expect(true),
		}, {
			Config:            providerBlock.Append(appBlock.SetOneValue("redeploy_on_linked_env_change", false)).String(),
			ConfigStateChecks: expect(false),
		}, {
			// Removed from the configuration: back to the default
			Config:            providerBlock.Append(appBlock.UnsetOneValue("redeploy_on_linked_env_change")).String(),
			ConfigStateChecks: expect(true),
		}},
	})
}
