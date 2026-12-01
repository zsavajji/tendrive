# Tendrive

Tendrive đưa kho lưu trữ đám mây của bạn vào **File Manager** của BlackBerry 10, ngay cạnh bộ nhớ của điện thoại:
Google Drive, OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP, SMB và S3. Mỗi tài khoản là một thư mục mà
bạn mở như mọi thư mục khác. Thư mục được liệt kê khi bạn mở nó và tệp được tải về khi bạn chạm vào; những gì bạn
sao chép vào, đổi tên hoặc xóa sẽ được gửi ngược lại dịch vụ. Không có gì được sao lưu đồng bộ vào điện thoại, và
mọi ứng dụng mở tệp qua File Manager đều dùng được đám mây của bạn.

::: warning Điện thoại đã root
Tendrive cần một điện thoại BlackBerry 10.3.3 **đã root**: thêm một nguồn vào File Manager sẽ ghi các thiết lập hệ
thống mà chỉ root mới ghi được. Đây là một dự án độc lập, không liên kết với Google, Microsoft, Dropbox, Box,
Yandex, MEGA hay BlackBerry. Hãy tự chịu rủi ro khi dùng.
:::

## Tendrive làm được gì

**Tài khoản**
- Google Drive (My Drive và Shared with me), OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP
  (mật khẩu hoặc khóa riêng), SMB (thư mục chia sẻ Windows) và dịch vụ lưu trữ tương thích S3.
- Đăng nhập qua trình duyệt bạn chọn trên điện thoại; trang của Tendrive cho biết khi nào quay lại.
- Đổi tên tài khoản, đổi thông tin đăng nhập, sắp xếp lại danh sách, bật và tắt tài khoản.
- Chi tiết tài khoản: kết nối, dung lượng đã dùng và còn trống, khóa của máy chủ SFTP, bộ nhớ đệm của File Manager.

**Trong File Manager**
- Mỗi tài khoản là một nguồn, theo yêu cầu: không đồng bộ, không có bản sao trên điện thoại.
- Giải phóng bộ nhớ đệm của File Manager, cho một tài khoản hoặc tất cả.
- Chia sẻ tệp vào một tài khoản từ bất kỳ ứng dụng nào; việc tải lên vẫn tiếp tục sau khi bạn đóng Tendrive.
- Giới hạn số lượt truyền song song (mặc định 2) giúp giữ bộ nhớ trong tầm kiểm soát.

**Bảo mật**
- Tệp chứa các tài khoản của bạn luôn được mã hóa.
- Cụm mật khẩu tùy chọn, không bao giờ được lưu: khi có nó, không thể đọc được gì từ bộ nhớ của điện thoại.
- Khóa đăng nhập riêng của bạn cho từng dịch vụ, được giữ trong tệp mã hóa đó. Xem
  [Thiết lập dịch vụ](./keys/).
- Khóa của máy chủ SFTP được ghim ở lần kết nối đầu tiên.

**Trên BlackBerry 10**
- Engine khởi động cùng điện thoại, và các nguồn của bạn tự trở lại sau khi khởi động lại.
- Cài đặt nằm trong menu vuốt xuống.
- Tiếng Anh, Đức, Pháp, Hindi, Indonesia, Ý, Ba Lan, Nga, Ukraina và Việt.

## Cách hoạt động

Tendrive gồm hai chương trình trong một gói:

- **Engine** (`tendrived`) chạy nền, kể cả khi ứng dụng đã đóng. Nó nói chuyện với các dịch vụ của bạn bằng
  [rclone](https://rclone.org) và tự phục vụ từng tài khoản cho điện thoại, ở một địa chỉ mà chỉ điện thoại mới
  truy cập được.
- **Ứng dụng** là nơi bạn thêm và quản lý tài khoản. Nó đăng ký từng tài khoản với dịch vụ thư mục mạng riêng của
  File Manager, và đó là cách File Manager hiển thị tài khoản.

### Được xây dựng trên

- **[rclone](https://rclone.org)** ([mã nguồn](https://github.com/rclone/rclone), giấy phép MIT) là nền tảng của
  engine: mọi dịch vụ Tendrive hỗ trợ, các lần đăng nhập và các thư mục mạng mà nó phục vụ đều đến từ rclone, kèm
  vài thay đổi cho BlackBerry 10 và cho File Manager.
- **[bb-fme](https://github.com/JBraddockm/bb-fme)** là dự án đầu tiên ghi lại cách thêm một thư mục làm nguồn vào
  File Manager của BlackBerry 10. Tendrive đăng ký các tài khoản của mình theo cùng cách đó.

## Bạn cần gì

- Một điện thoại BlackBerry 10.3.3 đã root.
- Bản vá bộ nhớ cho các dịch vụ chạy nền (addon *headless-mem*), nâng giới hạn của chúng từ 30 MB lên 128 MB.
  Tendrive đề nghị cài nó từ trang **Giới thiệu**.
- Một trình duyệt hiện đại trên điện thoại để đăng nhập: Google từ chối trình duyệt tích hợp sẵn.
- Với Google Drive, OneDrive, Dropbox, Box và Yandex Disk, khóa đăng nhập riêng của bạn cho từng dịch vụ:
  [Thiết lập dịch vụ](./keys/) hướng dẫn cách lấy từng bước một.

## Bắt đầu

1. Cài Tendrive và mở nó. Nếu trang **Giới thiệu** đề nghị cài bản vá bộ nhớ, hãy cài.
2. Với dịch vụ đăng nhập bằng OAuth (Google Drive, OneDrive, Dropbox, Box, Yandex Disk), hãy tạo khóa của bạn trước:
   làm theo trang của dịch vụ đó trong [Thiết lập dịch vụ](./keys/).
3. Chọn **Thêm dịch vụ**, chọn dịch vụ và đăng nhập.
4. Mở File Manager: tài khoản nằm đó, cạnh bộ nhớ của điện thoại.

File Manager có những quy tắc riêng mà Tendrive xử lý giúp bạn. Tên của một nguồn không được bắt đầu bằng OneDrive,
Dropbox hoặc Box, nên Tendrive gợi ý những tên như `MyOneDrive`. File Manager tự sắp xếp các nguồn. Và nó chỉ đọc
danh sách nguồn khi dịch vụ mạng của nó khởi động, nên Tendrive đề nghị khởi động lại dịch vụ đó sau khi bạn thêm
hoặc đổi tên một tài khoản.
