package cert_service

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"printer/core"
)

func AddStore() error {
	// openssl 1.1.1
	// openssl req -x509 -newkey rsa:4096 -keyout localhost.key -out localhost.crt -sha256 -days 36500 -nodes -subj "/C=cn/ST=zj/O=jx/OU=hy/CN=localhost" -addext "subjectAltName = DNS:localhost"
	// certutil -addstore root localhost.crt

	var crtFile = filepath.Join(core.GetAppPath(), "ssl", "localhost.crt")
	output, err := exec.Command("certutil", "-addstore", "root", crtFile).CombinedOutput()
	if err != nil {
		return core.HandleError(fmt.Errorf("run certutil failed, %w, output: %s", err, strings.TrimSpace(string(output))))
	}

	// err := win_process.StartProcessAsCurrentUser("certutil", fmt.Sprintf("-addstore root %s", crtFile), core.GetAppPath())
	// if err != nil {
	// 	return core.HandleError(fmt.Errorf("run certutil failed, %w", err))
	// }

	return nil
}
