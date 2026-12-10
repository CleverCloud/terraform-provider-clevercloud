package materiats_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
	"go.clever-cloud.com/terraform-provider/pkg/tests"
)

func TestAccMateriaTS_basic(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	rName := acctest.RandomWithPrefix("tf-test-ts")
	fullName := fmt.Sprintf("clevercloud_materia_timeseries.%s", rName)
	providerBlock := helper.NewProvider("clevercloud").SetOrganisation(tests.ORGANISATION)

	reader := map[string]any{"name": "reader", "kind": "READ", "labels": map[string]any{"env": "test"}}
	writer := map[string]any{"name": "writer", "kind": "WRITE", "description": "acceptance test", "tags": []string{"first"}}
	writerRetagged := map[string]any{"name": "writer", "kind": "WRITE", "description": "acceptance test", "tags": []string{"second"}}

	config := func(name string, maxActiveSeries int, tokens ...map[string]any) string {
		blocks := []helper.Block{}
		for _, token := range tokens {
			blocks = append(blocks, helper.NewBlock(token, nil))
		}
		ts := helper.NewRessource("clevercloud_materia_timeseries", rName, helper.SetKeyValues(map[string]any{
			"name":              name,
			"max_active_series": maxActiveSeries,
		})).AddNestedBlocks("token", blocks)
		return providerBlock.Append(ts).String()
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProtoV6Provider,
		PreCheck:                 tests.ExpectOrganisation(t),
		CheckDestroy:             tests.CheckDestroy(ctx),
		Steps: []resource.TestStep{{
			// out of the bounds GET /materiats/quotas publishes: refused at plan time
			Config:      config(rName, 1, reader),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(`quota out of bounds`),
		}, {
			Config: config(rName, 20000, reader),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("id"), knownvalue.StringRegexp(regexp.MustCompile(`^ts_.*`))),
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("max_active_series"), knownvalue.Int64Exact(20000)),
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("max_points_per_day"), knownvalue.NotNull()),
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("token_renewal_period"), knownvalue.NotNull()),
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("host"), knownvalue.NotNull()),
				statecheck.ExpectSensitiveValue(fullName, tfjsonpath.New("read_token")),
				statecheck.ExpectSensitiveValue(fullName, tfjsonpath.New("write_token")),
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("token").AtSliceIndex(0).AtMapKey("id"), knownvalue.StringRegexp(regexp.MustCompile(`^tsToken_.*`))),
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("token").AtSliceIndex(0).AtMapKey("expires_at"), knownvalue.NotNull()),
				statecheck.ExpectSensitiveValue(fullName, tfjsonpath.New("token").AtSliceIndex(0).AtMapKey("token")),
			},
		}, {
			// a new name and quota, a token added: the reader stays as it is
			Config: config(rName+"-edit", 30000, reader, writer),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(fullName, plancheck.ResourceActionUpdate),
					plancheck.ExpectKnownValue(fullName, tfjsonpath.New("token").AtSliceIndex(0).AtMapKey("id"), knownvalue.StringRegexp(regexp.MustCompile(`^tsToken_.*`))),
				},
			},
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("name"), knownvalue.StringExact(rName+"-edit")),
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("max_active_series"), knownvalue.Int64Exact(30000)),
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("token").AtSliceIndex(1).AtMapKey("tags"), knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact("first")})),
			},
		}, {
			// tags change in place
			Config: config(rName+"-edit", 30000, reader, writerRetagged),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectKnownValue(fullName, tfjsonpath.New("token").AtSliceIndex(1).AtMapKey("id"), knownvalue.StringRegexp(regexp.MustCompile(`^tsToken_.*`))),
				},
			},
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("token").AtSliceIndex(1).AtMapKey("tags"), knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact("second")})),
			},
		}, {
			// the reader removed is revoked
			Config: config(rName+"-edit", 30000, writerRetagged),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("token"), knownvalue.ListSizeExact(1)),
				statecheck.ExpectKnownValue(fullName, tfjsonpath.New("token").AtSliceIndex(0).AtMapKey("name"), knownvalue.StringExact("writer")),
			},
		}},
	})
}

func TestMateriaTS_duplicateTokenNames(t *testing.T) {
	providerBlock := helper.NewProvider("clevercloud").SetOrganisation("orga_00000000-0000-0000-0000-000000000000")
	ts := helper.NewRessource("clevercloud_materia_timeseries", "dup", helper.SetKeyValues(map[string]any{"name": "dup"})).
		AddNestedBlocks("token", []helper.Block{
			helper.NewBlock(map[string]any{"name": "same", "kind": "READ"}, nil),
			helper.NewBlock(map[string]any{"name": "same", "kind": "WRITE"}, nil),
		})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: tests.ProtoV6Provider,
		Steps: []resource.TestStep{{
			Config:      providerBlock.Append(ts).String(),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(`duplicate token name`),
		}},
	})
}
