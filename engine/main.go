// tendrived: rclone trimmed to the Google Drive backend and the WebDAV server.
package main

import (
	_ "github.com/rclone/rclone/backend/combine" // "My Drive" and "Shared with me" as two folders
	_ "github.com/rclone/rclone/backend/drive"
	_ "github.com/rclone/rclone/backend/local"
	"github.com/rclone/rclone/cmd"
	_ "github.com/rclone/rclone/cmd/config"
	_ "github.com/rclone/rclone/cmd/serve/webdav"
)

func main() {
	cmd.Main()
}
