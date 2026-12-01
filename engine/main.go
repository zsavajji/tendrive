// tendrived: rclone trimmed to the backends below and the WebDAV server, run as Tendrive's headless
// service (docs/protocol.md), or as plain rclone with "tendrived rclone ARGS...".
package main

import (
	"os"

	_ "github.com/rclone/rclone/backend/box"
	_ "github.com/rclone/rclone/backend/combine" // "My Drive" and "Shared with me" as two folders
	_ "github.com/rclone/rclone/backend/drive"
	_ "github.com/rclone/rclone/backend/dropbox"
	_ "github.com/rclone/rclone/backend/ftp"
	_ "github.com/rclone/rclone/backend/local"
	_ "github.com/rclone/rclone/backend/mega"
	_ "github.com/rclone/rclone/backend/onedrive"
	_ "github.com/rclone/rclone/backend/s3"
	_ "github.com/rclone/rclone/backend/sftp" // needs engine/patches/sftp
	_ "github.com/rclone/rclone/backend/smb"
	_ "github.com/rclone/rclone/backend/webdav"
	_ "github.com/rclone/rclone/backend/yandex"
	"github.com/rclone/rclone/cmd"
	_ "github.com/rclone/rclone/cmd/config"
	_ "github.com/rclone/rclone/cmd/serve/webdav"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "rclone" {
		os.Args = append(os.Args[:1], os.Args[2:]...)
		rcloneVault(os.Args[1:]) // the key of the engine's config, if the config has one
		cmd.Main()
		return
	}
	service(os.Args[1:])
}
