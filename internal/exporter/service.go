package exporter

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/ririnto/monit-exporter/internal/monit"
)

var (
	daemonInfo       = gauge("daemon_info", "Monit release information.", "version")
	daemonStart      = gauge("daemon_start_timestamp_seconds", "Start time of the Monit daemon in Unix seconds.")
	daemonUptime     = gauge("daemon_uptime_seconds", "Monit daemon uptime in seconds.")
	daemonPoll       = gauge("daemon_poll_interval_seconds", "Configured Monit polling interval in seconds.")
	daemonDelay      = gauge("daemon_start_delay_seconds", "Configured delay before the first poll in seconds.")
	daemonPort       = gauge("daemon_http_port", "Configured TCP port of the Monit HTTP server.")
	daemonTLS        = gauge("daemon_http_tls_enabled", "Whether Monit has enabled TLS on its HTTP listener.")
	platformCPU      = gauge("platform_cpus", "Number of CPUs reported by Monit.")
	platformMemory   = gauge("platform_memory_bytes", "Physical memory capacity in bytes.")
	platformSwap     = gauge("platform_swap_bytes", "Swap capacity in bytes.")
	collected        = gauge("service_collected_timestamp_seconds", "Time of the Monit service sample in Unix seconds.", "service_name")
	statusHint       = gauge("service_status_hint", "Legacy Monit status hint bitmap.", "service_name")
	monitorMode      = gauge("service_monitor_mode", "Monit service monitoring mode code.", "service_name")
	onReboot         = gauge("service_on_reboot", "Monit service reboot policy code.", "service_name")
	pendingAction    = gauge("service_pending_action", "Monit pending action code.", "service_name")
	scheduleType     = gauge("service_schedule_type", "Monit schedule type code for a nondefault schedule.", "service_name")
	scheduleCounter  = gauge("service_schedule_cycle_counter", "Current cycle in a skip-cycle schedule.", "service_name")
	scheduleNumber   = gauge("service_schedule_cycles", "Number of cycles in a skip-cycle schedule.", "service_name")
	eventState       = gauge("service_event_state", "Monit state code of a reported service event.", "service_name", "event_id")
	permissions      = gauge("service_permission_mode", "File permission bits decoded from Monit's octal mode.", "service_name")
	uid              = gauge("service_uid", "Numeric owner user ID.", "service_name")
	gid              = gauge("service_gid", "Numeric owner group ID.", "service_name")
	fileLinks        = gauge("service_file_hard_links", "Number of hard links to the monitored object.", "service_name")
	fileSize         = gauge("service_file_size_bytes", "Size of the monitored file in bytes.", "service_name")
	fileTimestamp    = gauge("service_file_timestamp_seconds", "File timestamp in Unix seconds by timestamp kind.", "service_name", "kind")
	programStarted   = gauge("service_program_started_timestamp_seconds", "Last program start time in Unix seconds.", "service_name")
	programStatus    = gauge("service_program_exit_status", "Exit status of the monitored program.", "service_name")
	probeAvailable   = gauge("service_probe_available", "Whether a Monit connection probe succeeded.", "service_name", "kind", "probe")
	probeResponse    = gauge("service_probe_response_seconds", "Response time of a successful connection probe in seconds.", "service_name", "kind", "probe")
	probeCertificate = gauge("service_probe_certificate_validity_seconds", "Remaining certificate validity in seconds, at whole-day precision.", "service_name", "kind", "probe")
	probePort        = gauge("service_probe_port", "Destination port number of a network probe.", "service_name", "kind", "probe")
)

