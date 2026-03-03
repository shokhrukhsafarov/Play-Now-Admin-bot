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

type ExtraLessonRepo struct {
	db *pgxpool.Pool
}

func NewExtraLessonRepo(db *pgxpool.Pool) storage.ExtraLessonRepoI {
	return &ExtraLessonRepo{
		db: db,
	}
}

func (r *ExtraLessonRepo) Create(ctx context.Context, req *models.CreateExtraLesson) (*models.ExtraLessonPrimaryKey, error) {
	id := uuid.New().String()

	query := `
		INSERT INTO "extra_lesson" (
			"id", 
			"owner_id",
			"day", 
			"time", 
			"complex_id"
		) VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(ctx, query,
		id,
		util.NewNullString(req.OwnerId),
		req.Day,
		pq.Array(req.Time),
		req.ComplexId,
	)
	if err != nil {
		return nil, err
	}

	return &models.ExtraLessonPrimaryKey{Id: id}, nil
}

func (r *ExtraLessonRepo) GetList(ctx context.Context, req *models.GetListExtraLessonRequest) (*models.GetListExtraLessonResponse, error) {
	resp := &models.GetListExtraLessonResponse{}

	var (
		query  string
		filter = " WHERE TRUE "
		sort   = " ORDER BY e.created_at DESC"
	)

	if req.OwnerId != "" {
		filter += fmt.Sprintf(" AND e.owner_id = '%v'", req.OwnerId)
	}
	if req.Day != "" {
		filter += fmt.Sprintf(" AND e.day = '%v'", req.Day)
	}
	if req.ComplexId != "" {
		filter += fmt.Sprintf(" AND e.complex_id = '%v'", req.ComplexId)
	}

	query = `
		SELECT
			COUNT(*) OVER(),
			e.id,
			e.owner_id,
			e.day,
			e.time,
			e.complex_id,
			c.name,
			c.address,
			e.created_at,
			e.updated_at
		FROM extra_lesson AS e
		JOIN complex c ON e.complex_id = c.id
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

		resp.ExtraLessons = append(resp.ExtraLessons, &models.ExtraLesson{
			Id:        id.String,
			OwnerId:   ownerId.String,
			Day:       models.DayOfWeek(day.String),
			Time:      time,
			Complex:   complex,
			CreatedAt: createdAt.String,
			UpdatedAt: updatedAt.String,
		})
	}

	return resp, nil
}

func (r *ExtraLessonRepo) Delete(ctx context.Context, req *models.ExtraLessonPrimaryKey) (int64, error) {
	query := `DELETE FROM "extra_lesson" WHERE id = $1`

	rowsAffected, err := r.db.Exec(ctx, query, req.Id)
	if err != nil {
		return 0, err
	}

	return rowsAffected.RowsAffected(), nil
}
