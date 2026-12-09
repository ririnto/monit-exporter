package exporter

import (
	"strconv"
	"strings"

	"github.com/ririnto/monit-exporter/internal/monit"
)

var serviceLabels = []string{"service_name", "service_type", "service_monitor_status"}
var (
	up                  = gauge("exporter_up", "Indicates whether the Monit endpoint is reachable (1) or not (0).")
	status              = gauge("exporter_service_check", "Indicates the status field from Monit.", serviceLabels...)
	processPID          = gauge("service_process_pid", "Process ID reported by Monit.", "service_name")
	processCPU          = gauge("service_cpu_perc", "CPU usage percentage for a Monit process check.", "check_name", "type")
	processMemory       = gauge("service_mem_bytes", "Memory usage in bytes for a Monit process check.", "check_name", "type")
	processWriteRate    = gauge("service_write_bytes_per_second", "Disk write rate in bytes per second for a Monit process check.", "check_name")
	processWriteBytes   = gauge("service_write_cumulative_bytes", "Cumulative disk bytes written as reported by Monit for a process check.", "check_name")
	blockUsage          = gauge("service_block_usage_bytes", "Block usage for filesystem-based services.", serviceLabels...)
	blockTotal          = gauge("service_block_total_bytes", "Block total capacity for filesystem-based services.", serviceLabels...)
	blockPercent        = gauge("service_block_usage_percent", "Block usage percentage for filesystem-based services.", serviceLabels...)
	inodeUsage          = gauge("service_inode_usage", "Inode usage for filesystem-based services.", serviceLabels...)
	inodeTotal          = gauge("service_inode_total", "Total number of inodes for filesystem-based services.", serviceLabels...)
	inodePercent        = gauge("service_inode_usage_percent", "Inode usage percentage for filesystem-based services.", serviceLabels...)
	portResponseTime    = gauge("service_port_response_seconds", "Response time in seconds for port-based checks.", serviceLabels...)
	systemLoadAvg01     = gauge("service_system_loadavg_01", "1-minute load average for system-based services.", serviceLabels...)
	systemLoadAvg05     = gauge("service_system_loadavg_05", "5-minute load average for system-based services.", serviceLabels...)
	systemLoadAvg15     = gauge("service_system_loadavg_15", "15-minute load average for system-based services.", serviceLabels...)
	systemCPUUser       = gauge("service_system_cpu_user_percent", "CPU usage in user space (percent).", serviceLabels...)
	systemCPUSystem     = gauge("service_system_cpu_system_percent", "CPU usage in kernel space (percent).", serviceLabels...)
	systemCPUWait       = gauge("service_system_cpu_wait_percent", "CPU usage waiting for I/O (percent).", serviceLabels...)
	systemMemPercent    = gauge("service_system_memory_usage_percent", "Memory usage percentage for system-based services.", serviceLabels...)
	systemMemKilobytes  = gauge("service_system_memory_usage_kilobytes", "Memory usage in kilobytes for system-based services.", serviceLabels...)
	systemSwapPercent   = gauge("service_system_swap_usage_percent", "Swap usage percentage for system-based services.", serviceLabels...)
	systemSwapKilobytes = gauge("service_system_swap_usage_kilobytes", "Swap usage in kilobytes for system-based services.", serviceLabels...)
)

func (ch samples) legacy(s *monit.Service) {
	labels := []string{s.Name, s.Type.String(), strconv.Itoa(s.Monitor)}
	ch.set(status, float64(s.Status), labels...)
	if s.Type == monit.Process {
		if pid, err := strconv.ParseInt(strings.TrimSpace(s.PID), 10, 32); err == nil && pid > 0 {
			ch.set(processPID, float64(pid), s.Name)
		}
		ch.number(processCPU, s.CPUPercent, s.Name, "percentage")
		ch.number(processCPU, s.CPUPercentTotal, s.Name, "percentage_total")
		ch.scaled(processMemory, s.MemoryKilobytes, 1024, s.Name, "process")
		ch.scaled(processMemory, s.MemoryKilobytesTotal, 1024, s.Name, "process_and_children")
		ch.number(processWriteRate, s.Write.Bytes.Rate, s.Name)
		ch.number(processWriteBytes, s.Write.Bytes.Total, s.Name)
	}
	if b := s.Block; b != nil {
		ch.set(blockUsage, zeroIfMissing(b.Usage), labels...)
		ch.set(blockTotal, zeroIfMissing(b.Total), labels...)
		ch.set(blockPercent, b.Percent, labels...)
	}
	if n := s.Inode; n != nil {
		ch.set(inodeUsage, float64(n.Usage), labels...)
		ch.set(inodeTotal, float64(n.Total), labels...)
		ch.set(inodePercent, n.Percent, labels...)
	}
	if len(s.Ports) > 0 {
		ch.set(portResponseTime, zeroIfMissing(s.Ports[len(s.Ports)-1].Response), labels...)
	}
	if sys := s.System; sys != nil {
		ch.set(systemLoadAvg01, sys.Avg01, labels...)
		ch.set(systemLoadAvg05, sys.Avg05, labels...)
		ch.set(systemLoadAvg15, sys.Avg15, labels...)
		ch.set(systemCPUUser, zeroIfMissing(sys.User), labels...)
		ch.set(systemCPUSystem, zeroIfMissing(sys.System), labels...)
		ch.set(systemCPUWait, zeroIfMissing(sys.Wait), labels...)
		ch.set(systemMemPercent, sys.MemoryPercent, labels...)
		ch.set(systemMemKilobytes, float64(sys.MemoryKB), labels...)
		ch.set(systemSwapPercent, sys.SwapPercent, labels...)
		ch.set(systemSwapKilobytes, float64(sys.SwapKB), labels...)
	}
}

func zeroIfMissing(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}
