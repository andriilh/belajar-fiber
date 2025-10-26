package dto

type BookData struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	ISBN        string `json:"isbn"`
	Description string `json:"description"`
}

type CreateBookRequest struct {
	Title       string `json:"title" validate:"required"`
	ISBN        string `json:"isbn" validate:"required"`
	Description string `json:"description"`
}

type UpdateBookRequest struct {
	ID          string `json:"-"`
	Title       string `json:"title" validate:"required"`
	ISBN        string `json:"isbn" validate:"required"`
	Description string `json:"description" validate:"required"`
}
