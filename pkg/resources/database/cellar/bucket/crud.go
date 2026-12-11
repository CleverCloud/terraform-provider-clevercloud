package bucket

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
	"go.clever-cloud.dev/sdk/models"
	"go.clever-cloud.dev/sdk/services/cellar"
)

// cellarRealID returns the real ID (cellar_xxx) the Cellar API takes, from the
// cellar_id of the configuration, which may also be the add-on ID (addon_xxx).
// found is false when the add-on no longer exists.
func (r *ResourceCellarBucket) cellarRealID(ctx context.Context, cellarID string) (realID string, found bool, err error) {
	if !strings.HasPrefix(cellarID, "addon_") {
		return cellarID, true, nil
	}

	res := r.SDK.V2().Organisations().ID(r.Organization()).Addons().Addonid(cellarID).GetAddon(ctx)
	if res.IsNotFoundError() {
		return "", false, nil
	}
	if res.HasError() {
		return "", false, res.Error()
	}

	return pkg.Deref(res.Payload().RealID), true, nil
}

// Create a new resource
func (r *ResourceCellarBucket) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	bucket := helper.PlanFrom[CellarBucket](ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	realID, found, err := r.cellarRealID(ctx, bucket.CellarID.ValueString())
	if err == nil && !found {
		err = fmt.Errorf("add-on %s not found", bucket.CellarID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("failed to find Cellar "+bucket.CellarID.ValueString(), err.Error())
		return
	}

	res := cellar.CreateCellarBucket(ctx, r.Client(), pkg.Tracer, r.Organization(), realID, &models.WannabeBucket{
		Name: bucket.Name.ValueString(),
	})
	if res.HasError() {
		resp.Diagnostics.AddError("failed to create bucket", res.Error().Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, bucket)...)
}

// Read resource information
func (r *ResourceCellarBucket) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	bucket := helper.StateFrom[CellarBucket](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if bucket.Name.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	realID, found, err := r.cellarRealID(ctx, bucket.CellarID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("failed to find Cellar "+bucket.CellarID.ValueString(), err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	// 404 for a bucket, and for a Cellar, that no longer exists
	res := cellar.GetCellarBucket(ctx, r.Client(), pkg.Tracer, r.Organization(), realID, bucket.Name.ValueString())
	if res.IsNotFoundError() {
		resp.State.RemoveResource(ctx)
		return
	}
	if res.HasError() {
		resp.Diagnostics.AddError("failed to get bucket", res.Error().Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, bucket)...)
}

// Update resource
func (r *ResourceCellarBucket) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	plan := helper.PlanFrom[CellarBucket](ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	state := helper.StateFrom[CellarBucket](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Validate that immutable fields haven't changed
	if plan.Name.ValueString() != state.Name.ValueString() {
		resp.Diagnostics.AddError(
			"Bucket name cannot be changed",
			"Bucket names are immutable and cannot be changed after creation. To use a different name, you must destroy and recreate the bucket.",
		)
		return
	}

	if plan.CellarID.ValueString() != state.CellarID.ValueString() {
		resp.Diagnostics.AddError(
			"Cellar ID cannot be changed",
			"The cellar_id is immutable and cannot be changed after creation. To use a different cellar, you must destroy and recreate the bucket.",
		)
		return
	}

	// No updateable attributes in current schema, just maintain current state
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Delete resource
func (r *ResourceCellarBucket) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	bucket := helper.StateFrom[CellarBucket](ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	realID, found, err := r.cellarRealID(ctx, bucket.CellarID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("failed to find Cellar "+bucket.CellarID.ValueString(), err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	// purgeObjects: the API deletes the objects first, those stored under a
	// prefix included, else it refuses a non-empty bucket
	res := cellar.DeleteCellarBucket(ctx, r.Client(), pkg.Tracer, r.Organization(), realID, bucket.Name.ValueString(), cellar.WithPurgeobjects(true))
	if res.HasError() && !res.IsNotFoundError() {
		resp.Diagnostics.AddError("failed to delete bucket", res.Error().Error())
		return
	}

	resp.State.RemoveResource(ctx)
}
