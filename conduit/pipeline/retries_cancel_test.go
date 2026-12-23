package pipeline

import (
	"context"
	"errors"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/algorand/conduit/conduit/data"
)

func TestRetriesCancelDuringDelay(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	p := &pipelineImpl{
		ctx:    ctx,
		logger: log.New(),
		cfg: &data.Config{
			RetryCount: 5,
			RetryDelay: 2 * time.Second,
		},
	}

	calls := 0
	start := time.Now()
	_, _, err := retries(func(x uint64) (empty, error) {
		calls++
		if calls == 1 {
			go func() {
				time.Sleep(20 * time.Millisecond)
				cancel()
			}()
		}
		return empty{}, errors.New("transient")
	}, uint64(1), p, "test")

	elapsed := time.Since(start)
	if err == nil {
		t.Fatalf("expected error on canceled context")
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("retries blocked for %v instead of aborting promptly on context cancel", elapsed)
	}
}
