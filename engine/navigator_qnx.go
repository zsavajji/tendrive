//go:build qnx

package main

/*
#cgo LDFLAGS: -lbps
#cgo CFLAGS: -Wno-deprecated-declarations
#include <stdio.h>
#include <errno.h>
#include <bps/bps.h>
#include <bps/navigator.h>
#include <bps/netstatus.h>

// 1 when the navigator asks the app to exit; 2 for a network status event, net holding
// "default interface|first default gateway" ("" with no network); 3 for an invoke (the boot timer every
// 6 minutes, or the UI's START); 0 for any other event; -1 on error.
static int td_next_event(char *net, int netlen) {
	bps_event_t *ev = NULL;
	netstatus_info_t *info;
	const char *ifc, *gw;
	// A signal interrupts the wait (Go preempts busy threads with SIGURG, so under load often): wait again.
	int rc;
	while ((rc = bps_get_event(&ev, -1)) != BPS_SUCCESS && errno == EINTR)
		;
	if (rc != BPS_SUCCESS)
		return -1;
	if (ev && bps_event_get_domain(ev) == netstatus_get_domain()) {
		// The event owns info: no free.
		if (bps_event_get_code(ev) != NETSTATUS_INFO || !(info = netstatus_event_get_info(ev)))
			return 0;
		net[0] = 0;
		if (netstatus_info_get_availability(info)) {
			ifc = netstatus_info_get_default_interface(info);
			gw = netstatus_info_get_num_default_gateways(info) > 0 ?
				netstatus_info_get_default_gateway(info, 0) : NULL;
			snprintf(net, netlen, "%s|%s", ifc ? ifc : "", gw ? gw : "");
		}
		return 2;
	}
	if (ev && bps_event_get_domain(ev) == navigator_get_domain()) {
		if (bps_event_get_code(ev) == NAVIGATOR_EXIT)
			return 1;
		if (bps_event_get_code(ev) == NAVIGATOR_INVOKE_TARGET)
			return 3;
	}
	return 0;
}
*/
import "C"

import (
	"os"
	"runtime"
	"syscall"

	"github.com/rclone/rclone/fs"
)

// connectNavigator tells the navigator the engine is up: it slays a headless app that hasn't
// connected within 6 s of launch (base-bb10, docs/09-headless-service.md). NAVIGATOR_EXIT, sent
// before a reinstall with 3 s to go, becomes a SIGTERM on stop. Each network status event goes to
// netChanged as "interface|gateway" ("" with no network) and each invoke as "invoke", on the BPS
// thread: it must not block.
// Started from a shell there's no navigator, and the engine runs on without it.
func connectNavigator(stop chan<- os.Signal, netChanged func(key string)) {
	go func() {
		// BPS is per thread: the init, the requests and every bps_get_event on this one.
		runtime.LockOSThread()
		if C.bps_initialize() != C.BPS_SUCCESS || C.navigator_request_events(0) != C.BPS_SUCCESS {
			fs.Logf(nil, "not connected to the navigator")
			return
		}
		if C.netstatus_request_events(0) != C.BPS_SUCCESS {
			fs.Logf(nil, "no network status events")
		}
		for {
			var net [128]C.char
			r, errno := C.td_next_event(&net[0], C.int(len(net)))
			switch r {
			case 1:
				stop <- syscall.SIGTERM
				return
			case 2:
				netChanged(C.GoString(&net[0]))
			case 3: // an account that failed for another reason than the network gets its next try here
				netChanged("invoke")
			case -1:
				fs.Errorf(nil, "bps_get_event failed: %v; no more navigator events", errno)
				return
			}
		}
	}()
}
