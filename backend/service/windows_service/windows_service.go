package windows_service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"printer/config"
	"printer/core"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	// ServiceName is the name Windows uses to register the service.
	ServiceName = "WebLabelPrinter"

	// ServiceDisplayName is the name shown in the Services snap-in.
	ServiceDisplayName = "Web Label Printer"

	// ServiceDescription describes the service in the Services snap-in.
	ServiceDescription = "Serves the web label printer HTTP(S) API and UI."

	serviceStateTimeout = 30 * time.Second
	serviceStatePoll    = 250 * time.Millisecond
)

// Run runs the process as a Windows service when the service control manager
// started it, otherwise as a console process. serve must return once ctx is
// cancelled; in service mode ctx is cancelled on the Stop/Shutdown control.
func Run(serve func(ctx context.Context) error) error {
	isService, err := svc.IsWindowsService()
	if err != nil {
		return core.HandleError(fmt.Errorf("detect windows service context: %w", err))
	}

	if !isService {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		return serve(ctx)
	}

	return svc.Run(ServiceName, &handler{serve: serve})
}

var _ svc.Handler = (*handler)(nil)

// handler connects the service control manager to serve.
type handler struct {
	serve func(ctx context.Context) error
}

// Execute implements svc.Handler.
func (h *handler) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	status <- svc.Status{State: svc.StartPending}

	errs := make(chan error, 1)
	go func() {
		errs <- h.serve(ctx)
	}()

	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

	for {
		select {
		case err := <-errs:
			if err != nil {
				core.HandleError(err)
				return true, 1
			}

			return false, 0

		case request := <-requests:
			switch request.Cmd {
			case svc.Interrogate:
				status <- request.CurrentStatus

			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending}
				cancel()

				if err := <-errs; err != nil {
					core.HandleError(err)
					return true, 1
				}

				return false, 0
			}
		}
	}
}

// Install registers the current executable as an auto-start Windows service.
// It does not start the service; call Start for that.
func Install() error {
	exePath, err := os.Executable()
	if err != nil {
		return core.HandleError(fmt.Errorf("locate executable: %w", err))
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return core.HandleError(fmt.Errorf("resolve executable path: %w", err))
	}

	m, err := mgr.Connect()
	if err != nil {
		return core.HandleError(fmt.Errorf("connect to service control manager: %w", err))
	}
	defer m.Disconnect()

	s, err := m.CreateService(
		ServiceName,
		exePath,
		mgr.Config{
			DisplayName:  ServiceDisplayName,
			Description:  ServiceDescription,
			StartType:    mgr.StartAutomatic,
			ErrorControl: mgr.ErrorNormal,
			ServiceType:  windows.SERVICE_WIN32_OWN_PROCESS | windows.SERVICE_INTERACTIVE_PROCESS,
		},
		fmt.Sprintf("--%s", config.ServiceCmdFlag),
	)

	if err != nil {
		if errors.Is(err, windows.ERROR_SERVICE_EXISTS) {
			return core.HandleError(fmt.Errorf("windows service %q is already installed", ServiceName))
		}

		return core.HandleError(fmt.Errorf("install windows service %q: %w", ServiceName, err))
	}

	return s.Close()
}

// Remove stops the service if it is running and deletes it from Windows.
func Remove() error {
	m, s, err := openService()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	defer s.Close()

	status, err := s.Query()
	if err != nil {
		return core.HandleError(fmt.Errorf("query windows service %q: %w", ServiceName, err))
	}

	if status.State != svc.Stopped {
		status, err = s.Control(svc.Stop)
		if err != nil && status.State != svc.Stopped {
			return core.HandleError(fmt.Errorf("stop windows service %q: %w", ServiceName, err))
		}

		if status.State != svc.Stopped {
			if err := waitForState(s, svc.Stopped); err != nil {
				return core.HandleError(err)
			}
		}
	}

	if err := s.Delete(); err != nil {
		return core.HandleError(fmt.Errorf("remove windows service %q: %w", ServiceName, err))
	}

	return nil
}

// Start starts the installed service and waits until it reports running.
// It succeeds if the service is already running.
func Start() error {
	m, s, err := openService()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	defer s.Close()

	status, err := s.Query()
	if err != nil {
		return core.HandleError(fmt.Errorf("query windows service %q: %w", ServiceName, err))
	}
	if status.State == svc.Running {
		return nil
	}

	if err := s.Start(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return core.HandleError(fmt.Errorf("start windows service %q: %w", ServiceName, err))
	}

	return waitForState(s, svc.Running)
}

// Stop stops the service and waits until it reports stopped.
// It succeeds if the service is already stopped.
func Stop() error {
	m, s, err := openService()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	defer s.Close()

	status, err := s.Query()
	if err != nil {
		return core.HandleError(fmt.Errorf("query windows service %q: %w", ServiceName, err))
	}

	if status.State == svc.Stopped {
		return nil
	}

	status, err = s.Control(svc.Stop)
	if err != nil && status.State != svc.Stopped {
		return core.HandleError(fmt.Errorf("stop windows service %q: %w", ServiceName, err))
	}

	if status.State == svc.Stopped {
		return nil
	}

	return waitForState(s, svc.Stopped)
}

func openService() (*mgr.Mgr, *mgr.Service, error) {
	m, err := mgr.Connect()
	if err != nil {
		return nil, nil, core.HandleError(fmt.Errorf("connect to service control manager: %w", err))
	}

	s, err := m.OpenService(ServiceName)
	if err != nil {
		m.Disconnect()

		if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			return nil, nil, core.HandleError(fmt.Errorf("windows service %q is not installed", ServiceName))
		}

		return nil, nil, core.HandleError(fmt.Errorf("open windows service %q: %w", ServiceName, err))
	}

	return m, s, nil
}

func waitForState(s *mgr.Service, want svc.State) error {
	deadline := time.Now().Add(serviceStateTimeout)
	for {
		status, err := s.Query()
		if err != nil {
			return core.HandleError(fmt.Errorf("query windows service %q: %w", ServiceName, err))
		}

		if status.State == want {
			return nil
		}

		if want == svc.Running && status.State == svc.Stopped {
			return core.HandleError(fmt.Errorf("windows service %q failed to start (win32 exit code %d)", ServiceName, status.Win32ExitCode))
		}

		if time.Now().After(deadline) {
			return core.HandleError(fmt.Errorf("timed out waiting for windows service %q to reach state %s", ServiceName, stateName(want)))
		}

		time.Sleep(serviceStatePoll)
	}
}

func stateName(state svc.State) string {
	switch state {
	case svc.Stopped:
		return "stopped"
	case svc.StartPending:
		return "start pending"
	case svc.StopPending:
		return "stop pending"
	case svc.Running:
		return "running"
	case svc.ContinuePending:
		return "continue pending"
	case svc.PausePending:
		return "pause pending"
	case svc.Paused:
		return "paused"
	default:
		return fmt.Sprintf("state %d", state)
	}
}
