package model

type MessageResponse struct {
	Message string `json:"message" example:"gin server is running"`
}

type StatusResponse struct {
	Status string `json:"status" example:"ok"`
}

// ErrorResponse is the common shape returned by HTTP handlers on failure.
type ErrorResponse struct {
	Title  string `json:"title" example:"Service Unavailable"`
	Status int    `json:"status" example:"503"`
	Detail string `json:"detail" example:"PostgreSQL is unavailable"`
}
