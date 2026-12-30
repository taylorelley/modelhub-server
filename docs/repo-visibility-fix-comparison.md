# Fixing repository list visibility: path prefix match or namespace_id column

## Background

`PublicToUser` (the repository list endpoints) and `BatchGetRepoExtra` used to filter private repositories by `repository.user_id`:

```sql
repository.private = false OR repository.user_id IN (own user ID, user IDs of the creators of each organization)
```

`repository.user_id` is the **personal user ID of the repository's creator** and `org.UserID` is the **personal user ID of the organization's creator**. Neither says which namespace owns the repository, so:

1. **Private data leaked**: any member of an organization could see every private repository of the organization's creator, including those in the creator's personal namespace and in unrelated organizations
2. **Repositories were missing**: private organization repositories created by other members were not shown

The correct rule matches the authoritative check for a single repository (`GetUserRepoPermission` / `CheckCurrentUserPermission`): **a private repository is visible if and only if the current user owns the repository's namespace or is a member of the organization that has that namespace**.

There are two ways to express namespace ownership in SQL.

## Option 1: path prefix match (chosen)

### Approach

Use the existing convention for `repository.path` (`<namespace>/<name>`) and change the filter to:

```sql
repository.private = false
OR repository.path LIKE '<username>/%' ESCAPE '\'
OR repository.path LIKE '<org1>/%'     ESCAPE '\'
OR ...
```

The component layer collects `user.Username` and each `org.Name` (the organization path) and passes them to the store layer. `escapeLikePattern` escapes `_` and `%` in namespaces.

### Scope

- `component/repo.go`: `PublicToUser`, `BatchGetRepoExtra`
- `builder/store/database/repository.go`: `PublicToUser`, `publicToUserTrending` (signature changes from `[]int64` to `[]string`)
- Regenerated mocks and matching unit tests

**Only the read path changes: no schema change, no backfill and no change to write paths.**

### Advantages

- **Single source of truth**: throughout the codebase the path prefix defines the namespace (`NamespaceAndName()`, `namespaceStore.FindByPath()`, the `filter.Owner` filter and the derived git_path). This option follows that and adds no redundant data to keep in sync
- **Small and low risk**: no migration, backfill or write path is involved, so the security fix can be merged quickly
- **Database compatibility**: `LIKE 'prefix/%'` behaves the same in PostgreSQL and sqlite (used by tests), and `filter.Owner` in the same query has long used the same pattern
- A prefix LIKE is sargable, so a `text_pattern_ops` index can be added later

### Disadvantages

- Ownership depends on the convention that the first path segment is the namespace; renaming a namespace relies on every repository path being rewritten correctly
- Comparing string prefixes row by row costs more in theory than comparing integers (see below)
- The OR condition gets long for a user who belongs to many organizations

### Performance

The effect is negligible:

- The original condition `private = false OR user_id IN (...)` was already a **row filter, not driven by an index**, because `private = false` in the OR has low selectivity. The `repositories` table has an index on `user_id`, but this query never used it. The new plan has the same shape, so no index lookup turns into a full scan
- OR is short-circuited: most rows (public repositories) match `private = false`, so LIKE only runs for private rows, and a non-matching prefix is rejected after a few characters
- Each row needs at most N prefix comparisons (N = 1 + number of organizations, usually a single digit), which is far cheaper than the joins, sort and count in the query

## Option 2: add a namespace_id column to repositories

### Approach

Add a `namespace_id` foreign key from `repositories` to `namespaces` (the same design as GitLab's `projects.namespace_id`) and change the filter to:

```sql
repository.private = false OR repository.namespace_id IN (?, ?, ...)
```

### Scope (much larger than option 1)

1. **Schema migration and backfill**: add a nullable column → `UPDATE repositories r SET namespace_id = n.id FROM namespaces n WHERE split_part(r.path,'/',1) = n.path` → check for NULLs (especially repositories from mirrors and multi-sync) → add NOT NULL and the foreign key
2. **Update every write path** (each one missed is a permission bug):
   - 2 direct callers of `repoStore.CreateRepo` (`component/repo.go:277` and `:544`)
   - 6 uses of `UpdateOrCreateRepo` in `component/multi_sync.go`
   - `CreateAndUpdateRepoPath` in 8 business stores (skill, code, model, mcp_server, dataset, space, prompt and others)
   - Changing a repository's path or transferring it must also update namespace_id
3. **One more step on the read path**: `rpc.User.Orgs` from the user service has organization paths but no namespace IDs, so either query `namespaces` as well or extend the user service's response
4. Consistency: reconciliation (or a trigger) is needed to stop the path prefix and namespace_id drifting apart

### Advantages

- **Correct model**: ownership is an explicit foreign key and does not depend on a string convention
- Integer equality can be indexed and has no LIKE escaping issues
- Ownership checks are more robust when a namespace is renamed or a repository is transferred

### Disadvantages

- **Second source of truth**: the path prefix and namespace_id must always stay in sync, and any write path missed creates a new permission bug, which is exactly the kind of bug being fixed here
- Large change: migration, backfill, more than ten write paths, a wider read path and end-to-end tests
- Little performance gain for this query: the bottleneck is the low selectivity of `private = false OR ...`. An integer IN is still a row filter unless combined with a partial index or a UNION rewrite
- Existing rows whose path does not match the namespaces table are a risk during the backfill

## Summary

| Aspect | Option 1: path LIKE prefix | Option 2: namespace_id column |
|---|---|---|
| Correct fix | ✅ Matches the authoritative permission model | ✅ Matches the authoritative permission model |
| Scope | Read paths in 2 files, plus tests | Migration and backfill, 10+ write paths, read path |
| Source of truth | One (path) | Two (path and namespace_id), always to be kept in sync |
| Risk of new permission bugs | Low | Medium (any missed write path leaks or hides repositories) |
| Query performance | Same as before (row filter, short-circuited) | Slightly better, but the plan has the same shape |
| Database compatibility | PostgreSQL and sqlite | Migration written for PostgreSQL; tests need adapting |
| Namespace renames | Rely on rewriting paths | More robust |
| Time to release | Immediate | In stages (backfill → dual write → reconcile → switch reads → add constraints) |

## Conclusion and recommendations

- **This security fix uses option 1**: it matches the existing permission model and code conventions, is small and closes the leak quickly
- **Evaluate option 2 separately as a refactoring**: if namespace renames or query performance ever require it, do it in stages: add column → backfill → dual write → reconcile → switch reads
- A compromise, if list queries do come under load: a PostgreSQL generated column `namespace text GENERATED ALWAYS AS (split_part(path,'/',1)) STORED` with an index. It is derived from path, so it cannot drift, and gives most of the query benefit of option 2 without dual writes (sqlite tests need a fallback)

## Appendix: verification of this fix

- `go build ./...` passes (also with `-tags ee` and `-tags saas`)
- `go test ./component/ ./builder/store/database/` passes, including cases for private visibility, trending, search and the owner filter on a real test database
