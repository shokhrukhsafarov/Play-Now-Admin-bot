package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"project/models"
	"project/storage"
	"project/util"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/lib/pq"
)

type OrderRepo struct {
	db *pgxpool.Pool
}

func NewOrderRepo(db *pgxpool.Pool) storage.OrderRepoI {
	return &OrderRepo{
		db: db,
	}
}

func (o *OrderRepo) GetById(ctx context.Context, req *models.OrderPrimaryKey) (*models.Order, error) {
	var (
		order models.Order
		query string
	)

	query = `
		SELECT
			o.id,
			o.owner_id,
			o.is_admin,
			TO_CHAR(o.date, 'DD-MM-YYYY'),
			o.time,
			o.price,
			o.img_url,
			o.status,
			o.payment_method,
			o.reason,
			o.complex_id,
			o.client_id,
			o.phone_number,
			o.created_at,
			o.updated_at,
			c.name,
			c.address,
			u.telegram_id,
			u.language_code
		FROM
			"order" o
		JOIN
			"complex" c ON o.complex_id = c.id
		JOIN
			"users" u ON o.client_id = u.id
		WHERE o.id = $1
	`

	var (
		id                 sql.NullString
		clientTelegramId   sql.NullString
		ownerId            sql.NullString
		isAdmin            sql.NullBool
		date               sql.NullString
		time               []string
		price              sql.NullFloat64
		imgUrl             sql.NullString
		status             sql.NullString
		method             sql.NullString
		reason             sql.NullString
		complexId          sql.NullString
		complexName        sql.NullString
		complexAddress     sql.NullString
		userId             sql.NullString
		phoneNumber        sql.NullString
		ownerPhoneNumber   sql.NullString
		clientLanguageCode sql.NullString
		createdAt          sql.NullString
		updatedAt          sql.NullString
	)

	err := o.db.QueryRow(ctx, query, req.Id).Scan(
		&id,
		&ownerId,
		&isAdmin,
		&date,
		pq.Array(&time),
		&price,
		&imgUrl,
		&status,
		&method,
		&reason,
		&complexId,
		&userId,
		&phoneNumber,
		&createdAt,
		&updatedAt,
		&complexName,
		&complexAddress,
		&clientTelegramId,
		&clientLanguageCode,
	)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return &order, nil
		}
		return &order, err
	}

	query = `
		SELECT
			phone_number
		FROM "users"
		WHERE telegram_id = $1
	`

	err = o.db.QueryRow(ctx, query, ownerId.String).Scan(
		&ownerPhoneNumber,
	)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return &order, nil
		}
		return &order, err
	}

	order = models.Order{
		Id:                 id.String,
		OwnerId:            ownerId.String,
		IsAdmin:            isAdmin.Bool,
		Date:               date.String,
		Time:               time,
		Price:              int(price.Float64),
		PaymentImg:         imgUrl.String,
		Status:             models.OrderStatus(status.String),
		PaymentMethod:      models.PaymentMethod(method.String),
		Reason:             reason.String,
		ComplexId:          complexId.String,
		ComplexName:        complexName.String,
		ComplexAddress:     complexAddress.String,
		UserId:             userId.String,
		PhoneNumber:        phoneNumber.String,
		ClientTelegramId:   clientTelegramId.String,
		OwnerPhoneNumber:   ownerPhoneNumber.String,
		ClientLanguageCode: clientLanguageCode.String,
		CreatedAt:          createdAt.String,
		UpdatedAt:          updatedAt.String,
	}

	return &order, nil
}

