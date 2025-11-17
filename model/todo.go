package model

import "time"

type (
	// A TODO expresses a task with its details and metadata
	TODO struct {
		ID          int64     `json:"id"`
		Subject     string    `json:"subject"`
		Description string    `json:"description"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
	}

	// A CreateTODORequest expresses the request payload for creating a TODO
	CreateTODORequest struct {
		Subject     string `json:"subject"`
		Description string `json:"description"`
	}

	// A CreateTODOResponse expresses the response payload after creating a TODO
	CreateTODOResponse struct {
		ID  int64 `json:"id"`
		TODO TODO `json:"todo"`
	}

	// A ReadTODORequest expresses the request payload for reading TODOs
	ReadTODORequest struct {
		ID int64 `json:"id"`
	}

	// A ReadTODOResponse expresses the response payload containing TODOs
	ReadTODOResponse struct {
		TODO TODO `json:"todo"`
	}

	// A UpdateTODORequest expresses the request payload for updating a TODO
	UpdateTODORequest struct {
		ID          int64  `json:"id"`
		Subject     string `json:"subject"`
		Description string `json:"description"`
	}

	// A UpdateTODOResponse expresses the response payload after updating a TODO
	UpdateTODOResponse struct {
		TODO TODO `json:"todo"`
	}

	// A DeleteTODORequest expresses the request payload for deleting TODOs
	DeleteTODORequest struct {
		ID int64 `json:"id"`
	}

	// A DeleteTODOResponse expresses the response payload after deleting TODOs
	DeleteTODOResponse struct {
	}
)
