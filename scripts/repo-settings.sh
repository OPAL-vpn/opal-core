#!/usr/bin/env bash
# Applies the repository settings that make the checks binding: changes reach
# the main branch only through a pull request that passed CI and was reviewed
# by a code owner, and Actions run with the least they need.
#
# A repository created from a template copies files, not settings, so this is
# run once for every new repository. Running it again is safe.
#
# usage: scripts/repo-settings.sh <owner/repo> [--template]
# needs: the GitHub CLI (gh), signed in as an administrator of the repository
set -euo pipefail

fail() {
	echo "error: $1" >&2
	exit 2
}

[ "$#" -ge 1 ] && [ "$#" -le 2 ] || fail "usage: scripts/repo-settings.sh <owner/repo> [--template]"
repo="$1"
[[ "$repo" =~ ^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]] || fail "the repository must look like owner/name"

template=""
if [ "$#" -eq 2 ]; then
	[ "$2" = "--template" ] || fail "unknown option $2"
	template='"is_template": true,'
fi

current=""

step() {
	current="$1"
	echo "step: $current"
}

# call <method> <path under the repository> [json body]
call() {
	local method="$1" path="repos/$repo$2" body="${3:-}"

	if [ -n "$body" ]; then
		printf '%s' "$body" | gh api -X "$method" "$path" --input - >/dev/null
	else
		gh api -X "$method" "$path" >/dev/null
	fi || {
		echo "error: step \"$current\" failed" >&2
		exit 1
	}
}

step "repository"
call PATCH "" "{
  $template
  \"default_branch\": \"master\",
  \"allow_squash_merge\": true,
  \"allow_rebase_merge\": false,
  \"allow_merge_commit\": false,
  \"allow_auto_merge\": false,
  \"delete_branch_on_merge\": true,
  \"has_wiki\": false,
  \"has_projects\": false
}"

step "secret-scanning"
call PATCH "" '{
  "security_and_analysis": {
    "secret_scanning": {"status": "enabled"},
    "secret_scanning_push_protection": {"status": "enabled"}
  }
}'

# The main branch: no direct pushes, no force pushes, no deletion. A pull
# request needs a green `check` and a code owner's approval. An administrator
# may merge without the approval, but still only through a pull request.
# Only squash: one pull request is one scenario and becomes one commit.
# The approval must come after the last push and from someone else.
# actor_id 5 is the repository's admin role; integration_id 15368 is GitHub
# Actions, so a status named `check` from anywhere else does not count.
ruleset='{
  "name": "master",
  "target": "branch",
  "enforcement": "active",
  "conditions": {"ref_name": {"include": ["~DEFAULT_BRANCH"], "exclude": []}},
  "bypass_actors": [
    {"actor_id": 5, "actor_type": "RepositoryRole", "bypass_mode": "pull_request"}
  ],
  "rules": [
    {"type": "deletion"},
    {"type": "non_fast_forward"},
    {"type": "required_linear_history"},
    {"type": "pull_request", "parameters": {
      "required_approving_review_count": 1,
      "require_code_owner_review": true,
      "dismiss_stale_reviews_on_push": true,
      "require_last_push_approval": true,
      "required_review_thread_resolution": true,
      "allowed_merge_methods": ["squash"]
    }},
    {"type": "required_status_checks", "parameters": {
      "strict_required_status_checks_policy": true,
      "required_status_checks": [{"context": "check", "integration_id": 15368}]
    }}
  ]
}'

step "ruleset"
existing="$(gh api -X GET "repos/$repo/rulesets" --jq '.[] | select(.name == "master") | .id')" || {
	echo "error: step \"$current\" failed" >&2
	exit 1
}
if [ -n "$existing" ]; then
	call PUT "/rulesets/$existing" "$ruleset"
else
	call POST "/rulesets" "$ruleset"
fi

# The workflow token can only read, and cannot approve pull requests.
step "actions-token"
call PUT "/actions/permissions/workflow" '{
  "default_workflow_permissions": "read",
  "can_approve_pull_request_reviews": false
}'

# Only actions published by GitHub, and only pinned by commit hash.
step "actions-allowed"
call PUT "/actions/permissions" '{
  "enabled": true,
  "allowed_actions": "selected",
  "sha_pinning_required": true
}'
call PUT "/actions/permissions/selected-actions" '{
  "github_owned_allowed": true,
  "verified_allowed": false,
  "patterns_allowed": []
}'

# A workflow on a pull request from outside waits for a maintainer.
step "fork-approval"
call PUT "/actions/permissions/fork-pr-contributor-approval" '{
  "approval_policy": "all_external_contributors"
}'

step "vulnerability-reporting"
call PUT "/private-vulnerability-reporting"
