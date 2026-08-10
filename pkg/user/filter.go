package user

// Filter holds equality predicates for narrowing a user list. A zero-value
// Filter matches every user.
type Filter struct {
	Kind string
}

// Apply returns the subset of users matching every non-empty field in f.
// A zero-value Filter returns users unchanged.
func (f Filter) Apply(users []*User) []*User {
	if f.Kind == "" {
		return users
	}

	var filtered []*User
	for _, u := range users {
		if u.Kind != f.Kind {
			continue
		}
		filtered = append(filtered, u)
	}
	return filtered
}
