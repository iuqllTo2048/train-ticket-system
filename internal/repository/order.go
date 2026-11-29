package repository

import (
	"context"
	"database/sql"
	"errors"

	"example.com/train-ticket-system/backend-app/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrOrderNotFound      = errors.New("订单不存在")
	ErrOrderNotRefundable = errors.New("订单状态或座位记录不支持退票")
)

// OrderRepository 定义订单查询和退票接口。
type OrderRepository interface {
	FindByOrderNo(
		ctx context.Context,
		orderNo string,
	) (model.Order, error)

	ListByUserID(
		ctx context.Context,
		userID string,
	) ([]model.Order, error)
	Cancel(ctx context.Context, orderNo, userID string) (model.Order, error)
}

// GORMOrderRepository 实现订单查询和退票接口。
type GORMOrderRepository struct {
	db *gorm.DB
}

func NewGORMOrderRepository(
	db *gorm.DB,
) *GORMOrderRepository {
	return &GORMOrderRepository{db: db}
}

// FindByOrderNo 根据订单编号查询订单。
func (r *GORMOrderRepository) FindByOrderNo(
	ctx context.Context,
	orderNo string,
) (model.Order, error) {
	var order model.Order
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		order, err = findOrderWithSeats(tx, orderNo)
		return err
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return order, err
}

func findOrderWithSeats(tx *gorm.DB, orderNo string) (model.Order, error) {
	var order model.Order

	err := tx.
		Where("order_no = ?", orderNo).
		Take(&order).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Order{}, ErrOrderNotFound
	}

	if err != nil {
		return model.Order{}, err
	}

	// 根据订单主键查询对应的座位编号。
	seatNumbers := make([]int, 0)

	err = tx.
		Model(&model.SeatAllocation{}).
		Where("order_id = ?", order.ID).
		Order("seat_no ASC").
		Pluck("seat_no", &seatNumbers).Error

	if err != nil {
		return model.Order{}, err
	}

	order.SeatNumbers = seatNumbers

	return order, nil
}

// ListByUserID 查询指定用户的全部订单。
func (r *GORMOrderRepository) ListByUserID(
	ctx context.Context,
	userID string,
) ([]model.Order, error) {
	var orders []model.Order
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		orders, err = listOrdersWithSeats(tx, userID)
		return err
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return orders, err
}

func listOrdersWithSeats(tx *gorm.DB, userID string) ([]model.Order, error) {
	orders := make([]model.Order, 0)

	// 1. 查询用户全部订单。
	err := tx.
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Find(&orders).Error

	if err != nil {
		return nil, err
	}

	if len(orders) == 0 {
		return orders, nil
	}

	// 2. 提取全部订单ID。
	orderIDs := make([]uint64, 0, len(orders))

	for _, order := range orders {
		orderIDs = append(orderIDs, order.ID)
	}

	// 3. 批量查询座位记录。
	var allocations []model.SeatAllocation

	err = tx.
		Where("order_id IN ?", orderIDs).
		Order("order_id ASC, seat_no ASC").
		Find(&allocations).Error

	if err != nil {
		return nil, err
	}

	// 4. 根据订单ID对座位进行分组。
	seatMap := make(map[uint64][]int)

	for _, allocation := range allocations {
		if allocation.OrderID == nil {
			continue
		}

		orderID := *allocation.OrderID

		seatMap[orderID] = append(
			seatMap[orderID],
			allocation.SeatNo,
		)
	}

	// 5. 将座位编号填充回订单对象。
	for i := range orders {
		orders[i].SeatNumbers = seatMap[orders[i].ID]
	}

	return orders, nil
}

// Cancel 在同一事务中取消订单、释放座位并恢复库存。
func (r *GORMOrderRepository) Cancel(ctx context.Context, orderNo, userID string) (model.Order, error) {
	db := r.db.WithContext(ctx)
	var order model.Order
	err := db.Where("order_no = ?", orderNo).Take(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Order{}, ErrOrderNotFound
	}
	if err != nil {
		return model.Order{}, err
	}
	if order.UserID != userID {
		return model.Order{}, ErrOrderNotFound
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		// 与购票使用同一个车次行锁，串行化同车次的库存和座位写入。
		lock := clause.Locking{Strength: "UPDATE"}
		var train model.Train
		if err := tx.Clauses(lock).Where("id = ?", order.TrainID).Take(&train).Error; err != nil {
			return err
		}
		if err := tx.Clauses(lock).Where("id = ?", order.ID).Take(&order).Error; err != nil {
			return err
		}
		if order.Status == model.OrderStatusCancelled {
			return nil
		}
		if order.Status != model.OrderStatusSuccess || order.Quantity <= 0 {
			return ErrOrderNotRefundable
		}

		var seats []model.SeatAllocation
		if err := tx.Where("order_id = ?", order.ID).Find(&seats).Error; err != nil {
			return err
		}
		if len(seats) != order.Quantity {
			return ErrOrderNotRefundable
		}
		for _, seat := range seats {
			if seat.TrainID != train.ID || seat.SeatNo < 1 || seat.SeatNo > train.TotalSeats {
				return ErrSeatStateConflict
			}
		}
		var occupied int64
		if err := tx.Model(&model.SeatAllocation{}).Where("train_id = ?", train.ID).Count(&occupied).Error; err != nil {
			return err
		}
		if train.AvailableSeats < 0 || occupied != int64(train.TotalSeats-train.AvailableSeats) {
			return ErrSeatStateConflict
		}

		released := tx.Where("train_id = ? AND order_id = ?", train.ID, order.ID).Delete(&model.SeatAllocation{})
		if released.Error != nil {
			return released.Error
		}
		if released.RowsAffected != int64(order.Quantity) {
			return ErrSeatStateConflict
		}
		if err := tx.Model(&train).Update("available_seats", train.AvailableSeats+order.Quantity).Error; err != nil {
			return err
		}
		return tx.Model(&order).Update("status", model.OrderStatusCancelled).Error
	})
	if err != nil {
		return model.Order{}, err
	}
	return order, nil
}
