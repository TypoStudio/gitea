// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package v1_26

import "xorm.io/xorm"

// MigrateIssueRefToDevLinks migrates existing Issue.Ref data to the issue_development_link table.
func MigrateIssueRefToDevLinks(x *xorm.Engine) error {
	type Issue struct {
		ID       int64  `xorm:"pk"`
		RepoID   int64  `xorm:"INDEX"`
		PosterID int64  `xorm:"INDEX"`
		Ref      string `xorm:"TEXT"`
	}

	type IssueDevelopmentLink struct {
		ID          int64  `xorm:"pk autoincr"`
		IssueID     int64  `xorm:"INDEX NOT NULL"`
		RepoID      int64  `xorm:"INDEX NOT NULL"`
		LinkType    int    `xorm:"NOT NULL"`
		RefName     string `xorm:"NOT NULL"`
		CreatedByID int64  `xorm:"NOT NULL"`
		CreatedUnix int64  `xorm:"INDEX created"`
	}

	const (
		devLinkBranch = 1
		devLinkTag    = 2
	)

	rows, err := x.Where("ref != '' AND ref IS NOT NULL").Rows(new(Issue))
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var issue Issue
		if err := rows.Scan(&issue); err != nil {
			return err
		}

		linkType := devLinkBranch
		refName := issue.Ref
		if len(refName) > 10 && refName[:10] == "refs/tags/" {
			linkType = devLinkTag
			refName = refName[10:]
		} else if len(refName) > 11 && refName[:11] == "refs/heads/" {
			refName = refName[11:]
		}

		link := IssueDevelopmentLink{
			IssueID:     issue.ID,
			RepoID:      issue.RepoID,
			LinkType:    linkType,
			RefName:     refName,
			CreatedByID: issue.PosterID,
		}
		if _, err := x.Insert(&link); err != nil {
			return err
		}
	}
	return nil
}
