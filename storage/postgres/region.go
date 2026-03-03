package postgres

import (
	"context"
	"database/sql"
	
	"project/models"
	"project/storage"
	"project/util"

	"github.com/jackc/pgx/v4/pgxpool"
)

type RegionRepo struct {
	db *pgxpool.Pool
}

func NewRegionRepo(db *pgxpool.Pool) storage.RegionRepoI {
	return &RegionRepo{
		db: db,
	}
}

func (c *RegionRepo) GetList(ctx context.Context, req *models.GetListRegionRequest) (resp *models.GetListRegionResponse, err error) {

	resp = &models.GetListRegionResponse{}

	var (
		query  string
		limit  = ""
		offset = " OFFSET 0 "
		params = make(map[string]interface{})
		filter = " WHERE TRUE"
		sort   = " ORDER BY created_at DESC"
	)

	query = `
		SELECT
			COUNT(*) OVER(),
			id,
			name,
			name_uz,
			name_ru,
			created_at,
			updated_at
		FROM "regions"
	`

	if len(req.Search) > 0 {
		filter += " AND name ILIKE '%' || '" + req.Search + "' || '%' "
	}

	if req.Limit > 0 {
		limit = " LIMIT :limit"
		params["limit"] = req.Limit
	}

	if req.Offset > 0 {
		offset = " OFFSET :offset"
		params["offset"] = req.Offset
	}

	query += filter + sort + offset + limit

	query, args := util.ReplaceQueryParams(query, params)
	rows, err := c.db.Query(ctx, query, args...)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id        sql.NullString
			name      sql.NullString
			nameUz    sql.NullString
			nameRu    sql.NullString
			createdAt sql.NullString
			updatedAt sql.NullString
		)

		err := rows.Scan(
			&resp.Count,
			&id,
			&name,
			&nameUz,
			&nameRu,
			&createdAt,
			&updatedAt,
		)

		if err != nil {
			return resp, err
		}

		resp.Regions = append(resp.Regions, &models.Region{
			Id:        id.String,
			Name:      name.String,
			NameUz:    nameUz.String,
			NameRu:    nameRu.String,
			CreatedAt: createdAt.String,
			UpdatedAt: updatedAt.String,
		})
	}

	return
}
