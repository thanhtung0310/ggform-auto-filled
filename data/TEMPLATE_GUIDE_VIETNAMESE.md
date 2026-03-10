# Sample Data File - Vietnamese Survey

## 📊 Cấu trúc file Excel cho dữ liệu Việt

### Tùy chọn 1: Sử dụng Entry IDs làm Header

**File: `data/answers.xlsx`**

| entry.2064388405 | entry.826201403 | entry.52120709      | entry.320258162 | entry.1774928843 | entry.1181723821 | entry.1882651046 | entry.303971501 |
| ---------------- | --------------- | ------------------- | --------------- | ---------------- | ---------------- | ---------------- | --------------- |
| Nữ               | 25-30           | Từ 1 đến dưới 3 năm | 15 - 25 triệu   | Nhân viên        | Không đồng ý     | Không đồng ý     | Không đồng ý    |
| Nữ               | <25             | Từ 1 đến dưới 3 năm | Dưới 15 triệu   | Nhân viên        | Đồng ý           | Đồng ý           | Trung lập       |
| Nữ               | 25-30           | Từ 1 đến dưới 3 năm | 15 - 25 triệu   | Nhân viên        | Đồng ý           | Đồng ý           | Đồng ý          |
| Nam              | 25-30           | Từ 3 năm trở lên    | 15 - 25 triệu   | Nhân viên        | Đồng ý           | Không đồng ý     | Đồng ý          |

---

### Tùy chọn 2: Sử dụng Tên Cột Thân Thiện + Field Mapping

**File: `field_mapping.json`**
```json
{
  "Giới tính": "entry.2064388405",
  "Tuổi": "entry.826201403",
  "Kinh nghiệm làm việc": "entry.52120709",
  "Mức lương": "entry.320258162",
  "Vị trí công việc": "entry.1774928843",
  "Câu 1": "entry.1181723821",
  "Câu 2": "entry.1882651046",
  "Câu 3": "entry.303971501",
  "Câu 4": "entry.1033156833",
  "Câu 5": "entry.121786155",
  ...
}
```

**File: `data/answers.xlsx`**

| Giới tính | Tuổi  | Kinh nghiệm làm việc | Mức lương     | Vị trí công việc | Câu 1        | Câu 2        | Câu 3        |
| --------- | ----- | -------------------- | ------------- | ---------------- | ------------ | ------------ | ------------ |
| Nữ        | 25-30 | Từ 1 đến dưới 3 năm  | 15 - 25 triệu | Nhân viên        | Không đồng ý | Không đồng ý | Không đồng ý |
| Nữ        | <25   | Từ 1 đến dưới 3 năm  | Dưới 15 triệu | Nhân viên        | Đồng ý       | Đồng ý       | Trung lập    |
| Nữ        | 25-30 | Từ 1 đến dưới 3 năm  | 15 - 25 triệu | Nhân viên        | Đồng ý       | Đồng ý       | Đồng ý       |
| Nam       | 25-30 | Từ 3 năm trở lên     | 15 - 25 triệu | Nhân viên        | Đồng ý       | Không đồng ý | Đồng ý       |

---

## 📋 Dữ liệu mẫu hoàn chỉnh (36 cột)

