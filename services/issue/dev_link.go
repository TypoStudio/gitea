// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issue

import (
	"context"
	"fmt"

	issues_model "code.gitea.io/gitea/models/issues"
	access_model "code.gitea.io/gitea/models/perm/access"
	perm_model "code.gitea.io/gitea/models/perm"
	repo_model "code.gitea.io/gitea/models/repo"
	"code.gitea.io/gitea/models/unit"
	user_model "code.gitea.io/gitea/models/user"
)

// AddDevelopmentLink adds a development link to an issue with permission check and dedup
func AddDevelopmentLink(ctx context.Context, doer *user_model.User, issue *issues_model.Issue, repo *repo_model.Repository, linkType issues_model.IssueDevelopmentLinkType, refName string) error {
	// Check read access to target repo
	hasAccess, err := access_model.HasAccessUnit(ctx, doer, repo, unit.TypeCode, perm_model.AccessModeRead)
	if err != nil {
		return err
	}
	if !hasAccess {
		return fmt.Errorf("no access to repository %s", repo.FullName())
	}

	// Check for duplicate
	exists, err := issues_model.HasIssueDevelopmentLink(ctx, issue.ID, repo.ID, linkType, refName)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	link := &issues_model.IssueDevelopmentLink{
		IssueID:     issue.ID,
		RepoID:      repo.ID,
		LinkType:    linkType,
		RefName:     refName,
		CreatedByID: doer.ID,
	}
	if err := issues_model.AddIssueDevelopmentLink(ctx, link); err != nil {
		return err
	}

	// Create timeline comment
	refDisplay := formatDevLinkRef(repo, issue.RepoID, linkType, refName)
	_, err = issues_model.CreateComment(ctx, &issues_model.CreateCommentOptions{
		Type:    issues_model.CommentTypeAddDevLink,
		Doer:    doer,
		Repo:    issue.Repo,
		Issue:   issue,
		Content: refDisplay,
	})
	return err
}

// RemoveDevelopmentLink removes a development link from an issue
func RemoveDevelopmentLink(ctx context.Context, doer *user_model.User, issue *issues_model.Issue, linkID int64) error {
	links, err := issues_model.GetIssueDevelopmentLinks(ctx, issue.ID)
	if err != nil {
		return err
	}

	var target *issues_model.IssueDevelopmentLink
	for _, l := range links {
		if l.ID == linkID {
			target = l
			break
		}
	}
	if target == nil {
		return nil
	}

	if err := issues_model.DeleteIssueDevelopmentLink(ctx, linkID, issue.ID); err != nil {
		return err
	}

	// Load repo for display
	targetRepo, err := repo_model.GetRepositoryByID(ctx, target.RepoID)
	if err != nil {
		return err
	}

	refDisplay := formatDevLinkRef(targetRepo, issue.RepoID, target.LinkType, target.RefName)
	_, err = issues_model.CreateComment(ctx, &issues_model.CreateCommentOptions{
		Type:    issues_model.CommentTypeRemoveDevLink,
		Doer:    doer,
		Repo:    issue.Repo,
		Issue:   issue,
		Content: refDisplay,
	})
	return err
}

// formatDevLinkRef formats a dev link reference for display
// Shows just refName if same repo, otherwise owner/repo:refName or owner/repo@sha
func formatDevLinkRef(repo *repo_model.Repository, issueRepoID int64, linkType issues_model.IssueDevelopmentLinkType, refName string) string {
	prefix := ""
	if repo.ID != issueRepoID {
		prefix = repo.FullName()
	}

	switch linkType {
	case issues_model.DevLinkCommit:
		if prefix != "" {
			return prefix + "@" + refName
		}
		return refName
	default:
		if prefix != "" {
			return prefix + ":" + refName
		}
		return refName
	}
}
