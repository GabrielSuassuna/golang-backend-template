package models

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"template/pkg/scopes"
)

type RepositoryInterface[T any] interface {
	FindAll(ctx context.Context) ([]*T, error)
	Find(ctx context.Context, page, pageSize int, filter T, sorts ...scopes.SortableField) ([]*T, int64, error)
	FindOne(ctx context.Context, filter *T) (*T, error)
	FindByID(ctx context.Context, id string) (*T, error)
	Create(ctx context.Context, item *T) error
	Save(ctx context.Context, item *T) error
	Delete(ctx context.Context, id string) error
	DeletePermanent(ctx context.Context, id string) error
}

type RepositoryModel[T any] struct {
}

func (r *RepositoryModel[T]) GetClient(ctx context.Context) *gorm.DB {
	return ctx.Value("DB").(*gorm.DB)
}

func (r *RepositoryModel[T]) FindAll(ctx context.Context) ([]*T, error) {
	var items []*T

	result := r.GetClient(ctx).Preload(clause.Associations).Find(&items)

	if result.Error != nil {
		return nil, result.Error
	}

	return items, nil
}

func (r *RepositoryModel[T]) Find(ctx context.Context, page, pageSize int, filter T, sorts ...scopes.SortableField) ([]*T, int64, error) {
	var count int64
	var items []*T

	result := r.GetClient(ctx).Model(&filter).Where(&filter).Count(&count)

	if result.Error != nil {
		return nil, 0, result.Error
	}

	result = r.GetClient(ctx).
		Scopes(scopes.Paginate(page, pageSize), scopes.Sort(sorts...)).
		Preload(clause.Associations).
		Where(&filter).Find(&items)

	if result.Error != nil {
		return nil, 0, result.Error
	}

	return items, count, nil
}

func (r *RepositoryModel[T]) FindOne(ctx context.Context, filter *T) (*T, error) {
	var item T

	result := r.GetClient(ctx).Preload(clause.Associations).Where(&filter).First(&item)

	if result.Error != nil {
		return nil, result.Error
	}

	return &item, nil
}

func (r *RepositoryModel[T]) FindByID(ctx context.Context, id string) (*T, error) {
	var item T

	result := r.GetClient(ctx).
		Preload(clause.Associations).
		Where("id = ?", id).First(&item)

	if result.Error != nil {
		return nil, result.Error
	}

	return &item, nil
}

func (r *RepositoryModel[T]) Create(ctx context.Context, item *T) error {
	result := r.GetClient(ctx).Create(&item)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *RepositoryModel[T]) Save(ctx context.Context, item *T) error {
	result := r.GetClient(ctx).Save(&item)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *RepositoryModel[T]) Update(ctx context.Context, id string, item *T) error {
	result := r.GetClient(ctx).Where("id = ?", id).Updates(&item)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *RepositoryModel[T]) Delete(ctx context.Context, id string) error {
	item, err := r.FindByID(ctx, id)

	if err != nil {
		return err
	}

	result := r.GetClient(ctx).Delete(&item)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *RepositoryModel[T]) DeletePermanent(ctx context.Context, id string) error {
	item, err := r.FindByID(ctx, id)

	if err != nil {
		return err
	}

	result := r.GetClient(ctx).Unscoped().Delete(&item)

	if result.Error != nil {
		return result.Error
	}

	return nil
}
