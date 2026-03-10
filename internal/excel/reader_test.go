package excel

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestReader_ReadAnswers(t *testing.T) {
	file := excelize.NewFile()
	defer file.Close()

	sheetName := "TestSheet"
	file.NewSheet(sheetName)
	file.DeleteSheet("Sheet1")

	file.SetCellValue(sheetName, "A1", "entry.123456")
	file.SetCellValue(sheetName, "B1", "entry.234567")
	file.SetCellValue(sheetName, "C1", "entry.345678")

	file.SetCellValue(sheetName, "A2", "Answer 1.1")
	file.SetCellValue(sheetName, "B2", "Answer 1.2")
	file.SetCellValue(sheetName, "C2", "Answer 1.3")

	file.SetCellValue(sheetName, "A3", "Answer 2.1")
	file.SetCellValue(sheetName, "B3", "Answer 2.2")
	file.SetCellValue(sheetName, "C3", "Answer 2.3")

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.xlsx")
	err := file.SaveAs(tmpFile)
	require.NoError(t, err)

	reader := NewReader(tmpFile)
	answers, err := reader.ReadAnswers(sheetName)

	require.NoError(t, err)
	assert.Len(t, answers, 2)

	assert.Equal(t, "Answer 1.1", answers[0]["entry.123456"])
	assert.Equal(t, "Answer 1.2", answers[0]["entry.234567"])
	assert.Equal(t, "Answer 1.3", answers[0]["entry.345678"])

	assert.Equal(t, "Answer 2.1", answers[1]["entry.123456"])
	assert.Equal(t, "Answer 2.2", answers[1]["entry.234567"])
	assert.Equal(t, "Answer 2.3", answers[1]["entry.345678"])
}

func TestReader_ReadAnswersWithCustomMapping(t *testing.T) {
	file := excelize.NewFile()
	defer file.Close()

	sheetName := "TestSheet"
	file.NewSheet(sheetName)
	file.DeleteSheet("Sheet1")

	file.SetCellValue(sheetName, "A1", "Name")
	file.SetCellValue(sheetName, "B1", "Email")
	file.SetCellValue(sheetName, "C1", "Phone")

	file.SetCellValue(sheetName, "A2", "John Doe")
	file.SetCellValue(sheetName, "B2", "john@example.com")
	file.SetCellValue(sheetName, "C2", "555-1234")

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.xlsx")
	err := file.SaveAs(tmpFile)
	require.NoError(t, err)

	reader := NewReader(tmpFile)
	fieldMapping := map[string]string{
		"Name":  "entry.123456",
		"Email": "entry.234567",
		"Phone": "entry.345678",
	}

	answers, err := reader.ReadAnswersWithCustomMapping(sheetName, fieldMapping)

	require.NoError(t, err)
	assert.Len(t, answers, 1)

	assert.Equal(t, "John Doe", answers[0]["entry.123456"])
	assert.Equal(t, "john@example.com", answers[0]["entry.234567"])
	assert.Equal(t, "555-1234", answers[0]["entry.345678"])
}

func TestReader_ValidateFile(t *testing.T) {
	t.Run("valid file", func(t *testing.T) {
		file := excelize.NewFile()
		defer file.Close()

		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "valid.xlsx")
		err := file.SaveAs(tmpFile)
		require.NoError(t, err)

		reader := NewReader(tmpFile)
		err = reader.ValidateFile()
		assert.NoError(t, err)
	})

	t.Run("invalid file", func(t *testing.T) {
		reader := NewReader("/nonexistent/file.xlsx")
		err := reader.ValidateFile()
		assert.Error(t, err)
	})

	t.Run("not an Excel file", func(t *testing.T) {
		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "notexcel.txt")
		err := os.WriteFile(tmpFile, []byte("not an excel file"), 0644)
		require.NoError(t, err)

		reader := NewReader(tmpFile)
		err = reader.ValidateFile()
		assert.Error(t, err)
	})
}

func TestReader_GetSheetNames(t *testing.T) {
	file := excelize.NewFile()
	defer file.Close()

	file.NewSheet("Sheet2")
	file.NewSheet("Sheet3")

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.xlsx")
	err := file.SaveAs(tmpFile)
	require.NoError(t, err)

	reader := NewReader(tmpFile)
	sheets, err := reader.GetSheetNames()

	require.NoError(t, err)
	assert.Contains(t, sheets, "Sheet1")
	assert.Contains(t, sheets, "Sheet2")
	assert.Contains(t, sheets, "Sheet3")
}

func TestReader_EmptySheet(t *testing.T) {
	file := excelize.NewFile()
	defer file.Close()

	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "empty.xlsx")
	err := file.SaveAs(tmpFile)
	require.NoError(t, err)

	reader := NewReader(tmpFile)
	answers, err := reader.ReadAnswers("Sheet1")

	assert.Error(t, err)
	assert.Nil(t, answers)
	assert.Contains(t, err.Error(), "empty")
}
