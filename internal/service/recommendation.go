package service

import (
	"context"
	"fmt"

	"example.com/train-ticket-system/backend-app/internal/datastructure"
	"example.com/train-ticket-system/backend-app/internal/model"
)

// 普通推荐接口。
func (s *TrainService) RecommendTrains(
	ctx context.Context,
	from, to, strategy string,
	k int,
) ([]model.Train, error) {

	result, _, err := s.recommendTrains(
		ctx, from, to, strategy, k, false,
	)

	return result, err
}

// 带有 Trace 的推荐接口。
func (s *TrainService) RecommendTrainsWithTrace(
	ctx context.Context,
	from, to, strategy string,
	k int,
) ([]model.Train, *datastructure.HeapTrace[model.Train], error) {

	return s.recommendTrains(
		ctx, from, to, strategy, k, true,
	)
}

// 两种接口共用的核心推荐算法。
func (s *TrainService) recommendTrains(
	ctx context.Context,
	from, to, strategy string,
	k int,
	enableTrace bool,
) ([]model.Train, *datastructure.HeapTrace[model.Train], error) {

	// 1. 参数校验。
	if k <= 0 || k > 50 {
		return nil, nil, fmt.Errorf(
			"%w: k 必须在 1 到 50 之间",
			ErrInvalidInput,
		)
	}

	// 2. 定义推荐优先级。
	var better func(a, b model.Train) bool

	switch strategy {
	case "price":
		better = func(a, b model.Train) bool {
			if a.PriceCents == b.PriceCents {
				return a.ID < b.ID
			}

			return a.PriceCents < b.PriceCents
		}

	case "seats":
		better = func(a, b model.Train) bool {
			if a.AvailableSeats == b.AvailableSeats {
				return a.ID < b.ID
			}

			return a.AvailableSeats > b.AvailableSeats
		}

	default:
		return nil, nil, fmt.Errorf(
			"%w: 不支持的推荐策略",
			ErrInvalidInput,
		)
	}

	// 3. 从数据库查询候选车次。
	trains, err := s.List(ctx, from, to)

	if err != nil {
		return nil, nil, err
	}

	// 4. 创建 Heap。
	h := datastructure.NewHeap(
		func(a, b model.Train) bool {
			return better(b, a)
		},
	)

	// 新增：按需开启 Trace。
	if enableTrace {
		h.EnableTrace()
	}

	// 5. 执行 Top-K 筛选。
	for _, train := range trains {

		// 跳过售罄车次。
		if train.AvailableSeats <= 0 {
			h.Record("skip_sold_out:" + train.ID)
			continue
		}

		// 记录当前候选车次。
		h.Record("candidate:" + train.ID)

		// 堆未满，直接插入。
		if h.Len() < k {
			h.Push(train)
			continue
		}

		// 获取当前最差候选车次。
		worst, _ := h.Peek()

		// 新车次更优，替换堆顶。
		if better(train, worst) {

			h.Record(
				"replace:" + worst.ID + "->" + train.ID,
			)

			h.Pop()
			h.Push(train)

		} else {
			h.Record("reject:" + train.ID)
		}
	}

	// 记录筛选结束时的 Heap。
	h.Record("selection_done")

	// 6. 按推荐顺序输出结果。
	result := make([]model.Train, h.Len())

	h.Record("output_start")

	for i := len(result) - 1; i >= 0; i-- {
		train, _ := h.Pop()
		result[i] = train
	}

	h.Record("output_done")

	// 新增：同时返回算法执行记录。
	return result, h.Trace(), nil
}
