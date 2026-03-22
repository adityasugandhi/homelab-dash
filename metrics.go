package main

import (
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

// SystemMetrics holds all the system info we collect.
// Each field has a json tag controlling the key name in the API response.
type SystemMetrics struct {
	Hostname    string  `json:"hostname"`
	Uptime      uint64  `json:"uptime_seconds"`
	CPUPercent  float64 `json:"cpu_percent"`
	MemTotal    uint64  `json:"mem_total_mb"`
	MemUsed     uint64  `json:"mem_used_mb"`
	MemPercent  float64 `json:"mem_percent"`
	DiskTotal   uint64  `json:"disk_total_gb"`
	DiskUsed    uint64  `json:"disk_used_gb"`
	DiskPercent float64 `json:"disk_percent"`
}

// collectMetrics gathers CPU, memory, disk, and host info.
// It returns a pointer to SystemMetrics and an error.
func collectMetrics() (*SystemMetrics, error) {
	// --- Host info ---
	hostInfo, err := host.Info()
	if err != nil {
		return nil, err
	}

	// --- CPU usage ---
	// cpu.Percent(interval, percpu) — interval=1s means it samples for 1 second
	// percpu=false means give us the combined average, not per-core
	cpuPercents, err := cpu.Percent(1*time.Second, false)
	if err != nil {
		return nil, err
	}

	// --- Memory ---
	memInfo, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	diskInfo, err := disk.Usage("/")
	if err != nil {
		return nil, err
	}

	metrics := &SystemMetrics{
		Hostname:    hostInfo.Hostname,
		Uptime:      hostInfo.Uptime,
		CPUPercent:  cpuPercents[0],
		MemTotal:    memInfo.Total / 1024 / 1024,
		MemUsed:     memInfo.Used / 1024 / 1024,
		MemPercent:  memInfo.UsedPercent,
		DiskTotal:   diskInfo.Total / 1024 / 1024 / 1024,
		DiskUsed:    diskInfo.Used / 1024 / 1024 / 1024,
		DiskPercent: diskInfo.UsedPercent,
	}

	return metrics, nil
}
