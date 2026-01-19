package dto

type SummaryResponse struct {
	User        UserDTO    `json:"user"`
	Permissions PermDTO    `json:"permissions"`
	Context     *VectorDTO `json:"context,omitempty"`
	Degraded    bool       `json:"degraded"`
}

type UserDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PermDTO struct {
	CanView bool `json:"canView"`
}

type VectorDTO struct {
	Snippets []string `json:"snippets"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
