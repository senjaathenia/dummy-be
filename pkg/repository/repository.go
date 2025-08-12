package repository

import (
	"context"

	"gorm.io/gorm"
)

type GenericRepository[T any] struct {
	DB *gorm.DB
}

func NewGenericRepository[T any](db *gorm.DB) *GenericRepository[T] {
	return &GenericRepository[T]{DB: db}
}



func (r *GenericRepository[T]) FindAll(ctx context.Context, out *[]T) error {
	return r.DB.WithContext(ctx).Find(out).Error
}

func (r *GenericRepository[T]) Create(ctx context.Context, entity *T) error {
	return r.DB.WithContext(ctx).Create(entity).Error
}

func (r *GenericRepository[T]) GetAll(ctx context.Context) ([]T, error) {
	var entities []T
	err := r.DB.WithContext(ctx).Find(&entities).Error
	return entities, err
}

func (r *GenericRepository[T]) GetByID(ctx context.Context, id uint) (*T, error) {
	var entity T
	err := r.DB.WithContext(ctx).First(&entity, id).Error
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

// Di repository.go, tambahkan fungsi khusus untuk preload relasi
func (r *GenericRepository[T]) FindAllWithPreload(ctx context.Context, out *[]T, preloads ...string) error {
    db := r.DB.WithContext(ctx)
    for _, preload := range preloads {
        db = db.Preload(preload)
    }
    return db.Find(out).Error
}

// Fungsi untuk GetByID dengan Preload
func (r *GenericRepository[T]) GetByIDWithPreload(ctx context.Context, id uint, preloads ...string) (*T, error) {
    var entity T
    db := r.DB.WithContext(ctx)
    for _, preload := range preloads {
        db = db.Preload(preload)
    }
    err := db.First(&entity, id).Error
    if err != nil {
        return nil, err
    }
    return &entity, nil
}

func (r *GenericRepository[T]) Update(ctx context.Context, entity *T) error {
	return r.DB.WithContext(ctx).Save(entity).Error
}

func (r *GenericRepository[T]) Delete(ctx context.Context, id uint) error {
	return r.DB.WithContext(ctx).Delete(new(T), id).Error
}

