package main

import (
	"time"
	"sync"
)

// LinkRequest представляет запрос на проверку набора ссылок
type LinkRequest struct {
	Links []string `json:"links"`
}

// LinkResponse содержит результаты проверки ссылок
type LinkResponse struct {
	Links    map[string]string `json:"links"`
	LinksNum int               `json:"links_num"`
}

// ReportRequest содержит список ID наборов ссылок для отчета
type ReportRequest struct {
	LinksList []int `json:"links_list"`
}

// LinkSet представляет проверенный набор ссылок с временем создания
type LinkSet struct {
	ID      int               `json:"id"`
	Links   map[string]string `json:"links"`
	Created time.Time         `json:"created"`
}

// App представляет основное приложение с состоянием и блокировками
// для безопасного доступа из нескольких горутин
type App struct {
	mu        sync.RWMutex
	state     *AppState
	stateFile string
}

// AppState хранит все данные приложения для сохранения между перезапусками
type AppState struct {
	LastID   int                `json:"last_id"`
	LinkSets map[int]*LinkSet   `json:"link_sets"`
}