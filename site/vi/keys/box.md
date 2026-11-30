# Box

Bạn đăng ký ứng dụng trong Box Developer Console bằng tài khoản Box của mình. Việc này miễn phí.

| | |
| --- | --- |
| **Ở đâu** | [app.box.com/developers/console](https://app.box.com/developers/console) |
| **Thời gian** | khoảng 5 phút |
| **URL chuyển hướng** | `http://127.0.0.1:53682/` |
| **Bạn nhận được** | một Client ID và một Client Secret, mỗi cái 32 ký tự |

## 1. Tạo ứng dụng

1. Mở [Developer Console](https://app.box.com/developers/console) và đăng nhập bằng tài khoản Box của bạn. Lần đầu
   vào, có thể nó yêu cầu chấp nhận điều khoản dành cho nhà phát triển.
2. Chạm **Create New App** (hoặc **New App**, hoặc **My Apps → Create New App**, tùy phiên bản của trang).
3. Loại ứng dụng: **Custom App** (ở các phiên bản mới hơn gọi là **User**).
4. **App name:** `Tendrive`. Nếu nó hỏi **Purpose**, chọn **Automation**. **Next**.
5. **Authentication method:** **User Authentication (OAuth 2.0)**. Không phải *Server Authentication* (JWT hoặc
   Client Credentials): chúng không cho đăng nhập lâu dài, và lựa chọn này không đổi được về sau.
6. Chạm **Create App**. Ứng dụng mở ra ở thẻ **Configuration**.

## 2. Cấu hình

Ở thẻ **Configuration**:

1. **OAuth 2.0 Credentials:** **Client ID** đã hiện sẵn; với **Client Secret**, chạm **Fetch Client Secret** (hoặc
   nút sao chép bên cạnh). Giữ cả hai.
2. **OAuth 2.0 Redirect URI:** `http://127.0.0.1:53682/`. Địa chỉ này được phép dùng `http` thường; giữ dấu gạch
   chéo cuối, và chỉ giữ một URI này.
3. **Application Scopes:** đánh dấu **Read all files and folders stored in Box** và
   **Write all files and folders stored in Box**.
4. Chạm **Save Changes** ở góc trên bên phải.

## 3. Trong Tendrive

1. Vuốt xuống, **Cài đặt → Khóa OAuth → Box**. Dán Client ID và Client Secret, **Lưu**.
2. **Thêm dịch vụ → Box**. File Manager từ chối nguồn có tên bắt đầu bằng "Box", nên Tendrive gợi ý `MyBox`. Chạm
   **Thêm**.
3. Đăng nhập vào Box. Nó yêu cầu **Grant access to Box**: chạm vào đó.
4. Trang ghi **Signed in**. Quay lại Tendrive.

## Khắc phục sự cố

| Bạn thấy | Hãy làm |
| --- | --- |
| `redirect_uri_mismatch` hoặc `insecure_redirect_uri` | Redirect URI phải chính xác là `http://127.0.0.1:53682/`: không phải `https`, không phải `localhost`. Sửa lại và **Save Changes**. |
| `redirect_uri_missing` | Có hơn một redirect URI được cấu hình. Chỉ giữ `http://127.0.0.1:53682/`. |
| `invalid_client` | Client ID hoặc secret bị dán sai. Sao chép lại từ **Configuration**. |
| *This app is not authorized by your enterprise* | Tài khoản Box doanh nghiệp mà quản trị viên hạn chế ứng dụng. Nhờ họ bật nó trong Admin Console. |
| Tải lên lỗi với thông báo về quyền | **Write all files and folders** chưa được đánh dấu hoặc chưa được lưu. Đánh dấu, **Save Changes**, rồi **Đăng nhập lại**. |
