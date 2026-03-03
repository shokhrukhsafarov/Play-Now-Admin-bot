package postgres

import (
	"database/sql"
	"project/models"
	"project/util"

	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v4/pgxpool"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{
		db: db,
	}
}

func (r *UserRepo) Create(ctx context.Context, req *models.CreateUser) (*models.UserPrimaryKey, error) {
	var (
		id    string = uuid.New().String()
		query string
		err   error
	)

	query = `
		INSERT INTO "users" (
			id,
			telegram_id,
			language_code,
			full_name,
			birthday,
			phone_number,
			role_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err = r.db.Exec(
		ctx,
		query,
		id,
		req.TelegramId,
		req.LanguageCode,
		req.FullName,
		req.Birthday,
		req.PhoneNumber,
		"94db9fc5-d0b1-4efa-9b2f-6703ef83a266",
	)
	if err != nil {
		return nil, err
	}

	return &models.UserPrimaryKey{Id: id}, nil
}

func (r *UserRepo) GetByTelegramId(ctx context.Context, req *models.UserTelegramId) (*models.User, error) {

	var (
		query string
		err   error
		user  models.User
	)

	query = `
		SELECT
			id,
			telegram_id,
			language_code,
			full_name,
			birthday,
			phone_number,
			created_at,
			updated_at
		FROM "users"
		WHERE telegram_id = $1
	`

	var (
		id           sql.NullString
		telegramId   sql.NullString
		languageCode sql.NullString
		fullName     sql.NullString
		birthday     sql.NullString
		phoneNumber  sql.NullString
		createdAt    sql.NullString
		updatedAt    sql.NullString
	)

	err = r.db.QueryRow(
		ctx,
		query,
		req.TelegramId,
	).Scan(
		&id,
		&telegramId,
		&languageCode,
		&fullName,
		&birthday,
		&phoneNumber,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return &user, nil
		}
		return &user, err
	}

	user = models.User{
		Id:           id.String,
		TelegramId:   telegramId.String,
		LanguageCode: languageCode.String,
		FullName:     fullName.String,
		Birthday:     birthday.String,
		PhoneNumber:  phoneNumber.String,
		CreatedAt:    createdAt.String,
		UpdatedAt:    updatedAt.String,
	}

	return &user, nil
}

func (c *UserRepo) UpdatePatch(ctx context.Context, req *models.UpdatePatchRequest) (rowsAffected int64, err error) {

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
			"users"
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

func (r *UserRepo) GetAll(ctx context.Context, offset int, limit int) ([]*models.User, int,  error) {
	query := `
		SELECT
			COUNT(*) OVER(),
			telegram_id,
			language_code
		FROM "users"
		ORDER BY created_at DESC
		LIMIT $1
		OFFSET $2
	`

	var (
		users []*models.User
		telegramId   sql.NullString
		totalCount   int
		lang 		 sql.NullString
	)

	rows, err := r.db.Query(
		ctx,
		query,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		err := rows.Scan(
			&totalCount,
			&telegramId,
			&lang,
		)

		if err != nil {
			return nil, 0, err
		}

		users = append(users, &models.User{
			TelegramId: telegramId.String,
			LanguageCode: lang.String,
		})
	}

	return users, totalCount, nil
}