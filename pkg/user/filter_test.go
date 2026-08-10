package user

import "testing"

func TestFilter_Apply(t *testing.T) {
	users := []*User{
		{Name: "sean", Kind: KindHuman},
		{Name: "agent-1", Kind: KindAgent},
		{Name: "agent-2", Kind: KindAgent},
	}

	all := Filter{}.Apply(users)
	if len(all) != 3 {
		t.Errorf("zero-value Filter: got %d users, want 3", len(all))
	}

	agents := Filter{Kind: KindAgent}.Apply(users)
	if len(agents) != 2 {
		t.Fatalf("Kind=agent: got %d users, want 2", len(agents))
	}
	for _, u := range agents {
		if u.Kind != KindAgent {
			t.Errorf("got user %q with Kind %q, want %q", u.Name, u.Kind, KindAgent)
		}
	}

	humans := Filter{Kind: KindHuman}.Apply(users)
	if len(humans) != 1 || humans[0].Name != "sean" {
		t.Errorf("Kind=human: got %v, want [sean]", humans)
	}
}
