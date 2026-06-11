package github

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/go-github/v52/github"
)

// CreateCheckRun creates a check run on GitHub for the given repository, commit SHA, and pipeline step details.
func (g *GitHub) CreateCheckRun(ctx context.Context, repo *Repo, sha string, step *PipelineStep) error {
	checkRunName := fmt.Sprintf("%s/%s", step.Name, step.Environment)

	// First, check if a check run with the same name and SHA already exists.
	opts := github.ListCheckRunsOptions{
		CheckName: github.String(checkRunName),
		Status:    github.String("all"),
	}
	existingCheckRuns, _, err := g.client.Checks.ListCheckRunsForRef(ctx, repo.Owner, repo.Name, sha, &opts)
	if err != nil {
		return err
	}

	var checkRunID int64
	for _, cr := range existingCheckRuns.CheckRuns {
		if cr.GetName() == checkRunName {
			checkRunID = cr.GetID()
			break
		}
	}

	if checkRunID != 0 {
		// Update the existing check run.
		_, _, err = g.client.Checks.UpdateCheckRun(ctx, repo.Owner, repo.Name, checkRunID, github.UpdateCheckRunOptions{
			Name:       checkRunName,
			Status:     github.String(step.Status),
			Conclusion: github.String(conclusionFromStatus(step.Status)),
			Output: &github.CheckRunOutput{
				Title:   github.String(step.Name),
				Summary: github.String(step.Summary),
			},
		})
	} else {
		// Create a new check run.
		_, _, err = g.client.Checks.CreateCheckRun(ctx, repo.Owner, repo.Name, github.CreateCheckRunOptions{
			Name:       checkRunName,
			HeadSHA:    sha,
			Status:     github.String(step.Status),
			Conclusion: github.String(conclusionFromStatus(step.Status)),
			Output: &github.CheckRunOutput{
				Title:   github.String(step.Name),
				Summary: github.String(step.Summary),
			},
		})
	}

	return err
}

// Helper function to map status to conclusion.
func conclusionFromStatus(status string) string {
	// Implement the logic to map status to conclusion as per GitHub's requirements.
	// For simplicity, let's assume a direct mapping for now.
	return status
}