```
entry.2064388405 | entry.826201403 | entry.52120709 | entry.320258162 | entry.1774928843 | entry.1181723821 | entry.1882651046 | entry.303971501 | entry.1033156833 | entry.121786155 | entry.2044259845 | entry.243199697 | entry.972756357 | entry.1167221222 | entry.54217183 | entry.797386850 | entry.1385534256 | entry.1713916328 | entry.1468409691 | entry.814944144 | entry.1282231034 | entry.200581765 | entry.712688180 | entry.434644365 | entry.188297606 | entry.620731924 | entry.1022136228 | entry.1512403298 | entry.991106162 | entry.1060366387 | entry.420274586 | entry.1039612946 | entry.1766605470 | entry.1760914005 | entry.1764667930 | entry.389073261 | entry.967965908 | entry.1744239355

Nữ | 25-30 | Từ 1 đến dưới 3 năm | 15 - 25 triệu | Nhân viên | Không đồng ý | Không đồng ý | Không đồng ý | Rất không đồng ý | Trung lập | Đồng ý | Không đồng ý | Rất không đồng ý | Trung lập | Không đồng ý | Không đồng ý | Rất không đồng ý | Rất không đồng ý | Không đồng ý | Rất không đồng ý | Rất không đồng ý | Rất không đồng ý | Không đồng ý | Không đồng ý | Không đồng ý | Đồng ý | Không đồng ý | Không đồng ý | Rất không đồng ý | Rất không đồng ý | Đồng ý | Rất không đồng ý | Đồng ý | Rất không đồng ý | Rất không đồng ý | Rất không đồng ý | Rất không đồng ý | Rất không đồng ý

Nữ | <25 | Từ 1 đến dưới 3 năm | Dưới 15 triệu | Nhân viên | Đồng ý | Đồng ý | Trung lập | Đồng ý | Trung lập | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Trung lập | Trung lập | Đồng ý | Đồng ý | Trung lập | Trung lập | Đồng ý | Trung lập | Trung lập | Trung lập | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Không đồng ý | Trung lập | Đồng ý | Trung lập | Đồng ý | Đồng ý | Trung lập | Trung lập | Trung lập

Nữ | 25-30 | Từ 1 đến dưới 3 năm | 15 - 25 triệu | Nhân viên | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Trung lập | Rất đồng ý | Đồng ý | Đồng ý | Rất đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Rất đồng ý | Rất đồng ý | Trung lập | Rất đồng ý | Đồng ý | Đồng ý | Trung lập | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Trung lập | Đồng ý | Đồng ý | Trung lập | Đồng ý | Đồng ý | Đồng ý | Trung lập | Đồng ý

Nữ | >30 | Từ 3 năm trở lên | 15 - 25 triệu | Nhân viên | Không đồng ý | Không đồng ý | Trung lập | Không đồng ý | Trung lập | Đồng ý | Trung lập | Trung lập | Đồng ý | Trung lập | Không đồng ý | Rất không đồng ý | Rất không đồng ý | Trung lập | Trung lập | Không đồng ý | Đồng ý | Trung lập | Trung lập | Rất không đồng ý | Trung lập | Trung lập | Trung lập | Trung lập | Rất đồng ý | Trung lập | Đồng ý | Đồng ý | Trung lập | Không đồng ý | Không đồng ý | Trung lập | Trung lập

Nữ | 25-30 | Từ 1 đến dưới 3 năm | 15 - 25 triệu | Nhân viên | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Trung lập | Trung lập | Trung lập | Trung lập | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý

Nữ | 25-30 | Từ 3 năm trở lên | 15 - 25 triệu | Nhân viên | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Trung lập | Đồng ý | Đồng ý | Trung lập | Không đồng ý | Không đồng ý | Không đồng ý | Không đồng ý | Không đồng ý | Trung lập | Trung lập | Trung lập | Đồng ý | Trung lập | Đồng ý | Trung lập | Đồng ý | Đồng ý | Đồng ý | Trung lập | Không đồng ý | Trung lập | Đồng ý | Không đồng ý | Không đồng ý | Không đồng ý | Không đồng ý | Không đồng ý | Không đồng ý

Nữ | <25 | Dưới 1 năm | Dưới 15 triệu | Nhân viên | Đồng ý | Đồng ý | Rất đồng ý | Trung lập | Đồng ý | Đồng ý | Đồng ý | Rất đồng ý | Đồng ý | Trung lập | Trung lập | Trung lập | Rất đồng ý | Đồng ý | Đồng ý | Trung lập | Đồng ý | Trung lập | Trung lập | Trung lập | Đồng ý | Trung lập | Không đồng ý | Trung lập | Không đồng ý | Trung lập | Trung lập | Không đồng ý | Trung lập | Không đồng ý | Không đồng ý | Không đồng ý | Trung lập

Nữ | 25-30 | Từ 1 đến dưới 3 năm | 15 - 25 triệu | Nhân viên | Trung lập | Không đồng ý | Trung lập | Trung lập | Trung lập | Đồng ý | Trung lập | Trung lập | Không đồng ý | Trung lập | Không đồng ý | Không đồng ý | Không đồng ý | Không đồng ý | Trung lập | Không đồng ý | Trung lập | Không đồng ý | Trung lập | Trung lập | Trung lập | Trung lập | Trung lập | Trung lập | Không đồng ý | Không đồng ý | Trung lập | Trung lập | Trung lập | Trung lập | Trung lập | Không đồng ý | Không đồng ý

Nam | 25-30 | Từ 3 năm trở lên | 15 - 25 triệu | Nhân viên | Đồng ý | Không đồng ý | Đồng ý | Đồng ý | Trung lập | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Trung lập | Không đồng ý | Không đồng ý | Không đồng ý | Đồng ý | Không đồng ý | Không đồng ý | Trung lập | Đồng ý | Đồng ý | Không đồng ý | Đồng ý | Đồng ý | Đồng ý | Đồng ý | Không đồng ý | Không đồng ý | Trung lập | Trung lập | Đồng ý | Trung lập | Trung lập | Đồng ý | Đồng ý
```

---

## 🔗 Cách tạo Excel

### Bằng Excel Desktop
1. Mở Excel, tạo bảng mới
2. Column A: Entry ID hoặc tên cột (ví dụ: "Giới tính")
3. Thêm dữ liệu từ hàng 2
4. Lưu với `.xlsx` format

### Bằng Google Sheets
1. Tạo spreadsheet mới
2. Thêm dữ liệu
3. Download > Microsoft Excel (.xlsx)

### Bằng Python 
```python
import pandas as pd

data = {
    'Giới tính': ['Nữ', 'Nữ', 'Nam'],
    'Tuổi': ['25-30', '<25', '25-30'],
    'Kinh nghiệm làm việc': ['Từ 1 đến dưới 3 năm', 'Từ 1 đến dưới 3 năm', 'Từ 3 năm trở lên'],
    'Mức lương': ['15 - 25 triệu', 'Dưới 15 triệu', '15 - 25 triệu'],
    'Vị trí công việc': ['Nhân viên', 'Nhân viên', 'Nhân viên'],
    'Câu 1': ['Không đồng ý', 'Đồng ý', 'Đồng ý'],
    'Câu 2': ['Không đồng ý', 'Đồng ý', 'Không đồng ý'],
    # ... thêm cột khác
}

df = pd.DataFrame(data)
df.to_excel('data/answers.xlsx', index=False, sheet_name='Sheet1')
```

---

## ✅ Kiểm tra trước khi chạy

1. **Excel tồn tại**: `ls data/answers.xlsx`
2. **Header hợp lệ**: Hàng đầu có tên cột
3. **Entry IDs hợp lệ**: Kiểm tra `form_fields.txt`
4. **Dữ liệu không trống**: Hàng 2 trở đi có dữ liệu
5. **Giá trị hợp lệ**: Sử dụng các giá trị đã liệt kê phía trên
