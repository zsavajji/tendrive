# Dropbox

Bạn đăng ký ứng dụng trong Dropbox App Console bằng tài khoản Dropbox của mình. Việc này miễn phí và không cần xét
duyệt khi dùng riêng.

| | |
| --- | --- |
| **Ở đâu** | [dropbox.com/developers/apps](https://www.dropbox.com/developers/apps) |
| **Thời gian** | khoảng 5 phút |
| **URL chuyển hướng** | `http://localhost:53682/` |
| **Allow public clients** | Allow |
| **Bạn nhận được** | một App key, 15 ký tự. (App secret bên cạnh không cần dùng.) |

## 1. Tạo ứng dụng

1. Mở [dropbox.com/developers/apps/create](https://www.dropbox.com/developers/apps/create) và đăng nhập bằng tài
   khoản Dropbox của bạn.
2. **Choose an API:** **Scoped access** (ở một số phiên bản trang, nó hiện là *Dropbox API*).
3. **Choose the type of access you need:** **Full Dropbox**. (*App folder* chỉ cho Tendrive thấy một thư mục.)
4. **Name your app:** tên được dùng chung trên toàn Dropbox, nên hãy đặt tên riêng của bạn: `Tendrive-tenban`. Nếu
   đã có người dùng, hãy thêm gì đó.
5. Đánh dấu đồng ý nếu được hỏi và chạm **Create app**. Trang của ứng dụng mở ra ở thẻ **Settings**.

## 2. Quyền

Mở thẻ **Permissions** và đánh dấu:

- `account_info.read`
- `files.metadata.write`
- `files.content.write`
- `files.content.read`
- `sharing.write`

Dropbox tự đánh dấu thêm `files.metadata.read` và `sharing.read`. Chạm **Submit** ở dưới.

::: warning Trước khi đăng nhập
Dropbox cấp những quyền đã được đánh dấu vào lúc bạn đăng nhập. Nếu bạn đổi chúng sau đó, hãy chọn
**Đăng nhập lại** trên tài khoản trong Tendrive.
:::

## 3. URL chuyển hướng, ứng dụng khách công khai và khóa

1. Quay lại thẻ **Settings**, tìm **OAuth 2 → Redirect URIs**. Gõ `http://localhost:53682/` và chạm **Add**. Nó
   hiện trong danh sách phía trên ô nhập.
2. Trong cùng mục **OAuth 2**, đặt **Allow public clients** thành **Allow**. Tendrive đăng nhập bằng PKCE, do công tắc
   này điều khiển: với **Disallow**, Dropbox từ chối đăng nhập.
3. Cũng ở thẻ này, **App key** là Client ID: giá trị duy nhất Tendrive cần. **App secret** bên dưới cứ để yên đó: với
   PKCE, việc đăng nhập không cần đến nó.

## 4. Trong Tendrive

1. Vuốt xuống, **Cài đặt → Khóa OAuth → Dropbox**. Dán App key vào **Client ID**, để trống
   **Client secret** rồi chạm **Lưu**.
2. **Thêm dịch vụ → Dropbox**. File Manager từ chối nguồn có tên bắt đầu bằng "Dropbox", nên Tendrive gợi ý
   `MyDropbox`. Chạm **Thêm**.
3. Đăng nhập vào Dropbox. Nó hiện tên ứng dụng của bạn và những gì nó yêu cầu: chạm **Allow**.
4. Trang ghi **Signed in**. Quay lại Tendrive.

## Nên biết

Một ứng dụng mới ở trạng thái *development*, cho phép chủ sở hữu và tối đa 500 người dùng: bạn là người duy nhất.
Không có gì hết hạn; bạn không cần xin chuyển sang production.

## Khắc phục sự cố

| Bạn thấy | Hãy làm |
| --- | --- |
| `Invalid redirect_uri` | Danh sách Redirect URIs phải có chính xác `http://localhost:53682/`, với `http`, `localhost` và dấu gạch chéo cuối. |
| Dropbox từ chối đăng nhập và danh sách Redirect URIs đã đúng | **OAuth 2 → Allow public clients** phải là **Allow** (bước 3). Đổi lại, rồi **Đăng nhập lại**. |
| `invalid_client` hoặc *Invalid client_id* | App key bị dán sai. Sao chép lại từ **Settings**. Nếu bạn cũng đã lưu App secret, có thể chính nó gây lỗi: chạm **Xóa**, rồi chỉ lưu App key. (Ô secret để trống sẽ giữ nguyên secret đã lưu.) |
| Tài khoản chạy được nhưng tải lên hoặc đổi tên lỗi với `missing_scope` | Có một quyền chưa được đánh dấu hoặc chưa được gửi. Đánh dấu danh sách ở bước 2, **Submit**, rồi **Đăng nhập lại**. |
| Tài khoản chỉ hiện một thư mục | Ứng dụng được tạo với quyền *App folder*. Tạo ứng dụng mới với **Full Dropbox**. |
