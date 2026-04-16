# 이슈 이동/복사 개발 플랜

**브랜치**: `feature/issue-move-copy` (origin/main에서 분기, 완료 후 upstairs에 머지)
**PR 대상**: go-gitea/gitea#453

---

## 현재 구현 완료

- [x] `issue_redirect` 테이블 및 마이그레이션 (`models/issues/issue_redirect.go`, `models/migrations/v1_26/v331.go`)
- [x] 이슈 이동: `repo_id`, `index` 업데이트 (`GetNextResourceIndex`로 충돌 방지)
- [x] 이슈 이동: 구독자 정리 — 대상 repo가 private이면 접근 권한 없는 사용자 제거
- [x] 이슈 이동: 검색 인덱스 업데이트
- [x] 이슈 이동: 타임라인 이벤트 기록 (원본 redirect stub + 이동된 이슈 양쪽)
- [x] 이슈 이동 opt-in: 라벨 (같은 org면 재사용, 아니면 이름으로 찾거나 생성)
- [x] 이슈 이동 opt-in: 마일스톤 (같은 org면 유지, 아니면 이름으로 찾거나 생성)
- [x] 이슈 이동 opt-in: 프로젝트 (같은 org면 재사용, 아니면 제목으로 찾거나 생성)
- [x] 이슈 복사: 새 이슈 생성 (title, content, poster 유지)
- [x] 이슈 복사 opt-in: 라벨, 마일스톤, 프로젝트 (이동과 동일 로직)
- [x] 이슈 복사 opt-in: 의존관계 링크 (`original_blocks_copy` / `copy_blocks_original`)
- [x] 이슈 복사: 타임라인 이벤트 기록 (원본 + 복사본 양쪽)
- [x] 이전 URL 리다이렉트 (`issue_view.go`에서 `issue_redirect` 조회 후 새 URL로 302)

---

## 남은 작업

### 1. 첨부파일 이동
**파일**: `routers/web/repo/issue.go` — `MoveIssueToRepo`

트랜잭션 내에서 이슈에 달린 모든 첨부파일(댓글 첨부 포함)의 `repo_id`를 새 repo ID로 업데이트.

```go
// 트랜잭션 내 추가
_, err = db.GetEngine(dbCtx).
    Where("issue_id = ? OR (comment_id IN (SELECT id FROM comment WHERE issue_id = ?))", issue.ID, issue.ID).
    Cols("repo_id").
    Update(&repo_model.Attachment{RepoID: newRepo.ID})
```

### 2. 첨부파일 복사 (opt-in)
**파일**: `routers/web/repo/issue.go` — `CopyIssueToRepo`

`copy_attachments=true`이면 원본 이슈의 첨부파일을 새 UUID로 복제.
- DB 레코드 복사: `repo_id`=newRepo, `issue_id`=newIssue, `uuid`=새 UUID
- 물리 파일 복사: `storage.Attachments.Copy(src, dst)`

### 3. 담당자(Assignee) 처리
**파일**: `routers/web/repo/issue.go` — `MoveIssueToRepo`, `CopyIssueToRepo`

이동/복사 후 기존 assignee 중 대상 repo에 접근 권한이 있는 사용자만 유지, 없는 사용자는 조용히 제거.

```go
// 이동: 기존 assignee 중 접근 불가 사용자 제거
origAssignees, _ := issues_model.GetAssigneesByIssue(ctx, issue)
for _, assignee := range origAssignees {
    canRead, _ := access_model.HasAccessUnit(ctx, assignee, newRepo, unit.TypeIssues, perm_model.AccessModeRead)
    if !canRead {
        _ = issues_model.DeleteNotPassedAssignee(ctx, issue, ctx.Doer, []*user_model.User{assignee})
    }
}

// 복사: 접근 가능한 assignee만 새 이슈에 추가
```

### 4. 핀(Pin) 처리
이동 시 원본 repo에서 핀 해제. 대상 repo에는 핀하지 않음 (핀 순서가 repo마다 독립적이므로 자동 이전 불가).

**파일**: `routers/web/repo/issue.go` — `MoveIssueToRepo`
```go
// 트랜잭션 내
_, _ = db.GetEngine(dbCtx).Where("issue_id = ?", issue.ID).Delete(&issues_model.IssuePin{})
```

### 5. 크로스-repo 의존관계
이동 후에도 의존관계 레코드는 그대로 유지 (`dependent_issue_id`가 다른 repo를 가리킬 수 있음). 현재로서는 그대로 두고, UI에서 깨진 링크는 별도 처리.

→ **일단 변경 없음**, 향후 이슈로 분리 검토.

### 6. Development 사이드바 (#31899)
브랜치/PR 연결(`pull_auto_merge`, `pull_request` 등)은 repo 스코프. 이동 시 해당 연결은 의미가 없으므로 제거.

**파일**: `routers/web/repo/issue.go` — `MoveIssueToRepo`
- 이슈에 연결된 브랜치/PR 레코드 확인 후 제거 또는 보존 여부 결정 (코드 분석 필요)

---

## 작업 순서

1. 첨부파일 이동 (가장 명확, 단순 SQL 업데이트)
2. 담당자 처리 (이동/복사 공통)
3. 핀 처리 (트랜잭션 내 단순 삭제)
4. 첨부파일 복사 (파일 스토리지 접근 필요, 별도 확인)
5. Development 사이드바 (코드 분석 후 결정)
6. 크로스-repo 의존관계 (일단 보류)

---

## 완료 후

- `feature/issue-move-copy` → `upstairs` 머지
- `TypoStudio/gitea`에 push
- go-gitea/gitea#453에 PR 제출
