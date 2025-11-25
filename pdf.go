package main

import (
	"bytes"
	"fmt"

	"github.com/jung-kurt/gofpdf"
)

func (app *App) GeneratePDFReport(linkSets []*LinkSet) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	
	// Заголовок отчета
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "Link Checker Report")
	pdf.Ln(12)

	// Для каждого набора ссылок
	for _, set := range linkSets {
		pdf.SetFont("Arial", "B", 12)
		pdf.Cell(40, 10, fmt.Sprintf("Link Set #%d (%s)", set.ID, set.Created.Format("2006-01-02 15:04:05")))
		pdf.Ln(8)
		
		// Список ссылок с статусами
		pdf.SetFont("Arial", "", 10)
		for link, status := range set.Links {
			statusSymbol := "✓"
			if status == "not available" {
				statusSymbol = "✗"
			}
			pdf.Cell(40, 6, fmt.Sprintf("  %s %s: %s", statusSymbol, link, status))
			pdf.Ln(6)
		}
		pdf.Ln(4)
	}

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	
	return buf.Bytes(), nil
}