# Yandex Disk

Bạn đăng ký ứng dụng tại Yandex OAuth bằng tài khoản Yandex của mình. Việc này miễn phí và không cần xét duyệt.

| | |
| --- | --- |
| **Ở đâu** | [oauth.yandex.com](https://oauth.yandex.com/) |
| **Thời gian** | khoảng 5 phút |
| **URL chuyển hướng** | `http://127.0.0.1:53682/` |
| **Bạn nhận được** | một ClientID, 32 ký tự. (Client secret bên cạnh không cần dùng.) |

## 1. Tạo ứng dụng

1. Mở [oauth.yandex.com/client/new](https://oauth.yandex.com/client/new) và đăng nhập bằng tài khoản Yandex có Disk
   của bạn.
2. **Service name:** `Tendrive`. (Biểu tượng là tùy chọn.)
3. **Platforms:** đánh dấu **Web services**. Trong **Redirect URI** gõ `http://127.0.0.1:53682/`. (Bỏ qua *URL for
   debugging* được gợi ý.)
4. **Data access:** tìm **Yandex.Disk REST API** và đánh dấu:
   - **Read all of Yandex Disk** (`cloud_api:disk.read`)
   - **Write anywhere on Yandex Disk** (`cloud_api:disk.write`)
   - **Access information about Yandex Disk** (`cloud_api:disk.info`)

   Không chỉ riêng *Access to app folder*: khi đó Tendrive chỉ thấy một thư mục.
5. **Email for communication:** địa chỉ của bạn.
6. Chạm **Create app**.

## 2. Các khóa

Trang của ứng dụng hiện **ClientID** (là Client ID) và **Client secret**. Tendrive chỉ cần ClientID: nó đăng nhập bằng
PKCE, không cần secret. Bạn có thể quay lại [oauth.yandex.com](https://oauth.yandex.com/) để xem lại.

## 3. Trong Tendrive

1. Vuốt xuống, **Cài đặt → Khóa OAuth → Yandex Disk**. Dán ClientID vào **Client ID**, để trống
   **Client secret** rồi chạm **Lưu**.
2. **Thêm dịch vụ → Yandex Disk → Thêm**.
3. Đăng nhập vào Yandex. Nó hiện tên ứng dụng của bạn và quyền truy cập nó yêu cầu: chạm **Allow**.
4. Trang ghi **Signed in**. Quay lại Tendrive.

## Khắc phục sự cố

| Bạn thấy | Hãy làm |
| --- | --- |
| `redirect_uri does not match` hoặc *invalid redirect_uri* | Sửa ứng dụng tại [oauth.yandex.com](https://oauth.yandex.com/): **Redirect URI** phải chính xác là `http://127.0.0.1:53682/`. |
| `invalid_client` | ClientID bị dán sai, hoặc đã lưu một secret không khớp với nó. Chạm **Xóa**, rồi chỉ lưu ClientID, sao chép lại từ trang của ứng dụng. (Ô secret để trống sẽ giữ nguyên secret đã lưu.) |
| Mọi thư mục đều trả lời *403 Forbidden* | Chỉ có *Access to app folder* được đánh dấu. Sửa ứng dụng, đánh dấu ba quyền ở bước 1.4, rồi **Đăng nhập lại**. |
