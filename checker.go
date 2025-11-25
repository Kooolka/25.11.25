package main

import (
	"net/http"
	"strings"
	"time"
	"sync"
)

// CheckLinks проверяет доступность всех переданных ссылок
func (app *App) CheckLinks(urls []string) map[string]string {
	results := make(map[string]string)
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Ограничиваем количество одновременных запросов
	semaphore := make(chan struct{}, 10)

	for _, url := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			
			// Захватываем слот в семафоре
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			status := app.CheckLink(u)
			
			mu.Lock()
			results[u] = status
			mu.Unlock()
		}(url)
	}

	wg.Wait()
	return results
}

// CheckLink проверяет доступность одной ссылки
func (app *App) CheckLink(url string) string {
	fullURL := url
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		fullURL = "https://" + url // Пробуем HTTPS сначала
	}

	client := http.Client{
		Timeout: 10 * time.Second,
	}
	
	resp, err := client.Head(fullURL)
	if err != nil {
		return "not available"
	}
	defer resp.Body.Close()
	
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return "available"
	}
	return "not available"
}