package models

type User struct {
	Id           string `json:"id"`
	TelegramId   string `json:"telegram_id"`
	LanguageCode string `json:"language_code"`
	FullName     string `json:"full_name"`
	Birthday     string `json:"birthday"`
	PhoneNumber  string `json:"phone_number"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type UserPrimaryKey struct {
	Id string `json:"id"`
}

type UserTelegramId struct {
	TelegramId string `json:"telegram_id"`
}

type CreateUser struct {
	TelegramId   string `json:"telegram_id"`
	LanguageCode string `json:"language_code"`
	FullName     string `json:"full_name"`
	Birthday     string `json:"birthday"`
	PhoneNumber  string `json:"phone_number"`
}

type GetListUserRequest struct {
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
	Search string `json:"search"`
}

type GetListUserResponse struct {
	Count int     `json:"count"`
	Users []*User `json:"data"`
}
