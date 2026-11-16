# Changelog

All notable changes to this project will be documented in this file. The
format follows Keep a Changelog, and releases use Semantic Versioning.

## [Unreleased]

## [0.3.4] - 2026-11-16

### Fixed

- Stop `gitee pr merge` from reporting failure on a successful merge whose
  HTTP 200 body carries a `message` field (`{"sha":"...","merged":true,
  "message":"..."}`). A 2xx body is now treated as an error only when every
  top-level key belongs to a known error envelope, so payloads with `sha`,
  `merged`, or other business fields are no longer misclassified.
- Keep the existing 2xx error detection intact: bodies made up solely of
  envelope fields (`message`, `messages`, `base`, `status`, `data`) are still
  reported as API errors.

## [0.3.3] - 2026-11-02

### Fixed

- Authenticate `gitee repo clone` for full HTTPS URLs by looking up the stored
  token for the URL host, so private repositories no longer fall back to
  interactive credential prompts.
- Keep SSH URLs, HTTP URLs, port-qualified HTTPS URLs, and hosts without a
  stored token on Git's default credential handling.

## [0.3.2] - 2026-09-24

### Fixed

- Fix `gitee search repos` returning no results by switching repository search
  to the new `/search/repos` endpoint.
- Remove the unsupported `--owner`, `--fork`, `--sort`, and `--order` flags
  from `gitee search repos`; use the query, `--language`, `--page`, and
  `--limit` instead.

## [0.3.1] - 2026-09-20

### Added

- Add a Gitee CLI usage guide covering installation, authentication, command
  discovery, common workflows, and the bundled Agent Skills.
- Document JSON field selection (`--json=field1,field2`, `--json=list`) and
  note that PowerShell must quote the `--json` value.

### Fixed

- Resolve enterprise three-segment project-group repositories
  (`<ent>/<group>/<repo>`) in `issue create`, `edit`, `close`, `reopen`, and
  `assign` by splitting owner/repo at the last slash; read commands and
  `pr create` are unchanged.
- Parse git remote URLs that carry userinfo (`https://user@host/...`) and
  enterprise three-segment paths over both HTTPS and SSH.
- Fail instead of silently succeeding when Gitee returns an error envelope
  (`base`, `messages`, or `message`) with a 2xx status; the command now exits
  non-zero and surfaces the message.
- Stop falling back to `default_repo` when a repository has remotes that
  cannot be parsed, and report the unparseable URLs with credentials redacted.

## [0.3.0] - 2026-08-31

### Added

- Add the `gitee pipeline` command group for Gitee Go pipelines: `list`,
  `view`, `run`, `build`, `commit`, `plugin`, `request`, and `program`,
  covering repository GitOps workflows as well as program-level and
  enterprise-level pipelines.
- Bundle pipeline-authoring guidance into the shipped Agent Skills with
  top-level rules for generating and assembling pipelines, side-effect
  confirmation tiers, and required `-R owner/repo` targeting in examples.

### Fixed

- Internationalize hardcoded Chinese strings in `gitee ai --chat`, including
  exit and greeting messages, so the interface follows the configured locale.
- Reject invalid `--page` and `--page-size` values before `pipeline build
  list` paging arithmetic.
- Verify history ownership before applying a program pipeline change.
- Correct the program build identifier and harden pipeline JSON decoding.
- Fix the zh argument order in the `pipeline commit` confirmation prompt.

## [0.2.3] - 2026-08-11

### Changed

- Auto-select the authenticated private Gitee host as the default when no
  `gitee.com` credential is configured, keeping `--hostname` unnecessary;
  logging in to a private instance makes it the default, and logging out
  restores `gitee.com`.

## [0.2.2] - 2026-08-11

### Added

- Add `gitee pr edit` and `gitee release edit` with non-interactive field
  updates and JSON output.
- Add the `gitee-release` Agent Skill for release creation, inspection,
  editing, deletion, and raw API fallback.

### Changed

- Extend `gitee issue edit` with labels and milestones, including explicit
  clearing of descriptions, assignees, and labels.
- Route unsupported Agent Skill operations through `gitee api --search`, with
  a second confirmation before API updates and deletions.
- Remove obsolete Gist references from the English and Chinese READMEs.

### Fixed

- Resolve and send the repository default branch when `gitee release create`
  is used without `--target`.
- Preserve omitted Issue fields instead of serializing unintended defaults.

## [0.2.1] - 2026-08-10

### Added

- Offline `curl` install script (`scripts/install.sh`) for macOS and Linux
  with platform detection, SHA-256 checksum verification, version pinning,
  and custom install directories.

### Fixed

- Quote alias help examples with single quotes so `$1` and `$(...)` are not
  expanded by the shell.

## [0.2.0] - 2026-08-09

### Added

- Offline `gitee skills list`, `install`, and `uninstall` commands with five
  embedded Agent Skills: `gitee-pr`, `gitee-issue`, `gitee-repo`,
  `gitee-search`, and `gitee-api`.
- JSON output and field selection for `gitee pr diff`.
- Custom Agent Skills installation directories through `--dir` or the
  `AGENTS_SKILLS_DIR` environment variable.

### Changed

- Treat npm as the primary installation channel in the user documentation.
- Mirror managed Agent Skill directories during installation, clean up names
  deprecated by earlier releases, and preserve skills from other sources.
- Validate embedded Agent Skills and compatibility scripts during release
  preflight.
- Relax the source build requirement from Go 1.25.12 to Go 1.25 or newer.

### Removed

- Remove the `gitee gist` command and the associated Gist API client.

### Fixed

- Keep `gitee skills` plain-text output correctly formatted in non-TUI
  environments.

## [0.1.0] - 2026-08-06

### Added

- Core Gitee workflows for pull requests, issues, repositories, releases,
  gists, SSH keys, users, and raw API requests.
- Issue list sorting by creation or update time in ascending or descending order.
- Interactive terminal tables, pagers, themes, and optional image rendering.
- JSON output and non-interactive flags for scripting and CI environments.
- Multi-host authentication for gitee.com and private Gitee deployments.
- AI-assisted pull request descriptions, issue drafts, code reviews, and chat.
- Shell completion and persistent command aliases.
- English and Simplified Chinese interface support.
- Cross-platform binary and npm packaging for Linux, macOS, and Windows.
- Release checksums, release-note generation, and resumable publishing tools.
- Contribution, security, conduct, and release documentation.

### Fixed

- Align plain-text list columns by Unicode terminal display width.
- Handle Chinese and other wide Unicode characters correctly when editing
  input in `gitee ai --chat`, and keep submitted user messages visible.

### Security

- Store credentials in files restricted to the current user and redact them
  from configuration output.
- Keep generated HTTPS clone credentials out of clone URLs and command-line
  arguments.
- Do not forward authentication headers across origins or redirects.
- Require confirmation or an explicit `--yes` flag for destructive commands.
- Restrict remote image downloads by protocol, address range, content type,
  response size, redirect count, and timeout.
