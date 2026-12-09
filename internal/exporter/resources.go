package exporter

import (
	"strings"

	"github.com/ririnto/monit-exporter/internal/monit"
)

var (
	fsUsed          = gauge("service_filesystem_used_bytes", "Used filesystem capacity converted from MiB to bytes.", "service_name")
	fsCapacity      = gauge("service_filesystem_capacity_bytes", "Total filesystem capacity converted from MiB to bytes.", "service_name")
	fsFlags         = gauge("service_filesystem_flags", "Numeric filesystem flags reported by older Monit releases.", "service_name")
	fsServiceTime   = gauge("service_filesystem_io_seconds_per_second", "Time spent on filesystem I/O in seconds per second.", "service_name", "kind")
	ioBytes         = counter("service_io_bytes_total", "Cumulative I/O bytes reported by Monit.", "service_name", "direction", "kind")
	ioBytesRate     = gauge("service_io_bytes_per_second", "I/O rate in bytes per second.", "service_name", "direction", "kind")
	ioOps           = counter("service_io_operations_total", "Cumulative I/O operations reported by Monit.", "service_name", "direction")
	ioOpsRate       = gauge("service_io_operations_per_second", "I/O operations per second.", "service_name", "direction")
	uptime          = gauge("service_uptime_seconds", "Process or system uptime in seconds.", "service_name")
	parentPID       = gauge("service_process_parent_pid", "Parent process ID.", "service_name")
	euid            = gauge("service_process_effective_uid", "Numeric effective user ID of the process.", "service_name")
	threads         = gauge("service_process_threads", "Number of threads in the process.", "service_name")
	children        = gauge("service_process_children", "Number of child processes reported by Monit.", "service_name")
	processMemRatio = gauge("service_process_memory_ratio", "Fraction of system memory used by the process or process tree.", "service_name", "scope")
	processFD       = gauge("service_process_open_fds", "Open file descriptors for the process or process tree.", "service_name", "scope")
	processFDLimit  = gauge("service_process_fd_limit", "Process file descriptor limit.", "service_name", "kind")
	bootTime        = gauge("service_system_boot_timestamp_seconds", "System boot time in Unix seconds.", "service_name")
	systemFD        = gauge("service_system_file_descriptors", "System file descriptors by allocation or limit.", "service_name", "kind")
	cpuRatio        = gauge("service_system_cpu_usage_ratio", "Fraction of CPU time in the reported mode.", "service_name", "mode")
	paging          = gauge("service_system_swap_pages_per_second", "Swap pages transferred per second.", "service_name", "direction")
	networkUp       = gauge("service_network_link_up", "Whether the monitored link is up.", "service_name")
	networkSpeed    = gauge("service_network_speed_bytes_per_second", "Reported link speed in bytes per second.", "service_name")
	networkDuplex   = gauge("service_network_full_duplex", "Whether the monitored link is full duplex.", "service_name")
	netBytes        = counter("service_network_bytes_total", "Cumulative bytes transferred by the interface.", "service_name", "direction")
	netBytesRate    = gauge("service_network_bytes_per_second", "Interface throughput in bytes per second.", "service_name", "direction")
	netPackets      = counter("service_network_packets_total", "Cumulative interface packets.", "service_name", "direction")
	netPacketsRate  = gauge("service_network_packets_per_second", "Interface packets per second.", "service_name", "direction")
	netErrors       = counter("service_network_errors_total", "Cumulative interface errors.", "service_name", "direction")
	netErrorsRate   = gauge("service_network_errors_per_second", "Interface errors per second.", "service_name", "direction")
)

func (ch samples) filesystem(s *monit.Service) {
	if b := s.Block; b != nil {
		// Early 5.x appended " MB" to values already measured in MiB.
		ch.scaled(fsUsed, strings.TrimSuffix(strings.TrimSpace(b.Usage), " MB"), 1048576, s.Name)
		ch.scaled(fsCapacity, strings.TrimSuffix(strings.TrimSpace(b.Total), " MB"), 1048576, s.Name)
	}
	ch.number(fsFlags, s.Flags, s.Name)
	ch.io(s.Name, "read", s.Read, "device")
	ch.io(s.Name, "write", s.Write, "device")
	ch.scaled(fsServiceTime, s.ReadTime, 0.001, s.Name, "read")
	ch.scaled(fsServiceTime, s.WriteTime, 0.001, s.Name, "write")
	ch.scaled(fsServiceTime, s.WaitTime, 0.001, s.Name, "wait")
	ch.scaled(fsServiceTime, s.RunTime, 0.001, s.Name, "run")
}

