## How to Run a Task with the Local Executor

Execute a task by running a shell script on the local machine, with the task's fields
passed as environment variables. The script controls the outcome by its exit code.

### Prerequisites

- A taipir project with a built index (`taipir build` has been run).
- The task you want to execute exists in the database and is not blocked by incomplete dependencies.

### Steps

1. Create the script directory.

   By default the local executor looks in `.taipir/executors/local/`. Create it if it
   does not already exist:

   ```bash
   mkdir -p .taipir/executors/local
   ```

   To use a different directory, set `script_dir` in `.taipir.toml` (see step 3).

2. Write a `run.sh` script that does the work.

   ```bash
   cat > .taipir/executors/local/run.sh << 'EOF'
   #!/bin/sh
   set -e

   echo "Running task: $TAIPIR_TASK_NAME"
   echo "Current lane: $TAIPIR_TASK_LANE"

   # --- do the real work here ---

   exit 0   # signal success
   EOF
   chmod +x .taipir/executors/local/run.sh
   ```

   The script receives every task field as an environment variable with a `TAIPIR_TASK_`
   prefix. Available variables:

   | Variable                   | Task field      |
   |----------------------------|-----------------|
   | `TAIPIR_TASK_NAME`         | `name`          |
   | `TAIPIR_TASK_LANE`         | `lane`          |
   | `TAIPIR_TASK_DESCRIPTION`  | `description`   |
   | `TAIPIR_TASK_STATUS`       | `status`        |
   | `TAIPIR_TASK_TAGS`         | `tags`          |
   | `TAIPIR_TASK_ASSIGNED_TO`  | `assigned-to`   |
   | `TAIPIR_TASK_PRIORITY`     | `priority`      |
   | `TAIPIR_TASK_PARENT`       | `parent`        |
   | `TAIPIR_TASK_DEPENDS_ON`   | `depends-on`    |
   | `TAIPIR_TASK_RELATED`      | `related`       |
   | `TAIPIR_TASK_DUE_DATE`     | `due-date`      |
   | `TAIPIR_TASK_ESTIMATE`     | `estimate`      |
   | `TAIPIR_TASK_FILE_PATH`    | file path on disk |

   Empty fields are not set in the environment.

3. Signal the outcome with an exit code.

   | Exit code | Meaning                        | What taipir does                        |
   |-----------|--------------------------------|-----------------------------------------|
   | `0`       | Task completed successfully    | Moves task lane to `done`               |
   | `2`       | Task is blocked, try again later | Moves task lane back to `todo`        |
   | any other | Task failed                    | Leaves lane unchanged, reports an error |

   Use exit code `2` (not `1`) to indicate a blocked state — `1` is treated as a
   generic failure.

4. (Optional) Configure a custom script directory in `.taipir.toml`.

   ```toml
   [executors.local]
   script_dir = "scripts/my-executor"
   ```

   The executor will then look for `scripts/my-executor/run.sh` instead of the default
   location.

5. (Optional) Set `executor: local` in the task's frontmatter.

   The `local` executor is the default. You only need to set this field explicitly if
   you have multiple executor types configured:

   ```yaml
   ---
   name: my-task
   lane: todo
   executor: local
   ---
   ```

6. Execute the task.

   ```bash
   taipir execute my-task
   ```

   Expected output (success):

   ```
   Executing task "my-task" with executor "local"
   Running task: my-task
   Current lane: in-progress
   Result: done
   ```

### Verify

After a successful run, confirm the task moved to `done`:

```bash
taipir show my-task
```

The `Lane` field should read `done`. If you check the `.md` file, the `lane` frontmatter
field will also reflect the updated value.

### Troubleshooting

**`no run script found in .taipir/executors/local (looked for run.sh / run.bat)`**
The script directory exists but `run.sh` is missing, or the directory itself does not
exist. Run `mkdir -p .taipir/executors/local` and place `run.sh` there, or set
`script_dir` in `.taipir.toml` to point at the correct directory.

**`task "my-task" is blocked by "other-task" (lane: todo)`**
The task has an unmet dependency. Move `other-task` to the `done` lane (or whichever
lane is configured as complete) before executing `my-task`.

**`script exited with error: exit status 1`**
The script exited with a non-zero, non-2 code. Check the script's stderr output (it is
forwarded directly to your terminal) to diagnose the failure. Fix the underlying issue
and re-run `taipir execute`.

**Task lane does not update after running**
Ensure `run.sh` is executable (`chmod +x run.sh`). A permission error causes the
executor to fail before it can update the lane.
