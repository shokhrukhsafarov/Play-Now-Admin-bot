package models

type Region struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	NameUz    string `json:"name_uz"`
	NameRu    string `json:"name_ru"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type GetListRegionRequest struct {
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
	Search string `json:"search"`
}

type GetListRegionResponse struct {
	Count   int       `json:"count"`
	Regions []*Region `json:"datas"`
}
