# Google Form Auto-Fill Tool

A Go application that automatically fills and submits Google Forms with data from Excel files using browser automation.

## Features

- Read answers from Excel files (.xlsx format)
- Browser automation using Chrome/Chromium for reliable form submission
- Automatic navigation through multi-page forms
- Blank response detection and prevention
- Retry mechanism with configurable attempts
- Detailed logging for tracking submissions
- Configurable delays between submissions to avoid rate limiting

## Prerequisites

- Go 1.24 or higher
- Chrome or Chromium browser installed
- Excel file with form answers matching the form structure

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd ggform-auto-filled
```

2. Install dependencies:
```bash
go mod download
```

3. Copy the example configuration:
```bash
cp config.env.example config.env
```

4. Configure your environment variables in `config.env`

## Configuration

Edit `config.env` with your form details:

```env
# Application Environment
GO_ENV=local
LOG_LEVEL=info

# Google Form URL (must use /formResponse endpoint)
GOOGLE_FORM_URL=https://docs.google.com/forms/d/e/YOUR_FORM_ID/formResponse

# Excel File Configuration
EXCEL_FILE_PATH=./data/answers.xlsx
SHEET_NAME=Sheet1

# Submission Configuration
DELAY_BETWEEN_SUBMISSIONS_MS=1000  # Delay between submissions in milliseconds
MAX_RETRIES=3                       # Maximum retry attempts per submission
```

### Getting the Form URL

1. Open your Google Form
2. Replace `/viewform` with `/formResponse` in the URL
3. URunning the Application

```bash
# Run directly
go run ./cmd/main.go

# Or build and run
go build ./cmd/main.go
./main

# Using make
make build
make run
```

The application will:
1. Read the Excel file specified in `config.env`
2. Open each form in a headless browser
3. Navigate through multi-page forms automatically
4. Fill in all fields from the Excel data
5. Submit each response
6. Verify the response was saved (not blank)
7. Log the edit URL for each successful submission
# Or build and run
make build
./bin/ggform-auto-filled
```

### Command Line Flags

```bash
# Specify custom Excel file
go run cmd/main.go -file ./data/my-answers.xlsx

# Specify custom sheet name
go run cmd/main.go -sheet "Responses"

# Dry run (validate without submitting)
go run cmd/main.go -dry-run
```

## Development

### Project Structure

```
ggform-auto-filled/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── config/              # Configuration management
│   │   └── config.go
│   ├── excel/               # Excel file reading
│   │   └── reader.go
│   └── form/                # Google Form submission
│       └── submitter.go
├── data/                    # Excel files directory
│  How It Works

1. **Browser Automation**: Uses chromedp to control a headless Chrome browser
2. **Pre-fill Navigation**: Loads the form with query parameters containing the data
3. **Page Navigation**: Automatically clicks "Next" buttons to navigate through multi-page forms
4. **Submit Detection**: Finds and clicks "Submit" (Gửi) buttons using multiple selectors
5. **Response Verification**: Fetches the edit URL and verifies the response contains actual data (not blank)
6. **Retry Logic**: If a submission fails or results in a blank response, retries up to MAX_RETRIES times

## Troubleshooting
 binary
make run            # Run the application with go run
make test           # Run tests
make lint           # Run golangci-lint
make clean          # Clean build artifacts
```

## Logging

Set `LOG_LEVEL` in config.env to control verbosity:
- `debug`: Detailed logs including browser actions and button detection
- `info`: Standard operation logs (default)
- `warn`: Warnings and errors only
- `error`: Errors only Check LOG_LEVEL=debug for detailed button detection logs

- **Blank responses**: Form submitted but data wasn't saved
  - The tool now detects this automatically and retries
  - Verified by checking the `data-response` marker in the edit URL

### Form Submission Fails

- Verify Chrome/Chromium is installed on your system
- CTechnical Details

- **Browser Engine**: chromedp (Chrome DevTools Protocol)
- **Excel Parsing**: github.com/xuri/excelize/v2
- **Logging**: go.uber.org/zap
- **Configuration**: Environment variables via godotenv

## Known Limitations

- Requires Chrome/Chromium to be installed
- Form must be publicly accessible or you must be logged into Google
- Multi-select checkboxes require one entry ID per option
- File uploads are not supported

## Security Notes

- Never commit `config.env` with real form URLs or data
- Respect Google's Terms of Service and rate limits
- Use appropriate delays between submissions
- The tool records edit URLs in logs - handle these securely
### Excel File Reading Errors

- Ensure the file is in .xlsx format (not .xls or .csv)
- Verify the sheet name matches `SHEET_NAME` in config.env
- Check that column headers match form entry IDs exactly
- Close the Excel file before running (avoid file locks)
make clean          # Clean build artifacts
```

## Troubleshooting

### Form Submission Fails

- Verify the Google Form is still accepting responses
- Check that the form URL is correct
- Ensure field IDs match your form structure
- Check for rate limiting (increase delay between submissions)

### Excel File Reading Errors

- Ensure the file is in .xlsx format
- Verify the sheet name is correct
- Check that the file is not open in another application

## Security Notes

- Never commit `config.env` with sensitive credentials
- Use service accounts for production deployments
- Implement appropriate rate limiting to respect Google's usage policies

## License

MIT License
