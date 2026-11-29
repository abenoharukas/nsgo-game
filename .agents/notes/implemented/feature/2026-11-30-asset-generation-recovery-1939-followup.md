# Agent Note: Asset generation request recovery

Status: implemented

## Problem

Some generators finish asynchronously and return a provider task ID before candidate bytes exist. The editor also needs an explicit cancellation boundary so closing the Generated Assets screen does not discard a paid request.

## Decision

The editor sends the stable fingerprint-derived `request_id` to generator tools that support it and accepts `remoteTask` or `remote_task` in the result. A configured `statusTool` receives the same request ID and remote task ID and is polled with a bounded timeout until candidates are available. The remote task is checkpointed in `job.yaml`. Closing the screen preserves the in-flight call. `CancelAssetGeneration` is the explicit cancellation action and marks the durable job cancelled.

## Alternatives considered

- Re-submitting after a timeout could charge the provider twice.
- Cancelling on screen close makes navigation destructive and loses the job's recovery boundary.

## Consequences

Providers without a status tool still return a clear pending-task error after checkpointing the remote task. Automatic retries and provider switching remain out of scope.
