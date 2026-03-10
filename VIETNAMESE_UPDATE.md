# Cập nhật - Google Form Auto-Fill (Phiên bản cải tiến)

## 📋 Tóm tắt các thay đổi

### 1. **Hỗ trợ dữ liệu tiếng Việt**
- ✅ Hỗ trợ đầu vào tiếng Việt trực tiếp (không cần chuyển đổi từ số)
- ✅ Tự động nhận diện và xử lý các lựa chọn Likert Vietnamese
- ✅ Hỗ trợ cả đầu vào số (1,2,3,4,5) lẫn tiếng Việt

### 2. **Sửa lỗi Google Form trả về blank**
- ✅ Chuẩn hóa URL Google Form sang đúng endpoint `/formResponse`
- ✅ Lọc bỏ các trường trống trước khi gửi
- ✅ Cải thiện xử lý lỗi kết nối

### 3. **Hỗ trợ Field Mapping**
- ✅ Cho phép ánh xạ cột Excel thân thiện → entry ID
- ✅ Tải cấu hình từ tệp JSON
- ✅ Hỗ trợ cấu trúc dữ liệu linh hoạt

---

## 🚀 Cách sử dụng

### Option 1: Excel với Entry IDs làm Header (Đơn giản nhất)

1. **Tạo file Excel** với headers là entry IDs:
   ```
   entry.2064388405 | entry.826201403 | entry.52120709 | entry.320258162 | entry.1774928843 | entry.1181723821 | ... (tiếp tục)
   ```

2. **Thêm dữ liệu tiếng Việt**:
   ```
   Nữ | 25-30 | Từ 1 đến dưới 3 năm | 15 - 25 triệu | Nhân viên | Không đồng ý | ... (tiếp tục)
   ```

3. **Lưu** file Excel là `answers.xlsx` trong thư mục `data/`

4. **Chạy**:
   ```bash
   go run ./cmd/main.go
   ```

### Option 2: Excel với tên cột thân thiện + Field Mapping (Khuyến nghị)

1. **Tạo file `field_mapping.json`** (sao chép từ `field_mapping.json.example`):
   ```json
   {
     "Giới tính": "entry.2064388405",
     "Tuổi": "entry.826201403",
     "Kinh nghiệm làm việc": "entry.52120709",
     "Mức lương": "entry.320258162",
     "Vị trí công việc": "entry.1774928843",
     "Câu 1": "entry.1181723821",
     "Câu 2": "entry.1882651046",
     ... (tiếp tục)
   }
   ```

2. **Tạo Excel** với headers thân thiện:
   ```
   Giới tính | Tuổi | Kinh nghiệm làm việc | Mức lương | Vị trí công việc | Câu 1 | Câu 2 | ... (tiếp tục)
   ```

3. **Thêm dữ liệu**:
   ```
   Nữ | 25-30 | Từ 1 đến dưới 3 năm | 15 - 25 triệu | Nhân viên | Không đồng ý | Không đồng ý | ...
   ```

4. **Cập nhật `config.env`**:
   ```bash
   FIELD_MAPPING_FILE=field_mapping.json
   ```

5. **Chạy**:
   ```bash
   go run ./cmd/main.go
   ```

---

## 📝 Định dạng dữ liệu được hỗ trợ

### Giới tính (entry.2064388405)
- `1` → `Nam` (hoặc nhập trực tiếp `Nam`)
- `2` → `Nữ` (hoặc nhập trực tiếp `Nữ`)

### Tuổi (entry.826201403)
- `1` → `<25`
- `2` → `25-30`
- `3` → `>30`

### Kinh nghiệm (entry.52120709)
- `1` → `Dưới 1 năm`
- `2` → `Từ 1 đến dưới 3 năm`
- `3` → `Từ 3 năm trở lên`

### Mức lương (entry.320258162)
- `1` → `Dưới 15 triệu`
- `2` → `15 - 25 triệu`
- `3` → `Trên 25 triệu`

### Vị trí (entry.1774928843)
- `1` → `Nhân viên`
- `2` → `Cấp quản lý (Trưởng/phó phòng, hội đồng quản trị, v.v)`

### Likert Scale (các câu hỏi khác)
- `1` → `Rất không đồng ý`
- `2` → `Không đồng ý`
- `3` → `Trung lập`
- `4` → `Đồng ý`
- `5` → `Rất đồng ý`

