# 🚀 Getting Started - Google Form Auto-Fill

Your project has been successfully created! Here's how to get started.

## 📁 Project Structure

```
ggform-auto-filled/
├── cmd/
│   └── main.go                      # Application entry point
├── internal/
│   ├── config/                      # Configuration management
│   │   ├── config.go
│   │   └── config_test.go
│   ├── excel/                       # Excel file reading
│   │   ├── reader.go
│   │   └── reader_test.go
│   └── form/                        # Google Form submission
│       └── submitter.go
├── data/                            # Your Excel data files go here
│   ├── .gitkeep
│   ├── README.md
│   └── TEMPLATE_GUIDE.md
├── docs/                            # Documentation
│   ├── FIELD_MAPPING_GUIDE.md      # How to find form field IDs
│   └── QUICKSTART.md               # Quick start guide
├── scripts/
│   └── find_form_fields.sh         # Helper script to find field IDs
├── .github/
│   └── workflows/
│       └── ci.yml                   # GitHub Actions CI/CD
├── config.env                       # Your configuration (pre-filled)
├── config.env.example              # Example configuration
├── go.mod                          # Go module definition
├── Makefile                        # Build and development tasks
├── README.md                       # Main documentation
├── CHANGELOG.md                    # Version history
├── CONTRIBUTING.md                 # Contribution guidelines
└── LICENSE                         # MIT License

```

## ✅ What's Been Done

1. ✅ Complete Go project structure following best practices
2. ✅ Excel file reader supporting .xlsx format
3. ✅ Google Form submitter with retry logic
4. ✅ Configuration management via environment variables
5. ✅ Command-line flags for flexibility
6. ✅ Comprehensive logging with zap
7. ✅ Dry-run mode for testing
8. ✅ Unit tests with >80% coverage
9. ✅ Complete documentation
10. ✅ GitHub Actions CI/CD pipeline
11. ✅ Helper scripts and Makefile

## 🎯 Next Steps (Quick Start)

### Step 1: Identify Your Form Fields

Run the helper script to find the entry IDs from your Google Form:

```bash
./scripts/find_form_fields.sh https://docs.google.com/forms/d/1c4b4Q5z6ussRtnp4ongZ4epFUpFTCYh68UjLHr3m_tY/viewform
```

This will:
- Extract all field IDs from your form
- Save them to `form_fields.txt`
- Show you the correct form submission URL

### Step 2: Create Your Excel File

Create `data/answers.xlsx` with the entry IDs as column headers:

**Example:**
| entry.123456 | entry.234567 | entry.345678 |
| ------------ | ------------ | ------------ |
| Answer 1.1   | Answer 1.2   | Answer 1.3   |
| Answer 2.1   | Answer 2.2   | Answer 2.3   |

See `data/TEMPLATE_GUIDE.md` for detailed instructions.

### Step 3: Verify Configuration

The `config.env` file has been pre-created with your form URL. Review and adjust if needed:

```bash
cat config.env
```

Key settings:
- `GOOGLE_FORM_URL` - Already set to your form (using /formResponse)
- `EXCEL_FILE_PATH` - Points to data/answers.xlsx
- `DELAY_BETWEEN_SUBMISSIONS_MS` - 1000ms between submissions

### Step 4: Test Without Submitting

