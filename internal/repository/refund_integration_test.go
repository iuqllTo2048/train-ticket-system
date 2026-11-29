package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"example.com/train-ticket-system/backend-app/internal/model"
	mysqlconfig "github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestRefundMissingSeatRollback(t *testing.T) {
	if os.Getenv("RAILWAY_DB_TESTS") != "1" {
		t.Skip("set RAILWAY_DB_TESTS=1 with MYSQL_USER and MYSQL_PASSWORD for MySQL integration")
	}
	address := os.Getenv("MYSQL_ADDR")
	if address == "" {
		address = "127.0.0.1:3306"
	}
	config := mysqlconfig.Config{
		User: os.Getenv("MYSQL_USER"), Passwd: os.Getenv("MYSQL_PASSWORD"),
		Net: "tcp", Addr: address, DBName: "train_ticket_app", ParseTime: true,
		Params: map[string]string{"charset": "utf8mb4"}, Loc: time.Local,
	}
	db, err := gorm.Open(gormmysql.Open(config.FormatDSN()), &gorm.Config{})
	if err != nil {
		t.Fatal("cannot connect to configured MySQL integration database")
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal("cannot access connection")
	}
	defer sqlDB.Close()
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	key := fmt.Sprintf("QA-LEGACY-%d", time.Now().UnixNano())
	train := model.Train{ID: key, FromStation: "测试东", ToStation: "测试北", PriceCents: 100, TotalSeats: 1, AvailableSeats: 0}
	order := model.Order{OrderNo: key, TrainID: key, UserID: key, Quantity: 1, UnitPriceCents: 100, TotalAmountCents: 100, Status: model.OrderStatusSuccess}
	rollback := errors.New("intentional fixture rollback")
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&train).Error; err != nil {
			return err
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		_, err := NewGORMOrderRepository(tx).Cancel(ctx, order.OrderNo, order.UserID)
		if !errors.Is(err, ErrOrderNotRefundable) {
			return fmt.Errorf("expected missing-seat conflict, got %v", err)
		}
		var savedTrain model.Train
		if err := tx.Take(&savedTrain, "id = ?", key).Error; err != nil {
			return err
		}
		var savedOrder model.Order
		if err := tx.Take(&savedOrder, "id = ?", order.ID).Error; err != nil {
			return err
		}
		if savedOrder.Status != model.OrderStatusSuccess || savedTrain.AvailableSeats != 0 {
			return errors.New("order or inventory changed")
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	var remaining int64
	if err := db.WithContext(ctx).Model(&model.Train{}).Where("id = ?", key).Count(&remaining).Error; err != nil || remaining != 0 {
		t.Fatal("fixture rollback failed")
	}
	t.Log("missing seats rejected; status=SUCCESS available=0; outer rollback left 0 fixture rows")
}