func (ch samples) io(name, direction string, io monit.IO, kind string) {
	bytes := io.Bytes
	if kind == "device" && bytes == (monit.Statistic{}) {
		// Monit 5.27 through 5.29 serialized device bytes as bytesgeneric.
		bytes = io.GenericBytes
	}
	ch.number(ioBytes, bytes.Total, name, direction, kind)
	ch.number(ioBytesRate, bytes.Rate, name, direction, kind)
	if kind == "physical" {
		ch.number(ioBytes, io.GenericBytes.Total, name, direction, "generic")
		ch.number(ioBytesRate, io.GenericBytes.Rate, name, direction, "generic")
	}
	ch.number(ioOps, io.Operations.Total, name, direction)
	ch.number(ioOpsRate, io.Operations.Rate, name, direction)
}

func (ch samples) process(s *monit.Service) {
	ch.number(parentPID, s.PPID, s.Name)
	ch.number(uid, s.UID, s.Name)
	ch.number(euid, s.EUID, s.Name)
	ch.number(gid, s.GID, s.Name)
	ch.number(uptime, s.Uptime, s.Name)
	ch.number(threads, s.Threads, s.Name)
	ch.number(children, s.Children, s.Name)
	ch.scaled(processMemRatio, s.MemoryPercent, 0.01, s.Name, "process")
	ch.scaled(processMemRatio, s.MemoryPercentTotal, 0.01, s.Name, "process_and_children")
	ch.number(processFD, s.Open, s.Name, "process")
	ch.number(processFD, s.OpenTotal, s.Name, "process_and_children")
	ch.number(processFDLimit, s.SoftLimit, s.Name, "soft")
	ch.number(processFDLimit, s.HardLimit, s.Name, "hard")
	ch.io(s.Name, "read", s.Read, "physical")
	ch.io(s.Name, "write", s.Write, "physical")
}

func (ch samples) system(s *monit.Service) {
	ch.number(uptime, s.Uptime, s.Name)
	ch.number(bootTime, s.BootTime, s.Name)
	ch.number(systemFD, s.Allocated, s.Name, "allocated")
	ch.number(systemFD, s.Unused, s.Name, "unused")
	ch.number(systemFD, s.Maximum, s.Name, "maximum")
	if sys := s.System; sys != nil {
		ch.scaled(cpuRatio, sys.User, .01, s.Name, "user")
		ch.scaled(cpuRatio, sys.System, .01, s.Name, "system")
		ch.scaled(cpuRatio, sys.Wait, .01, s.Name, "wait")
		ch.scaled(cpuRatio, sys.Nice, .01, s.Name, "nice")
		ch.scaled(cpuRatio, sys.HardIRQ, .01, s.Name, "hardirq")
		ch.scaled(cpuRatio, sys.SoftIRQ, .01, s.Name, "softirq")
		ch.scaled(cpuRatio, sys.Steal, .01, s.Name, "steal")
		ch.scaled(cpuRatio, sys.Guest, .01, s.Name, "guest")
		ch.scaled(cpuRatio, sys.GuestNice, .01, s.Name, "guestnice")
		ch.number(paging, sys.PageIn, s.Name, "in")
		ch.number(paging, sys.PageOut, s.Name, "out")
	}
}

func (ch samples) network(s *monit.Service) {
	ch.number(networkUp, s.Link.State, s.Name)
	ch.scaled(networkSpeed, s.Link.Speed, 1.0/8, s.Name)
	ch.number(networkDuplex, s.Link.Duplex, s.Name)
	ch.traffic(s.Name, "download", s.Link.Download)
	ch.traffic(s.Name, "upload", s.Link.Upload)
}

func (ch samples) traffic(name, direction string, t monit.Traffic) {
	ch.number(netBytes, t.BytesTotal, name, direction)
	ch.number(netBytesRate, t.BytesRate, name, direction)
	ch.number(netPackets, t.PacketsTotal, name, direction)
	ch.number(netPacketsRate, t.PacketsRate, name, direction)
	ch.number(netErrors, t.ErrorsTotal, name, direction)
	ch.number(netErrorsRate, t.ErrorsRate, name, direction)
}
