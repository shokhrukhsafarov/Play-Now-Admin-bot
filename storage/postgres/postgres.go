package postgres

import (
	"project/config"
	"project/storage"

	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

type Postgres struct {
	db          *pgxpool.Pool
	user        storage.UserRepoI
	category    storage.CategoryRepoI
	region      storage.RegionRepoI
	complex     storage.ComplexRepoI
	order       storage.OrderRepoI
	longTerm    storage.LongTermRepoI
	extraLesson storage.ExtraLessonRepoI
}

func NewPostgres(ctx context.Context, cfg *config.Config) (storage.StorageI, error) {
	pg := cfg.PostgresProd

	config, err := pgxpool.ParseConfig(fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		pg.User,
		pg.Password,
		pg.Host,
		pg.Port,
		pg.DBName,
	))
	if err != nil {
		return nil, err
	}

	config.MaxConns = pg.MaxConnections

	pool, err := pgxpool.ConnectConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	return &Postgres{
		db: pool,
	}, nil
}

func (p *Postgres) CloseDB() {
	p.db.Close()
}

func (p *Postgres) User() storage.UserRepoI {
	if p.user == nil {
		p.user = NewUserRepo(p.db)
	}
	return p.user
}

func (p *Postgres) Category() storage.CategoryRepoI {
	if p.category == nil {
		p.category = NewCategoryRepo(p.db)
	}
	return p.category
}

func (p *Postgres) Region() storage.RegionRepoI {
	if p.region == nil {
		p.region = NewRegionRepo(p.db)
	}
	return p.region
}

func (p *Postgres) Complex() storage.ComplexRepoI {
	if p.complex == nil {
		p.complex = NewComplexRepo(p.db)
	}
	return p.complex
}

func (p *Postgres) Order() storage.OrderRepoI {
	if p.order == nil {
		p.order = NewOrderRepo(p.db)
	}
	return p.order
}

func (p *Postgres) LongTerm() storage.LongTermRepoI {
	if p.longTerm == nil {
		p.longTerm = NewLongTermRepo(p.db)
	}
	return p.longTerm
}

func (p *Postgres) ExtraLesson() storage.ExtraLessonRepoI {
	if p.extraLesson == nil {
		p.extraLesson = NewExtraLessonRepo(p.db)
	}
	return p.extraLesson
}
