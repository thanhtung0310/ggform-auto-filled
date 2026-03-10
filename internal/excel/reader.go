package excel

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

// Reader handles reading data from Excel files
type Reader struct {
	filePath string
}

// NewReader creates a new Excel reader
func NewReader(filePath string) *Reader {
	return &Reader{
		filePath: filePath,
	}
}

// ReadAnswers reads all answers from the specified sheet
// Returns a slice of rows, where each row is a map of column name to value
func (r *Reader) ReadAnswers(sheetName string) ([]map[string]string, error) {
	file, err := excelize.OpenFile(r.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			// Log error but don't fail
		}
	}()

	// Get all rows from the sheet
	rows, err := file.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to read sheet '%s': %w", sheetName, err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("sheet '%s' is empty", sheetName)
	}

	// First row contains headers (column names)
	headers := rows[0]
	if len(headers) == 0 {
		return nil, fmt.Errorf("sheet '%s' has no columns", sheetName)
	}

	// Parse data rows
	var results []map[string]string
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 {
			continue // Skip empty rows
		}

		rowData := make(map[string]string)
		for j, header := range headers {
			if j < len(row) {
				rowData[header] = row[j]
			} else {
				rowData[header] = ""
			}
		}
		results = append(results, rowData)
	}

	return results, nil
}

// ReadAnswersWithCustomMapping reads answers and maps them to form field IDs
// fieldMapping: map of Excel column name to Google Form entry ID
func (r *Reader) ReadAnswersWithCustomMapping(sheetName string, fieldMapping map[string]string) ([]map[string]string, error) {
	// Read raw data
	rawData, err := r.ReadAnswers(sheetName)
	if err != nil {
		return nil, err
	}

	// Transform data using field mapping
	var results []map[string]string
	for _, row := range rawData {
		mappedRow := make(map[string]string)
		for excelColumn, formFieldID := range fieldMapping {
			if value, exists := row[excelColumn]; exists {
				// Map the Excel column value to the form field ID
				mappedRow[formFieldID] = value
			}
		}
		results = append(results, mappedRow)
	}

	return results, nil
}

// GetSheetNames returns all sheet names in the Excel file
func (r *Reader) GetSheetNames() ([]string, error) {
	file, err := excelize.OpenFile(r.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer file.Close()

	return file.GetSheetList(), nil
}

// ValidateFile checks if the Excel file exists and is readable
func (r *Reader) ValidateFile() error {
	file, err := excelize.OpenFile(r.filePath)
	if err != nil {
		return fmt.Errorf("failed to validate Excel file: %w", err)
	}
	defer file.Close()

	return nil
}
