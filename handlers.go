package main

import (
	"encoding/json"
	"net/http"
)

func (app *App) CheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Links) == 0 {
		http.Error(w, "No links provided", http.StatusBadRequest)
		return
	}

	// Проверяем ссылки конкурентно
	results := app.CheckLinks(req.Links)
	linkSet := app.SaveLinkSet(results)
	
	// Сохраняем состояние после каждого запроса
	if err := app.SaveState(); err != nil {
		http.Error(w, "Failed to save state: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(LinkResponse{
		Links:    results,
		LinksNum: linkSet.ID,
	})
}

func (app *App) ReportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.LinksList) == 0 {
		http.Error(w, "No links list provided", http.StatusBadRequest)
		return
	}

	linkSets := app.GetLinkSets(req.LinksList)
	
	if len(linkSets) == 0 {
		http.Error(w, "No link sets found for provided IDs", http.StatusNotFound)
		return
	}

	pdfData, err := app.GeneratePDFReport(linkSets)
	if err != nil {
		http.Error(w, "Error generating PDF: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	w.Write(pdfData)
}