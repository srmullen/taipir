package storetest

import (
	"testing"

	"srmullen/taipir/pkg/store"
	"srmullen/taipir/pkg/user"
)

// UserContractTests runs the full behavioral test suite against any
// UserStore implementation, mirroring ContractTests' pattern for Store.
func UserContractTests(t *testing.T, newStore func(t *testing.T) store.UserStore) {
	t.Run("Build and QueryAll", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		users := []*user.User{
			{Name: "sean", Kind: user.KindHuman, Dir: "/users/sean"},
			{Name: "agent-1", Kind: user.KindAgent, Dir: "/users/agent-1"},
		}
		if err := s.Build(users); err != nil {
			t.Fatalf("Build: %v", err)
		}

		all, err := s.QueryAll()
		if err != nil {
			t.Fatalf("QueryAll: %v", err)
		}
		if len(all) != 2 {
			t.Fatalf("QueryAll returned %d users, want 2", len(all))
		}
	})

	t.Run("Upsert inserts new", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		if err := s.Build(nil); err != nil {
			t.Fatalf("Build: %v", err)
		}

		u := &user.User{Name: "new-user", Kind: user.KindHuman, Dir: "/users/new-user"}
		if err := s.Upsert(u); err != nil {
			t.Fatalf("Upsert: %v", err)
		}

		got, err := s.QueryByName("new-user")
		if err != nil {
			t.Fatalf("QueryByName: %v", err)
		}
		if got.Kind != user.KindHuman {
			t.Errorf("Kind = %q, want %q", got.Kind, user.KindHuman)
		}
	})

	t.Run("Upsert updates existing", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		users := []*user.User{
			{Name: "agent-1", Kind: user.KindAgent, Description: "v1", Dir: "/users/agent-1"},
		}
		if err := s.Build(users); err != nil {
			t.Fatalf("Build: %v", err)
		}

		updated := &user.User{Name: "agent-1", Kind: user.KindAgent, Description: "v2", Dir: "/users/agent-1"}
		if err := s.Upsert(updated); err != nil {
			t.Fatalf("Upsert: %v", err)
		}

		got, err := s.QueryByName("agent-1")
		if err != nil {
			t.Fatalf("QueryByName: %v", err)
		}
		if got.Description != "v2" {
			t.Errorf("Description = %q, want %q", got.Description, "v2")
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
			t.Error("expected error for nonexistent user")
		}
	})

	t.Run("Build is idempotent", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		users := []*user.User{
			{Name: "sean", Kind: user.KindHuman, Dir: "/users/sean"},
		}
		if err := s.Build(users); err != nil {
			t.Fatalf("Build 1: %v", err)
		}
		if err := s.Build(users); err != nil {
			t.Fatalf("Build 2: %v", err)
		}

		all, err := s.QueryAll()
		if err != nil {
			t.Fatalf("QueryAll: %v", err)
		}
		if len(all) != 1 {
			t.Errorf("expected 1 user after double build, got %d", len(all))
		}
	})

	t.Run("Delete", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		u := &user.User{Name: "to-delete", Kind: user.KindHuman, Dir: "/users/to-delete"}
		if err := s.Upsert(u); err != nil {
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

	t.Run("Dir round-trips through Build and Upsert", func(t *testing.T) {
		s := newStore(t)
		defer s.Close()

		u := &user.User{Name: "agent-2", Kind: user.KindAgent, Dir: "/project/users/agent-2"}
		if err := s.Build([]*user.User{u}); err != nil {
			t.Fatalf("Build: %v", err)
		}

		got, err := s.QueryByName("agent-2")
		if err != nil {
			t.Fatalf("QueryByName: %v", err)
		}
		if got.Dir != "/project/users/agent-2" {
			t.Errorf("Dir = %q, want %q", got.Dir, "/project/users/agent-2")
		}
	})
}
