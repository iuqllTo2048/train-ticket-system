package service

import (
	"context"

	"example.com/train-ticket-system/backend-app/internal/datastructure"
	"example.com/train-ticket-system/backend-app/internal/repository"
)

type SeatState struct {
	TrainID        string                    `json:"train_id"`
	TotalSeats     int                       `json:"total_seats"`
	AvailableSeats int                       `json:"available_seats"`
	Bitmap         datastructure.BitmapState `json:"bitmap"`
}

func (s *TrainService) SeatSnapshot(
	ctx context.Context,
	trainID string,
) (SeatState, error) {

	// 1. 从数据库读取真实座位记录。
	train, occupied, err := s.repo.ReadSeatState(
		ctx,
		trainID,
	)

	if err != nil {
		return SeatState{}, err
	}

	if train.TotalSeats <= 0 {
		return SeatState{}, repository.ErrSeatStateConflict
	}

	// 2. 创建临时 Bitmap。
	bitmap := datastructure.NewBitmap(train.TotalSeats)

	// 3. 恢复真实座位状态。
	for _, seatNo := range occupied {

		index := seatNo - 1

		if index < 0 || index >= bitmap.Size() {
			return SeatState{}, repository.ErrSeatStateConflict
		}

		bitmap.Set(index)
	}

	// 4. 生成状态快照。
	state := bitmap.StateSnapshot()

	// 5. 检查库存一致性。
	if state.Free != train.AvailableSeats {
		return SeatState{}, repository.ErrSeatStateConflict
	}

	// 6. 返回完整座位状态。
	return SeatState{
		TrainID:        train.ID,
		TotalSeats:     train.TotalSeats,
		AvailableSeats: train.AvailableSeats,
		Bitmap:         state,
	}, nil
}

type SeatAllocationPreview struct {
	TrainID     string                    `json:"train_id"`
	Quantity    int                       `json:"quantity"`
	Success     bool                      `json:"success"`
	SeatNumbers []int                     `json:"seat_numbers"`
	Before      datastructure.BitmapState `json:"before"`
	After       datastructure.BitmapState `json:"after"`
	Trace       datastructure.BitmapTrace `json:"trace"`
	Preview     bool                      `json:"preview"`
}

func (s *TrainService) PreviewSeatAllocation(
	ctx context.Context,
	trainID string,
	quantity int,
) (SeatAllocationPreview, error) {

	if quantity <= 0 || quantity > 10 {
		return SeatAllocationPreview{}, ErrInvalidInput
	}

	// 1. 获取真实座位状态。
	state, err := s.SeatSnapshot(ctx, trainID)

	if err != nil {
		return SeatAllocationPreview{}, err
	}

	// 2. 构造用于分配预演的临时 Bitmap。
	bitmap := datastructure.NewBitmap(state.TotalSeats)

	for index, occupied := range state.Bitmap.Bits {
		if occupied {
			bitmap.Set(index)
		}
	}

	// 3. 执行真实分配算法，同时记录过程。
	indexes, ok, trace := bitmap.AllocateWithTrace(quantity)

	seatNumbers := make([]int, 0, len(indexes))

	for _, index := range indexes {
		seatNumbers = append(seatNumbers, index+1)
	}

	// 4. 返回分配前后状态及执行记录。
	return SeatAllocationPreview{
		TrainID:     trainID,
		Quantity:    quantity,
		Success:     ok,
		SeatNumbers: seatNumbers,
		Before:      state.Bitmap,
		After:       bitmap.StateSnapshot(),
		Trace:       trace,
		Preview:     true,
	}, nil
}
