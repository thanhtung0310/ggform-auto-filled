# How to Find Google Form Field IDs

This guide will help you identify the field IDs needed to submit data to your Google Form.

## Method 1: Inspect Form Source Code

### Step 1: Open the Form
Open your Google Form in edit mode:
```
https://docs.google.com/forms/d/YOUR_FORM_ID/edit
```

### Step 2: Preview the Form
Click the "Preview" button (eye icon) to open the form in a new tab.

### Step 3: Inspect the HTML
1. Right-click on any question field
2. Select "Inspect" or "Inspect Element"
3. Look for input elements with names starting with `entry.`

### Example HTML:
```html
<input type="text" name="entry.1234567890" ...>
<input type="text" name="entry.9876543210" ...>
```

The field IDs are `entry.1234567890` and `entry.9876543210`.

## Method 2: Use Browser Developer Tools

### Step 1: Open Form in Preview Mode
Open the form preview URL.

### Step 2: Open Developer Console
Press `F12` (Windows/Linux) or `Cmd+Option+I` (Mac) to open developer tools.

### Step 3: Search for "entry."
1. Go to the "Elements" or "Inspector" tab
2. Press `Ctrl+F` (Windows/Linux) or `Cmd+F` (Mac)
3. Search for `entry.`
4. Note all the entry IDs you find

## Method 3: View Page Source

### Step 1: Open Form Preview
Open the form preview URL.

### Step 2: View Source
1. Right-click on the page
2. Select "View Page Source" or press `Ctrl+U` (Windows/Linux) or `Cmd+U` (Mac)

### Step 3: Search for Entry IDs
1. Press `Ctrl+F` (Windows/Linux) or `Cmd+F` (Mac)
2. Search for `entry.`
3. Note all unique entry IDs

## Mapping Form Fields to Excel Columns

Once you have identified the field IDs, you need to map them to your Excel columns.

### Example Mapping:

**Google Form Questions:**
1. Name → `entry.1234567890`
2. Email → `entry.2345678901`
3. Phone → `entry.3456789012`
4. Comments → `entry.4567890123`

**Excel File Structure:**
| Name       | Email            | Phone    | Comments   |
| ---------- | ---------------- | -------- | ---------- |
| John Doe   | john@example.com | 555-1234 | Great!     |
| Jane Smith | jane@example.com | 555-5678 | Excellent! |

### Configuration in Code:

You have two options:

#### Option 1: Use Excel Column Names Directly

Set your Excel first row (headers) to match the entry IDs:

| entry.1234567890 | entry.2345678901 | entry.3456789012 | entry.4567890123 |
| ---------------- | ---------------- | ---------------- | ---------------- |
| John Doe         | john@example.com | 555-1234         | Great!           |

#### Option 2: Use Custom Mapping (Recommended)

Keep readable column names in Excel and create a mapping. Modify `cmd/main.go`:

```go
// Add after reading answers
fieldMapping := map[string]string{
    "Name":     "entry.1234567890",
    "Email":    "entry.2345678901",
    "Phone":    "entry.3456789012",
    "Comments": "entry.4567890123",
}

// Use custom mapping
answers, err := reader.ReadAnswersWithCustomMapping(cfg.SheetName, fieldMapping)
```

## Testing Your Configuration

### Step 1: Create Test Excel File

Create a file `data/test.xlsx` with one or two test rows:

| Name      | Email            | Phone    | Comments        |
| --------- | ---------------- | -------- | --------------- |
| Test User | test@example.com | 555-0000 | Test submission |

### Step 2: Run in Dry-Run Mode

```bash
make run-dry
```

This will validate your Excel file without submitting to the form.

### Step 3: Test with One Submission

Manually submit one test entry to verify the form accepts your data format.

### Step 4: Run Full Batch

Once verified, run the full batch:

```bash
make run
```

## Common Issues

### Wrong Field ID
**Problem:** Form submission returns error or doesn't save data.
**Solution:** Double-check field IDs in the form source code.

### Multiple Choice / Checkbox Fields
**Problem:** How to format values for multiple choice fields?
**Solution:** Use the exact text as it appears in the form. For checkboxes, you may need to inspect how Google Forms expects the data.

### Required Fields
**Problem:** Submission fails due to missing required fields.
**Solution:** Ensure all required form fields have corresponding data in your Excel file.

## Example: Complete Setup

1. **Identify field IDs from your form:**
   - Question 1: "What is your name?" → `entry.123456`
   - Question 2: "What is your email?" → `entry.234567`

2. **Create Excel file (`data/answers.xlsx`):**
   ```
   | entry.123456 | entry.234567     |
   | ------------ | ---------------- |
   | John Doe     | john@example.com |
   | Jane Smith   | jane@example.com |
   ```

3. **Update `config.env`:**
   ```env
   GOOGLE_FORM_URL=https://docs.google.com/forms/d/YOUR_FORM_ID/formResponse
   EXCEL_FILE_PATH=./data/answers.xlsx
   SHEET_NAME=Sheet1
   ```

4. **Run the application:**
   ```bash
   make run
   ```

## Notes

- The form URL for submission should end with `/formResponse`, not `/viewform`
- If your original URL is `/viewform`, replace it with `/formResponse`
- Test with a small dataset first to ensure everything works correctly
- Respect rate limits by adjusting `DELAY_BETWEEN_SUBMISSIONS_MS` in config
