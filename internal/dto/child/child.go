package child

type CreateInput struct {
	Name      string `json:"name" binding:"required,max=80"`
	BirthDate string `json:"birth_date" binding:"required"`
	Sex       string `json:"sex" binding:"required,oneof=F M"`
}
