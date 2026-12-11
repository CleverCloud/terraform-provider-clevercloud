package bucket

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.com/terraform-provider/pkg/helper"
)

var (
	_ resource.Resource                = &ResourceCellarBucket{}
	_ resource.ResourceWithImportState = &ResourceCellarBucket{}
)

var (
	cellarIDRegExp = regexp.MustCompile(`^cellar_[0-9a-fA-F]{8}\-[0-9a-fA-F]{4}\-[0-9a-fA-F]{4}\-[0-9a-fA-F]{4}\-[0-9a-fA-F]{12}$`)
	// 3 to 63 characters, starting and ending with a letter or a digit
	bucketNameRegExp = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.\-_:]{1,61}[A-Za-z0-9]$`)
	ipAddressRegExp  = regexp.MustCompile(`^(\d+\.){3}\d+$`)
)

// checkBucketName applies the S3 bucket naming rules, the relaxed ones that
// Cellar accepts.
func checkBucketName(name string) error {
	switch {
	case !bucketNameRegExp.MatchString(name):
		return errors.New("a bucket name has 3 to 63 letters, digits, '.', '-', '_' or ':', and starts and ends with a letter or a digit")
	case ipAddressRegExp.MatchString(name):
		return errors.New("a bucket name cannot be an IP address")
	case strings.Contains(name, "..") || strings.Contains(name, ".-") || strings.Contains(name, "-."):
		return errors.New("a bucket name cannot contain '..', '.-' or '-.'")
	}
	return nil
}

type ResourceCellarBucket struct {
	helper.Configurer
}

func NewResourceCellarBucket() resource.Resource {
	return &ResourceCellarBucket{}
}

func (r *ResourceCellarBucket) Metadata(ctx context.Context, req resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = req.ProviderTypeName + "_cellar_bucket"
}

// ImportState takes "<cellar_id>/<bucket_name>": a bucket name alone does not
// tell which Cellar holds it, and a bucket name cannot contain a slash.
// cellar_id is kept as given, real ID or add-on ID, so it matches whichever
// form the configuration references.
func (r *ResourceCellarBucket) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	cellarID, name, _ := strings.Cut(req.ID, "/")
	if !cellarIDRegExp.MatchString(cellarID) && !pkg.AddonRegExp.MatchString(cellarID) {
		resp.Diagnostics.AddError(
			"invalid import ID",
			fmt.Sprintf("expected \"<cellar_id>/<bucket_name>\" with a cellar_id like cellar_xxx or addon_xxx, got %q", req.ID),
		)
		return
	}
	if err := checkBucketName(name); err != nil {
		resp.Diagnostics.AddError(
			"invalid import ID",
			fmt.Sprintf("expected \"<cellar_id>/<bucket_name>\", got %q: %s", req.ID, err.Error()),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("cellar_id"), cellarID)...)
}
