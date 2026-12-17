// Package milestone sets the milestone of a PR based on the base branch.
//
// Branches are expected to be named "collectd-<major>.<minor>", milestones are
// expected to be titled "<major>.<minor>".
package milestone

import (
	"context"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/octo/ghbot/client"
	"github.com/octo/ghbot/event"
)

const tagPrefix = "collectd-"

func init() {
	event.PullRequestHandler("milestone", handler)
}

func handler(ctx context.Context, e *github.PullRequestEvent) error {
	if a := e.GetAction(); a != "opened" && a != "edited" {
		return nil
	}

	c, err := client.New(ctx, client.DefaultOwner, client.DefaultRepo)
	if err != nil {
		return err
	}

	pr := c.WrapPR(e.PullRequest)

	ref := pr.PullRequest.Base.GetRef()

	var version string
	switch {
	case strings.HasPrefix(ref, tagPrefix):
		version = strings.TrimPrefix(ref, tagPrefix)
	case ref == "v5/main":
		version = "5.13"
	default:
		// This is likely a PR for the main branch.
		return nil
	}

	// Only issues report the milestone :(
	i, err := pr.Issue(ctx)
	if err != nil {
		return err
	}

	// A milestone has already been set.
	if i.Issue.Milestone != nil {
		return nil
	}

	milestones, err := c.Milestones(ctx)
	if err != nil {
		return err
	}

	if id, ok := milestones[version]; ok {
		return i.Milestone(ctx, id)
	}

	return nil
}
