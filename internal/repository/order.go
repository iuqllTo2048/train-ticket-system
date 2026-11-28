package repository

import (
	"context"
	"errors"

	"example.com/train-ticket-system/backend-app/internal/model"
	"gorm.io/gorm"
)

var ErrOrderNotFound = errors.New("订单不存在")

// OrderRepository 定义订单查询接口。
type OrderRepository interface {
	FindByOrderNo(
		ctx context.Context,
		orderNo string,
	) (model.Order, error)

	ListByUserID(
		ctx context.Context,
		userID string,
	) ([]model.Order, error)
}

// GORMOrderRepository 实现订单查询接口。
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

	err := r.db.WithContext(ctx).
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

	err = r.db.WithContext(ctx).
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

	orders := make([]model.Order, 0)

	// 1. 查询用户全部订单。
	err := r.db.WithContext(ctx).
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

	err = r.db.WithContext(ctx).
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
