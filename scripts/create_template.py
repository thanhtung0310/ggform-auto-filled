#!/usr/bin/env python3
"""Create Excel template with correct 13 fields from actual form"""

import openpyxl
from openpyxl.styles import Font, PatternFill
import sys

# The 13 actual entry IDs from the form (in order)
ENTRY_IDS = [
    "entry.2064388405",  # Giới tính
    "entry.826201403",   # Độ tuổi
    "entry.52120709",    # Thâm niên
    "entry.320258162",   # Thu nhập
    "entry.1774928843",  # Chức vụ
    "entry.1181723821",  # Sự giao tiếp
    "entry.121786155",   # Làm việc theo nhóm
    "entry.1167221222",  # Đào tạo và phát triển
    "entry.1713916328",  # (Likert question)
    "entry.200581765",   # (Likert question)
    "entry.620731924",   # (Likert question)
    "entry.1060366387",  # (Likert question)
    "entry.1760914005",  # (Likert question)
]

# Sample data for template
SAMPLE_DATA = [
    ["Nữ", "25-30", "Từ 3 năm trở lên", "Trên 25 triệu", "Nhân viên", 
     "Đồng ý", "Rất đồng ý", "Đồng ý", "Trung lập", "Rất đồng ý", 
     "Trung lập", "Rất không đồng ý", "Rất đồng ý"],
    ["Nam", "<25", "Dưới 1 năm", "Dưới 15 triệu", "Cấp quản lý (Trưởng/phó phòng, hội đồng quản trị, v.v)", 
     "Không đồng ý", "Đồng ý", "Trung lập", "Đồng ý", "Đồng ý", 
     "Không đồng ý", "Trung lập", "Đồng ý"],
]

def create_template_excel(filename):
    """Create Excel template with headers and sample data"""
    wb = openpyxl.Workbook()
    ws = wb.active
    ws.title = "Sheet1"
    
    # Write headers (entry IDs)
    header_fill = PatternFill(start_color="4472C4", end_color="4472C4", fill_type="solid")
    header_font = Font(bold=True, color="FFFFFF")
    
    for col_idx, entry_id in enumerate(ENTRY_IDS, start=1):
        cell = ws.cell(row=1, column=col_idx, value=entry_id)
        cell.fill = header_fill
        cell.font = header_font
    
    # Write sample data
    for row_idx, row_data in enumerate(SAMPLE_DATA, start=2):
        for col_idx, value in enumerate(row_data, start=1):
            ws.cell(row=row_idx, column=col_idx, value=value)
    
    # Auto-adjust column widths
    for column in ws.columns:
        max_length = 0
        column_letter = column[0].column_letter
        for cell in column:
            try:
                if len(str(cell.value)) > max_length:
                    max_length = len(str(cell.value))
            except:
                pass
        adjusted_width = min(max_length + 2, 50)
        ws.column_dimensions[column_letter].width = adjusted_width
    
    wb.save(filename)
    print(f"Created template: {filename}")
    print(f"Columns: {len(ENTRY_IDS)}")
    print(f"Sample rows: {len(SAMPLE_DATA)}")

if __name__ == "__main__":
    output_file = sys.argv[1] if len(sys.argv) > 1 else "data/answers_corrected.xlsx"
    create_template_excel(output_file)
