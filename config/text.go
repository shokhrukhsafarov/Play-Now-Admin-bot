package config

import (
	"github.com/kyokomi/emoji"
)

type Language struct {
	Uz string `json:"uz"`
	Ru string `json:"ru"`
}

var texts = map[string]Language{
	// Auth
	"welcome_msg": {
		Uz: "PlayNowAdmin ga xush kelibsiz! 🌟 Avval sizni ro'yxatdan o'tkazamiz. 📝",
		Ru: "Добро пожаловать в PlayNowAdmin! 🌟 Сначала давайте зарегистрируем вас. 📝",
	},
	"send_phone_number_msg": {
		Uz: emoji.Sprintf("Telefon raqamingizni yuboring\n\nBuning uchun \n:telephone_receiver: <b>Telefon raqamimni yuborish</b>\n tugmasini bosing"),
		Ru: emoji.Sprintf("Отправьте свой номер телефона\n\nДля этого нажмите на кнопку\n :telephone_receiver: <b>Отправить мой номер телефона</b>"),
	},
	"share_phone_number_msg": {
		Uz: emoji.Sprintf(":telephone_receiver: Telefon raqamimni yuborish"),
		Ru: emoji.Sprintf(":telephone_receiver: Отправить мой номер телефона"),
	},
	"full_name_msg": {
		Uz: emoji.Sprintf(":bust_in_silhouette: To'liq ismingizni yuboring\n\nMasalan: \"Safarov Shohrux\""),
		Ru: emoji.Sprintf(":bust_in_silhouette: Введите полное имя\n\nНапример: \"Сафаров Шохрух\""),
	},
	"wrong_name_msg": {
		Uz: emoji.Sprintf(":warning: Ism raqamlar, belgilar yoki emoji bo'lmasligi kerak"),
		Ru: emoji.Sprintf(":warning: Имя не должно содержать цифры, символы или эмоджи"),
	},
	"birthday_msg": {
		Uz: emoji.Sprintf(":birthday: Tug'ilgan kuningizni yuboring\n\nMasalan: \"28-05-2003\""),
		Ru: emoji.Sprintf(":birthday: Введите дату рождения\n\nНапример: \"28-05-2003\""),
	},
	"wrong_birthday_msg": {
		Uz: emoji.Sprintf(":warning: Tug'ilgan kuningizni notog'ri formatida kiritingis, <b>kun-oy-yil<b> formatida kiriting"),
		Ru: emoji.Sprintf(":warning: Дата введена в неправильном формате.\nПравильный формат: <b>день-месяц-год</b>"),
	},
	"success_register_msg": {
		Uz: emoji.Sprintf(":white_check_mark: Siz muvaffaqiyatli ro'yxatdan o'tdingiz!"),
		Ru: emoji.Sprintf(":white_check_mark: Вы успешно зарегистрировались!"),
	},
	"send_phone_error_msg": {
		Uz: emoji.Sprintf(":warning: <b>Telefon raqamimni yuborish</b> tugmasini bosing"),
		Ru: emoji.Sprintf(":warning: Нажмите на кнопку <b>Отправить мой номер телефона</b>"),
	},

	// Menu
	"main_menu_msg": {
		Uz: emoji.Sprintf(":arrow_down: Asosiy menyu :arrow_down:"),
		Ru: emoji.Sprintf(":arrow_down: Главное меню :arrow_down:"),
	},
	"create_complex_msg": {
		Uz: emoji.Sprintf(":heavy_plus_sign: Stadion yaratish"),
		Ru: emoji.Sprintf(":heavy_plus_sign: Создать стадион"),
	},
	"complex_list_msg": {
		Uz: emoji.Sprintf(":stadium: Komplekslar ro'yxati"),
		Ru: emoji.Sprintf(":stadium: Список комплексов"),
	},
	"active_requests_msg": {
		Uz: emoji.Sprintf(":inbox_tray: Aktiv so'rovlar"),
		Ru: emoji.Sprintf(":inbox_tray: Активные запросы"),
	},
	"history_requests_msg": {
		Uz: emoji.Sprintf(":card_index_dividers: So'rovlar tarixi"),
		Ru: emoji.Sprintf(":card_index_dividers: История запросов"),
	},
	"back_btn": {
		Uz: emoji.Sprintf(":leftwards_arrow_with_hook: Orqaga"),
		Ru: emoji.Sprintf(":leftwards_arrow_with_hook: Назад"),
	},
	"long_term_msg": {
		Uz: emoji.Sprintf(":person: Uzoq muddatli mijozlar"),
		Ru: emoji.Sprint(":person: Долгосрочные клиенты"),
	},
	"extra_lesson_msg": {
		Uz: emoji.Sprintf(":performing_arts: To'garaklar"),
		Ru: emoji.Sprint(":performing_arts: Кружки"),
	},

	// Requests
	"empty_requests_msg": {
		Uz: emoji.Sprintf("Sizda aktiv so'rovlar yo'q :mailbox_with_no_mail:"),
		Ru: emoji.Sprintf("У вас нет активных запросов :mailbox_with_no_mail:"),
	},
	"empty_history_requests_msg": {
		Uz: emoji.Sprintf("So'rovlar tarixi bo'sh :mailbox_with_no_mail:"),
		Ru: emoji.Sprintf("История запросов пуста :mailbox_with_no_mail:"),
	},
	"your_active_request_mgs": {
		Ru: emoji.Sprintf(":inbox_tray: Ваши активные запросы"),
		Uz: emoji.Sprintf(":inbox_tray: Sizning aktiv so'rovlaringiz"),
	},
	"stadium_name_msg": {
		Uz: emoji.Sprintf(":stadium: <b>Stadion nomi</b>"),
		Ru: emoji.Sprintf(":stadium: <b>Название стадиона</b>"),
	},
	"stadium_address_msg": {
		Uz: emoji.Sprintf(":round_pushpin: <b>Stadion manzili</b>"),
		Ru: emoji.Sprintf(":round_pushpin: <b>Адрес стадиона</b>"),
	},
	"working_time_msg": {
		Uz: emoji.Sprintf(":clock1: <b>Ish vaqti</b>"),
		Ru: emoji.Sprintf(":clock1: <b>Время работы</b>"),
	},
	"time_msg": {
		Uz: emoji.Sprintf(":clock1: <b>Vaqt</b>"),
		Ru: emoji.Sprintf(":clock1: <b>Время</b>"),
	},
	"phone_number_msg": {
		Uz: emoji.Sprintf(":telephone_receiver: <b>Telefon raqam</b>"),
		Ru: emoji.Sprintf(":telephone_receiver: <b>Номер телефона</b>"),
	},
	"card_msg": {
		Uz: emoji.Sprintf(":credit_card: <b>Karta</b>"),
		Ru: emoji.Sprintf(":credit_card: <b>Карта</b>"),
	},
	"price_msg": {
		Uz: emoji.Sprintf(":moneybag: <b>Narxi</b>"),
		Ru: emoji.Sprintf(":moneybag: <b>Цена</b>"),
	},
	"payment_method_msg": {
		Uz: emoji.Sprintf(":credit_card: <b>To'lov usuli</b>"),
		Ru: emoji.Sprintf(":credit_card: <b>Способ оплаты</b>"),
	},
	"date_msg": {
		Uz: emoji.Sprintf(":calendar: <b>Sana</b>"),
		Ru: emoji.Sprintf(":calendar: <b>Дата</b>"),
	},
	"client_phone_number_msg": {
		Uz: emoji.Sprintf(":telephone_receiver: <b>Mijozning raqami</b>"),
		Ru: emoji.Sprintf(":telephone_receiver: <b>Номер клиента</b>"),
	},
	"extra_info_msg": {
		Uz: emoji.Sprintf(":information_source: <b>Qo'shimcha ma'lumot:</b>\nUshbu so'rov administrator tomonidan yaratilgan"),
		Ru: emoji.Sprintf(":information_source: <b>Дополнительная информация:</b>\nЭтот запрос создан администратором"),
	},
	"accept_request_btn": {
		Uz: emoji.Sprintf(":white_check_mark: Qabul qilish"),
		Ru: emoji.Sprintf(":white_check_mark: Принять"),
	},
	"reject_request_btn": {
		Uz: emoji.Sprintf(":x: Rad etish"),
		Ru: emoji.Sprintf(":x: Отклонить"),
	},
	"last_ten_orders_msg": {
		Uz: emoji.Sprintf(":file_folder: Sizning oxirgi 10 so'rovingiz tarixi"),
		Ru: emoji.Sprintf(":file_folder: История ваших последних 10 запросов"),
	},
	"cash_msg": {
		Uz: emoji.Sprintf("Naqd"),
		Ru: emoji.Sprintf("Наличные"),
	},
	"plastic_card_msg": {
		Uz: emoji.Sprintf("Karta"),
		Ru: emoji.Sprintf("Карта"),
	},
	"request_accepted_msg": {
		Uz: emoji.Sprintf(":white_check_mark: So'rov qabul qilindi"),
		Ru: emoji.Sprintf(":white_check_mark: Запрос принят"),
	},
	"request_canceled_msg": {
		Uz: emoji.Sprintf(":x: So'rov rad etildi"),
		Ru: emoji.Sprintf(":x: Запрос отклонен"),
	},
	"ask_why_cancel_msg": {
		Uz: emoji.Sprintf(":writing_hand: Sababni yozing. Faqat shundan keyin so'rov rad etiladi"),
		Ru: emoji.Sprintf(":writing_hand: Напишите причину. Только после этого запрос будет отклонен"),
	},
	"status_msg": {
		Uz: emoji.Sprintf(":information_source: <b>So'rov holati</b>"),
		Ru: emoji.Sprintf(":information_source: <b>Статус запроса</b>"),
	},
	"reason_msg": {
		Uz: emoji.Sprintf(":grey_question: <b>Sabab</b>"),
		Ru: emoji.Sprintf(":grey_question: <b>Причина</b>"),
	},
	"accepted_request_msg": {
		Uz: emoji.Sprintf("Sizning so'rovingiz QABUL QILINDI :white_check_mark:"),
		Ru: emoji.Sprintf("Ваш запрос ПРИНЯТ :white_check_mark:"),
	},
	"rejected_request_msg": {
		Uz: emoji.Sprintf("Sizning so'rovingiz RAD ETILDI :x:"),
		Ru: emoji.Sprintf("Ваш запрос ОТКЛОНЕН :x:"),
	},
	"owner_phone_number_msg": {
		Uz: emoji.Sprintf(":telephone_receiver: <b>Stadion egasining raqami</b>"),
		Ru: emoji.Sprintf(":telephone_receiver: <b>Номер владельца стадиона</b>"),
	},

	// complex
	"ask_stadium_name_msg": {
		Uz: emoji.Sprintf(":stadium: Stadion nomini yuboring"),
		Ru: emoji.Sprintf(":stadium: Отправьте название стадиона"),
	},
	"exceed_complex_name_limit_msg": {
		Uz: emoji.Sprintf(":warning: Stadion nomi 50 belgidan kam bo'lishi kerak"),
		Ru: emoji.Sprintf(":warning: Название стадиона должно быть менее 50 символов"),
	},
	"select_category_msg": {
		Uz: emoji.Sprintf(":arrow_down: Kategoriyani tanlang :arrow_down:"),
		Ru: emoji.Sprintf(":arrow_down: Выберите категорию :arrow_down:"),
	},
	"wrong_category_msg": {
		Uz: emoji.Sprintf(":warning: Kategoriya tanlanmadi"),
		Ru: emoji.Sprintf(":warning: Категория не выбрана"),
	},
	"select_region_msg": {
		Uz: emoji.Sprintf(":round_pushpin: Hududni tanlang"),
		Ru: emoji.Sprintf(":round_pushpin: Выберите район"),
	},
	"wrong_region_msg": {
		Uz: emoji.Sprintf(":warning: Hudud tanlanmadi"),
		Ru: emoji.Sprintf(":warning: Район не выбран"),
	},
	"ask_picture_msg": {
		Uz: emoji.Sprintf(":frame_with_picture: Stadioningizning rasmlarini yuboring. <b>Maksimum faqat 5 ta rasm yuklanadi</b>"),
		Ru: emoji.Sprintf(":frame_with_picture: Пожалуйста, отправьте фотографии вашего стадиона. <b>Максимум можно загрузить только 5 фотографий</b>"),
	},
	"wrong_picture_msg": {
		Ru: emoji.Sprintf(":warning: Пожалуйста, отправьте фотографию"),
		Uz: emoji.Sprintf(":warning: Iltimos, rasim yuboring"),
	},
	"ask_price_msg": {
		Uz: emoji.Sprintf(":moneybag: Narxni yuboring\n:exclamation: <b>1 soat uchun narx va so'mda kiritilgan bo'lishi kerak</b>"),
		Ru: emoji.Sprintf(":moneybag: Отправьте стоимость\n:exclamation: <b>Указана цена за 1 час и в сумах</b>"),
	},
	"wrong_price_msg": {
		Uz: emoji.Sprintf(":warning: Tog'ri narx kiriting"),
		Ru: emoji.Sprintf(":warning: Введите правильную цену"),
	},
	"ask_address_msg": {
		Uz: emoji.Sprintf(":world_map: Manzilni yuboring"),
		Ru: emoji.Sprintf(":world_map: Отправьте адрес"),
	},
	"ask_location_msg": {
		Uz: emoji.Sprintf(":round_pushpin: Lokatsiyani yuboring"),
		Ru: emoji.Sprintf(":round_pushpin: Отправьте локацию"),
	},
	"send_location_btn": {
		Uz: emoji.Sprintf(":round_pushpin: Hozirgi lokatsiyani yuboring"),
		Ru: emoji.Sprintf(":round_pushpin: Отправить текущее местоположение"),
	},
	"wrong_location_msg": {
		Uz: emoji.Sprintf(":warning: Lokatsiya yuborilmadi"),
		Ru: emoji.Sprintf(":warning: Локация не отправлена"),
	},
	"ask_description_msg": {
		Uz: emoji.Sprintf(":face_with_monocle: Stadion ta'rifini yuboring"),
		Ru: emoji.Sprintf(":face_with_monocle: Отправьте описание стадиона"),
	},
	"wrong_description_msg": {
		Uz: emoji.Sprintf(":warning: Ta'rifingiz 150 belgidan kam bo'lishi kerak"),
		Ru: emoji.Sprintf(":warning: Описание должно быть менее 150 символов"),
	},
	"ask_work_hour_msg": {
		Uz: emoji.Sprintf(":clock1: Ish vaqtini yuboring\n\nMasalan: <b>8:00 - 23:00</b>"),
		Ru: emoji.Sprintf(":clock1: Отправьте время работы\n\nНапример: <b>8:00 - 23:00</b>"),
	},
	"wrong_work_hour_msg": {
		Uz: emoji.Sprintf(":warning: Ish vaqti notog'ri formatda kiritildi, to'g'ri format: <b>8:00-23:00</b>"),
		Ru: emoji.Sprintf(":warning: Время работы введено в неправильном формате, правильный формат: <b>8:00-23:00</b>"),
	},
	"ask_card_number_msg": {
		Uz: emoji.Sprintf(":credit_card: Karta raqamini yuboring"),
		Ru: emoji.Sprintf(":credit_card: Отправьте номер карты"),
	},
	"wrong_card_number_msg": {
		Uz: emoji.Sprintf(":warning: Karta raqami notog'ri formatda kiritildi"),
		Ru: emoji.Sprintf(":warning: Номер карты введен в неправильном формате"),
	},
	"ask_phone_number_msg": {
		Uz: emoji.Sprintf(":telephone_receiver: Telefon raqamni yuboring\n\nMasalan: <b>998901234567</b>"),
		Ru: emoji.Sprintf(":telephone_receiver: Отправьте номер телефона\n\nНапример: <b>998901234567</b>"),
	},
	"wrong_phone_number_msg": {
		Uz: emoji.Sprintf(":warning: Telefon raqami notog'ri formatda kiritildi"),
		Ru: emoji.Sprintf(":warning: Номер телефона введен в неправильном формате"),
	},
	"success_msg": {
		Uz: emoji.Sprintf(":white_check_mark: Stadion muvaffaqiyatli yaratildi"),
		Ru: emoji.Sprintf(":white_check_mark: Стадион успешно создан"),
	},
	"empty_stadium_msg": {
		Uz: emoji.Sprintf(":soccer: Sizda stadionlar yo'q"),
		Ru: emoji.Sprintf(":soccer: У вас нет стадионов"),
	},
	"stadium_list_msg": {
		Uz: emoji.Sprintf(":soccer: Sizning stadionlaringiz"),
		Ru: emoji.Sprintf(":soccer: Ваши стадионы"),
	},
	"edit_btn": {
		Uz: emoji.Sprintf(":pencil2: O'zgartirish"),
		Ru: emoji.Sprintf(":pencil2: Редактировать"),
	},
	"make_order_btn": {
		Uz: emoji.Sprintf(":heavy_plus_sign: Buyurtma berish"),
		Ru: emoji.Sprintf(":heavy_plus_sign: Бронировать"),
	},
	"success_delete_msg": {
		Uz: emoji.Sprintf(":white_check_mark: Stadion muvaffaqiyatli o'chirildi"),
		Ru: emoji.Sprintf(":white_check_mark: Стадион успешно удален"),
	},
	"next_msg": {
		Uz: emoji.Sprintf("Keyingisi"),
		Ru: emoji.Sprintf("Дальше"),
	},

	"system_error_msg": {
		Uz: emoji.Sprintf(":warning: Xatolik yuz berdi"),
		Ru: emoji.Sprintf(":warning: Что-то пошло не так"),
	},
	"unknown_msg_error": {
		Uz: emoji.Sprintf(":warning: Noto'g'ri formatda xabar"),
		Ru: emoji.Sprintf(":warning: Незнакомая системе команда"),
	},

	// long term
	"delete_client_btn": {
		Uz: emoji.Sprintf(":wastebasket: Ro'yxatdan o'chirish"),
		Ru: emoji.Sprintf(":wastebasket: Удалить из списка"),
	},
	"no_clients_msg": {
		Ru: emoji.Sprintf(":pensive: У вас нет долгосрочных клиентов"),
		Uz: emoji.Sprintf(":pensive: Sizda uzoq muddatli mijozlar yo'q"),
	},
	"day_msg": {
		Uz: emoji.Sprintf(":date: <b>Hafta kuni</b>"),
		Ru: emoji.Sprintf(":date: <b>День недели</b>"),
	},
	"success_long_term": {
		Ru: emoji.Sprintf(":white_check_mark: Долгосрочный клиент успешно добавлен"),
		Uz: emoji.Sprintf(":white_check_mark: Uzoq muddatli mijoz muvaffaqiyatli qo'shildi"),
	},
	"success_long_delete_msg": {
		Ru: emoji.Sprintf(":white_check_mark: Долгосрочный клиент успешно удален"),
		Uz: emoji.Sprintf(":white_check_mark: Uzoq muddatli mijoz muvaffaqiyatli o'chirildi"),
	},
	"Monday": {
		Uz: emoji.Sprintf("Dushanba"),
		Ru: emoji.Sprintf("Понедельник"),
	},
	"Tuesday": {
		Uz: emoji.Sprintf("Seshanba"),
		Ru: emoji.Sprintf("Вторник"),
	},
	"Wednesday": {
		Uz: emoji.Sprintf("Chorshanba"),
		Ru: emoji.Sprintf("Среда"),
	},
	"Thursday": {
		Uz: emoji.Sprintf("Payshanba"),
		Ru: emoji.Sprintf("Четверг"),
	},
	"Friday": {
		Uz: emoji.Sprintf("Juma"),
		Ru: emoji.Sprintf("Пятница"),
	},
	"Saturday": {
		Uz: emoji.Sprintf("Shanba"),
		Ru: emoji.Sprintf("Суббота"),
	},
	"Sunday": {
		Uz: emoji.Sprintf("Yakshanba"),
		Ru: emoji.Sprintf("Воскресенье"),
	},

	// EXTRA LESSON
	"no_extra_lesson_msg": {
		Uz: emoji.Sprintf(":pensive: Sizning stadyonlaringizda to'garaklar yo'q"),
		Ru: emoji.Sprintf(":pensive: У ваших стадионов нет кружков"),
	},
	"extra_lesson_added_msg": {
		Uz: emoji.Sprintf(":white_check_mark: To'garak muvaffaqiyatli yaratildi"),
		Ru: emoji.Sprintf(":white_check_mark: Кружок успешно создан"),
	},
	"conflict_msg": {
		Uz: emoji.Sprintf(":warning: Ayni paytda sizda buyurtma, to'garak yoki uzoq muddatli mijoz bor"),
		Ru: emoji.Sprintf(":warning: У вас есть заказ, дополнительное занятие или долгосрочный клиент на это время"),
	},
	"choose_time_msg": {
		Uz: emoji.Sprintf(":clock5: Vaqt tanlang"),
		Ru: emoji.Sprintf(":clock5: Выберите время"),
	},
	"choose_day_week_msg": {
		Uz: emoji.Sprintf(":date: Hafta kunini tanlang"),
		Ru: emoji.Sprintf(":date: Выберите день недели"),
	},
	"extra_lesson_deleted_msg": {
		Uz: emoji.Sprintf(":white_check_mark: To'garak muvaffaqiyatli o'chirildi"),
		Ru: emoji.Sprintf(":white_check_mark: Кружок успешно удален"),
	},

	// EDIT COMPLEX
	"choose_edit_msg": {
		Uz: emoji.Sprintf(":pencil2: O'zgartirmoqchi bo'lgan narsani tanlang"),
		Ru: emoji.Sprintf(":pencil2: Выберите, что вы хотите отредактировать"),
	},
	"edit_name_msg": {
		Uz: emoji.Sprintf("Nomi"),
		Ru: emoji.Sprintf("Название"),
	},
	"edit_price_msg": {
		Uz: emoji.Sprintf("Narxi"),
		Ru: emoji.Sprintf("Цена"),
	},
	"edit_time_msg": {
		Uz: emoji.Sprintf("Vaqti"),
		Ru: emoji.Sprintf("Время"),
	},
	"edit_phone_msg": {
		Uz: emoji.Sprintf("Telefon"),
		Ru: emoji.Sprintf("Телефон"),
	},
	"edit_card_msg": {
		Uz: emoji.Sprintf("Karta"),
		Ru: emoji.Sprintf("Карта"),
	},
	"delete_btn": {
		Uz: emoji.Sprintf("O'chirish"),
		Ru: emoji.Sprintf("Удалить"),
	},
	"add_extra_lesson_msg": {
		Uz: emoji.Sprintf("To'garak qo'shish"),
		Ru: emoji.Sprintf("Добавить кружок"),
	},
	"update_success_msg": {
		Uz: emoji.Sprintf(":white_check_mark: Muvaffaqiyatli yangilandi!"),
		Ru: emoji.Sprintf(":white_check_mark: Обновлено успешно!"),
	},
	"new_name_msg": {
		Uz: emoji.Sprintf(":pencil2: Yangi nom bering"),
		Ru: emoji.Sprintf(":pencil2: Укажите новое имя"),
	},
	"new_cost_msg": {
		Uz: emoji.Sprintf(":pencil2: Yangi narx bering"),
		Ru: emoji.Sprintf(":pencil2: Укажите новую цену"),
	},
	"new_time_msg": {
		Uz: emoji.Sprintf(":pencil2: Yangi vaqt bering"),
		Ru: emoji.Sprintf(":pencil2: Укажите новое время"),
	},
	"new_phone_msg": {
		Uz: emoji.Sprintf(":pencil2: Yangi nomer bering"),
		Ru: emoji.Sprintf(":pencil2: Укажите новый телефон"),
	},
	"new_card_msg": {
		Uz: emoji.Sprintf(":pencil2: Yangi karta bering"),
		Ru: emoji.Sprintf(":pencil2: Укажите новую карту"),
	},

	// ORDER
	"choose_cl_type_msg": {
		Uz: emoji.Sprintf(":grey_question: Mijoz turini kiriting"),
		Ru: emoji.Sprintf(":grey_question: Укажите тип клиента"),
	},
	"long_term_btn": {
		Uz: emoji.Sprintf("Uzoq muddatli"),
		Ru: emoji.Sprintf("Долгосрочный"),
	},
	"one_time_btn": {
		Uz: emoji.Sprintf("Bir marta"),
		Ru: emoji.Sprintf("Одноразовый"),
	},
	"choose_payment_method": {
		Uz: emoji.Sprintf(":money_mouth_face: To'lov usulini tanlang"),
		Ru: emoji.Sprintf(":money_mouth_face: Выберите метод оплаты"),
	},
	"reserve_success_msg": {
		Uz: emoji.Sprintf(":white_check_mark: Muvaffaqiyatli band qilindi"),
		Ru: emoji.Sprintf(":white_check_mark: Успешно забронировалось"),
	},
	"ask_client_phone_msg": {
		Uz: emoji.Sprintf(":telephone_receiver: Mijozning telefon raqamini yuboring\n\nMasalan: <b>998901234567</b>"),
		Ru: emoji.Sprintf(":telephone_receiver: Отправьте номер клиента\n\nНапример: <b>998901234567</b>"),
	},
	"new_complex_added": {
		Uz: emoji.Sprintf("Yangi Complex qo'shildi 🏟"),
		Ru: emoji.Sprintf("Добавлен новый стадион 🏟"),
	},
}

func (c *Config) GetText(key, lang string) string {
	if lang == "uz" {
		return texts[key].Uz
	}
	return texts[key].Ru
}
