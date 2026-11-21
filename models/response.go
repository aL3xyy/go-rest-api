package models

type APIResponse struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

type HelloRequest struct {
	Name string `json:"name"`
}
