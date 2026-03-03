package models

type DayOfWeek string

const (
	Monday    DayOfWeek = "Monday"
	Tuesday   DayOfWeek = "Tuesday"
	Wednesday DayOfWeek = "Wednesday"
	Thursday  DayOfWeek = "Thursday"
	Friday    DayOfWeek = "Friday"
	Saturday  DayOfWeek = "Saturday"
	Sunday    DayOfWeek = "Sunday"
)

type LongTerm struct {
	Id          string    `json:"id"`
	OwnerId     string    `json:"owner_id"`
	UserId      string    `json:"client_id"`
	PhoneNumber string    `json:"phone_number"`
	Day         DayOfWeek `json:"day"`
	Time        []string  `json:"time"`
	Complex     *Complex  `json:"complex"`
	CreatedAt   string    `json:"created_at"`
	UpdatedAt   string    `json:"updated_at"`
}

type LongTermPrimaryKey struct {
	Id string `json:"id"`
}

type CreateLongTerm struct {
	OwnerId     string    `json:"owner_id"`
	UserId      string    `json:"client_id"`
	PhoneNumber string    `json:"phone_number"`
	Day         DayOfWeek `json:"day"`
	Time        []string  `json:"time"`
	ComplexId   string    `json:"complex_id"`
}

type GetListLongTermRequest struct {
	OwnerId   string    `json:"owner_id"`
	Day       DayOfWeek `json:"day"`
	ComplexId string    `json:"complex_id"`
}

type GetListLongTermResponse struct {
	Count     int         `json:"count"`
	LongTerms []*LongTerm `json:"datas"`
}