func (o *OrderRepo) Create(ctx context.Context, req *models.CreateOrder) (*models.OrderPrimaryKey, error) {
	id := uuid.New().String()

	query := `
	INSERT INTO "order" (
		"id", 
		"owner_id",
		"is_admin",
		"date",
		"time",
		"status",
		"payment_method",
		"phone_number", 
		"complex_id"
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := o.db.Exec(ctx, query,
		id,
		util.NewNullString(req.OwnerId),
		true,
		req.Date,
		pq.Array(req.Time),
		"accepted",
		req.PaymentMethod,
		req.PhoneNumber,
		req.ComplexId,
	)
	if err != nil {
		fmt.Println("error from order->", err)
		return &models.OrderPrimaryKey{}, err
	}

	return &models.OrderPrimaryKey{Id: id}, nil
}

func (o *OrderRepo) GetList(ctx context.Context, req *models.GetListOrderRequest) (*models.GetListOrderResponse, error) {
	var (
		resp   = &models.GetListOrderResponse{}
		query  string
		filter string
		sort   string
	)

	query = `
		SELECT
			COUNT(*) OVER(),
			o.id,
			o.owner_id,
			o.is_admin,
			TO_CHAR(o.date, 'DD-MM-YYYY'),
			o.time,
			o.price,
			o.img_url,
			o.status,
			o.payment_method,
			o.reason,
			o.complex_id,
			o.client_id,
			o.phone_number,
			o.created_at,
			o.updated_at,
			c.name,
			c.address
		FROM
			"order" o
		JOIN
			"complex" c ON o.complex_id = c.id
	`

	if req.IsHistoryRequest {
		filter = " WHERE o.owner_id = " + "'" + req.OwnerId + "'" + " AND o.status != 'pending'"
		sort = " ORDER BY o.updated_at DESC"
		query += filter + sort + " LIMIT " + fmt.Sprintf("%v", req.Limit)
	} else {
		filter = " WHERE o.owner_id = " + "'" + req.OwnerId + "'" + " AND o.status = 'pending'"
		sort = " ORDER BY o.created_at DESC"
		query += filter + sort
	}

	rows, err := o.db.Query(ctx, query)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id             sql.NullString
			ownerId        sql.NullString
			isAdmin        sql.NullBool
			date           sql.NullString
			time           []string
			price          sql.NullFloat64
			imgUrl         sql.NullString
			status         sql.NullString
			method         sql.NullString
			reason         sql.NullString
			complexId      sql.NullString
			complexName    sql.NullString
			complexAddress sql.NullString
			userId         sql.NullString
			phoneNumber    sql.NullString
			createdAt      sql.NullString
			updatedAt      sql.NullString
		)

		err := rows.Scan(
			&resp.Count,
			&id,
			&ownerId,
			&isAdmin,
			&date,
			pq.Array(&time),
			&price,
			&imgUrl,
			&status,
			&method,
			&reason,
			&complexId,
			&userId,
			&phoneNumber,
			&createdAt,
			&updatedAt,
			&complexName,
			&complexAddress,
		)
		if err != nil {
			return resp, err
		}

		resp.Orders = append(resp.Orders, &models.Order{
			Id:             id.String,
			OwnerId:        ownerId.String,
			IsAdmin:        isAdmin.Bool,
			Date:           date.String,
			Time:           time,
			Price:          int(price.Float64),
			PaymentImg:     imgUrl.String,
			Status:         models.OrderStatus(status.String),
			PaymentMethod:  models.PaymentMethod(method.String),
			Reason:         reason.String,
			ComplexId:      complexId.String,
			ComplexName:    complexName.String,
			ComplexAddress: complexAddress.String,
			UserId:         userId.String,
			PhoneNumber:    phoneNumber.String,
			CreatedAt:      createdAt.String,
			UpdatedAt:      updatedAt.String,
		})
	}

	return resp, nil
}

func (c *OrderRepo) GetFreeTimeSlots(ctx context.Context, req *models.GetFreeTimeSlotsRequest) (*models.GetFreeTimeSlotsResponse, error) {
	resp := &models.GetFreeTimeSlotsResponse{}

	query := "SELECT * FROM obtain_free_time_slots($1, $2, $3)"

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return resp, err
	}

	var slotTime time.Time

	if date.Truncate(24 * time.Hour).Equal(time.Now().Truncate(24 * time.Hour)) {
		slotTime = roundToNearestHour(time.Now().Add(5 * time.Hour))
	} else {
		slotTime = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	}

	row := c.db.QueryRow(context.Background(), query, req.Date, req.ComplexId, slotTime.Format("15:04"))
	err = row.Scan(&resp.FreeTimeSlots)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

func (c *OrderRepo) CalculateTimeSlots(ctx context.Context, req *models.CalculateTimeSlotsRequest) (*models.CalculateTimeSlotsResponse, error) {
	resp := &models.CalculateTimeSlotsResponse{}

	query := `SELECT from_time FROM complex WHERE id = $1`
	row := c.db.QueryRow(context.Background(), query, req.ComplexId)
	var fromTime sql.NullString
	err := row.Scan(&fromTime)
	if err != nil {
		return resp, nil
	}

	query = "SELECT * FROM calculate_slots($1, $2)"
	row = c.db.QueryRow(context.Background(), query, req.ComplexId, fromTime.String)
	err = row.Scan(&resp.TimeSlots)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

func (c *OrderRepo) CheckTime(ctx context.Context, req *models.CheckTimeRequest) (*models.CheckTimeResponse, error) {
	resp := &models.CheckTimeResponse{}

	query := "SELECT * FROM check_schedule($1, $2, $3)"

	row := c.db.QueryRow(context.Background(), query, req.Day, req.TimeSlots, req.ComplexId)
	err := row.Scan(&resp.Exists)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

func (c *OrderRepo) UpdatePatch(ctx context.Context, req *models.UpdatePatchRequest) (rowsAffected int64, err error) {

	var (
		set   = " SET "
		ind   = 0
		query string
	)

	if len(req.Fields) == 0 {
		err = errors.New("no updates provided")
		return
	}

	req.Fields["id"] = req.Id

	for key := range req.Fields {
		set += fmt.Sprintf(" %s = :%s ", key, key)
		if ind != len(req.Fields)-1 {
			set += ", "
		}
		ind++
	}

	query = `
		UPDATE
			"order"
	` + set + ` , updated_at = now()
		WHERE
			id = :id
	`

	query, args := util.ReplaceQueryParams(query, req.Fields)

	result, err := c.db.Exec(ctx, query, args...)
	if err != nil {
		return
	}

	return result.RowsAffected(), err
}

func roundToNearestHour(t time.Time) time.Time {
	if t.Minute() < 30 {
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location())
	}
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, t.Location())
}
