### Changed

- CI: the Test, Quality and Examples workflows now classify a pull request's changed paths with the same `internal/ciscope` classifier as the Check workflow, skip their heavy steps on a documentation-only change, and end in their own aggregate required check (`Test Required CI`, `Quality Required CI`, `Examples Required CI`) alongside the Check workflow's `Required CI`.
