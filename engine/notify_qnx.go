//go:build qnx

package main

/*
#cgo LDFLAGS: -lbps
#cgo CFLAGS: -Wno-deprecated-declarations
#include <stdlib.h>
#include <string.h>
#include <bps/bps.h>
#include <bps/notification.h>

// Posts the Hub item id (title non-NULL; tapping it invokes the app with payload) or deletes it (title NULL).
// BPS is per thread: the caller keeps its thread locked. -1 when BPS does not start, else BPS_SUCCESS or
// BPS_FAILURE with errno.
static int td_hub(const char *id, const char *title, const char *body, const char *payload) {
	notification_message_t *m = NULL;
	int rc;
	if (bps_initialize() != BPS_SUCCESS)
		return -1;
	if (notification_message_create(&m) != BPS_SUCCESS) {
		bps_shutdown();
		return -1;
	}
	notification_message_set_item_id(m, id);
	if (title) {
		notification_message_set_title(m, title);
		notification_message_set_subtitle(m, body);
		notification_message_set_invocation_target(m, "com.zsavajji.tendrive.app");
		notification_message_set_invocation_action(m, "com.zsavajji.tendrive.CONFLICTS");
		notification_message_set_invocation_type(m, "text/plain");
		notification_message_set_invocation_payload(m, payload, strlen(payload));
		rc = notification_notify(m);
	} else {
		rc = notification_delete(m);
	}
	notification_message_destroy(&m);
	bps_shutdown();
	return rc;
}
*/
import "C"

import (
	"runtime"
	"unsafe"

	"github.com/rclone/rclone/fs"
)

// hubNotify posts a Hub item whose tap opens the app with payload; the same id replaces the item.
func hubNotify(id, title, body, payload string) {
	hub(id, &title, body, payload)
}

// hubDelete removes the Hub item, if it is there.
func hubDelete(id string) {
	hub(id, nil, "", "")
}

func hub(id string, title *string, body, payload string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cid := C.CString(id)
	defer C.free(unsafe.Pointer(cid))
	var ct, cb, cp *C.char
	if title != nil {
		ct, cb, cp = C.CString(*title), C.CString(body), C.CString(payload)
		defer C.free(unsafe.Pointer(ct))
		defer C.free(unsafe.Pointer(cb))
		defer C.free(unsafe.Pointer(cp))
	}
	if rc, errno := C.td_hub(cid, ct, cb, cp); rc != C.BPS_SUCCESS {
		fs.Errorf(nil, "hub notification %q: %v", id, errno)
	}
}
