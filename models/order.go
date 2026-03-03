package models

type OrderStatus string

const (
	Pending   OrderStatus = "pending"
	Accepted  OrderStatus = "accepted"
	Cancelled OrderStatus = "cancelled"
)

type PaymentMethod string

const (
	Cash PaymentMethod = "cash"
	Card PaymentMethod = "card"
)

type Order struct {
	Id                 string        `json:"id"`
	OwnerId            string        `json:"owner_id"`
	IsAdmin            bool          `json:"is_admin"`
	Date               string        `json:"date"`
	Time               []string      `json:"time"`
	Price              int           `json:"price"`
	PaymentImg         string        `json:"img_url"`
	Status             OrderStatus   `json:"status"`
	PaymentMethod      PaymentMethod `json:"payment_method"`
	Reason             string        `json:"reason"`
	ComplexId          string        `json:"complex_id"`
	ComplexName        string        `json:"complex_name"`
	ComplexAddress     string        `json:"complex_address"`
	UserId             string        `json:"client_id"`
	PhoneNumber        string        `json:"phone_number"`
	ClientTelegramId   string        `json:"telegram_id"`
	OwnerPhoneNumber   string        `json:"owner_phone_number"`
	ClientLanguageCode string        `json:"language_code"`
	CreatedAt          string        `json:"created_at"`
	UpdatedAt          string        `json:"updated_at"`
}

type CreateOrder struct {
	OwnerId       string        `json:"owner_id"`
	Date          string        `json:"date"`
	Time          []string      `json:"time"`
	PaymentMethod PaymentMethod `json:"payment_method"`
	ComplexId     string        `json:"complex_id"`
	PhoneNumber   string        `json:"phone_number"`
}

type OrderPrimaryKey struct {
	Id string `json:"id"`
}

type GetListOrderRequest struct {
	OwnerId          string `json:"owner_id"`
	IsHistoryRequest bool   `json:"is_history_request"`
	Offset           int    `json:"offset"`
	Limit            int    `json:"limit"`
}

type GetListOrderResponse struct {
	Count  int      `json:"count"`
	Orders []*Order `json:"datas"`
}

type GetFreeTimeSlotsRequest struct {
	Date      string `json:"date"`
	ComplexId string `json:"complex_id"`
}

type GetFreeTimeSlotsResponse struct {
	FreeTimeSlots []string `json:"free_time_slots"`
}

type CalculateTimeSlotsRequest struct {
	ComplexId string `json:"complex_id"`
}

type CalculateTimeSlotsResponse struct {
	TimeSlots []string `json:"time_slots"`
}

type CheckTimeRequest struct {
	Day       string   `json:"day"`
	TimeSlots []string `json:"time_slots"`
	ComplexId string   `json:"complex_id"`
}

type CheckTimeResponse struct {
	Exists bool `json:"exists"`
}
