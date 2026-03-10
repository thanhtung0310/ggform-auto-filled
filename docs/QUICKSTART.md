# Quick Start Guide

Get started with Google Form Auto-Fill in 5 minutes!

## Prerequisites

- Go 1.21 or higher installed
- A Google Form URL
- Excel file with your form answers

## Step 1: Setup Project

```bash
# Clone or download the project
cd ggform-auto-filled

# Setup development environment
make setup
```

This will:
- Copy `config.env.example` to `config.env`
- Install all Go dependencies

## Step 2: Identify Form Field IDs

### Quick Method:

1. Open your Google Form in preview mode
2. Right-click → Inspect Element
3. Search for `entry.` in the HTML
4. Note down all entry IDs (e.g., `entry.1234567890`)

👉 **Detailed instructions:** See [docs/FIELD_MAPPING_GUIDE.md](docs/FIELD_MAPPING_GUIDE.md)

## Step 3: Prepare Your Excel File

### Option A: Use Entry IDs as Column Headers (Easiest)

Create `data/answers.xlsx` with entry IDs as the first row:

| entry.123456 | entry.234567 | entry.345678 |
| ------------ | ------------ | ------------ |
| Answer 1.1   | Answer 1.2   | Answer 1.3   |
| Answer 2.1   | Answer 2.2   | Answer 2.3   |

### Option B: Use Readable Column Names (Recommended)

Create `data/answers.xlsx` with readable headers:

| Name       | Email            | Phone    |
| ---------- | ---------------- | -------- |
| John Doe   | john@example.com | 555-1234 |
| Jane Smith | jane@example.com | 555-5678 |

Then modify `cmd/main.go` to add mapping (see [docs/FIELD_MAPPING_GUIDE.md](docs/FIELD_MAPPING_GUIDE.md#option-2-use-custom-mapping-recommended))

## Step 4: Configure the Application

Edit `config.env`:

```env
# Change this to your form's submission URL (replace /viewform with /formResponse)
GOOGLE_FORM_URL=https://docs.google.com/forms/d/YOUR_FORM_ID/formResponse

# Your Excel file path
EXCEL_FILE_PATH=./data/answers.xlsx

# Sheet name in your Excel file
SHEET_NAME=Sheet1

# Delay between submissions (milliseconds) - increase if you hit rate limits
DELAY_BETWEEN_SUBMISSIONS_MS=1000

# Maximum retries for failed submissions
MAX_RETRIES=3
```

⚠️ **Important:** Change `/viewform` to `/formResponse` in your form URL!

## Step 5: Test Your Setup

Run in dry-run mode to validate without submitting:

```bash
make run-dry
```

You should see:
```
✓ Successfully read answers from Excel
✓ Data validation successful
```

## Step 6: Submit to Google Form

Run the full submission:

```bash
make run
```

Or run directly with Go:

```bash
go run cmd/main.go
```

You should see:
```
INFO  submitting form response  index=1/total=10
INFO  successfully submitted response  index=1
...
INFO  all submissions completed successfully!
```

## Common Commands

```bash
# Setup environment
make setup

# Run in dry-run mode (validate only)
make run-dry

# Run full submission
make run

# Build executable
make build

# Run the built executable
./bin/ggform-auto-filled

# Run with custom file
go run cmd/main.go -file ./data/custom.xlsx

# Run with custom sheet
go run cmd/main.go -sheet "Sheet2"

# Format code
make fmt

# Run tests
make test

# Clean build artifacts
make clean
```

## Troubleshooting

### "Failed to submit form: unexpected status code"

**Problem:** Form URL might be incorrect or form not accepting responses.

**Solutions:**
1. Ensure URL ends with `/formResponse` not `/viewform`
2. Check if form is still accepting responses
3. Verify field IDs are correct

### "Sheet not found"

**Problem:** Sheet name in config doesn't match Excel file.

**Solutions:**
1. Check sheet name in your Excel file
2. Update `SHEET_NAME` in `config.env`
3. Or use `-sheet "YourSheetName"` flag

### "No data to submit"

**Problem:** Excel file is empty or has no data rows.

**Solutions:**
1. Ensure Excel file has at least one data row (besides headers)
2. Check that columns have entry IDs or you've set up mapping

### Rate Limiting Issues

**Problem:** Too many requests causing failures.

**Solutions:**
1. Increase `DELAY_BETWEEN_SUBMISSIONS_MS` in config (try 2000-5000)
2. Submit in smaller batches
3. Check Google Form's usage limits

## Example Workflow

Here's a complete example for a feedback form:

### 1. Your Google Form has these questions:
- What is your name? → `entry.123456`
- What is your email? → `entry.234567`  
- Your feedback? → `entry.345678`

### 2. Create `data/feedback.xlsx`:

| entry.123456  | entry.234567      | entry.345678         |
| ------------- | ----------------- | -------------------- |
| Alice Johnson | alice@example.com | Great service!       |
| Bob Williams  | bob@example.com   | Very satisfied       |
| Carol Davis   | carol@example.com | Excellent experience |

### 3. Update `config.env`:

```env
GOOGLE_FORM_URL=https://docs.google.com/forms/d/ABC123/formResponse
EXCEL_FILE_PATH=./data/feedback.xlsx
SHEET_NAME=Sheet1
DELAY_BETWEEN_SUBMISSIONS_MS=1500
```

### 4. Run:

```bash
# Test first
make run-dry

# Then submit
make run
```

### 5. Verify:

Check your Google Form responses to see all submissions!

## Next Steps

- Read the detailed [Field Mapping Guide](docs/FIELD_MAPPING_GUIDE.md)
- Check out the full [README.md](README.md) for advanced features
- Customize the code for your specific needs

## Need Help?

1. Check [docs/FIELD_MAPPING_GUIDE.md](docs/FIELD_MAPPING_GUIDE.md) for detailed field ID instructions
2. Review error messages in the log output
3. Test with a small sample (1-2 rows) first
4. Verify your form accepts manual submissions before automating

Happy automating! 🚀
