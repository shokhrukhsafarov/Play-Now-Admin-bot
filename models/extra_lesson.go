package models

type ExtraLesson struct {
	Id        string    `json:"id"`
	OwnerId   string    `json:"owner_id"`
	Day       DayOfWeek `json:"day"`
	Time      []string  `json:"time"`
	Complex   *Complex  `json:"complex"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

type CreateExtraLesson struct {
	OwnerId   string    `json:"owner_id"`
	Day       DayOfWeek `json:"day"`
	Time      []string  `json:"time"`
	ComplexId string    `json:"complex_id"`
}

type ExtraLessonPrimaryKey struct {
	Id string `json:"id"`
}

type GetListExtraLessonRequest struct {
	OwnerId   string    `json:"owner_id"`
	Day       DayOfWeek `json:"day"`
	ComplexId string    `json:"complex_id"`
}

type GetListExtraLessonResponse struct {
	Count        int            `json:"count"`
	ExtraLessons []*ExtraLesson `json:"datas"`
}
