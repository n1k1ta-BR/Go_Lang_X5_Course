package processor

import (
	"context"
	"log"
	"sync"
	"time"
)

// ProcessFiles запускает обработчик и сразу возвращает два канала.
// results передаёт результаты; done закрывается после выхода раздатчика и работников.
// После отмены получатель может перестать читать results, но должен дождаться done.
func ProcessFiles(ctx context.Context, paths []string, workers int, lineDelay time.Duration) (<-chan Result, <-chan struct{}) {
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan string)
	results := make(chan Result)
	done := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(jobs)
		for _, path := range paths {
			// TODO 2: дайте раздатчику выйти, если контекст отменили.
			select {
			case <-ctx.Done():
				log.Printf("Раздатчик завершился: %v", ctx.Err())
				return
			case jobs <- path:
			}
		}
	}()

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					log.Printf("Работник завершился: %v", ctx.Err())
					return
				case path, ok := <-jobs:
					if ok == false {
						return
					}
					if ctx.Err() != nil {
						log.Printf("Работник завершил работу: %v", ctx.Err())
						return
					}
					result := analyzeFile(ctx, path, lineDelay)
					select {
					case <-ctx.Done():
						log.Printf("Работник завершился: %v", ctx.Err())
						return
					case results <- result:
					}
				}
			}

		}()
	}

	go func() {
		wg.Wait()
		close(results)
		close(done)
	}()
	return results, done
}
