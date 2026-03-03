package models

type Category struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	NameUz    string `json:"name_uz"`
	NameRu    string `json:"name_ru"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type GetListCategoryRequest struct {
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
	Search string `json:"search"`
}

type GetListCategoryResponse struct {
	Count      int         `json:"count"`
	Categories []*Category `json:"datas"`
}