func (ch samples) daemon(r *monit.Monit) {
	if r.Server.Version != "" {
		ch.set(daemonInfo, 1, r.Server.Version)
	}
	ch.number(daemonStart, r.Server.Incarnation)
	ch.number(daemonUptime, r.Server.Uptime)
	ch.number(daemonPoll, r.Server.Poll)
	ch.number(daemonDelay, r.Server.StartDelay)
	ch.number(daemonPort, r.Server.HTTPPort)
	if ssl, err := strconv.ParseUint(r.Server.HTTPSSL, 10, 32); err == nil {
		if ssl > 0 {
			ssl = 1
		}
		ch.set(daemonTLS, float64(ssl))
	}
	ch.number(platformCPU, r.Platform.CPU)
	ch.scaled(platformMemory, r.Platform.Memory, 1024)
	ch.scaled(platformSwap, r.Platform.Swap, 1024)
}

func (ch samples) service(s *monit.Service) {
	if sec, err := strconv.ParseUint(s.CollectedSec, 10, 64); err == nil {
		usec, err := strconv.ParseUint(s.CollectedUsec, 10, 32)
		if (err == nil || s.CollectedUsec == "") && usec < 1e6 {
			ch.set(collected, float64(sec)+float64(usec)/1e6, s.Name)
		}
	}
	if hint, err := strconv.ParseInt(s.StatusHint, 10, 64); err == nil {
		ch.set(statusHint, float64(hint), s.Name)
	}
	ch.number(monitorMode, s.MonitorMode, s.Name)
	ch.number(onReboot, s.OnReboot, s.Name)
	ch.number(pendingAction, s.PendingAction, s.Name)
	ch.number(scheduleType, s.ScheduleType, s.Name)
	ch.number(scheduleCounter, s.ScheduleCounter, s.Name)
	ch.number(scheduleNumber, s.ScheduleNumber, s.Name)
	for event := range slices.Values(s.Events) {
		if id, err := strconv.ParseUint(event.ID, 10, 16); err == nil {
			ch.number(eventState, event.State, s.Name, strconv.FormatUint(id, 10))
		}
	}
	ch.probes(s.Name, "port", s.Ports)
	ch.probes(s.Name, "icmp", s.ICMP)
	ch.probes(s.Name, "unix", s.Unix)
	switch s.Type {
	case monit.Filesystem, monit.Directory, monit.File, monit.FIFO:
		if bits, err := strconv.ParseUint(s.Mode, 8, 12); err == nil {
			ch.set(permissions, float64(bits), s.Name)
		}
		ch.number(uid, s.UID, s.Name)
		ch.number(gid, s.GID, s.Name)
		if s.Type == monit.Filesystem {
			ch.filesystem(s)
		} else {
			ch.number(fileLinks, s.Hardlinks, s.Name)
			ch.number(fileTimestamp, s.Timestamp, s.Name, "legacy")
			ch.number(fileTimestamp, s.Access, s.Name, "access")
			ch.number(fileTimestamp, s.Change, s.Name, "change")
			ch.number(fileTimestamp, s.Modify, s.Name, "modify")
			if s.Type == monit.File {
				ch.number(fileSize, s.Size, s.Name)
			}
		}
	case monit.Process:
		ch.process(s)
	case monit.System:
		ch.system(s)
	case monit.Program:
		ch.number(programStarted, s.ProgramStarted, s.Name)
		if code, err := strconv.ParseInt(strings.TrimSpace(s.ProgramStatus), 10, 32); err == nil {
			ch.set(programStatus, float64(code), s.Name)
		}
	case monit.Network:
		ch.network(s)
	}
}

func (ch samples) probes(name, kind string, checks []monit.Probe) {
	for i, p := range checks {
		labels := []string{name, kind, strconv.Itoa(i + 1)}
		if v, err := strconv.ParseFloat(strings.TrimSpace(p.Response), 64); err == nil {
			switch {
			case v == -1:
				ch.set(probeAvailable, 0, labels...)
			case v >= 0 && !math.IsInf(v, 1):
				ch.set(probeAvailable, 1, labels...)
				ch.set(probeResponse, v, labels...)
			}
		}
		if kind == "port" {
			ch.scaled(probeCertificate, p.CertificateDays, 86400, labels...)
			ch.number(probePort, p.Port, labels...)
		}
	}
}
