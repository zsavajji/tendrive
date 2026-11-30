# OneDrive

Bạn đăng ký ứng dụng trong Microsoft Azure (Microsoft Entra ID) bằng một tài khoản Microsoft. Đăng ký ứng dụng là
miễn phí, nhưng Microsoft đòi bạn có tài khoản Azure trước.

| | |
| --- | --- |
| **Ở đâu** | [portal.azure.com](https://portal.azure.com/), **App registrations** |
| **Thời gian** | khoảng 15 phút, lâu hơn ở lần đầu nếu bạn cần tài khoản Azure |
| **URL chuyển hướng** | `http://localhost:53682/`, nền tảng **Web** |
| **Bạn nhận được** | một Application (client) ID dạng `1a2b3c4d-…` (36 ký tự), và một giá trị bí mật (Value) dài khoảng 40 ký tự |

## 1. Một tài khoản Azure

Mở [portal.azure.com](https://portal.azure.com/) và đăng nhập bằng tài khoản Microsoft của bạn (dùng tài khoản của
OneDrive là đơn giản nhất). Nếu cổng thông tin mở ra, chuyển sang bước 2.

Nếu nó yêu cầu đăng ký, hãy tạo một [tài khoản Azure miễn phí](https://azure.microsoft.com/free/) bằng cùng tài
khoản Microsoft đó. Microsoft xác minh bạn bằng số điện thoại, địa chỉ và thẻ tín dụng; đăng ký ứng dụng là miễn
phí và không bị tính tiền.

## 2. Đăng ký ứng dụng

1. Trong thanh tìm kiếm của cổng thông tin, gõ `App registrations` và mở nó (hoặc mở thẳng
   [App registrations](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade)).
2. Chạm **New registration**.
3. **Name:** `Tendrive`.
4. **Supported account types:** *Accounts in any organizational directory (Any Microsoft Entra ID tenant -
   Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)*. Đây là lựa chọn cho phép OneDrive cá nhân đăng
   nhập; cách diễn đạt có thể hơi khác, nhưng nó là lựa chọn nhắc đến *personal Microsoft accounts* (tài khoản
   Microsoft cá nhân).
5. **Redirect URI:** ở ô đầu tiên chọn **Web**; ở ô thứ hai gõ `http://localhost:53682/`. Hãy gõ chứ đừng dán, để
   không bị kèm theo dấu cách.
6. Chạm **Register**.

Trang **Overview** của ứng dụng mở ra. Sao chép **Application (client) ID**: đó là Client ID. (Không phải *Directory
(tenant) ID* hay *Object ID* ở bên dưới.)

## 3. Tạo một client secret

1. Ở menu bên trái của ứng dụng, mở **Certificates & secrets** (chứng chỉ và bí mật), thẻ **Client secrets**, rồi
   chạm **New client secret**.
2. **Description:** `Tendrive`. **Expires:** thời hạn dài nhất được đưa ra (24 tháng). Chạm **Add**.
3. Dòng mới có một **Value** và một **Secret ID**. Sao chép ngay **Value**: đó là Client secret, và cổng thông tin
   sẽ ẩn nó ngay khi bạn rời trang.

::: warning Value, không phải Secret ID
Hai cái trông giống nhau. Secret ID là cái sai: khi đó đăng nhập sẽ lỗi với `AADSTS7000215`.
:::

## 4. Cho nó quyền truy cập tệp của bạn

1. Ở menu bên trái, mở **API permissions** và chạm **Add a permission**.
2. Chọn **Microsoft Graph**, rồi **Delegated permissions**.
3. Dùng ô tìm kiếm để tìm và đánh dấu từng quyền sau:
   `Files.Read`, `Files.ReadWrite`, `Files.Read.All`, `Files.ReadWrite.All`, `Sites.Read.All`, `offline_access`,
   `User.Read` (đã có sẵn trong ứng dụng mới).
4. Chạm **Add permissions**. Danh sách hiện tất cả với loại *Delegated*.

## 5. Trong Tendrive

1. Vuốt xuống, **Cài đặt → Khóa OAuth → OneDrive**. Dán Client ID và Value của secret, **Lưu**.
2. **Thêm dịch vụ → OneDrive**. File Manager từ chối nguồn có tên bắt đầu bằng "OneDrive", nên Tendrive gợi ý
   `MyOneDrive`. Chạm **Thêm**.
3. Đăng nhập bằng tài khoản Microsoft của bạn. Microsoft liệt kê những gì *Tendrive* yêu cầu, và ứng dụng của bạn
   được đánh dấu *unverified* (chưa xác minh): đó là ứng dụng của chính bạn. Chạm **Accept**.
4. Trang ghi **Signed in**. Quay lại Tendrive.

## Giữ cho nó hoạt động

Secret hết hạn sau khoảng thời gian bạn đã chọn (tối đa 24 tháng). Khi đó, đăng nhập sẽ lỗi với `AADSTS7000222`.
Hãy tạo secret mới (bước 3), lưu vào Tendrive, và chọn **Đăng nhập lại** trên từng tài khoản OneDrive.

## Khắc phục sự cố

| Bạn thấy | Hãy làm |
| --- | --- |
| `AADSTS7000215` (invalid client secret) | Bạn đã sao chép Secret ID, hoặc chỉ một phần của Value. Tạo secret mới và sao chép **Value** của nó. |
| `AADSTS50011` (redirect URI mismatch) | Trong **Authentication**, nền tảng **Web** phải có chính xác `http://localhost:53682/`. |
| `AADSTS700025` (public client) | URL chuyển hướng đã được thêm vào *Mobile and desktop applications*. Hãy xóa nó ở đó và thêm vào **Web**, hoặc xóa secret trong Tendrive và chỉ lưu Client ID. |
| `userAudience` hoặc *not enabled for consumers*, hoặc `AADSTS50020` | Các loại tài khoản được hỗ trợ đang loại trừ tài khoản cá nhân. Đăng ký mới với lựa chọn ở bước 2.4. |
| *Need admin approval* | Tài khoản cơ quan hoặc trường học mà tổ chức chặn ứng dụng chưa xác minh. Nhờ quản trị viên duyệt ứng dụng, hoặc đăng ký nó trong thư mục của tổ chức đó. |
| `AADSTS7000222` (secret hết hạn) | Xem *Giữ cho nó hoạt động* ở trên. |