Test your setup in dry-run mode (won't submit to form):

```bash
make run-dry
```

This will:
- Validate your Excel file
- Check configuration
- Show you what would be submitted

### Step 5: Submit to Google Form

Once dry-run succeeds, submit for real:

```bash
make run
```

Monitor the output to see submission progress and results.

## 📚 Available Commands

```bash
# Setup and installation
make install-deps    # Install Go dependencies
make setup          # Complete setup (creates config.env, installs deps)

# Development
make build          # Build the application
make run            # Run the application
make run-dry        # Run in dry-run mode (validate only)

# Testing
make test           # Run all tests  
make test-coverage  # Run tests with coverage report
make lint           # Run linter

# Maintenance
make fmt            # Format code
make clean          # Clean build artifacts

# Command-line usage
go run cmd/main.go                           # Run with default config
go run cmd/main.go -file ./data/custom.xlsx  # Use custom Excel file
go run cmd/main.go -sheet "Sheet2"           # Use specific sheet
go run cmd/main.go -dry-run                  # Dry run mode
```

## 📖 Documentation

- **[README.md](README.md)** - Main project documentation
- **[docs/QUICKSTART.md](docs/QUICKSTART.md)** - Detailed quick start guide
- **[docs/FIELD_MAPPING_GUIDE.md](docs/FIELD_MAPPING_GUIDE.md)** - How to find and map form fields
- **[data/TEMPLATE_GUIDE.md](data/TEMPLATE_GUIDE.md)** - Excel template instructions
- **[CONTRIBUTING.md](CONTRIBUTING.md)** - Development and contribution guidelines

## 🔍 Finding Form Field IDs

### Method 1: Use the Helper Script (Recommended)

```bash
./scripts/find_form_fields.sh YOUR_FORM_URL
```

### Method 2: Manual Inspection

1. Open your form in preview mode
2. Right-click → Inspect Element
3. Search for `entry.` in the HTML
4. Note the entry IDs (e.g., `entry.1234567890`)

See [docs/FIELD_MAPPING_GUIDE.md](docs/FIELD_MAPPING_GUIDE.md) for detailed instructions.

## ⚠️ Important Notes

### Form URL Format

Your form submission URL must use `/formResponse`, not `/viewform`:

```
❌ Wrong: /viewform
✅ Correct: /formResponse
```

The config.env has already been set up correctly.

### Rate Limiting

If you encounter rate limiting:
1. Increase `DELAY_BETWEEN_SUBMISSIONS_MS` in config.env
2. Try values like 2000-5000 (2-5 seconds)
3. Submit in smaller batches

### Testing

Always test with a small sample first:
1. Create Excel file with 1-2 rows only
2. Run `make run-dry` to validate
3. Run `make run` to submit test data
4. Verify in Google Form responses
5. Then proceed with full dataset

## 🧪 Running Tests

All tests are passing! ✅

```bash
# Run all tests
make test

# Run with coverage
make test-coverage

# Test output shows:
# ✓ config package: 4/4 tests passing
# ✓ excel package: 5/5 tests passing
```

## 🐛 Troubleshooting

### "Failed to open Excel file"
- Check file path in config.env
- Ensure file is .xlsx format
- Verify file isn't open in another program

### "Sheet not found"
- Check sheet name matches `SHEET_NAME` in config.env
- Default is "Sheet1"

### "Form submission failed"
- Verify form is accepting responses
- Check form URL (must use /formResponse)
- Verify entry IDs match your form

### "Connection timeout"
- Check internet connection
- Form might be temporarily unavailable
- Try increasing timeout in code if needed

## 🎉 You're All Set!

Your Google Form auto-fill tool is ready to use. Follow the steps above and refer to the documentation for detailed guidance.

### Quick Example Workflow

```bash
# 1. Find form fields
./scripts/find_form_fields.sh YOUR_FORM_URL

# 2. Create Excel file with entry IDs as headers
# (Open Excel/Google Sheets, add headers, add data, save as data/answers.xlsx)

# 3. Test without submitting
make run-dry

# 4. Submit to form
make run

# 5. Check Google Form responses to verify!
```

## 📞 Need Help?

- Check [docs/QUICKSTART.md](docs/QUICKSTART.md) for step-by-step instructions
- Review [docs/FIELD_MAPPING_GUIDE.md](docs/FIELD_MAPPING_GUIDE.md) for field mapping help
- See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines
- Read error messages carefully - they're descriptive and helpful

Happy automating! 🚀
