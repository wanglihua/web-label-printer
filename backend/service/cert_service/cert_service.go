package cert_service

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"printer/core"
	"strings"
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
	return nil
}
