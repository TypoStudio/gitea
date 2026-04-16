// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issues

import (
	"context"

	"code.gitea.io/gitea/models/db"
	repo_model "code.gitea.io/gitea/models/repo"
	user_model "code.gitea.io/gitea/models/user"
	"code.gitea.io/gitea/modules/timeutil"
)

// IssueDevelopmentLinkType represents the type of development link
type IssueDevelopmentLinkType int

const (
	DevLinkBranch      IssueDevelopmentLinkType = iota + 1 // 1
	DevLinkTag                                             // 2
	DevLinkCommit                                          // 3
	DevLinkPullRequest                                     // 4
)

// IssueDevelopmentLink represents a link between an issue and a development reference (branch, tag, commit, PR)
type IssueDevelopmentLink struct {
	ID          int64                    `xorm:"pk autoincr"`
	IssueID     int64                    `xorm:"INDEX NOT NULL"`
	RepoID      int64                    `xorm:"INDEX NOT NULL"`
	LinkType    IssueDevelopmentLinkType `xorm:"NOT NULL"`
	RefName     string                   `xorm:"NOT NULL"`
	CreatedByID int64                    `xorm:"NOT NULL"`
	CreatedUnix timeutil.TimeStamp       `xorm:"INDEX created"`

	Repo      *repo_model.Repository `xorm:"-"`
	CreatedBy *user_model.User       `xorm:"-"`
	Issue     *Issue                 `xorm:"-"`
}

func init() {
	db.RegisterModel(new(IssueDevelopmentLink))
}

// AddIssueDevelopmentLink adds a development link to an issue
func AddIssueDevelopmentLink(ctx context.Context, link *IssueDevelopmentLink) error {
	_, err := db.GetEngine(ctx).Insert(link)
	return err
}

// DeleteIssueDevelopmentLink deletes a development link by ID
func DeleteIssueDevelopmentLink(ctx context.Context, linkID, issueID int64) error {
	_, err := db.GetEngine(ctx).Where("id = ? AND issue_id = ?", linkID, issueID).Delete(new(IssueDevelopmentLink))
	return err
}

// GetIssueDevelopmentLinks returns all development links for an issue
func GetIssueDevelopmentLinks(ctx context.Context, issueID int64) ([]*IssueDevelopmentLink, error) {
	links := make([]*IssueDevelopmentLink, 0, 5)
	return links, db.GetEngine(ctx).Where("issue_id = ?", issueID).OrderBy("created_unix ASC").Find(&links)
}

// HasIssueDevelopmentLink checks if a specific development link already exists
func HasIssueDevelopmentLink(ctx context.Context, issueID, repoID int64, linkType IssueDevelopmentLinkType, refName string) (bool, error) {
	return db.GetEngine(ctx).Where("issue_id = ? AND repo_id = ? AND link_type = ? AND ref_name = ?",
		issueID, repoID, linkType, refName).Exist(new(IssueDevelopmentLink))
}

// LoadDevLinkAttributes loads Repo and CreatedBy for a list of development links
func LoadDevLinkAttributes(ctx context.Context, links []*IssueDevelopmentLink) error {
	if len(links) == 0 {
		return nil
	}

	repoIDs := make([]int64, 0, len(links))
	userIDs := make([]int64, 0, len(links))
	for _, l := range links {
		repoIDs = append(repoIDs, l.RepoID)
		userIDs = append(userIDs, l.CreatedByID)
	}

	repos := make(map[int64]*repo_model.Repository)
	if err := db.GetEngine(ctx).In("id", repoIDs).Find(&repos); err != nil {
		return err
	}

	users := make(map[int64]*user_model.User)
	if err := db.GetEngine(ctx).In("id", userIDs).Find(&users); err != nil {
		return err
	}

	for _, l := range links {
		l.Repo = repos[l.RepoID]
		l.CreatedBy = users[l.CreatedByID]
	}
	return nil
}
