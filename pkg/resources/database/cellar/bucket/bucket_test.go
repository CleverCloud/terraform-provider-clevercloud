package bucket_test

import (
	_ "embed"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
	"go.clever-cloud.com/terraform-provider/pkg/tests"
	"go.clever-cloud.dev/client"
)

func TestAccCellarBucket_basic(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	callarName := acctest.RandomWithPrefix("tf-test-cellar")
	rName := acctest.RandomWithPrefix("my-bucket")
	fullName := "clevercloud_cellar_bucket." + rName
	providerBlock := helper.NewProvider("clevercloud").SetOrganisation(tests.ORGANISATION)

	cellarBlock := helper.NewRessource(
		"clevercloud_cellar",
		"cellar1",
		helper.SetKeyValues(map[string]any{
			"name": callarName,
		}),
	)

	cellarBucketBlock := helper.NewRessource(
		"clevercloud_cellar_bucket",
		rName,
		helper.SetKeyValues(map[string]any{
			"id":        rName,
			"cellar_id": "${clevercloud_cellar.cellar1.id}",
		}))

	resource.Test(t, resource.TestCase{
		PreCheck:                 tests.ExpectOrganisation(t),
		ProtoV6ProviderFactories: tests.ProtoV6Provider,
		Steps: []resource.TestStep{{
			ResourceName:      fullName,
			Config:            providerBlock.Append(cellarBlock, cellarBucketBlock).String(),
			ConfigStateChecks: []statecheck.StateCheck{
				// TODO
			},
		}},
		CheckDestroy: tests.CheckDestroy(ctx),
	})
}

// TestAccCellarBucket_deleteNonEmpty tests the scenarios described in issues #295
// and #514, where a bucket holding objects, at its root or under a prefix,
// cannot be deleted
func TestAccCellarBucket_deleteNonEmpty(t *testing.T) {
	t.Parallel()
	cc := client.New(client.WithAutoOauthConfig())
	ctx := t.Context()
	callarName := acctest.RandomWithPrefix("tf-test-cellar")
	rName := acctest.RandomWithPrefix("tf-test-bucket")
	fullName := "clevercloud_cellar_bucket." + rName
	providerBlock := helper.NewProvider("clevercloud").SetOrganisation(tests.ORGANISATION)

	cellarBlock := helper.NewRessource(
		"clevercloud_cellar",
		"cellar_nonempty",
		helper.SetKeyValues(map[string]any{"name": callarName}),
	)

	cellarBucketBlock := helper.NewRessource(
		"clevercloud_cellar_bucket",
		rName,
		helper.SetKeyValues(map[string]any{
			"id":        rName,
			"cellar_id": "${clevercloud_cellar.cellar_nonempty.id}",
		}))

	resource.Test(t, resource.TestCase{
		PreCheck:                 tests.ExpectOrganisation(t),
		ProtoV6ProviderFactories: tests.ProtoV6Provider,
		Steps: []resource.TestStep{{
			ResourceName: fullName,
			Config:       providerBlock.Append(cellarBlock, cellarBucketBlock).String(),
			Check: func(state *terraform.State) error {
				resourceState, ok := state.RootModule().Resources[fullName]
				if !ok {
					return fmt.Errorf("resource %s not found in state", fullName)
				}

				cellarID := resourceState.Primary.Attributes["cellar_id"]
				bucketName := resourceState.Primary.Attributes["id"]

				objectContent := "This is test content to make the bucket non-empty"
				// at the root, under a prefix, under nested prefixes, and where the
				// S3 backend of Terraform stores the state of a workspace
				for _, objectName := range []string{
					"test-object.txt",
					"dir/test-object.txt",
					"dir/sub/test-object.txt",
					"env:/staging/terraform.tfstate",
				} {
					if err := putObject(ctx, cc, cellarID, bucketName, objectName, objectContent); err != nil {
						return err
					}

					t.Logf("Successfully uploaded object '%s' to bucket '%s'", objectName, bucketName)
				}
				return nil
			},
		}},
		CheckDestroy: tests.CheckDestroy(ctx),
	})
}
