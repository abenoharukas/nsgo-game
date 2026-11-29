# Agent Note: The conflict label job reads one pull request per pull request run and sweeps hourly

Status: implemented

## Problem

`.github/workflows/conflict-label.yml` ran on every push to main and on every push to a pull request, and each run read every open pull request with `GET /pulls/{number}`, up to four times each while `mergeable` was still null. The job uses the repository's `GITHUB_TOKEN`, whose hourly request quota every workflow in the repository shares. On 2026-11-28 the repository had over 300 open pull requests and dozens of pushes an hour, so a single run cost 300 to 1,200 requests, the quota stayed empty, and every job that calls the API failed with "API rate limit exceeded for installation": the conflict label job itself, and `CodeQL / go` and `CodeQL / actions`, which upload their results through the API, on main and on every pull request.

## Decision

- A pull request run (`pull_request_target`) reads only that pull request: one label lookup and at most four reads of `mergeable`.
- The sweep over every open pull request, needed because a new commit on main can make any of them conflict, runs on a schedule once an hour (and by hand through `workflow_dispatch`), not on each push to main, and reads each pull request once. A read that returns null starts GitHub's computation, so the next sweep, or the pull request's own next push, finds it computed.

## Alternatives considered

- **Sweep on every push to main, reading each pull request at most twice**: what the job did first after the pull request runs were narrowed. Its cost still grew with the number of pushes, and a burst of direct pushes to main on 2026-11-29 spent the quota again within the hour and failed `Configure Pages` in the Website workflow on main. An hourly schedule bounds the sweep to one read per open pull request an hour.

- **Keep the full sweep on pull request runs**: it only re-labels other pull requests, which the next push to main does anyway, at a cost that grows with the number of open pull requests times the number of pushes.
- **Read `mergeable` from a bulk GraphQL listing**: one request per hundred pull requests, but bulk listings never make GitHub compute `mergeable`, so it stays UNKNOWN there right after a push.
- **A personal access token or a GitHub App token with its own quota**: moves the cost instead of removing it, and adds a secret to manage.

## Consequences

- The sweep costs at most one request per open pull request an hour, however often main moves.
- A pull request that a push to main makes conflicting is labelled within an hour, or by its own next push; one that GitHub had not computed by then waits one more sweep.
