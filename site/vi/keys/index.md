# Khóa của riêng bạn

Google Drive, OneDrive, Dropbox, Box và Yandex Disk đăng nhập bằng OAuth: bạn cho phép truy cập trong trình duyệt,
rồi dịch vụ trao một mã thông báo (token) cho ứng dụng đã yêu cầu. Mỗi dịch vụ muốn biết ứng dụng nào đang hỏi, nên
ứng dụng cần có một bản đăng ký, gồm một **Client ID** và, với phần lớn dịch vụ, một **Client secret**.

Client ID luôn cần có. Secret thì không cần với Dropbox và Yandex Disk: Tendrive đăng nhập vào hai dịch vụ này bằng
PKCE, một mã dùng một lần được tạo cho mỗi lần đăng nhập và không cần secret. Hãy để trống **Client secret** cho hai
dịch vụ đó. Google Drive, OneDrive và Box vẫn cần nó.

Tendrive không đi kèm bản đăng ký dùng chung: một khóa nhúng sẵn trong ứng dụng có thể bị lấy ra và lạm dụng, khi đó
dịch vụ sẽ chặn nó với mọi người. Vì vậy bạn tự tạo khóa của mình, một lần cho mỗi dịch vụ. Nó miễn phí, chỉ của
riêng bạn, và việc người khác dùng không thể làm nó chậm đi hay bị chặn.

MEGA, WebDAV, FTP, SFTP, SMB và S3 không cần khóa: chúng đăng nhập bằng tên người dùng và mật khẩu riêng, hoặc tệp khóa.

## Trước khi bắt đầu

- **Thời gian:** 5 đến 15 phút cho mỗi dịch vụ, chỉ một lần.
- **Tài khoản** bạn sẽ dùng với Tendrive (tài khoản Google, Microsoft, Dropbox, Box hoặc Yandex của bạn).
- **Một trình duyệt.** Máy tính là thoải mái nhất, nhưng trình duyệt trên điện thoại cũng được.
- **Một chỗ để giữ các giá trị** cho đến khi chúng nằm trong Tendrive: một số trang quản trị chỉ hiện secret một lần.

## Các bước, cho mọi dịch vụ

1. **Đăng ký ứng dụng** tại dịch vụ, theo trang của nó:
   [Google Drive](./drive) · [OneDrive](./onedrive) · [Dropbox](./dropbox) · [Box](./box) · [Yandex Disk](./yandex).
2. **Đăng ký URL chuyển hướng** mà trang đó đưa ra. Tendrive hiện cùng URL này ở trang của dịch vụ, trong
   **Cài đặt → Khóa OAuth**. Nó phải khớp chính xác: `http`, không phải `https`; `localhost` hoặc `127.0.0.1` đúng
   như đã cho; cổng `53682`; dấu gạch chéo ở cuối.
3. **Đưa khóa vào Tendrive.** Vuốt xuống từ đầu màn hình, mở **Cài đặt → Khóa OAuth** và chạm vào dịch vụ. Dán
   Client ID, và Client secret nếu dịch vụ cần, rồi chạm **Lưu**. Dòng ở trên cùng giờ ghi **Khóa của bạn**.
4. **Thêm tài khoản.** Ở màn hình chính chọn **Thêm dịch vụ**, rồi chọn dịch vụ. Biểu mẫu ghi
   **Dùng khóa của chính bạn**. Chạm **Thêm**. Trình duyệt mở trang đăng nhập của dịch vụ: đăng nhập và cho phép
   truy cập. Khi trang ghi **Signed in**, quay lại Tendrive. Tài khoản xuất hiện trong danh sách và trong
   File Manager.

Nếu bạn thêm một dịch vụ chưa có khóa, biểu mẫu tự hỏi Client ID và Client secret: điền vào (secret
chỉ khi dịch vụ cần) rồi chạm **Thêm**. Tendrive giữ chúng làm khóa của dịch vụ, như thể bạn đã lưu chúng trong
**Cài đặt → Khóa OAuth**.

## Đưa khóa vào điện thoại

Client ID dài từ 15 đến 80 ký tự; không ai muốn gõ nó. Chọn một cách:

- **Làm hết trên điện thoại.** Mở trang quản trị trong trình duyệt điện thoại, nhấn giữ vào giá trị, chọn
  **Sao chép**, chuyển sang Tendrive, nhấn giữ trong ô và chọn **Dán**.
- **Từ máy tính.** Gửi cho chính mình các giá trị (một e-mail, một ghi chú có đồng bộ, một tin nhắn) rồi sao chép
  từ đó trên điện thoại. Sau đó xóa tin nhắn ấy: secret là một mật khẩu.

## Đổi hoặc gỡ khóa

Khóa trong **Cài đặt → Khóa OAuth** là khóa mà mọi tài khoản mới của dịch vụ đó dùng. Lưu khóa mới ở đó, rồi mở
từng tài khoản đang dùng nó và chọn **Đăng nhập lại**: tài khoản sẽ chuyển sang khóa mới. **Xóa** sẽ gỡ khóa; các
tài khoản vẫn hoạt động, nhưng lần **Đăng nhập lại** tiếp theo cần có khóa.

## Khóa chỉ cho một tài khoản

Một tài khoản cũng có thể có khóa riêng, ví dụ tài khoản Google thứ hai (mỗi tài khoản Google cần ứng dụng
riêng). Khi thêm tài khoản, bật **Dùng khóa khác cho tài khoản này** rồi điền **Client ID chỉ cho tài khoản này** và
**Client secret chỉ cho tài khoản này**; với
tài khoản đã có, dùng **Sửa**, rồi **Đăng nhập lại**. **Chi tiết** của nó ghi **Khóa riêng của tài khoản này**.
Xóa trống Client ID đó để quay lại khóa trong Cài đặt.

## Khi đăng nhập thất bại

Tendrive hiện **Đăng nhập thất bại** kèm một gợi ý và thông báo của chính dịch vụ. Trang của mỗi dịch vụ có danh
sách riêng; các nguyên nhân thường gặp nhất là:

| Thông báo có nhắc đến | Ý nghĩa |
| --- | --- |
| `redirect_uri_mismatch`, `AADSTS50011`, `invalid redirect_uri` | URL chuyển hướng đã đăng ký ở dịch vụ khác với URL Tendrive hiện. Kiểm tra `http`, tên máy chủ, cổng và dấu gạch chéo cuối. |
| `invalid_client`, `unauthorized_client` | Client ID hoặc secret bị sai, hoặc thuộc về dịch vụ khác. Dán lại cả hai. |
| `access_denied` | Quyền truy cập bị từ chối trong trình duyệt. Đăng nhập lại và cho phép. |
| `code has expired` | Việc đăng nhập mất quá lâu. Làm lại từ đầu và hoàn tất trong vài phút. |
