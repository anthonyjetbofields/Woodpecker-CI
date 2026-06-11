package github

import (
	"context"
	"log"

	"github.com/google/go-github/v53/github"
)

type client struct {
	client *github.Client
}

func (c *client) CreateCheckRun(ctx context.Context, owner, repo, ref string, opts github.CreateCheckRunOptions) (*github.CheckRun, error) {
	// Use external_id to ensure idempotency
	externalID := opts.GetExternalID()
	if externalID != "" {
		list, _, err := c.client.Checks.ListCheckRunsForRef(ctx, owner, repo, ref, &github.ListCheckRunsOptions{})
		if err != nil {
			log.Printf("Failed to list check runs for ref %s: %v", ref, err)
			// Return gracefully on API errors to prevent failing the build status reporting
			return nil, nil
		}

		for _, run := range list.CheckRuns {
			if run.GetExternalID() == externalID {
				// Update existing instead of creating new
				updateOpts := github.UpdateCheckRunOptions{
					Name:        opts.Name,
					DetailsURL:  opts.DetailsURL,
					ExternalID:  opts.ExternalID,
					Status:      opts.Status,
					Conclusion:  opts.Conclusion,
					CompletedAt: opts.CompletedAt,
					Output:      opts.Output,
					Actions:     opts.Actions,
				}
				updatedRun, _, err := c.client.Checks.UpdateCheckRun(ctx, owner, repo, run.GetID(), updateOpts)
				if err != nil {
					log.Printf("Failed to update check run: %v", err)
					return nil, nil
				}
				return updatedRun, nil
			}
		}
	}

	newRun, _, err := c.client.Checks.CreateCheckRun(ctx, owner, repo, opts)
	if err != nil {
		log.Printf("Failed to create check run: %v", err)
		return nil, nil
	}
	return newRun, nil
}
