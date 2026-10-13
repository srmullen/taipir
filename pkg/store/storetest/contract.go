// Package storetest provides reusable contract tests for store.Store implementations.
package storetest

import (
	"testing"

	"srmullen/taipir/pkg/store"
	"srmullen/taipir/pkg/task"
)

// ContractTests runs the full behavioral test suite against any Store implementation.
func ContractTests(t *testing.T, newStore func(t *testing.T) store.Store) {
	t.Run("Build and QueryAll", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		tasks := []*task.Task{
			{Name: "task-a", Lane: "backlog", FilePath: "a.md"},
			{Name: "task-b", Lane: "done", FilePath: "b.md"},
		}
		if err := s.Build(tasks); err != nil {
			t.Fatalf("Build: %v", err)
		}

		all, err := s.QueryAll()
		if err != nil {
			t.Fatalf("QueryAll: %v", err)
		}
		if len(all) != 2 {
			t.Fatalf("QueryAll returned %d tasks, want 2", len(all))
		}
	})

	t.Run("Upsert inserts new", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		if err := s.Build(nil); err != nil {
			t.Fatalf("Build: %v", err)
		}

		tk := &task.Task{Name: "new-task", Lane: "todo", FilePath: "new.md"}
		if err := s.Upsert(tk); err != nil {
			t.Fatalf("Upsert: %v", err)
		}

		got, err := s.QueryByName("new-task")
		if err != nil {
			t.Fatalf("QueryByName: %v", err)
		}
		if got.Lane != "todo" {
			t.Errorf("Lane = %q, want %q", got.Lane, "todo")
		}
	})

	t.Run("Upsert updates existing", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		tasks := []*task.Task{
			{Name: "task-a", Lane: "backlog", FilePath: "a.md"},
		}
		if err := s.Build(tasks); err != nil {
			t.Fatalf("Build: %v", err)
		}

		updated := &task.Task{Name: "task-a", Lane: "done", Status: "shipped", FilePath: "a.md"}
		if err := s.Upsert(updated); err != nil {
			t.Fatalf("Upsert: %v", err)
		}

		got, err := s.QueryByName("task-a")
		if err != nil {
			t.Fatalf("QueryByName: %v", err)
		}
		if got.Lane != "done" {
			t.Errorf("Lane = %q, want %q", got.Lane, "done")
		}
		if got.Status != "shipped" {
			t.Errorf("Status = %q, want %q", got.Status, "shipped")
		}
	})

	t.Run("QueryByLane filters", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		tasks := []*task.Task{
			{Name: "task-a", Lane: "backlog", FilePath: "a.md"},
			{Name: "task-b", Lane: "done", FilePath: "b.md"},
			{Name: "task-c", Lane: "backlog", FilePath: "c.md"},
		}
		if err := s.Build(tasks); err != nil {
			t.Fatalf("Build: %v", err)
		}

		got, err := s.QueryByLane("backlog")
		if err != nil {
			t.Fatalf("QueryByLane: %v", err)
		}
		if len(got) != 2 {
			t.Errorf("QueryByLane(backlog) returned %d, want 2", len(got))
		}
	})

	t.Run("QueryByName not found", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		if err := s.Build(nil); err != nil {
			t.Fatalf("Build: %v", err)
		}

		_, err := s.QueryByName("nonexistent")
		if err == nil {
			t.Error("expected error for nonexistent task")
		}
	})

	t.Run("Build is idempotent", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		tasks := []*task.Task{
			{Name: "task-a", Lane: "backlog", FilePath: "a.md"},
		}
		if err := s.Build(tasks); err != nil {
			t.Fatalf("Build 1: %v", err)
		}
		if err := s.Build(tasks); err != nil {
			t.Fatalf("Build 2: %v", err)
		}

		all, err := s.QueryAll()
		if err != nil {
			t.Fatalf("QueryAll: %v", err)
		}
		if len(all) != 1 {
			t.Errorf("expected 1 task after double build, got %d", len(all))
		}
	})

	t.Run("Children", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		tasks := []*task.Task{
			{Name: "epic-1", Lane: "backlog", FilePath: "e.md"},
			{Name: "child-a", Lane: "todo", Parent: "epic-1", FilePath: "ca.md"},
			{Name: "child-b", Lane: "todo", Parent: "epic-1", FilePath: "cb.md"},
			{Name: "other", Lane: "done", FilePath: "o.md"},
		}
		if err := s.Build(tasks); err != nil {
			t.Fatalf("Build: %v", err)
		}

		children, err := s.Children("epic-1")
		if err != nil {
			t.Fatalf("Children: %v", err)
		}
		if len(children) != 2 {
			t.Errorf("Children(epic-1) = %d, want 2", len(children))
		}
	})

	t.Run("Blockers", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		tasks := []*task.Task{
			{Name: "dep-1", Lane: "backlog", FilePath: "d1.md"},
			{Name: "dep-2", Lane: "todo", FilePath: "d2.md"},
			{Name: "blocked", Lane: "backlog", DependsOn: "dep-1, dep-2", FilePath: "b.md"},
		}
		if err := s.Build(tasks); err != nil {
			t.Fatalf("Build: %v", err)
		}

		blockers, err := s.Blockers("blocked")
		if err != nil {
			t.Fatalf("Blockers: %v", err)
		}
		if len(blockers) != 2 {
			t.Errorf("Blockers(blocked) = %d, want 2", len(blockers))
		}
	})

	t.Run("Delete", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		tk := &task.Task{Name: "to-delete", Lane: "todo", FilePath: "del.md"}
		if err := s.Upsert(tk); err != nil {
			t.Fatalf("Upsert: %v", err)
		}

		if err := s.Delete("to-delete"); err != nil {
			t.Fatalf("Delete: %v", err)
		}

		if _, err := s.QueryByName("to-delete"); err == nil {
			t.Error("expected error after Delete, got nil")
		}

		// idempotent second delete
		if err := s.Delete("to-delete"); err != nil {
			t.Fatalf("second Delete: %v", err)
		}
	})

	t.Run("Unblocked", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		tasks := []*task.Task{
			{Name: "dep-done", Lane: "done", FilePath: "dd.md"},
			{Name: "free", Lane: "backlog", FilePath: "f.md"},
			{Name: "blocked-by-done", Lane: "todo", DependsOn: "dep-done", FilePath: "bd.md"},
			{Name: "still-blocked", Lane: "todo", DependsOn: "free", FilePath: "sb.md"},
		}
		if err := s.Build(tasks); err != nil {
			t.Fatalf("Build: %v", err)
		}

		unblocked, err := s.Unblocked([]string{"done"})
		if err != nil {
			t.Fatalf("Unblocked: %v", err)
		}

		names := make(map[string]bool)
		for _, tk := range unblocked {
			names[tk.Name] = true
		}
		if len(unblocked) != 3 {
			t.Errorf("Unblocked = %d tasks %v, want 3", len(unblocked), names)
		}
		if names["still-blocked"] {
			t.Error("still-blocked should not be unblocked")
		}
	})

	t.Run("QueryByBoard filters", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		tasks := []*task.Task{
			{Name: "default-a", Lane: "backlog", Board: "", FilePath: "a.md"},
			{Name: "proja-1", Lane: "triage", Board: "proja", FilePath: "proja/p1.md"},
			{Name: "proja-2", Lane: "triage", Board: "proja", FilePath: "proja/p2.md"},
			{Name: "projb-1", Lane: "todo", Board: "projb", FilePath: "projb/b1.md"},
		}
		if err := s.Build(tasks); err != nil {
			t.Fatalf("Build: %v", err)
		}

		got, err := s.QueryByBoard("proja")
		if err != nil {
			t.Fatalf("QueryByBoard: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("QueryByBoard(proja) returned %d, want 2", len(got))
		}
		for _, tk := range got {
			if tk.Board != "proja" {
				t.Errorf("got task %q with Board %q, want %q", tk.Name, tk.Board, "proja")
			}
		}

		defaultBoard, err := s.QueryByBoard("")
		if err != nil {
			t.Fatalf("QueryByBoard(\"\"): %v", err)
		}
		if len(defaultBoard) != 1 || defaultBoard[0].Name != "default-a" {
			t.Errorf("QueryByBoard(\"\") = %v, want [default-a]", defaultBoard)
		}
	})

	t.Run("QueryAll combines all boards with Board populated", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		tasks := []*task.Task{
			{Name: "default-a", Lane: "backlog", Board: "", FilePath: "a.md"},
			{Name: "proja-1", Lane: "triage", Board: "proja", FilePath: "proja/p1.md"},
		}
		if err := s.Build(tasks); err != nil {
			t.Fatalf("Build: %v", err)
		}

		all, err := s.QueryAll()
		if err != nil {
			t.Fatalf("QueryAll: %v", err)
		}
		if len(all) != 2 {
			t.Fatalf("QueryAll returned %d, want 2", len(all))
		}

		boardByName := make(map[string]string)
		for _, tk := range all {
			boardByName[tk.Name] = tk.Board
		}
		if boardByName["default-a"] != "" {
			t.Errorf("default-a Board = %q, want empty", boardByName["default-a"])
		}
		if boardByName["proja-1"] != "proja" {
			t.Errorf("proja-1 Board = %q, want %q", boardByName["proja-1"], "proja")
		}
	})

	// Board and lane are optional, unvalidated references: every set/unset
	// combination is stored and read back exactly as given (ADR-0028).
	t.Run("Board and lane are optional", func(t *testing.T) {
		combos := []*task.Task{
			{Name: "neither", FilePath: "n.md"},
			{Name: "lane-only", Lane: "nowhere", FilePath: "l.md"},
			{Name: "board-only", Board: "ghost", FilePath: "b.md"},
			{Name: "both", Board: "ghost", Lane: "nowhere", FilePath: "bl.md"},
		}

		check := func(t *testing.T, s store.Store) {
			t.Helper()
			for _, want := range combos {
				got, err := s.QueryByName(want.Name)
				if err != nil {
					t.Fatalf("QueryByName(%s): %v", want.Name, err)
				}
				if got.Board != want.Board || got.Lane != want.Lane {
					t.Errorf("%s: board=%q lane=%q, want board=%q lane=%q",
						want.Name, got.Board, got.Lane, want.Board, want.Lane)
				}
			}

			onGhost, err := s.QueryByBoard("ghost")
			if err != nil {
				t.Fatalf("QueryByBoard: %v", err)
			}
			if len(onGhost) != 2 {
				t.Errorf("QueryByBoard(ghost) returned %d, want 2", len(onGhost))
			}
			inNowhere, err := s.QueryByLane("nowhere")
			if err != nil {
				t.Fatalf("QueryByLane: %v", err)
			}
			if len(inNowhere) != 2 {
				t.Errorf("QueryByLane(nowhere) returned %d, want 2", len(inNowhere))
			}
		}

		t.Run("Build", func(t *testing.T) {
			s := newStore(t)
			defer s.Close()
			if err := s.Build(combos); err != nil {
				t.Fatalf("Build: %v", err)
			}
			check(t, s)
		})

		t.Run("Upsert", func(t *testing.T) {
			s := newStore(t)
			defer s.Close()
			for _, tk := range combos {
				if err := s.Upsert(tk); err != nil {
					t.Fatalf("Upsert(%s): %v", tk.Name, err)
				}
			}
			check(t, s)
		})
	})

	t.Run("Upsert can clear board and lane", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		if err := s.Upsert(&task.Task{Name: "task-a", Board: "proja", Lane: "triage", FilePath: "a.md"}); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
		if err := s.Upsert(&task.Task{Name: "task-a", FilePath: "a.md"}); err != nil {
			t.Fatalf("Upsert: %v", err)
		}

		got, err := s.QueryByName("task-a")
		if err != nil {
			t.Fatalf("QueryByName: %v", err)
		}
		if got.Board != "" || got.Lane != "" {
			t.Errorf("board=%q lane=%q, want both empty", got.Board, got.Lane)
		}
	})

	t.Run("Changing board leaves lane untouched", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		if err := s.Upsert(&task.Task{Name: "task-a", Board: "proja", Lane: "triage", FilePath: "a.md"}); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
		if err := s.Upsert(&task.Task{Name: "task-a", Board: "projb", Lane: "triage", FilePath: "a.md"}); err != nil {
			t.Fatalf("Upsert: %v", err)
		}

		got, err := s.QueryByName("task-a")
		if err != nil {
			t.Fatalf("QueryByName: %v", err)
		}
		if got.Board != "projb" || got.Lane != "triage" {
			t.Errorf("board=%q lane=%q, want board=projb lane=triage", got.Board, got.Lane)
		}
	})
}
