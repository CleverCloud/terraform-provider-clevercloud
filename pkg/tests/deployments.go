package tests

import (
	"context"
	"fmt"
	"sort"
	"time"

	"go.clever-cloud.com/terraform-provider/pkg"
	"go.clever-cloud.dev/client"
	"go.clever-cloud.dev/sdk/models"
)

// WaitForDeploymentsSettled polls the application deployments until at least
// minCount of them are listed and every one reached a final state (OK or
// FAIL), and returns them, most recent first.
//
// minCount is the number of deployments the caller expects: the platform
// lists a deployment some time after the push that triggers it, so the
// previous ones, already settled, must not be taken for the whole list.
func WaitForDeploymentsSettled(ctx context.Context, cc *client.Client, appID string, minCount int, timeout time.Duration) ([]models.DeploymentView, error) {
	deadline, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	listed := 0
	for {
		select {
		case <-deadline.Done():
			// the commit the platform holds tells a push that started no
			// deployment from a push that never happened
			commit := "unknown"
			if appRes := pkg.SDK(cc).V2().Organisations().ID(ORGANISATION).Applications().Appid(appID).GetApplication(ctx); !appRes.HasError() {
				commit = pkg.Deref(appRes.Payload().CommitID)
			}
			return nil, fmt.Errorf(
				"timeout waiting for %d deployment(s) of %s to settle, last listed %d, application commit is %q: %w",
				minCount, appID, listed, commit, deadline.Err(),
			)
		case <-ticker.C:
			res := pkg.SDK(cc).V2().Organisations().ID(ORGANISATION).Applications().Appid(appID).Deployments().ListApplicationDeployments(deadline)
			if deadline.Err() != nil {
				// a request cut by the deadline carries no response to inspect
				continue
			}
			if res.IsNotFoundError() {
				continue
			}
			if res.HasError() {
				return nil, fmt.Errorf("failed to list deployments: %w", res.Error())
			}

			deployments := *res.Payload()
			listed = len(deployments)
			if listed == 0 || listed < minCount {
				continue
			}

			settled := true
			for _, d := range deployments {
				if d.State != "OK" && d.State != "FAIL" {
					settled = false
				}
			}
			if !settled {
				continue
			}

			sort.Slice(deployments, func(i, j int) bool { return pkg.Deref(deployments[i].Date) > pkg.Deref(deployments[j].Date) })
			return deployments, nil
		}
	}
}
