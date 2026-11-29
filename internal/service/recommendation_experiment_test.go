package service

import (
	"context"
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"testing"

	"example.com/train-ticket-system/backend-app/internal/model"
	"example.com/train-ticket-system/backend-app/internal/repository"
)

// 只覆盖 List，其余仓储方法不参与算法实验。
type candidateRepository struct {
	repository.TrainRepository
	trains []model.Train
}

func (r candidateRepository) List(context.Context, string, string) ([]model.Train, error) {
	return r.trains, nil
}

func experimentTrains(n int) []model.Train {
	rng := rand.New(rand.NewSource(20261129))
	trains := make([]model.Train, n)
	for i := range trains {
		trains[i] = model.Train{ID: fmt.Sprintf("T%06d", i), PriceCents: int64(rng.Intn(100000) + 1), AvailableSeats: rng.Intn(101)}
	}
	return trains
}

func sortedRecommendation(input []model.Train, strategy string, k int) []model.Train {
	copy := make([]model.Train, 0, len(input))
	for _, train := range input {
		if train.AvailableSeats > 0 {
			copy = append(copy, train)
		}
	}
	sort.Slice(copy, func(i, j int) bool {
		a, b := copy[i], copy[j]
		if strategy == "price" {
			if a.PriceCents != b.PriceCents {
				return a.PriceCents < b.PriceCents
			}
		} else if a.AvailableSeats != b.AvailableSeats {
			return a.AvailableSeats > b.AvailableSeats
		}
		return a.ID < b.ID
	})
	return copy[:min(k, len(copy))]
}

func TestRecommendationReference(t *testing.T) {
	for _, n := range []int{0, 1, 10, 100, 1000} {
		trains := experimentTrains(n)
		for _, strategy := range []string{"price", "seats"} {
			for _, k := range []int{1, 3, 10, 50} {
				t.Run(fmt.Sprintf("%s/n=%d/k=%d", strategy, n, k), func(t *testing.T) {
					svc := NewTrainService(candidateRepository{trains: trains})
					got, err := svc.RecommendTrains(context.Background(), "", "", strategy, k)
					want := sortedRecommendation(trains, strategy, k)
					if err != nil || !reflect.DeepEqual(got, want) {
						t.Fatalf("n=%d k=%d strategy=%s error=%v", n, k, strategy, err)
					}
					t.Logf("seed=20261129 compared=%d result_count=%d exact_match=true", n, len(got))
				})
			}
		}
	}
}

func BenchmarkTopKExperiment(b *testing.B) {
	for _, n := range []int{100, 1000, 10000, 100000} {
		trains := experimentTrains(n)
		svc := NewTrainService(candidateRepository{trains: trains})
		for _, k := range []int{3, 10, 50} {
			want := sortedRecommendation(trains, "price", k)
			got, err := svc.RecommendTrains(context.Background(), "", "", "price", k)
			if err != nil || !reflect.DeepEqual(got, want) {
				b.Fatal("reference mismatch")
			}
			b.Run(fmt.Sprintf("Heap/n=%d/k=%d", n, k), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					result, err := svc.RecommendTrains(context.Background(), "", "", "price", k)
					if err != nil || len(result) != len(want) {
						b.Fatal(err)
					}
				}
			})
			b.Run(fmt.Sprintf("Sort/n=%d/k=%d", n, k), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					result := sortedRecommendation(trains, "price", k)
					if len(result) != len(want) {
						b.Fatal("size")
					}
				}
			})
		}
	}
}
