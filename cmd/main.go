package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/vmo/ggform-auto-filled/internal/config"
	"github.com/vmo/ggform-auto-filled/internal/excel"
	"github.com/vmo/ggform-auto-filled/internal/form"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	excelFile string
	sheetName string
	dryRun    bool
)

func init() {
	flag.StringVar(&excelFile, "file", "", "Path to Excel file (overrides config)")
	flag.StringVar(&sheetName, "sheet", "", "Sheet name to read (overrides config)")
	flag.BoolVar(&dryRun, "dry-run", false, "Validate data without submitting")
	flag.Parse()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Override with command line flags
	if excelFile != "" {
		cfg.ExcelFilePath = excelFile
	}
	if sheetName != "" {
		cfg.SheetName = sheetName
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return err
	}

	// Initialize logger
	logger, err := initLogger(cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}
	defer logger.Sync()

	logger.Info("starting Google Form auto-fill application",
		zap.String("excel_file", cfg.ExcelFilePath),
		zap.String("sheet_name", cfg.SheetName),
		zap.Bool("dry_run", dryRun))

	// Create context that respects interrupt signals
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		logger.Warn("received interrupt signal, shutting down...")
		cancel()
	}()

	// Initialize Excel reader
	reader := excel.NewReader(cfg.ExcelFilePath)

	// Validate Excel file
	if err := reader.ValidateFile(); err != nil {
		return fmt.Errorf("failed to validate Excel file: %w", err)
	}

	// Get sheet names for informational purposes
	sheets, err := reader.GetSheetNames()
	if err != nil {
		logger.Warn("failed to get sheet names", zap.Error(err))
	} else {
		logger.Info("available sheets", zap.Strings("sheets", sheets))
	}

	// Read answers from Excel
	logger.Info("reading answers from Excel file")
	var answers []map[string]string
	if len(cfg.FieldMapping) > 0 {
		logger.Info("using field mapping", zap.Int("mapping_count", len(cfg.FieldMapping)))
		answers, err = reader.ReadAnswersWithCustomMapping(cfg.SheetName, cfg.FieldMapping)
	} else {
		answers, err = reader.ReadAnswers(cfg.SheetName)
	}
	if err != nil {
		return fmt.Errorf("failed to read answers: %w", err)
	}

	logger.Info("successfully read answers from Excel",
		zap.Int("total_rows", len(answers)))

	converted := normalizeAnswersForForm(answers, cfg.LikertMapNumericToText)
	if converted > 0 {
		logger.Info("normalized answer values for form submission",
			zap.Int("converted_values", converted))
	}

	if len(answers) == 0 {
		logger.Warn("no data found in Excel file")
		return nil
	}

	// Display sample data
	logger.Info("sample data (first row)",
		zap.Any("data", answers[0]))

	// Check for dry run
	if dryRun {
		logger.Info("dry run mode - skipping form submission")
		logger.Info("data validation successful",
			zap.Int("total_responses", len(answers)))
		return nil
	}

	// Initialize form submitter
	submitter := form.NewSubmitter(cfg.GoogleFormURL, logger, cfg.MaxRetries)

	// Submit batch
	logger.Info("starting batch submission",
		zap.Int("total_responses", len(answers)),
		zap.Duration("delay_between_submissions", cfg.DelayBetweenSubmissions))

	result, err := submitter.SubmitBatch(ctx, answers, cfg.DelayBetweenSubmissions)
	if err != nil {
		if err == context.Canceled {
			logger.Warn("batch submission cancelled by user")
		} else {
			logger.Error("batch submission error", zap.Error(err))
		}
	}

	// Display results
	logger.Info("batch submission completed",
		zap.Int("total", result.Total),
		zap.Int("successful", result.Successful),
		zap.Int("failed", result.Failed))

	if result.Failed > 0 {
		logger.Error("some submissions failed",
			zap.Int("failed_count", result.Failed))
		for _, submissionErr := range result.Errors {
			logger.Error("failed submission",
				zap.Int("row_index", submissionErr.Index+1),
				zap.Error(submissionErr.Error),
				zap.Any("data", submissionErr.Data))
		}
		return fmt.Errorf("%d out of %d submissions failed", result.Failed, result.Total)
	}

	logger.Info("all submissions completed successfully!")
	return nil
}

