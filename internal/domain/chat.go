package domain

type User struct {
	ID   string
	Name string
}

type Permissions struct {
	CanView bool
}

type VectorContext struct {
	Snippets []string
}

type Summary struct {
	User        User
	Permissions Permissions
	Context     *VectorContext
	Degraded    bool
}
