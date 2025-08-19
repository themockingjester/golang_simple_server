package constants

// Body Parameter
type CreateClientParams struct {
	Name string `json:"name" binding:"required"`
}

// Query Parameter
type GetSpecificClientParams struct {
	ID   *string `form:"id,omitempty"` // pointer makes it optional
	Name *string `form:"name,omitempty"`
}

// Path parameter
type UpdateClientUsingParams struct {
	ID string `uri:"id" binding:"required"`
}

type DataToUpdateFromParam struct {
	Name string `json:"name" binding:"required"`
}

type DeleteClientUsingParam struct {
	ID string `uri:"id" binding:"required"`
}
