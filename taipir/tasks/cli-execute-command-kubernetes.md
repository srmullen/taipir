---
name: cli-execute-command-kubernetes
description: Add KubernetesExecutor backend that runs tasks as Kubernetes Jobs.
board: main
lane: cancelled
tags: epic, cli
created-at: "2026-02-24"
created-by: Claude
parent: cli-execute-command
---

# Goals

- Implement `KubernetesExecutor` in `pkg/executor/kubernetes.go` that submits a Kubernetes Job to run a task.
- Add `kubernetes` executor type to `buildExecutor` in `cmd/execute.go`.
- Add Kubernetes config fields (namespace, image, serviceAccount) to `ExecutorConfig` in `pkg/config/config.go`.
