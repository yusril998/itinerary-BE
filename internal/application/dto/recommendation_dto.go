package dto

type RecommendationRequestV2 struct {
	Title string `json:"title" validate:"required"`
}

type RecommendationResponseV2 struct {
	UUID    string `json:"uuid"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Cost    string `json:"cost"`
}
