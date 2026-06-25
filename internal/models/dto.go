package models

type RegisterRequest struct {
	Name     string `json:"name" example:"John Doe"`
	Email    string `json:"email" example:"john@example.com"`
	Password string `json:"password" example:"secret123"`
}

type LoginRequest struct {
	Email    string `json:"email" example:"john@example.com"`
	Password string `json:"password" example:"secret123"`
}

type AuthResponse struct {
	Token string `json:"token"`
}

type NoteRequest struct {
	Title   string `json:"title" example:"Meeting notes"`
	Content string `json:"content" example:"Discuss API implementation"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"invalid request"`
}
