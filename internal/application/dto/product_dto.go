package dto

type ProductItem struct {
	Id          int           `json:"id"`
	Title       string        `json:"title"`
	Price       float64       `json:"price"`
	Description string        `json:"description"`
	Category    string        `json:"category"`
	Brand       string        `json:"brand"`
	Stock       int           `json:"stock"`
	Image       string        `json:"image"`
	Specs       ProductSpecs  `json:"specs"`
	Rating      ProductRating `json:"rating"`
}

type ProductSpecs struct {
	Color   string `json:"color"`
	Weight  string `json:"weight"`
	Storage string `json:"storage"`
}

type ProductRating struct {
	Rate  float64 `json:"rate"`
	Count int     `json:"count"`
}

type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type ProductResponse struct {
	Data       []ProductItem `json:"data"`
	Pagination Pagination    `json:"pagination"`
}
