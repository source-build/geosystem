package gen

import (
	"context"
	"os"
	"time"
)

func NewID(dataCenterID ...int64) uint64 {
	var id int64
	if len(dataCenterID) > 0 {
		id = dataCenterID[0]
	} else {
		id = int64(os.Getppid())
	}

	nw := NewWorker(int64(os.Getppid()), id)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	return next(ctx, nw)
}

func next(ctx context.Context, nw *Worker) uint64 {
	for {
		select {
		case <-ctx.Done():
			return uint64(time.Now().UnixNano())
		default:
		}

		id, err := nw.NextID()
		if err != nil {
			time.Sleep(time.Second)
			continue
		}

		return id
	}
}
