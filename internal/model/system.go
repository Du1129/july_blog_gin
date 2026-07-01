package model

type MessageResponse struct {
	Message string `json:"message" doc:"Service status message" example:"gin server is running"`
}

type MessageOutput struct {
	Body MessageResponse
}

type StatusResponse struct {
	Status string `json:"status" doc:"Current service status" example:"ok"`
}

type StatusOutput struct {
	Body StatusResponse
}
