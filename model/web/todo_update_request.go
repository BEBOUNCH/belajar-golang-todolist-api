package web

type TodoUpdateRequest struct {
	Id          int    `validate:"required" json:"id"`
	Title       string `validate:"required,min=1,max=255" json:"title"`
	IsCompleted bool   `json:"is_completed"`
}
