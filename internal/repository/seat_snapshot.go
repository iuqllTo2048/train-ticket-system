package repository

import (
	"context"
	"database/sql"
	"errors"

	"example.com/train-ticket-system/backend-app/internal/model"
	"gorm.io/gorm"
)

// ReadSeatState 读取指定车次的一致座位状态。
func (r *GORMTrainRepository) ReadSeatState(
	ctx context.Context,
	trainID string,
) (model.Train, []int, error) {

	var train model.Train

	occupied := make([]int, 0)

	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			// 1. 查询车次基本信息。
			err := tx.
				Where("id = ?", trainID).
				Take(&train).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			if err != nil {
				return err
			}

			// 2. 查询全部已占用座位编号。
			return tx.
				Model(&model.SeatAllocation{}).
				Where("train_id = ?", trainID).
				Order("seat_no ASC").
				Pluck("seat_no", &occupied).Error
		},
		&sql.TxOptions{
			Isolation: sql.LevelRepeatableRead,
			ReadOnly:  true,
		},
	)

	if err != nil {
		return model.Train{}, nil, err
	}

	return train, occupied, nil
}
