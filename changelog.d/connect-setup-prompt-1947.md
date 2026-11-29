### Added

- The editor's Connect dialog has a Copy setup prompt button beside the install command's Copy button, copying the host-neutral agent setup prompt (`go tool game mcp prompt` with no host) so the person can paste the reuse-install-prove steps into any agent. The prompt text itself now lives on `editor.AgentSetupPrompt`, and `game mcp prompt` prints the same text. (#1947)
