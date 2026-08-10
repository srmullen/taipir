package store

import "srmullen/taipir/pkg/user"

// UserStore defines the contract for user persistence backends. It is a
// separate interface from Store rather than an extension of it: Store is
// scoped to task persistence (its Children/Blockers/Unblocked/QueryByLane/
// QueryByBoard methods exist specifically for Task's hierarchy and
// partitioning, neither of which User has). See
// docs/adr/0020-user-sqlite-store.md.
type UserStore interface {
	// Close releases any resources held by the store.
	Close() error

	// Build drops all existing data and inserts the provided users.
	Build(users []*user.User) error

	// Upsert inserts or updates a single user.
	Upsert(u *user.User) error

	// QueryAll returns all users.
	QueryAll() ([]*user.User, error)

	// QueryByName returns a single user by name, or an error if not found.
	QueryByName(name string) (*user.User, error)

	// Delete removes a user by name. Returns nil if the user did not exist.
	Delete(name string) error
}
