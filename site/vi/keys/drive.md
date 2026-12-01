# Google Drive

Bạn đăng ký ứng dụng trong bảng điều khiển Google Cloud bằng tài khoản Google của mình, ở chế độ **Personal** của
Google: một ứng dụng chỉ dành cho tài khoản của bạn. Việc này miễn phí, Google không xét duyệt nó, và phiên đăng nhập
không hết hạn.

| | |
| --- | --- |
| **Ở đâu** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (bảng điều khiển Google Cloud) |
| **Thời gian** | khoảng 5 phút |
| **URL chuyển hướng** | không cần cho client **Desktop app** (nên dùng); `http://127.0.0.1:53682/` cho client **Web application** |
| **Bạn nhận được** | một Client ID kết thúc bằng `.apps.googleusercontent.com`, và một Client secret bắt đầu bằng `GOCSPX-` |

::: info Mỗi tài khoản Google một ứng dụng
Ứng dụng Personal chỉ cho tài khoản Google đã tạo ra nó đăng nhập; mọi tài khoản khác đều bị từ chối với
`client_user_mismatch`. Hãy tạo nó khi đang đăng nhập bằng tài khoản có Drive mà bạn muốn dùng trong Tendrive.
Với các tài khoản Google khác, xem [Thêm tài khoản Google](#more-google-accounts).
:::

## 1. Tạo ứng dụng

1. Mở [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal),
   trang khởi tạo của Google cho chế độ Personal, và đăng nhập bằng tài khoản Google có Drive mà bạn muốn dùng trong
   Tendrive. Chấp nhận các điều khoản nếu đây là lần đầu bạn vào.
2. Điền những gì nó hỏi (tên ứng dụng `Tendrive`, e-mail của bạn) và xác nhận. Nó tạo dự án, thiết lập ứng dụng và
   tạo client OAuth trong một bước.
3. Sao chép ngay **Client ID** và **Client secret** mà nó hiện: Google hiện secret **chỉ một lần này** và sau đó chỉ
   giữ bốn ký tự cuối.
4. Kiểm tra loại của client: mở [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients)
   và đọc cột **Type**.
   - **Desktop app**: không cần làm gì thêm. Đây là loại nên dùng: Google chấp nhận URL chuyển hướng của Tendrive mà
     không cần đăng ký.
   - **Web application**: mở client, bên dưới **Authorized redirect URIs** chạm **Add URI**, nhập chính xác
     `http://127.0.0.1:53682/` (`http`, `127.0.0.1`, không phải `localhost`, có dấu gạch chéo ở cuối) rồi **Save**.
     Thiếu nó, Google từ chối đăng nhập. Thay đổi có thể mất vài phút mới có hiệu lực.

   Nếu bạn tự tạo client bằng **Create client**: chọn **Desktop app** làm Application type.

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

## 4. Thêm tài khoản Google {#more-google-accounts}

Mỗi tài khoản Google cần ứng dụng Personal riêng của nó, và Tendrive có thể cấp cho mỗi tài khoản một khóa riêng.

1. Trong trình duyệt, đăng nhập Google bằng tài khoản **kia** (hoặc dùng cửa sổ riêng tư), rồi làm lại bước 1 và 2
   với tài khoản đó: bạn có ứng dụng thứ hai, trong dự án thứ hai, với Client ID và secret riêng.
2. Trong Tendrive, chọn **Thêm dịch vụ → Google Drive**. Giữ nguyên khóa trong Cài đặt: nó thuộc về tài khoản đầu
   tiên của bạn.
3. Bật **Dùng khóa khác cho tài khoản này**, điền **Client ID chỉ cho tài khoản này** và
   **Client secret chỉ cho tài khoản này** bằng giá trị của ứng dụng thứ hai, rồi chạm **Thêm**.
4. Đăng nhập bằng tài khoản thứ hai.

**Chi tiết** của tài khoản khi đó ghi **Khóa riêng của tài khoản này**. Để quay lại khóa trong Cài đặt, mở tài
khoản, chọn **Sửa**, xóa trống Client ID của tài khoản này, **Lưu**, rồi **Đăng nhập lại**.

## Khắc phục sự cố

| Bạn thấy | Hãy làm |
| --- | --- |
| `client_user_mismatch` | Bạn đã đăng nhập bằng một tài khoản Google khác với tài khoản đã tạo ứng dụng. Hãy chọn tài khoản đó khi đăng nhập, hoặc cấp cho tài khoản này khóa của ứng dụng riêng của nó (bước 4). |
| *Access blocked: … request is invalid*, `Error 400: redirect_uri_mismatch` | Client là loại Web application mà thiếu URL chuyển hướng của Tendrive. Hãy thêm `http://127.0.0.1:53682/` vào Authorized redirect URIs của nó (bước 1.4), hoặc tạo client Desktop app và dán khóa của nó vào Tendrive. |
| `invalid_client` | Client ID hoặc secret bị dán sai, hoặc secret đã bị xóa. Tạo secret mới (mẹo ở trên). |
| `Google Drive API has not been used in project … or it is disabled` | API chưa bật trong dự án của ứng dụng. Làm bước 2 khi đã chọn dự án đó. |
| Chế độ Personal không được đưa ra, hoặc trang đòi một tổ chức | Tài khoản thuộc một tổ chức Google Workspace mà quản trị viên hạn chế ứng dụng. Hãy hỏi họ, hoặc dùng tài khoản Google cá nhân. |
