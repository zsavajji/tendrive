# Google Drive

Bạn đăng ký ứng dụng trong bảng điều khiển Google Cloud bằng tài khoản Google của mình, ở chế độ **Personal** của
Google: một ứng dụng chỉ dành cho tài khoản của bạn. Việc này miễn phí, Google không xét duyệt nó, và phiên đăng nhập
không hết hạn.

| | |
| --- | --- |
| **Ở đâu** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (bảng điều khiển Google Cloud) |
| **Thời gian** | khoảng 5 phút |
| **URL chuyển hướng** | không cần đăng ký |
| **Bạn nhận được** | một Client ID kết thúc bằng `.apps.googleusercontent.com`, và một Client secret bắt đầu bằng `GOCSPX-` |

::: info Chỉ một tài khoản Google
Ứng dụng Personal chỉ cho tài khoản Google đã tạo ra nó đăng nhập; mọi tài khoản khác đều bị từ chối với
`client_user_mismatch`. Hãy tạo nó khi đang đăng nhập bằng tài khoản có Drive mà bạn muốn dùng trong Tendrive.
:::

## 1. Tạo ứng dụng

1. Mở [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal),
   trang khởi tạo của Google cho chế độ Personal, và đăng nhập bằng tài khoản Google có Drive mà bạn muốn dùng trong
   Tendrive. Chấp nhận các điều khoản nếu đây là lần đầu bạn vào.
2. Điền những gì nó hỏi (tên ứng dụng `Tendrive`, e-mail của bạn) và xác nhận. Nó tạo dự án, thiết lập ứng dụng và
   tạo client OAuth trong một bước.
3. Sao chép ngay **Client ID** và **Client secret** mà nó hiện: Google hiện secret **chỉ một lần này** và sau đó chỉ
   giữ bốn ký tự cuối.

## 2. Bật Google Drive API

1. Mở [trang Google Drive API](https://console.cloud.google.com/apis/library/drive.googleapis.com).
2. Kiểm tra rằng dự án ghi ở trên cùng là dự án mà chế độ Personal vừa tạo (mở bộ chọn dự án để đổi).
3. Chạm **Enable**. Trang chuyển sang chi tiết của API, với nút **Disable API**: nghĩa là nó đã bật.

## 3. Trong Tendrive

1. Vuốt xuống, **Cài đặt → Khóa OAuth → Google Drive**. Dán Client ID và Client secret, **Lưu**.
2. **Thêm dịch vụ → Google Drive → Thêm**. Trình duyệt mở trang đăng nhập của Google.
3. Chọn tài khoản đã tạo ứng dụng.
4. Google liệt kê những gì Tendrive yêu cầu: cho phép truy cập các tệp Google Drive của bạn và chạm **Continue**.
5. Trang ghi **Signed in**. Quay lại Tendrive: tài khoản hiện **My Drive** và **Shared with me**.

::: tip Làm mất secret?
Mở [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients) trong dự án của ứng dụng, mở
client, chạm **Add secret**, sao chép secret mới và lưu nó vào Tendrive. Rồi tắt và xóa cái cũ.
:::

## Khắc phục sự cố

| Bạn thấy | Hãy làm |
| --- | --- |
| `client_user_mismatch` | Bạn đã đăng nhập bằng một tài khoản Google khác với tài khoản đã tạo ứng dụng. Hãy chọn tài khoản đó khi đăng nhập. |
| `invalid_client` | Client ID hoặc secret bị dán sai, hoặc secret đã bị xóa. Tạo secret mới (mẹo ở trên). |
| `Google Drive API has not been used in project … or it is disabled` | API chưa bật trong dự án của ứng dụng. Làm bước 2 khi đã chọn dự án đó. |
| Chế độ Personal không được đưa ra, hoặc trang đòi một tổ chức | Tài khoản thuộc một tổ chức Google Workspace mà quản trị viên hạn chế ứng dụng. Hãy hỏi họ, hoặc dùng tài khoản Google cá nhân. |
