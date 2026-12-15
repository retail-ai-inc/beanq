package event

type EditCommand struct {
	ID      *string `json:"id"`
	Payload *string `json:"payload" validate:"required"`
}
