package main

import (
	"os"
	"path/filepath"

	"opensidervscode/internal/automation"
	"opensidervscode/internal/connectors"
	"opensidervscode/internal/host"
	"opensidervscode/internal/sessionctl"
	"opensidervscode/internal/sysperm"
)

func main() {
	raw := os.Args[1:]
	if len(raw) > 0 && raw[0] == "--permission-helper" {
		sysperm.HelperMain(raw[1:])
		return
	}
	if filepath.Base(os.Args[0]) == "opensider-permission-helper" && (len(raw) == 0 || raw[0] != "permissions") {
		sysperm.HelperMain(raw)
		return
	}
	if len(raw) > 0 && raw[0] == "permissions" {
		os.Exit(sysperm.RunCLI(raw[1:]))
	}
	if len(raw) > 0 && raw[0] == "automation" {
		os.Exit(automation.RunCLI(raw[1:]))
	}
	if len(raw) > 0 && raw[0] == "connectors" {
		os.Exit(connectors.RunCLI(raw[1:]))
	}
	if len(raw) > 0 && raw[0] == "sessions" {
		os.Exit(sessionctl.RunCLI(raw[1:]))
	}
	host.Run()
}
