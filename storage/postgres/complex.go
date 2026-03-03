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

type ComplexRepo struct {
	db *pgxpool.Pool
}

func NewComplexRepo(db *pgxpool.Pool) storage.ComplexRepoI {
	return &ComplexRepo{
		db: db,
	}
}

func (c *ComplexRepo) Create(ctx context.Context, req *models.CreateComplex) (*models.ComplexPrimaryKey, error) {
	id := uuid.New().String()

	query := `INSERT INTO "complex" (
		id,
		owner_id,
		name,
		phone_number,
		plastic_card,
		img_urls,
		cost,
		long,
		address,
		lat,
		description,
		duration_minute,
		from_time,
		to_time,
		regions_id,
		category_id
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`

	_, err := c.db.Exec(ctx,
		query,
		id,
		util.NewNullString(req.OwnerId),
		util.NewNullString(req.Name),
		util.NewNullString(req.PhoneNumber),
		util.NewNullString(req.PlasticCard),
		pq.Array(req.ImgUrls),
		req.Cost,
		req.Long,
		util.NewNullString(req.Address),
		req.Lat,
		util.NewNullString(req.Description),
		req.Duration,
		util.NewNullString(req.FromTime),
		util.NewNullString(req.ToTime),
		util.NewNullString(req.RegionId),
		util.NewNullString(req.CategoryId),
	)
	if err != nil {
		return nil, err
	}

	return &models.ComplexPrimaryKey{Id: id}, nil
}

func (c *ComplexRepo) GetList(ctx context.Context, req *models.GetListComplexRequest) (*models.GetListComplexResponse, error) {
	resp := &models.GetListComplexResponse{}

	var (
		query  string
		filter = " WHERE owner_id = " + "'" + req.OwnerId + "'"
		sort   = " ORDER BY c.created_at DESC"
	)

	query = `
		SELECT
			COUNT(*) OVER(),
			c.id,
			c.img_urls,
			c.name,
			c.address,
			c.cost,
			c.from_time,
			c.to_time,
			c.phone_number,
			c.plastic_card
		FROM "complex" c
	`

	query += filter + sort

	rows, err := c.db.Query(ctx, query)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id      sql.NullString
			imgUrls []string
			name    sql.NullString
			address sql.NullString
			cost    sql.NullFloat64
			from    sql.NullString
			to      sql.NullString
			phone   sql.NullString
			card    sql.NullString
		)
		err := rows.Scan(
			&resp.Count,
			&id,
			pq.Array(&imgUrls),
			&name,
			&address,
			&cost,
			&from,
			&to,
			&phone,
			&card,
		)
		if err != nil {
			return resp, err
		}

		layout := "15:04:05.999999"
		parsedFrom, _ := time.Parse(layout, from.String)
		from.String = parsedFrom.Format("15:04")
		parsedTo, _ := time.Parse(layout, to.String)
		to.String = parsedTo.Format("15:04")

		resp.Complexes = append(resp.Complexes, &models.Complex{
			Id:          id.String,
			ImgUrls:     imgUrls,
			Name:        name.String,
			Address:     address.String,
			Cost:        int(cost.Float64),
			FromTime:    from.String,
			ToTime:      to.String,
			PhoneNumber: phone.String,
			PlasticCard: card.String,
		})
	}

	return resp, nil
}

func (c *ComplexRepo) UpdatePatch(ctx context.Context, req *models.UpdatePatchRequest) (rowsAffected int64, err error) {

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
			"complex"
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

func (c *ComplexRepo) Delete(ctx context.Context, req *models.ComplexPrimaryKey) (int64, error) {
	query := `DELETE FROM "complex" WHERE id = $1`

	rowsAffected, err := c.db.Exec(ctx, query, req.Id)
	if err != nil {
		return 0, err
	}

	return rowsAffected.RowsAffected(), nil
}
