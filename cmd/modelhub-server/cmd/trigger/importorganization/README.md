# Importing an organization structure (EE)

`trigger import-organization-units` exists only in EE builds. Before running it, finish the database migrations and set `MODELHUB_SERVER_ORGANIZATION_ENABLE_UNIT=true`.

```bash
./modelhub-server trigger import-organization-units \
  --config local.toml \
  --input cmd/modelhub-server/cmd/trigger/importorganization/example.yaml \
  --access_token "$ADMIN_ACCESS_TOKEN" \
  --check
```

`--check` validates the YAML, the ModelHub access token, permission to manage platform organizations and the state of the database. It creates no data and does not initialise SSO or OpenFGA. Remove `--check` to run the import. Both the check and the import look at the account status of the token's user and reject banned accounts. The user must also have `account/organization`, `account/*` or `*` through an active platform administrator role. Use an existing ModelHub access token (its app is `git` in the database); gateway API keys, mirror tokens and login JWTs do not work.

See the [example YAML](example.yaml) for the input format:

- `organization` defines the single root organization. `units` lists its direct children and may be empty or omitted.
- Every node needs a `name` (display name) and a `path` (namespace identifier), and may have a `description` and `children`. Children of the root must be listed under `units`.
- `path` follows the existing namespace rules: 2–64 characters, starting with a letter and ending with a letter or digit, using only letters, digits and `-_.`, without consecutive special characters.
- Names and paths must each be unique in the whole tree. Differences in case still count as a conflict. Existing organization and user namespaces are checked too. A name may not be empty, start or end with whitespace, or contain control characters.
- `members`, unknown fields, duplicate YAML keys, aliases, multiple documents and implicit numbers, booleans or nulls are not supported. The tree may have at most 32 levels (including the root) and the file at most 4 MiB.

How the root organization is handled:

| Database state | Result |
| --- | --- |
| No active multi-level root organization | Creates the root and its tree; the token's user becomes admin of the root |
| The root's name or path differs from the YAML | Error |
| The root's name and path both match and it has no children | Reuses the root, creates the tree and keeps existing memberships |
| The root matches but already has children | Error; nothing is merged, overwritten or deleted |

Names and paths are compared exactly. The same name with a different path does not create a second root. A reused root keeps its description. If an older root lacks its structure node, the root unit and its self-closure entry are added in the same transaction. Soft-deleted organizations do not count as an active root or child, but identifiers left over in the external SSO can still make the import fail.

All organizations, namespaces, units, closure entries and the admin member of a new root are written in one SQL transaction, which is rolled back if any step fails. The import takes the same PostgreSQL lock as normal root creation and also locks an existing root, to prevent concurrent initialisation.

The import creates organizations in the usual way and syncs their SSO identities, and the namespaces, parent-child relations and root admin permissions in OpenFGA. It does not import members or register ordinary users. SSO and OpenFGA cannot take part in the SQL transaction: if a sync or the database commit fails, the import tries to undo the external identities and permissions it has just created, and prints the UUIDs of any it could not clean up. This cannot be guaranteed if the process is killed or an external service is unavailable. `--check` does not test the health of these external services.

The command does not log the access token, but local users who can see process command lines can see the `--access_token` argument. The example expands the token from an existing environment variable so that it is not written to the shell history.
