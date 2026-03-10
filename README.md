# Google Form Auto-Fill Tool

A Go application that automatically fills Google Forms with data from Excel files.

## Features

- Read answers from Excel files (.xlsx format)
- Automatically submit data to Google Forms
- Configurable submission delays to avoid rate limiting
- Retry mechanism for failed submissions
- Detailed logging for tracking submissions

## Prerequisites

- Go 1.21 or higher
- Excel file with form answers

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

### Getting Google Form Field IDs

To fill a Google Form programmatically, you need to identify the field IDs:

1. Open your Google Form in edit mode
2. Right-click on the page and select "Inspect" or "View Page Source"
3. Look for input fields with names like `entry.XXXXXXXXX`
4. These entry IDs correspond to each question in your form

### Excel File Format

Your Excel file should have the following structure:

| Column 1 (Question 1) | Column 2 (Question 2) | Column 3 (Question 3) | ... |
| --------------------- | --------------------- | --------------------- | --- |
| Answer 1.1            | Answer 1.2            | Answer 1.3            | ... |
| Answer 2.1            | Answer 2.2            | Answer 2.3            | ... |

- First row: Column headers (optional, can be question names)
- Subsequent rows: Form responses (one row = one form submission)

## Usage

### Basic Usage

```bash
# Run with default configuration
go run cmd/main.go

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
│   └── .gitkeep
├── config.env.example       # Example configuration
├── go.mod                   # Go module definition
├── Makefile                 # Build and development tasks
└── README.md                # This file
```

### Available Make Commands

```bash
make build          # Build the application
make run            # Run the application
make test           # Run tests
make lint           # Run linter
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
