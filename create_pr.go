package bitbucket

import (
	"context"
	"errors"
	"net/http"
)

type PullRequestBranch struct {
	Branch struct {
		Name string `json:"name"`
	} `json:"branch"`
}

type PullRequestReviewer struct {
	UUID string `json:"uuid"`
}

type PullRequestCreate struct {
	Title             string                `json:"title"`
	Description       string                `json:"description,omitempty"`
	Source            PullRequestBranch     `json:"source"`
	Destination       PullRequestBranch     `json:"destination"`
	Reviewers         []PullRequestReviewer `json:"reviewers,omitempty"`
	Draft             bool                  `json:"draft"`
	CloseSourceBranch bool                  `json:"close_source_branch"`
}

func (c *Client) PullRequestRepository(ctx context.Context, repo string) (Repository, error) {
	target, err := c.lookupRepository(ctx, repo, "uuid,slug,project.key,project.uuid,mainbranch.name")
	if err != nil {
		return Repository{}, err
	}
	if err = c.checkRepositoryLookup(repo, target); err != nil {
		return Repository{}, err
	}
	return target, nil
}

func (c *Client) CreatePullRequest(ctx context.Context, repo string, before Repository, body PullRequestCreate) (int, error) {
	return c.writePullRequest(ctx, repo, before, http.MethodPost, c.repoPath(before.UUID, "pullrequests"), body)
}

// PullRequestUpdate changes only supplied fields. Use an empty, non-nil
// Reviewers slice to remove reviewers and a pointer to "" to clear the description.
type PullRequestUpdate struct {
	Title             *string               `json:"title,omitempty"`
	Description       *string               `json:"description,omitempty"`
	Source            *PullRequestBranch    `json:"source,omitempty"`
	Destination       *PullRequestBranch    `json:"destination,omitempty"`
	Reviewers         []PullRequestReviewer `json:"reviewers,omitzero"`
	Draft             *bool                 `json:"draft,omitempty"`
	CloseSourceBranch *bool                 `json:"close_source_branch,omitempty"`
}

// UpdatePullRequest updates an open PR in the previously resolved repository.
func (c *Client) UpdatePullRequest(ctx context.Context, repo string, before Repository, id int, body PullRequestUpdate) (int, error) {
	if id < 1 {
		return 0, errors.New("a positive pull request ID is required")
	}
	if body.Title == nil && body.Description == nil && body.Source == nil && body.Destination == nil && body.Reviewers == nil && body.Draft == nil && body.CloseSourceBranch == nil {
		return 0, errors.New("at least one pull request field is required")
	}
	updated, err := c.writePullRequest(ctx, repo, before, http.MethodPut, c.pullRequestPath(before.UUID, id), body)
	if err == nil && updated != id {
		return 0, errors.New("bitbucket returned a different or missing pull request ID; check the PR before retrying")
	}
	return updated, err
}

func (c *Client) writePullRequest(ctx context.Context, repo string, before Repository, method, path string, body any) (int, error) {
	checkCtx, cancel := repositoryCheckContext(ctx)
	defer cancel()
	if err := c.checkRepositoryIdentity(checkCtx, repo, before); err != nil {
		return 0, err
	}
	var result struct {
		ID int `json:"id"`
	}
	err := c.sendUnchecked(ctx, method, APIURL+path, c.basicAuth, body, &result)
	return result.ID, err
}