func normalizeAnswersForForm(answers []map[string]string, mapLikertNumericToText bool) int {
	converted := 0

	// Demographic field mappings: numeric -> Vietnamese text
	demographicMappings := map[string]map[string]string{
		"entry.2064388405": {
			"1": "Nam",
			"2": "Nữ",
		},
		"entry.2064388405_sentinel": {
			"1": "Nam",
			"2": "Nữ",
		},
		"entry.826201403": {
			"1": "<25",
			"2": "25-30",
			"3": ">30",
		},
		"entry.826201403_sentinel": {
			"1": "<25",
			"2": "25-30",
			"3": ">30",
		},
		"entry.52120709": {
			"1": "Dưới 1 năm",
			"2": "Từ 1 đến dưới 3 năm",
			"3": "Từ 3 năm trở lên",
		},
		"entry.52120709_sentinel": {
			"1": "Dưới 1 năm",
			"2": "Từ 1 đến dưới 3 năm",
			"3": "Từ 3 năm trở lên",
		},
		"entry.320258162": {
			"1": "Dưới 15 triệu",
			"2": "15 - 25 triệu",
			"3": "Trên 25 triệu",
		},
		"entry.320258162_sentinel": {
			"1": "Dưới 15 triệu",
			"2": "15 - 25 triệu",
			"3": "Trên 25 triệu",
		},
		"entry.1774928843": {
			"1": "Nhân viên",
			"2": "Cấp quản lý (Trưởng/phó phòng, hội đồng quản trị, v.v)",
		},
		"entry.1774928843_sentinel": {
			"1": "Nhân viên",
			"2": "Cấp quản lý (Trưởng/phó phòng, hội đồng quản trị, v.v)",
		},
	}

	// Likert scale mappings: numeric -> Vietnamese text
	likertMappings := map[string]string{
		"1": "Rất không đồng ý",
		"2": "Không đồng ý",
		"3": "Trung lập",
		"4": "Đồng ý",
		"5": "Rất đồng ý",
	}

	// Reverse Likert mapping: Vietnamese text -> numeric (in case input is already Vietnamese)
	reverseLikertMapping := map[string]string{
		"Rất không đồng ý": "1",
		"Không đồng ý":     "2",
		"Trung lập":        "3",
		"Đồng ý":           "4",
		"Rất đồng ý":       "5",
	}

	// Fields that use Likert scale
	likertFields := map[string]struct{}{
		"entry.1181723821": {},
		"entry.1882651046": {},
		"entry.303971501":  {},
		"entry.1033156833": {},
		"entry.121786155":  {},
		"entry.2044259845": {},
		"entry.243199697":  {},
		"entry.972756357":  {},
		"entry.1167221222": {},
		"entry.54217183":   {},
		"entry.797386850":  {},
		"entry.1385534256": {},
		"entry.1713916328": {},
		"entry.1468409691": {},
		"entry.814944144":  {},
		"entry.1282231034": {},
		"entry.200581765":  {},
		"entry.712688180":  {},
		"entry.434644365":  {},
		"entry.188297606":  {},
		"entry.620731924":  {},
		"entry.1022136228": {},
		"entry.1512403298": {},
		"entry.991106162":  {},
		"entry.1060366387": {},
		"entry.420274586":  {},
		"entry.1039612946": {},
		"entry.1766605470": {},
		"entry.1760914005": {},
		"entry.1764667930": {},
		"entry.389073261":  {},
		"entry.967965908":  {},
		"entry.1744239355": {},
	}

	for _, row := range answers {
		for fieldID, rawValue := range row {
			value := strings.TrimSpace(rawValue)
			if value == "" {
				continue
			}

			// Handle demographic fields
			if demoMap, ok := demographicMappings[fieldID]; ok {
				// Check if it's a numeric value that needs mapping
				if mapped, exists := demoMap[value]; exists {
					if row[fieldID] != mapped {
						row[fieldID] = mapped
						converted++
					}
				}
				continue
			}

			// Handle Likert scale fields
			if _, ok := likertFields[fieldID]; ok {
				// First try numeric->Vietnamese mapping
				if mapped, exists := likertMappings[value]; exists {
					if !mapLikertNumericToText {
						// Keep numeric Likert values as-is by default.
						continue
					}
					if row[fieldID] != mapped {
						row[fieldID] = mapped
						converted++
					}
					continue
				}

				// If not found in numeric mapping, check if it's already Vietnamese text
				// If it is, keep it as-is (Google Forms will handle it)
				if _, exists := reverseLikertMapping[value]; exists {
					// Already in Vietnamese text format, no conversion needed
					continue
				}

				// If value doesn't match any mapping, log warning but keep original value
				// This allows for direct text values that might be in the form
			}
		}
	}

	return converted
}

func initLogger(logLevel string) (*zap.Logger, error) {
	// Parse log level
	level := zapcore.InfoLevel
	switch logLevel {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	}

	// Create logger configuration
	config := zap.Config{
		Level:            zap.NewAtomicLevelAt(level),
		Development:      false,
		Encoding:         "console",
		EncoderConfig:    zap.NewDevelopmentEncoderConfig(),
		OutputPaths:      []string{"stdout"},
		ErrorOutputPaths: []string{"stderr"},
	}

	// Customize encoder config for better readability
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	return config.Build()
}
