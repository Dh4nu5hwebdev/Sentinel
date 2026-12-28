package main

import (
	f "fmt"
	os "os"
	r "runtime"
)

type SystemInfo struct {
	OperatingSystem  string
	Architecture     string
	LogicalCPUs      int
	ProcessID        int
	WorkingDirectory string
	Hostname         string
}

func printSystemInfo() {
	sysInfo := SystemInfo{
		OperatingSystem: r.GOOS,
		Architecture:    r.GOARCH,
		LogicalCPUs:     r.NumCPU(),
		ProcessID:       os.Getpid(),
	}
	WorkingDir, directoryErr := os.Getwd()
	HostName, hostErr := os.Hostname()
	f.Println("Project Sentinel Initialized!!")
	f.Println("Sentinel V0.1")
	f.Println("System Reconnaissance Utility...")
	// OperatingSystem := r.GOOS
	// Architecture:= r.GOARCH
	// CPUCores := r.NumCPU()
	// ProcID := os.Getpid()
	f.Println("\n [+] Fetching System Info...")
	f.Println()
	f.Println("Operating System: ", sysInfo.OperatingSystem)
	f.Println("Architecture: ", sysInfo.Architecture)
	f.Println("CPU Cores: ", sysInfo.LogicalCPUs)
	f.Println("Process ID: ", sysInfo.ProcessID)
	if directoryErr != nil {
		f.Println("[-] Failed to retrieve current working directory:", directoryErr)
	} else {
		sysInfo.WorkingDirectory = WorkingDir
		f.Println("Current Working Directory: ", sysInfo.WorkingDirectory)
	}
	if hostErr != nil {
		f.Println("[-] Failed to retrieve hostname:", hostErr)
	} else {
		sysInfo.Hostname = HostName
		f.Println("Hostname:", sysInfo.Hostname)
	}

}
