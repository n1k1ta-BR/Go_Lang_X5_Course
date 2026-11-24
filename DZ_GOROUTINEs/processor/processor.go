package processor

import (
	"sync"
	"sync/atomic"
)

// для вывода атомиков из доп задания
type Stats struct {
	//mu sinc.Mutex
	TotalWords atomic.Int64
	TotalLines atomic.Int64
}

func ProcessFiles(paths []string, workers int, stats *Stats) <-chan Result {
	if workers < 1 {
		workers = 1
	}
	results := make(chan Result)

	jobs := make(chan string)
	go func() {
		for _, path := range paths {
			jobs <- path
		}
		close(jobs)
	}()

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				result := analyzeFile(path)
				//stats.mu.Lock()
				stats.TotalWords.Add(int64(result.Words))
				stats.TotalLines.Add(int64(result.Lines))
				//stats.mu.Unlock()
				results <- result
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}
