# Sample Excel Templates

This directory contains sample Excel templates to help you get started quickly.

## Template Format

Your Excel file should follow this structure:

### Format 1: Direct Entry IDs (Recommended for Beginners)

Use Google Form entry IDs directly as column headers:

```
| entry.1234567890 | entry.2345678901 | entry.3456789012 |
| ---------------- | ---------------- | ---------------- |
| Value 1          | Value 2          | Value 3          |
| Value 4          | Value 5          | Value 6          |
```

**Pros:**
- No code modification needed
- Works immediately after setup
- Simple configuration

**Cons:**
- Column headers are not human-readable
- Harder to maintain

### Format 2: Readable Column Names (Recommended for Production)

Use descriptive column names:

```
| Name       | Email            | Phone    | Comments   |
| ---------- | ---------------- | -------- | ---------- |
| John Doe   | john@example.com | 555-1234 | Great!     |
| Jane Smith | jane@example.com | 555-5678 | Excellent! |
```

**Requires:** Field mapping configuration in code (see below)

**Pros:**
- Human-readable headers
- Easier to maintain and share
- Better for large datasets

**Cons:**
- Requires code modification for mapping

## How to Use Format 2 (Readable Names)

### Step 1: Create your Excel file with readable headers

Save your file as `data/answers.xlsx`

### Step 2: Modify cmd/main.go

Add this code after reading the configuration (around line 65):

```go
// Define field mapping
fieldMapping := map[string]string{
    "Name":     "entry.1234567890",  // Replace with your actual entry IDs
    "Email":    "entry.2345678901",
    "Phone":    "entry.3456789012",
    "Comments": "entry.4567890123",
}
```

### Step 3: Update the ReadAnswers call

Replace:
```go
answers, err := reader.ReadAnswers(cfg.SheetName)
```

With:
```go
answers, err := reader.ReadAnswersWithCustomMapping(cfg.SheetName, fieldMapping)
```

## Sample Templates by Use Case

### 1. Customer Feedback Form

**Columns:**
- Customer Name
- Email Address
- Product Name
- Rating (1-5)
- Feedback Comments
- Would Recommend (Yes/No)

### 2. Event Registration Form

**Columns:**
- Full Name
- Email
- Phone Number
- Company/Organization
- Dietary Restrictions
- T-Shirt Size

### 3. Survey Response Form

**Columns:**
- Respondent ID
- Question 1 Response
- Question 2 Response
- Question 3 Response
- Additional Comments
- Submission Date

### 4. Contact Information Collection

**Columns:**
- First Name
- Last Name
- Email
- Phone
- Company
- Job Title
- Country

## Excel File Best Practices

### 1. Data Validation

- Ensure all required fields have values
- Use consistent date formats (e.g., YYYY-MM-DD)
- Keep phone numbers in consistent format
- Validate email addresses before import

### 2. Data Quality

- Remove duplicate rows
- Trim extra spaces from cells
- Check for special characters that might cause issues
- Ensure encoding is UTF-8 for international characters

### 3. File Organization

- Keep one submission per row
- Use the first row for headers only
- Avoid merged cells
- Don't use formulas in data cells
- Keep sheet names simple (no special characters)

### 4. Testing

- Always test with a small sample first (2-3 rows)
- Verify one manual submission before bulk import
- Check form responses after test submission
- Validate all required fields are filled

## Common Data Types

### Text Fields
```
Simple text, no special formatting needed
```

### Email Fields
```
john@example.com
```

### Phone Numbers
```
Format: 555-123-4567 or +1-555-123-4567
Keep consistent within your dataset
```

### Multiple Choice (Single Answer)
```
Use exact text as it appears in form
Example: "Option 1" not "option 1" or "Option1"
```

### Checkboxes (Multiple Answers)
```
For multiple selections, check Google Forms documentation
May require special formatting or multiple columns
```

### Dates
```
Format: YYYY-MM-DD (e.g., 2024-03-15)
Or use format expected by your form
```

### Numbers/Ratings
```
Use plain numbers: 5, 4.5, 100
No formatting symbols
```

### Long Text/Paragraphs
```
Can include multiple lines
Excel will preserve line breaks
```

## Example Template

Here's a complete example for a product feedback form:

| entry.123456 | entry.234567     | entry.345678 | entry.456789 | entry.567890                         |
| ------------ | ---------------- | ------------ | ------------ | ------------------------------------ |
| John Doe     | john@example.com | Product A    | 5            | Excellent quality and fast shipping! |
| Jane Smith   | jane@example.com | Product B    | 4            | Good product, minor packaging issue. |
| Bob Johnson  | bob@example.com  | Product A    | 5            | Exceeded expectations!               |

Or with readable headers (requires mapping):

| Customer Name | Email            | Product   | Rating | Comments                             |
| ------------- | ---------------- | --------- | ------ | ------------------------------------ |
| John Doe      | john@example.com | Product A | 5      | Excellent quality and fast shipping! |
| Jane Smith    | jane@example.com | Product B | 4      | Good product, minor packaging issue. |
| Bob Johnson   | bob@example.com  | Product A | 5      | Exceeded expectations!               |

## Creating Your Template

1. **Start with a sample:** Create an Excel file with 2-3 test rows
2. **Identify form fields:** Find the entry IDs from your Google Form
3. **Choose format:** Decide between entry IDs or readable names
4. **Add headers:** First row should contain column headers
5. **Add data:** Subsequent rows contain your form responses
6. **Test:** Run with `make run-dry` to validate
7. **Submit:** Run with `make run` to submit to form

## Troubleshooting Templates

**Issue:** "Sheet not found"
- Check that sheet name matches `SHEET_NAME` in config
- Default is "Sheet1"

**Issue:** "No data found"
- Ensure you have at least one data row (besides headers)
- Check that cells are not empty

**Issue:** "Invalid data format"
- Verify data types match form expectations
- Check for special characters
- Ensure encoding is correct

**Issue:** Form rejects submission
- Verify entry IDs are correct
- Check that all required fields have data
- Ensure data format matches form expectations

## Need Help?

- See [FIELD_MAPPING_GUIDE.md](FIELD_MAPPING_GUIDE.md) for finding entry IDs
- See [QUICKSTART.md](QUICKSTART.md) for step-by-step setup
- Check the main [README.md](../README.md) for general information
