# Sample Data File

Since Excel files are binary and cannot be committed directly, here's how to create your sample data file:

## Option 1: Create in Excel/Google Sheets

1. Open Excel or Google Sheets
2. Create a new spreadsheet
3. Add headers in the first row (use entry IDs from your form):
   ```
   | entry.1234567890 | entry.2345678901 | entry.3456789012 |
   ```
4. Add data rows:
   ```
   | Answer 1 | Answer 2 | Answer 3 |
   | Answer 4 | Answer 5 | Answer 6 |
   ```
5. Save as `answers.xlsx` in this directory

## Option 2: Use the Test Script

You can also test the form field detection first:

```bash
# From the project root
./scripts/find_form_fields.sh https://docs.google.com/forms/d/YOUR_FORM_ID/viewform
```

This will help you identify the correct entry IDs for your form.

## Quick Example for Your Form

Based on your form URL: `https://docs.google.com/forms/d/1c4b4Q5z6ussRtnp4ongZ4epFUpFTCYh68UjLHr3m_tY/viewform`

1. Run the field detector:
   ```bash
   ./scripts/find_form_fields.sh https://docs.google.com/forms/d/1c4b4Q5z6ussRtnp4ongZ4epFUpFTCYh68UjLHr3m_tY/viewform
   ```

2. The script will output the entry IDs found in your form

3. Create your Excel file with those entry IDs as column headers

4. Add your test data in the rows below

5. Save the file as `answers.xlsx` in this directory

## Testing

Once you've created your Excel file:

```bash
# From project root
# Test reading the file without submitting
make run-dry

# If successful, submit to the form
make run
```

## Notes

- Make sure the form is set to accept responses
- Test with just 1-2 rows first
- Check the form responses after submission to verify data was captured correctly
