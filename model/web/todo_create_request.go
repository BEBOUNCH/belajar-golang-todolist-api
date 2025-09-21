package web

type TodoCreateRequest struct {
	Title string `validate:"required,min=1,max=255" json:"title"`
}
