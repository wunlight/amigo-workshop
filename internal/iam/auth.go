package iam

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type MeResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}
