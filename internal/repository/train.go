package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"

	"example.com/train-ticket-system/backend-app/internal/datastructure"
	"example.com/train-ticket-system/backend-app/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrSeatStateConflict = errors.New("座位占用状态与库存不一致")

	ErrNotFound = errors.New("车次不存在")

	ErrInsufficientSeats = errors.New("余票不足")

	ErrConflict = errors.New("数据冲突或存在购票记录")
)

type TrainRepository interface {
	ReadSeatState(
		ctx context.Context,
		trainID string,
	) (model.Train, []int, error)

	// 查询单个车次
	FindByID(
		ctx context.Context,
		id string,
	) (model.Train, error)

	// 查询车次列表
	List(
		ctx context.Context,
		from, to string,
	) ([]model.Train, error)

	// 新增车次
	Create(
		ctx context.Context,
		train model.Train,
	) error

	// 更新车次基本信息
	UpdateInfo(
		ctx context.Context,
		id string,
		changes map[string]any,
	) error

	// 删除车次
	Delete(
		ctx context.Context,
		id string,
	) error

	// 原子扣票,创建订单及购票流水
	Purchase(
		ctx context.Context,
		id string,
		userID string,
		quantity int,
	) (model.Order, error)
}

type GORMTrainRepository struct {
	db *gorm.DB
}

func NewGORMTrainRepository(db *gorm.DB) *GORMTrainRepository {
	return &GORMTrainRepository{db: db}
}

// FindByID 查询单个车次。
func (r *GORMTrainRepository) FindByID(
	ctx context.Context,
	id string,
) (model.Train, error) {

	var train model.Train

	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		Take(&train).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return train, ErrNotFound
	}

	return train, err
}

// List 查询车次列表。
func (r *GORMTrainRepository) List(
	ctx context.Context,
	from, to string,
) ([]model.Train, error) {

	trains := make([]model.Train, 0)

	query := r.db.WithContext(ctx).
		Model(&model.Train{})

	if from != "" {
		query = query.Where("from_station = ?", from)
	}

	if to != "" {
		query = query.Where("to_station = ?", to)
	}

	err := query.Order("id ASC").
		Find(&trains).Error

	return trains, err
}

// Create 插入新车次。
func (r *GORMTrainRepository) Create(
	ctx context.Context,
	train model.Train,
) error {

	err := r.db.WithContext(ctx).
		Create(&train).Error

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrConflict
	}

	return err
}

// UpdateInfo 更新车次的基本信息，不修改余票。
func (r *GORMTrainRepository) UpdateInfo(
	ctx context.Context,
	id string,
	changes map[string]any,
) error {

	result := r.db.WithContext(ctx).
		Model(&model.Train{}).
		Where("id = ?", id).
		Updates(changes)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected > 0 {
		return nil
	}

	// MySQL 对“修改为原值”可能返回 0。
	// 此时需要进一步判断车次是否存在。
	_, err := r.FindByID(ctx, id)
	return err
}

// Delete 删除车次。
// 存在购票流水时，由外键约束禁止删除。
func (r *GORMTrainRepository) Delete(
	ctx context.Context,
	id string,
) error {

	result := r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&model.Train{})

	if errors.Is(result.Error, gorm.ErrForeignKeyViolated) {
		return ErrConflict
	}

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

// generateOrderNo 生成随机订单编号。
func generateOrderNo() (string, error) {

	var data [16]byte

	_, err := rand.Read(data[:])

	if err != nil {
		return "", err
	}

	return "ORD-" + hex.EncodeToString(data[:]), nil
}

// Purchase 原子扣票，创建订单及购票流水
func (r *GORMTrainRepository) Purchase(
	ctx context.Context,
	id string,
	userID string,
	quantity int,
) (model.Order, error) {

	if quantity <= 0 || quantity > 10 {
		return model.Order{}, errors.New("非法购票数量")
	}

	var order model.Order

	orderNo, err := generateOrderNo()
	if err != nil {
		return model.Order{}, err
	}

	err = r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			// 第一步：获取车次行锁。
			var train model.Train

			err := tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).
				Where("id = ?", id).
				Take(&train).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			if err != nil {
				return err
			}

			// 第二步：查询当前已占用座位。
			var allocations []model.SeatAllocation

			if err := tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).
				Where("train_id = ?", train.ID).
				Find(&allocations).Error; err != nil {

				return err
			}

			// 第三步：构建 Bitmap，恢复座位状态。
			bitmap := datastructure.NewBitmap(
				train.TotalSeats,
			)

			for _, allocation := range allocations {

				index := allocation.SeatNo - 1

				if index < 0 || index >= bitmap.Size() {
					return ErrSeatStateConflict
				}

				bitmap.Set(index)
			}

			// 第四步：检查库存一致性。
			if bitmap.CountFree() != train.AvailableSeats {
				return ErrSeatStateConflict
			}

			// 第五步：使用 Bitmap 自动分配座位。
			indexes, ok := bitmap.Allocate(quantity)

			if !ok {
				return ErrInsufficientSeats
			}

			// 第六步：扣减数据库库存。
			result := tx.Model(&model.Train{}).
				Where(
					"id = ? AND available_seats >= ?",
					train.ID,
					quantity,
				).
				Update(
					"available_seats",
					gorm.Expr(
						"available_seats - ?",
						quantity,
					),
				)

			if result.Error != nil {
				return result.Error
			}

			if result.RowsAffected != 1 {
				return ErrSeatStateConflict
			}

			// 第七步：生成正式订单。
			if train.PriceCents <= 0 ||
				train.PriceCents > math.MaxInt64/int64(quantity) {

				return errors.New("订单金额不合法")
			}

			order = model.Order{
				OrderNo:          orderNo,
				TrainID:          train.ID,
				UserID:           userID,
				Quantity:         quantity,
				UnitPriceCents:   train.PriceCents,
				TotalAmountCents: train.PriceCents * int64(quantity),
				Status:           model.OrderStatusSuccess,
			}

			if err := tx.Create(&order).Error; err != nil {
				return err
			}

			// 第八步：持久化新分配的座位。
			newAllocations := make(
				[]model.SeatAllocation,
				0,
				quantity,
			)

			seatNumbers := make([]int, 0, quantity)

			for _, index := range indexes {

				seatNo := index + 1

				newAllocations = append(
					newAllocations,
					model.SeatAllocation{
						TrainID: train.ID,
						SeatNo:  seatNo,
						OrderID: &order.ID,
					},
				)

				seatNumbers = append(seatNumbers, seatNo)
			}

			if err := tx.Create(&newAllocations).Error; err != nil {
				return err
			}

			order.SeatNumbers = seatNumbers

			// 第九步：写入原有购票流水。
			log := model.PurchaseLog{
				TrainID:  train.ID,
				Quantity: quantity,
			}

			return tx.Create(&log).Error
		},
	)

	if err != nil {
		return model.Order{}, err
	}

	return order, nil
}
