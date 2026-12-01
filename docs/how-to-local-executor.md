## How to Run a Task with the Local Executor

Execute a task by running a shell script on the local machine, with the task's fields
passed as environment variables. The script controls the outcome by its exit code.

### Prerequisites

- A taipir project with a built index (`taipir build` has been run).
- The task you want to execute exists in the database and is not blocked by incomplete
  dependencies (see [How taipir decides a dependency is complete](#how-taipir-decides-a-dependency-is-complete)).
- To have a successful run move the task, the task's board needs a lane marked
  `completed: true` (see step 3).

### Steps

1. Create the script directory.

   By default the local executor looks in `taipir/executors/local/`, relative to the
   directory you run `taipir execute` from. Create it if it does not already exist:

   ```bash
   mkdir -p taipir/executors/local
   ```

   To use a different directory, set `script_dir` in `taipir.toml` (see step 4).

2. Write a `run.sh` script that does the work.

   ```bash
   cat > taipir/executors/local/run.sh << 'EOF'
   #!/bin/sh
   set -e

   echo "Running task: $TAIPIR_TASK_NAME"
   echo "Current lane: $TAIPIR_TASK_LANE"

   # --- do the real work here ---

   exit 0   # signal success
   EOF
   chmod +x taipir/executors/local/run.sh
   ```

   The script receives the task's fields as environment variables with a `TAIPIR_TASK_`
   prefix. Available variables:

   | Variable                   | Task field      |
   |----------------------------|-----------------|
   | `TAIPIR_TASK_NAME`         | `name`          |
   | `TAIPIR_TASK_LANE`         | `lane`          |
   | `TAIPIR_TASK_DESCRIPTION`  | `description`   |
   | `TAIPIR_TASK_STATUS`       | `status`        |
   | `TAIPIR_TASK_TAGS`         | `tags`          |
   | `TAIPIR_TASK_CREATED_AT`   | `created-at`    |
   | `TAIPIR_TASK_CREATED_BY`   | `created-by`    |
   | `TAIPIR_TASK_ASSIGNED_TO`  | `assigned-to`   |
   | `TAIPIR_TASK_PRIORITY`     | `priority`      |
   | `TAIPIR_TASK_PARENT`       | `parent`        |
   | `TAIPIR_TASK_DEPENDS_ON`   | `depends-on`    |
   | `TAIPIR_TASK_RELATED`      | `related`       |
   | `TAIPIR_TASK_DUE_DATE`     | `due-date`      |
   | `TAIPIR_TASK_ESTIMATE`     | `estimate`      |
   | `TAIPIR_TASK_EXECUTOR`     | `executor`      |
   | `TAIPIR_TASK_FILE_PATH`    | file path on disk |

   Empty fields are not set in the environment. The task's `board` is not passed as a
   variable; a script that needs it can read it from the file at `TAIPIR_TASK_FILE_PATH`.

   `taipir execute` runs the script with the task's lane as it is. It does not move the
   task anywhere before the script starts.

3. Signal the outcome with an exit code.

   | Exit code | Meaning                          | What taipir does                                                              |
   |-----------|----------------------------------|-------------------------------------------------------------------------------|
   | `0`       | Task completed successfully      | Moves the task to its board's first `completed` lane; reports `Result: done`  |
   | `2`       | Task is blocked, try again later | Leaves the lane unchanged; reports `Result: blocked`                          |
   | any other | Task failed                      | Leaves the lane unchanged; reports `Result: failed` and an error              |

   Use exit code `2` (not `1`) to indicate a blocked state — `1` is treated as a
   generic failure.

   "Its board's first `completed` lane" is the first lane, in lane order, whose Lane file
   has `completed: true` in its frontmatter — for example `boards/main/done.md`:

   ```markdown
   ---
   order: 5
   completed: true
   ---
   ```

   The lane's name does not matter. If the task has no `board`, names a board that does
   not exist, or its board has no `completed` lane, a successful run still reports
   `Result: done` but the task's lane is left unchanged: taipir does not guess where
   finished work goes.

4. (Optional) Configure a custom script directory in `taipir.toml`.

   ```toml
   [executors.local]
   script_dir = "scripts/my-executor"
   ```

   The executor will then look for `scripts/my-executor/run.sh` instead of the default
   location. A relative `script_dir` is also relative to the directory you run
   `taipir execute` from.

5. (Optional) Set `executor: local` in the task's frontmatter.

   The `local` executor is the default. You only need to set this field explicitly if
   you have multiple executor types configured:

   ```yaml
   ---
   name: my-task
   board: main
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
   Current lane: todo
   Result: done
   ```

### Verify

After a successful run, confirm the task moved to its board's `completed` lane:

```bash
taipir show my-task
```

With the `done.md` Lane file above, the `Lane` field should read `done`. If you check
the `.md` file, the `lane` frontmatter field will also reflect the updated value.

### How taipir decides a dependency is complete

Before running the script, `taipir execute` checks every task named in the task's
`depends-on`. A dependency is complete when the lane it is in is marked
`completed: true` **on the dependency's own board**. Lane names play no part: a lane
called `done` without `completed: true` does not count, and a lane called `shipped`
with it does.

A dependency with no `board`, no `lane`, or a board or lane that does not exist is
not complete. There is no other way to mark a task finished, so a finished task that
has been taken off its lane will block the tasks that depend on it.

### Troubleshooting

**`no run script found in taipir/executors/local (looked for run.sh / run.bat)`**
The script directory exists but `run.sh` is missing, the directory itself does not
exist, or you ran `taipir execute` from a different directory. Run
`mkdir -p taipir/executors/local` and place `run.sh` there, or set `script_dir` in
`taipir.toml` to point at the correct directory.

**`task "my-task" is blocked by "other-task" (board: main, lane: todo)`**
The task has an unmet dependency. Move `other-task` to a lane of its board that is
marked `completed: true` before executing `my-task`. If `other-task` is already in the
lane you think of as finished, add `completed: true` to that lane's Lane file.

**`script exited with error: exit status 1`**
The script exited with a non-zero, non-2 code. Check the script's stderr output (it is
forwarded directly to your terminal) to diagnose the failure. Fix the underlying issue
and re-run `taipir execute`.

**Task lane does not update after running**
Check that the task has a `board`, and that the board has a lane with
`completed: true` — without one a successful run leaves the lane alone. Also ensure
`run.sh` is executable (`chmod +x run.sh`): a permission error makes the run fail, and
a failed run never changes the lane.
