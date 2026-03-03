package models

type Complex struct {
	Id          string   `json:"id"`
	OwnerId     string   `json:"owner_id"`
	Name        string   `json:"name"`
	Rating      float32  `json:"rating"`
	PhoneNumber string   `json:"phone_number"`
	PlasticCard string   `json:"plastic_card"`
	ImgUrls     []string `json:"img_urls"`
	Cost        int      `json:"cost"`
	Long        float64  `json:"long"`
	Lat         float64  `json:"lat"`
	Address     string   `json:"address"`
	Description string   `json:"description"`
	Duration    int      `json:"duration_minute"`
	FromTime    string   `json:"from_time"`
	ToTime      string   `json:"to_time"`
	CategoryId  string   `json:"category_id"`
	RegionId    string   `json:"regions_id"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

type ComplexPrimaryKey struct {
	Id string `json:"id"`
}

type CreateComplex struct {
	OwnerId     string   `json:"owner_id"`
	Name        string   `json:"name"`
	PhoneNumber string   `json:"phone_number"`
	PlasticCard string   `json:"plastic_card"`
	ImgUrls     []string `json:"img_urls"`
	Cost        int      `json:"cost"`
	Long        float64  `json:"long"`
	Lat         float64  `json:"lat"`
	Address     string   `json:"address"`
	Description string   `json:"description"`
	Duration    int      `json:"duration_minute"`
	FromTime    string   `json:"from_time"`
	ToTime      string   `json:"to_time"`
	CategoryId  string   `json:"category_id"`
	RegionId    string   `json:"regions_id"`
}

type GetListComplexRequest struct {
	OwnerId string `json:"owner_id"`
	Offset  int    `json:"offset"`
	Limit   int    `json:"limit"`
}

type GetListComplexResponse struct {
	Count     int        `json:"count"`
	Complexes []*Complex `json:"datas"`
}
