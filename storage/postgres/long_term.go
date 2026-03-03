package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"project/models"
	"project/storage"
	"project/util"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/lib/pq"
)

type LongTermRepo struct {
	db *pgxpool.Pool
}

func NewLongTermRepo(db *pgxpool.Pool) storage.LongTermRepoI {
	return &LongTermRepo{
		db: db,
	}
}

func (r *LongTermRepo) Create(ctx context.Context, req *models.CreateLongTerm) (*models.LongTermPrimaryKey, error) {
	id := uuid.New().String()

	query := `
		INSERT INTO "long_term" (
			"id", 
			"owner_id",
			"client_id", 
			"phone_number", 
			"day", 
			"time", 
			"complex_id"
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(ctx, query,
		id,
		util.NewNullString(req.OwnerId),
		util.NewNullString(req.UserId),
		util.NewNullString(req.PhoneNumber),
		req.Day,
		pq.Array(req.Time),
		req.ComplexId,
	)
	if err != nil {
		return &models.LongTermPrimaryKey{}, err
	}

	return &models.LongTermPrimaryKey{Id: id}, nil
}

func (r *LongTermRepo) GetList(ctx context.Context, req *models.GetListLongTermRequest) (*models.GetListLongTermResponse, error) {
	resp := &models.GetListLongTermResponse{}

	var (
		query  string
		filter = " WHERE TRUE "
		sort   = " ORDER BY lt.created_at DESC"
	)

	if req.OwnerId != "" {
		filter += fmt.Sprintf(" AND lt.owner_id = '%v'", req.OwnerId)
	}
	if req.Day != "" {
		filter += fmt.Sprintf(" AND lt.day = '%v'", req.Day)
	}
	if req.ComplexId != "" {
		filter += fmt.Sprintf(" AND lt.complex_id = '%v'", req.ComplexId)
	}

	query = `
		SELECT
			COUNT(*) OVER(),
			lt.id,
			lt.owner_id,
			lt.client_id,
			lt.phone_number,
			lt.day,
			lt.time,
			lt.complex_id,
			c.name,
			c.address,
			lt.created_at,
			lt.updated_at
		FROM long_term AS lt
		JOIN complex c ON lt.complex_id = c.id
	`

	query += filter + sort

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id             sql.NullString
			ownerId        sql.NullString
			userId         sql.NullString
			phoneNumber    sql.NullString
			day            sql.NullString
			time           []string
			complexId      sql.NullString
			complexName    sql.NullString
			complexAddress sql.NullString
			createdAt      sql.NullString
			updatedAt      sql.NullString
		)
		err := rows.Scan(
			&resp.Count,
			&id,
			&ownerId,
			&userId,
			&phoneNumber,
			&day,
			pq.Array(&time),
			&complexId,
			&complexName,
			&complexAddress,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return resp, err
		}

		complex := &models.Complex{}
		complex.Id = complexId.String
		complex.Name = complexName.String
		complex.Address = complexAddress.String

		resp.LongTerms = append(resp.LongTerms, &models.LongTerm{
			Id:          id.String,
			OwnerId:     ownerId.String,
			UserId:      userId.String,
			PhoneNumber: phoneNumber.String,
			Day:         models.DayOfWeek(day.String),
			Time:        time,
			Complex:     complex,
			CreatedAt:   createdAt.String,
			UpdatedAt:   updatedAt.String,
		})
	}

	return resp, nil
}

func (r *LongTermRepo) Delete(ctx context.Context, req *models.LongTermPrimaryKey) (int64, error) {
	query := `DELETE FROM "long_term" WHERE id = $1`

	rowsAffected, err := r.db.Exec(ctx, query, req.Id)
	if err != nil {
		return 0, err
	}

	return rowsAffected.RowsAffected(), nil
}