**Hoặc nhập trực tiếp bằng tiếng Việt:**
- `Rất không đồng ý`, `Không đồng ý`, `Trung lập`, `Đồng ý`, `Rất đồng ý`

---

## 🔧 Cấu hình

### config.env

```bash
# Tùy chọn cơ bản
GO_ENV=local
LOG_LEVEL=info          # debug, info, warn, error

# Google Form
GOOGLE_FORM_URL=https://docs.google.com/forms/d/YOUR_FORM_ID/viewform

# Excel
EXCEL_FILE_PATH=./data/answers.xlsx
SHEET_NAME=Sheet1

# Field Mapping (tùy chọn)
FIELD_MAPPING_FILE=field_mapping.json

# Gửi dữ liệu
DELAY_BETWEEN_SUBMISSIONS_MS=1000
MAX_RETRIES=3
```

---

## ✅ Danh sách kiểm tra

Trước khi chạy, đảm bảo:

- [ ] `config.env` có `GOOGLE_FORM_URL` đúng
- [ ] Excel file tồn tại tại `EXCEL_FILE_PATH`
- [ ] Nếu dùng field mapping, file `field_mapping.json` tồn tại
- [ ] Dữ liệu Excel có hàng đầu tiên là headers
- [ ] Dữ liệu các cột Likert sử dụng giá trị hợp lệ (số 1-5 hoặc tiếng Việt)

---

## 🐛 Khắc phục sự cố

### Google Form vẫn nhận blank responses

**Nguyên nhân:**
- URL Form không khớp entry ID
- File mapping sai tên cột
- Dữ liệu Excel có ô trống

**Giải pháp:**
```bash
# Kiểm tra log chi tiết
LOG_LEVEL=debug go run ./cmd/main.go

# Kiểm tra dữ liệu
go run ./cmd/main.go -dry-run

# Xác nhận entry IDs bằng script
./scripts/find_form_fields.sh https://docs.google.com/forms/d/YOUR_FORM_ID/viewform
```

### Entry IDs không khớp

```bash
# Lấy danh sách entry IDs mới
./scripts/find_form_fields.sh https://docs.google.com/forms/d/YOUR_FORM_ID/viewform

# Cập nhật field_mapping.json
```

---

## 📊 Ví dụ dữ liệu đầu vào

**Excel với entry IDs:**
```
entry.2064388405 | entry.826201403 | entry.52120709 | entry.320258162 | entry.1774928843 | entry.1181723821 | ...
Nữ               | 25-30           | Từ 1 đến dưới 3 năm | 15 - 25 triệu | Nhân viên | Không đồng ý | ...
Nam              | <25             | Dưới 1 năm       | Dưới 15 triệu | Nhân viên | Rất đồng ý | ...
```

**Excel với field mapping:**
```
Giới tính | Tuổi | Kinh nghiệm | Lương | Vị trí | Câu1 | Câu2 | ...
Nữ       | 25-30 | Từ 1 đến dưới 3 năm | 15 - 25 triệu | Nhân viên | Không đồng ý | Không đồng ý | ...
Nam      | <25   | Dưới 1 năm | Dưới 15 triệu | Nhân viên | Rất đồng ý | Đồng ý | ...
```

---

## 🆕 Các thay đổi mã code

### internal/config/config.go
- Thêm hỗ trợ `FieldMapping` và `FieldMappingFile`
- Hàm `normalizeFormURL()` tự động sửa URL
- Hàm `LoadFieldMapping()` tải cấu hình từ JSON

### cmd/main.go
- Cải thiện `normalizeAnswersForForm()` để xử lý tiếng Việt
- Thêm logic để chọn giữa mapping trực tiếp hoặc entry IDs
- Hỗ trợ đầu vào cả số lẫn tiếng Việt

### internal/form/submitter.go
- Lọc các trường trống trước gửi
- Cải thiện logging cho debug

---

## 📞 Hỗ trợ

Nếu có vấn đề:
1. Chạy với `LOG_LEVEL=debug`
2. Kiểm tra `dry-run` trước gửi: `go run ./cmd/main.go -dry-run`
3. Xác nhận entry IDs với script `scripts/find_form_fields.sh`
