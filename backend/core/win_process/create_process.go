package win_process

import (
	"fmt"
	"printer/core"
	"syscall"
)

func CreateProcess(cmdLine string) error {
	// Convert the command line to a null-terminated string
	cmdLinePtr, err := syscall.UTF16PtrFromString(cmdLine)
	if err != nil {
		return core.HandleError(fmt.Errorf("Error converting command line: %w", err))
	}

	var si syscall.StartupInfo
	var pi syscall.ProcessInformation

	err = syscall.CreateProcess(
		nil,        // Module name (use command line)
		cmdLinePtr, // Command line
		nil,        // Process attributes
		nil,        // Thread attributes
		false,      // Inherit handles
		0,          // Creation flags (0 means no special flags)
		nil,        // Environment block (use parent's environment)
		nil,        // Current directory (use parent's starting directory)
		&si,        // Pointer to STARTUPINFO structure
		&pi,        // Pointer to PROCESS_INFORMATION structure
	)

	if err != nil {
		return core.HandleError(fmt.Errorf("CreateProcess failed: %w", err))
	}

	// Wait until the child process exits.
	syscall.WaitForSingleObject(pi.Process, syscall.INFINITE)

	var exitCode uint32
	syscall.GetExitCodeProcess(pi.Process, &exitCode)

	if exitCode != 0 {
		return core.HandleError(fmt.Errorf("%s Exit Code: (%d).\n", cmdLine, exitCode))
	}

	syscall.CloseHandle(pi.Process)
	syscall.CloseHandle(pi.Thread)

	return nil
}
