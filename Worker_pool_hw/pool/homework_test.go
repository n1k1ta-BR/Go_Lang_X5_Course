package pool

import (
	"context"
	"errors"
	"maps"
	"testing"
	"time"
)

const homeworkTestTimeout = 2 * time.Second

func TestHomeworkResults(t *testing.T) {
	cases := []struct {
		name      string
		workers   int
		queueSize int
		input     []Order
		want      map[int]int
	}{
		{
			name:      "one_worker_unbuffered",
			workers:   1,
			queueSize: 0,
			input:     []Order{{ID: 1}, {ID: 2}, {ID: 3}},
			want:      map[int]int{1: 1, 2: 1, 3: 1},
		},
		{
			name:      "repeated_id",
			workers:   3,
			queueSize: 2,
			input:     []Order{{ID: 7}, {ID: 9}, {ID: 7}, {ID: 7}},
			want:      map[int]int{7: 3, 9: 1},
		},
	}

	type outcome struct {
		results []Result
		err     error
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), homeworkTestTimeout)
			defer cancel()

			done := make(chan outcome, 1)
			go func() {
				results, err := Run(ctx, testCase.workers, testCase.queueSize, testCase.input,
					func(context.Context, Order) (string, error) {
						return "ok", nil
					})
				done <- outcome{results: results, err: err}
			}()

			var got outcome
			select {
			case got = <-done:
			case <-ctx.Done():
				t.Fatal("Run did not finish in time")
			}
			if got.err != nil {
				t.Fatalf("Run returned an error: %v", got.err)
			}

			counts := make(map[int]int)
			for _, result := range got.results {
				if result.Confirmation != "ok" || result.Err != nil {
					t.Fatalf("unexpected result: %+v", result)
				}
				counts[result.OrderID]++
			}
			if !maps.Equal(counts, testCase.want) {
				t.Fatalf("result counts = %v, want %v", counts, testCase.want)
			}
		})
	}
}

func TestHomeworkCancelAfterStart(t *testing.T) {
	limit, stop := context.WithTimeout(context.Background(), homeworkTestTimeout)
	defer stop()
	ctx, cancel := context.WithCancel(limit)
	defer cancel()

	started := make(chan struct{})
	finished := make(chan struct{})
	done := make(chan error, 1)

	go func() {
		_, err := Run(ctx, 1, 0, []Order{{ID: 1}}, func(handlerCtx context.Context, _ Order) (string, error) {
			defer close(finished)
			close(started)

			select {
			case <-handlerCtx.Done():
				return "", handlerCtx.Err()
			case <-limit.Done():
				return "", limit.Err()
			}
		})
		done <- err
	}()

	select {
	case <-started:
		cancel()
	case err := <-done:
		t.Fatalf("Run returned before the handler started: %v", err)
	case <-limit.Done():
		t.Fatal("handler did not start in time")
	}

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run returned %v, want %v", err, context.Canceled)
		}
	case <-limit.Done():
		t.Fatal("Run did not finish after cancellation")
	}

	select {
	case <-finished:
	default:
		t.Fatal("Run returned before the handler finished")
	}
}
