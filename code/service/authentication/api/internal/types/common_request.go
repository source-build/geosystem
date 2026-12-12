package types

type PageRequest struct {
	Page     int `form:"page" json:"page" validate:"required,min=1"`
	PageSize int `form:"page_size" json:"page_size" validate:"required,min=5,max=50"`
}

func (p *PageRequest) Offset() int {
	return (p.Page - 1) * p.PageSize
}
