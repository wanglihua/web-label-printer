package cert_service

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"printer/core"

	"golang.org/x/sys/windows"
)

func AddStore() error {
	// openssl 1.1.1
	// openssl req -x509 -newkey rsa:4096 -keyout localhost.key -out localhost.crt -sha256 -days 36500 -nodes -subj "/C=cn/ST=zj/O=jx/OU=hy/CN=localhost" -addext "subjectAltName = DNS:localhost"
	// certutil -addstore root localhost.crt

	var crtFile = filepath.Join(core.GetAppPath(), "ssl", "localhost.crt")
	var cmd = exec.Command("certutil", "-addstore", "root", crtFile)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NO_WINDOW,
		HideWindow:    true,
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return core.HandleError(fmt.Errorf("run certutil failed, %w, output: %s", err, strings.TrimSpace(string(output))))
	}

	/*
	 // this would not show the command line window also

	 import "github.com/goforj/execx"

	 out, _ := execx.Command("your_command", "args").HideWindow(true).Output()
	 */

	// this would show the command line window
	// err := win_process.CreateProcess(fmt.Sprintf("certutil -addstore root %s", crtFile))
	// if err != nil {
	// 	return core.HandleError(fmt.Errorf("run certutil failed, %w", err))
	// }

	return nil
}

func DelStore() error {
	// openssl 1.1.1
	// openssl req -x509 -newkey rsa:4096 -keyout localhost.key -out localhost.crt -sha256 -days 36500 -nodes -subj "/C=cn/ST=zj/O=jx/OU=hy/CN=localhost" -addext "subjectAltName = DNS:localhost"
	// certutil -delstore root /C=cn/ST=zj/O=jx/OU=hy/CN=localhost

	var cmd = exec.Command("certutil", "-delstore", "root", "localhost")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NO_WINDOW,
		HideWindow:    true,
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return core.HandleError(fmt.Errorf("run certutil failed, %w, output: %s", err, strings.TrimSpace(string(output))))
	}

	return nil
}
