// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package v1_26

import "xorm.io/xorm"

// AddIssueDevelopmentLinkTable adds the issue_development_link table for cross-repo development links.
func AddIssueDevelopmentLinkTable(x *xorm.Engine) error {
	type IssueDevelopmentLink struct {
		ID          int64  `xorm:"pk autoincr"`
		IssueID     int64  `xorm:"INDEX NOT NULL"`
		RepoID      int64  `xorm:"INDEX NOT NULL"`
		LinkType    int    `xorm:"NOT NULL"`
		RefName     string `xorm:"NOT NULL"`
		CreatedByID int64  `xorm:"NOT NULL"`
		CreatedUnix int64  `xorm:"INDEX created"`
	}
	return x.Sync(new(IssueDevelopmentLink))
}
