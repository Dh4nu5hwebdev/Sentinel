package main

import (
	f "fmt"
	"os/exec"
)

func windowsInfo() {
	f.Println("[+] Fetching Windows System Info...")
	command := exec.Command(
		"Powershell.exe",
		"-NoProfile",
		"-Command",
		"Get-CimInstance Win32_OperatingSystem | Select-Object Caption, Version, BuildNumber, OSArchitecture  | Format-Table -AutoSize",
	)
	output, commandErr := command.Output()
	if commandErr != nil {
		f.Println("[-] Failed to execute the command: ", commandErr)
	} else {
		f.Println("[+] Windows System Info:")
		f.Println()
		f.Println(string(output))
		f.Println("[+] Windows System Info Successfully Retrieved.")
	}
}
