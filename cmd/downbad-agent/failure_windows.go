package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

// Never persist the error itself. Even a path or a transport error may contain
// user data. These fixed summaries are also safe for the on-screen dialog.
func failureSummary(err error) string {
	for _, summary := range []error{installClean, installPartial, installUnknown} {
		if err == summary {
			return summary.Error()
		}
	}
	for _, pair := range [][2]string{
		{"approval timed out", "Approval timed out. Check Infrastructure before requesting a new link."},
		{"request expired", "Request expired. Check Infrastructure for an unclaimed machine."},
		{"request denied", "Approval declined. No install was started."},
		{"polling interrupted", "Polling interrupted. Inspect Infrastructure before retrying."},
		{"registration refused", "Registration refused. Inspect the existing server and workspace limit."},
		{"install reply missing", "Ticket not received. Confirm the machine and workspace in Infrastructure. Recover only an expired unclaimed machine."},
		{"service installation", "Service installation or rollback needs attention. Check pninefive Agent in Windows Services and review Infrastructure."},
		{"installed, first report", "First report or service confirmation missing. Check the service and Infrastructure."},
		{"existing installation", "Check the existing installation before retrying. Do not replace it."},
	} {
		if strings.HasPrefix(err.Error(), pair[0]) {
			return pair[1]
		}
	}
	return "Setup incomplete. Check Administrator access, network and Infrastructure before retrying."
}

func notifySetupFailure(err error, interactive bool) {
	message := failureSummary(err)
	if f, e := os.CreateTemp("", "downbad-setup-*.txt"); e == nil {
		_, werr := f.WriteString(time.Now().UTC().Format(time.RFC3339) + " " + message + "\r\n")
		if f.Close() == nil && werr == nil {
			message += "\n\nDiagnostic saved in %TEMP% as " + filepath.Base(f.Name())
		}
	}
	if !interactive {
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		title, _ := windows.UTF16PtrFromString("pninefive · Setup stopped")
		text, _ := windows.UTF16PtrFromString(message)
		windows.MessageBox(0, text, title, windows.MB_ICONERROR|windows.MB_SETFOREGROUND|windows.MB_TOPMOST)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
	}
}
