package service

type ReserveRequest struct {
	OrderID string        `json:"order_id"`
	Items   []ReserveItem `json:"items"`
}

type ReserveItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type UpdateRequest struct {
	AvailableStock int `json:"available_stock" binding:"required,min=0"`
}
