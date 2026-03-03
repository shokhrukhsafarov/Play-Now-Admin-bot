package storage

import (
	"project/models"

	"context"
)

type StorageI interface {
	CloseDB()
	User() UserRepoI
	Category() CategoryRepoI
	Region() RegionRepoI
	Complex() ComplexRepoI
	Order() OrderRepoI
	LongTerm() LongTermRepoI
	ExtraLesson() ExtraLessonRepoI
}

type UserRepoI interface {
	Create(context.Context, *models.CreateUser) (*models.UserPrimaryKey, error)
	GetByTelegramId(context.Context, *models.UserTelegramId) (*models.User, error)
	UpdatePatch(context.Context, *models.UpdatePatchRequest) (rowsAffected int64, err error)
	GetAll(ctx context.Context, offset int, limit int) ([]*models.User, int,  error)
}

type CategoryRepoI interface {
	GetList(ctx context.Context, req *models.GetListCategoryRequest) (resp *models.GetListCategoryResponse, err error)
}

type RegionRepoI interface {
	GetList(ctx context.Context, req *models.GetListRegionRequest) (resp *models.GetListRegionResponse, err error)
}

type ComplexRepoI interface {
	Create(ctx context.Context, req *models.CreateComplex) (resp *models.ComplexPrimaryKey, err error)
	GetList(ctx context.Context, req *models.GetListComplexRequest) (resp *models.GetListComplexResponse, err error)
	UpdatePatch(context.Context, *models.UpdatePatchRequest) (rowsAffected int64, err error)
	Delete(ctx context.Context, req *models.ComplexPrimaryKey) (rowsAffected int64, err error)
}

type OrderRepoI interface {
	Create(ctx context.Context, req *models.CreateOrder) (*models.OrderPrimaryKey, error)
	GetById(ctx context.Context, req *models.OrderPrimaryKey) (*models.Order, error)
	GetList(ctx context.Context, req *models.GetListOrderRequest) (resp *models.GetListOrderResponse, err error)
	GetFreeTimeSlots(ctx context.Context, req *models.GetFreeTimeSlotsRequest) (*models.GetFreeTimeSlotsResponse, error)
	CalculateTimeSlots(ctx context.Context, req *models.CalculateTimeSlotsRequest) (*models.CalculateTimeSlotsResponse, error)
	CheckTime(ctx context.Context, req *models.CheckTimeRequest) (*models.CheckTimeResponse, error)
	UpdatePatch(ctx context.Context, req *models.UpdatePatchRequest) (rowsAffected int64, err error)
}

type LongTermRepoI interface {
	Create(ctx context.Context, req *models.CreateLongTerm) (resp *models.LongTermPrimaryKey, err error)
	GetList(ctx context.Context, req *models.GetListLongTermRequest) (resp *models.GetListLongTermResponse, err error)
	Delete(ctx context.Context, req *models.LongTermPrimaryKey) (rowsAffected int64, err error)
}

type ExtraLessonRepoI interface {
	Create(ctx context.Context, req *models.CreateExtraLesson) (resp *models.ExtraLessonPrimaryKey, err error)
	GetList(ctx context.Context, req *models.GetListExtraLessonRequest) (resp *models.GetListExtraLessonResponse, err error)
	Delete(ctx context.Context, req *models.ExtraLessonPrimaryKey) (rowsAffected int64, err error)
}
