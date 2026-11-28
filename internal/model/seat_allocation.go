package model

type SeatAllocation struct {
	TrainID string `gorm:"column:train_id;primaryKey;size:32" json:"train_id"`

	SeatNo int `gorm:"column:seat_no;primaryKey;autoIncrement:false" json:"seat_no"`

	OrderID *uint64 `gorm:"column:order_id" json:"order_id"`
}

func (SeatAllocation) TableName() string {
	return "seat_allocations"
}
