package domain

type Inventory struct {
	ProductID      string `json:"product_id"`
	AvailableStock int    `json:"available_stock"`
	ReservedStock  int    `json:"reserved_stock"`
}
