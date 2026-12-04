package handler

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func writeCSV(c *gin.Context, filename string, header []string, rows [][]string) {
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Status(http.StatusOK)

	w := csv.NewWriter(c.Writer)
	_ = w.Write(header)
	_ = w.WriteAll(rows)
}

// formatCents renders integer cents as a decimal amount, e.g. -1250 -> "-12.50".
func formatCents(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

// safeCell stops spreadsheet apps from evaluating user-provided text as a formula.
func safeCell(value string) string {
	if strings.ContainsAny(value[:min(1, len(value))], "=+-@\t\r") {
		return "'" + value
	}
	return value
}
