package processor

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

var stats Stats

func TestAnalyzeFile(t *testing.T) {
	path := filepath.Join("..", "testdata", "orders-a.txt")
	got := analyzeFile(path)
	if got.Err != nil || got.Path != path || got.Lines != 3 || got.Words != 5 {
		t.Fatalf("результат = %+v, ожидаем этот путь, 3 строки и 5 слов", got)
	}
}

func TestProcessFiles(t *testing.T) {
	paths := []string{
		filepath.Join("..", "testdata", "orders-a.txt"),
		filepath.Join("..", "testdata", "orders-b.txt"),
		filepath.Join("..", "testdata", "empty.txt"),
	}
	want := map[string][2]int{
		paths[0]: {3, 5},
		paths[1]: {2, 4},
		paths[2]: {0, 0},
	}

	for got := range ProcessFiles(paths, 2, &stats) {
		stats, found := want[got.Path]
		if !found {
			t.Fatalf("лишний результат для %q", got.Path)
		}
		if got.Err != nil || got.Lines != stats[0] || got.Words != stats[1] {
			t.Fatalf("для %q получили %+v, ожидаем строк и слов %v", got.Path, got, stats)
		}
		delete(want, got.Path)
	}
	if len(want) > 0 {
		t.Fatalf("не получены результаты: %v", want)
	}
}

func TestProcessFilesWithMissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.txt")
	existing := filepath.Join("..", "testdata", "orders-a.txt")
	results := ProcessFiles([]string{missing, existing}, 1, &Stats{})

	missingResult := <-results
	existingResult := <-results
	if missingResult.Path == existing {
		missingResult, existingResult = existingResult, missingResult
	}
	if missingResult.Path != missing || !errors.Is(missingResult.Err, os.ErrNotExist) {
		t.Errorf("для %q получили %+v, ожидаем ошибку отсутствия файла", missing, missingResult)
	}
	if existingResult.Path != existing || existingResult.Err != nil || existingResult.Lines != 3 || existingResult.Words != 5 {
		t.Errorf("для %q получили %+v, ожидаем 3 строки и 5 слов", existing, existingResult)
	}
	if extra, ok := <-results; ok {
		t.Errorf("лишний результат: %+v", extra)
	}
}
