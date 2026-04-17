package service

type CreateInput struct {
	Name         string  `json:"name"          binding:"required"`
	Price        float64 `json:"price"         binding:"required,gt=0"`
	InitialStock int     `json:"initial_stock"`
}

type UpdateInput struct {
	Name  *string  `json:"name"`
	Price *float64 `json:"price"`
}

type Filter struct {
	MinPrice float64
	MaxPrice float64
	Page     int
	PageSize int
}
