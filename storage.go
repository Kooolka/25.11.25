package main

import (
	"encoding/json"
	"os"
	"time"
)

func NewApp(stateFile string) *App {
	app := &App{
		state: &AppState{
			LastID:   0,
			LinkSets: make(map[int]*LinkSet),
		},
		stateFile: stateFile,
	}
	
	// Автоматически загружаем состояние при создании
	if err := app.LoadState(); err != nil {
		// Если файла нет - нормально для первого запуска
		if !os.IsNotExist(err) {
			panic("Failed to load state: " + err.Error())
		}
	}
	
	return app
}

func (app *App) SaveLinkSet(links map[string]string) *LinkSet {
	app.mu.Lock()
	defer app.mu.Unlock()

	app.state.LastID++
	linkSet := &LinkSet{
		ID:      app.state.LastID,
		Links:   links,
		Created: time.Now(),
	}
	
	app.state.LinkSets[linkSet.ID] = linkSet
	
	return linkSet
}

func (app *App) GetLinkSets(ids []int) []*LinkSet {
	app.mu.RLock()
	defer app.mu.RUnlock()

	result := make([]*LinkSet, 0, len(ids))
	for _, id := range ids {
		if linkSet, exists := app.state.LinkSets[id]; exists {
			result = append(result, linkSet)
		}
	}
	return result
}

func (app *App) SaveState() error {
	app.mu.RLock()
	defer app.mu.RUnlock()

	data, err := json.MarshalIndent(app.state, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(app.stateFile, data, 0644)
}

func (app *App) LoadState() error {
	app.mu.Lock()
	defer app.mu.Unlock()

	data, err := os.ReadFile(app.stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // файл не существует 
		}
		return err
	}
	
	return json.Unmarshal(data, &app.state)
}