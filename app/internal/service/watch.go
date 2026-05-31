package service

import (
	"beholder/app/internal/initializers"
	"beholder/app/internal/models"
	"beholder/gen/beholder_outer_v1"
	"context"
	"fmt"
	"log"

	syncmap "github.com/zolstein/sync-map"
)

var (
	Services = syncmap.Map[string, *models.Service]{}
	Signals  = make(chan models.ServiceSignal)
)

func StartWatching(ctx context.Context) {
	for {
		select {
		case signal := <-Signals:
			_, err := initializers.BeholderHandler.PropagateSignal(ctx, &beholder_outer_v1.ServiceSignal{
				Id:     signal.Id,
				Signal: string(signal.Signal),
			})
			if err != nil {
				log.Println(fmt.Sprintf("error sending signal:%s to service:%s", signal.Signal, signal.Id), err)
				continue
			}
			log.Println(fmt.Sprintf("service:%s sending signal:%s", signal.Id, signal.Signal))
		case <-ctx.Done():
			return
		}
	}
}
