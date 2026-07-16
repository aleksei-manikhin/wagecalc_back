package rosstat

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

var yearRegexp = regexp.MustCompile(`\b(19\d{2}|20\d{2})\b`)
var moneyRegexp = regexp.MustCompile(`[0-9][0-9[:space:]\x{00A0}]*(?:[,.][0-9]+)?`)

func parseSalaryXLSX(data []byte, sourceURL string, fileHash string, fetchedAt time.Time) ([]domain.RosstatSalaryValue, error) {
	workbook, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("open rosstat xlsx: %w", err)
	}
	defer workbook.Close()

	byPeriod := make(map[domain.Period]domain.RosstatSalaryValue)

	for _, sheet := range workbook.GetSheetList() {
		rows, err := workbook.GetRows(sheet)
		if err != nil {
			return nil, fmt.Errorf("read rosstat sheet %q: %w", sheet, err)
		}

		quarterColumns := findQuarterColumns(rows)
		if len(quarterColumns) == 0 {
			continue
		}

		for _, row := range rows {
			year, ok := yearFromRow(row)
			if !ok {
				continue
			}

			for quarter, columnIndex := range quarterColumns {
				if columnIndex >= len(row) {
					continue
				}

				money, ok, err := parseRosstatMoney(row[columnIndex])
				if err != nil {
					return nil, fmt.Errorf("parse salary for %d Q%d: %w", year, quarter, err)
				}
				if !ok {
					continue
				}

				period := domain.Period{
					Year:    year,
					Quarter: domain.Quarter(quarter),
				}
				byPeriod[period] = domain.RosstatSalaryValue{
					Period:        period,
					Value:         money,
					SourceFileURL: sourceURL,
					FileHash:      fileHash,
					FetchedAt:     fetchedAt,
				}
			}
		}
	}

	values := make([]domain.RosstatSalaryValue, 0, len(byPeriod))
	for _, value := range byPeriod {
		values = append(values, value)
	}

	sort.Slice(values, func(i, j int) bool {
		if values[i].Period.Year != values[j].Period.Year {
			return values[i].Period.Year < values[j].Period.Year
		}
		return values[i].Period.Quarter < values[j].Period.Quarter
	})

	return values, nil
}

func findQuarterColumns(rows [][]string) map[int]int {
	for _, row := range rows {
		result := make(map[int]int)

		for columnIndex, cell := range row {
			quarter, ok := quarterFromHeader(cell)
			if ok {
				result[quarter] = columnIndex
			}
		}

		if len(result) >= 3 {
			return result
		}
	}
	return nil
}

func quarterFromHeader(value string) (int, bool) {
	normalized := normalizeText(value)
	normalized = strings.Trim(normalized, ".")
	switch normalized {
	case "i", "1", "i квартал", "1 квартал":
		return 1, true
	case "ii", "2", "ii квартал", "2 квартал":
		return 2, true
	case "iii", "3", "iii квартал", "3 квартал":
		return 3, true
	case "iv", "4", "iv квартал", "4 квартал":
		return 4, true
	default:
		return 0, false
	}
}

func yearFromRow(row []string) (int, bool) {
	for _, cell := range row {
		match := yearRegexp.FindString(cell)
		if match == "" {
			continue
		}

		year, err := strconv.Atoi(match)
		if err != nil {
			continue
		}

		return year, true
	}

	return 0, false
}

func parseRosstatMoney(value string) (domain.Money, bool, error) {
	match := moneyRegexp.FindString(value)
	if match == "" {
		return domain.Money{}, false, nil
	}

	cleaned := strings.ReplaceAll(match, "\u00a0", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	cleaned = strings.ReplaceAll(cleaned, ",", ".")

	money, err := domain.ParseMoney(cleaned)
	if err != nil {
		return domain.Money{}, false, err
	}
	if !money.IsPositive() {
		return domain.Money{}, false, nil
	}

	return money, true, nil
}

func normalizeText(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "\u00a0", " ")
	value = strings.ReplaceAll(value, "ё", "е")
	return strings.Join(strings.Fields(value), " ")
}
