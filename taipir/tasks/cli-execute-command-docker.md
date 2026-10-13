---
name: cli-execute-command-docker
description: Add DockerExecutor backend that runs tasks inside a Docker container.
board: main
lane: cancelled
tags: epic, cli
created-at: "2026-02-24"
created-by: Claude
parent: cli-execute-command
---

# Goals

- Implement `DockerExecutor` in `pkg/executor/docker.go` that runs a configured Docker image with task env vars injected.
- Add `docker` executor type to `buildExecutor` in `cmd/execute.go`.
- Add `DockerExecutor` config fields (image, volumes, network) to `ExecutorConfig` in `pkg/config/config.go`.
