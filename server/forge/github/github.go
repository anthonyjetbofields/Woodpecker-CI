package github

import (
	"context"
	"fmt"
	"github.com/google/go-github/v53/github"
)

func (c *client) CreateCheckRun(ctx context.Context, owner, repo, ref string, opts github.CreateCheckRunOptions) (*github.CheckRun, error) {
	// Use external_id to ensure idempotency
	externalID := opts.GetExternalID()
	if externalID != "" {
		list, _, err := c.client.Checks.ListCheckRunsForRef(ctx, owner, repo, ref, &github.ListCheckRunsOptions{})
		if err == nil {
			for _, run := range list.CheckRuns {
				if run.GetExternalID() == externalID {
					// Update existing instead of creating new
					updateOpts := github.UpdateCheckRunOptions{
						Name:    opts.Name,
						Status:  opts.Status,
						Conclusion: opts.Conclusion,
					}
					return c.client.Checks.UpdateCheckRun(ctx, owner, repo, run.GetID(), updateOpts)
				}
			}
		}
	}
	return c.client.Checks.CreateCheckRun(ctx, owner, repo, opts)
}