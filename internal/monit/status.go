package monit

import "encoding/xml"

// Monit holds the numeric status report common to both XML layouts.
type Monit struct {
	XMLName xml.Name `xml:"monit"`
	Server  struct {
		Version     string `xml:"version"`
		Incarnation string `xml:"incarnation"`
		Uptime      string `xml:"uptime"`
		Poll        string `xml:"poll"`
		StartDelay  string `xml:"startdelay"`
		HTTPPort    string `xml:"httpd>port"`
		HTTPSSL     string `xml:"httpd>ssl"`
	} `xml:"server"`
	Platform struct {
		CPU    string `xml:"cpu"`
		Memory string `xml:"memory"`
		Swap   string `xml:"swap"`
	} `xml:"platform"`
	Services []Service `xml:"service"`
}

// ServiceType is the numeric service type on the Monit wire.
type ServiceType string

// These codes follow the Service_Type enum in Monit.
const (
	Filesystem ServiceType = "0"
	Directory  ServiceType = "1"
	File       ServiceType = "2"
	Process    ServiceType = "3"
	Host       ServiceType = "4"
	System     ServiceType = "5"
	FIFO       ServiceType = "6"
	Program    ServiceType = "7"
	Network    ServiceType = "8"
)

func (t ServiceType) String() string {
	switch t {
	case Filesystem:
		return "Filesystem"
	case Directory:
		return "Directory"
	case File:
		return "File"
	case Process:
		return "Process"
	case Host:
		return "Remote host"
	case System:
		return "System"
	case FIFO:
		return "Fifo"
	case Program:
		return "Program"
	case Network:
		return "Network"
	default:
		return "unknown"
	}
}

// Service contains the fields used by the exporter, without request or command text.
type Service struct {
	Type            ServiceType `xml:"type,attr"`
	Name            string      `xml:"name"`
	Status          string      `xml:"status"`
	Monitor         string      `xml:"monitor"`
	StatusHint      string      `xml:"status_hint"`
	CollectedSec    string      `xml:"collected_sec"`
	CollectedUsec   string      `xml:"collected_usec"`
	MonitorMode     string      `xml:"monitormode"`
	OnReboot        string      `xml:"onreboot"`
	PendingAction   string      `xml:"pendingaction"`
	ScheduleType    string      `xml:"every>type"`
	ScheduleCounter string      `xml:"every>counter"`
	ScheduleNumber  string      `xml:"every>number"`
	Events          []struct {
		ID    string `xml:"id,attr"`
		State string `xml:"state,attr"`
	} `xml:"errors>event"`
	Mode      string `xml:"mode"`
	UID       string `xml:"uid"`
	EUID      string `xml:"euid"`
	GID       string `xml:"gid"`
	Size      string `xml:"size"`
	Hardlinks string `xml:"hardlink"`
	Timestamp string `xml:"timestamp"`
	Access    string `xml:"timestamps>access"`
	Change    string `xml:"timestamps>change"`
	Modify    string `xml:"timestamps>modify"`
	Flags     string `xml:"flags"`
	Block     *struct {
		Usage   string `xml:"usage"`
		Total   string `xml:"total"`
		Percent string `xml:"percent"`
	} `xml:"block"`
	Inode *struct {
		Usage   string `xml:"usage"`
		Total   string `xml:"total"`
		Percent string `xml:"percent"`
	} `xml:"inode"`
	PID                  string  `xml:"pid"`
	PPID                 string  `xml:"ppid"`
	Uptime               string  `xml:"uptime"`
	BootTime             string  `xml:"boottime"`
	Threads              string  `xml:"threads"`
	Children             string  `xml:"children"`
	CPUPercent           string  `xml:"cpu>percent"`
	CPUPercentTotal      string  `xml:"cpu>percenttotal"`
	MemoryPercent        string  `xml:"memory>percent"`
	MemoryPercentTotal   string  `xml:"memory>percenttotal"`
	MemoryKilobytes      string  `xml:"memory>kilobyte"`
	MemoryKilobytesTotal string  `xml:"memory>kilobytetotal"`
	Open                 string  `xml:"filedescriptors>open"`
	OpenTotal            string  `xml:"filedescriptors>opentotal"`
	SoftLimit            string  `xml:"filedescriptors>limit>soft"`
	HardLimit            string  `xml:"filedescriptors>limit>hard"`
	Allocated            string  `xml:"filedescriptors>allocated"`
	Unused               string  `xml:"filedescriptors>unused"`
	Maximum              string  `xml:"filedescriptors>maximum"`
	Read                 IO      `xml:"read"`
	Write                IO      `xml:"write"`
	ReadTime             string  `xml:"servicetime>read"`
	WriteTime            string  `xml:"servicetime>write"`
	WaitTime             string  `xml:"servicetime>wait"`
	RunTime              string  `xml:"servicetime>run"`
	Ports                []Probe `xml:"port"`
	ICMP                 []Probe `xml:"icmp"`
	Unix                 []Probe `xml:"unix"`
	ProgramStarted       string  `xml:"program>started"`
	ProgramStatus        string  `xml:"program>status"`
	System               *struct {
		Avg01         string `xml:"load>avg01"`
		Avg05         string `xml:"load>avg05"`
		Avg15         string `xml:"load>avg15"`
		User          string `xml:"cpu>user"`
		System        string `xml:"cpu>system"`
		Wait          string `xml:"cpu>wait"`
		Nice          string `xml:"cpu>nice"`
		HardIRQ       string `xml:"cpu>hardirq"`
		SoftIRQ       string `xml:"cpu>softirq"`
		Steal         string `xml:"cpu>steal"`
		Guest         string `xml:"cpu>guest"`
		GuestNice     string `xml:"cpu>guestnice"`
		MemoryPercent string `xml:"memory>percent"`
		MemoryKB      string `xml:"memory>kilobyte"`
		SwapPercent   string `xml:"swap>percent"`
		SwapKB        string `xml:"swap>kilobyte"`
		PageIn        string `xml:"paging>in"`
		PageOut       string `xml:"paging>out"`
	} `xml:"system"`
	Link struct {
		State    string  `xml:"state"`
		Speed    string  `xml:"speed"`
		Duplex   string  `xml:"duplex"`
		Download Traffic `xml:"download"`
		Upload   Traffic `xml:"upload"`
	} `xml:"link"`
}

// Probe is a single result in Monit's ordered list for each check kind.
type Probe struct {
	Response        string `xml:"responsetime"`
	Port            string `xml:"portnumber"`
	CertificateDays string `xml:"certificate>valid"`
}

// IO holds disk throughput and operation counts for one direction.
type IO struct {
	Bytes        Statistic `xml:"bytes"`
	GenericBytes Statistic `xml:"bytesgeneric"`
	Operations   Statistic `xml:"operations"`
}

// Statistic holds Monit's per-second rate and cumulative count.
type Statistic struct {
	Rate  string `xml:"count"`
	Total string `xml:"total"`
}

// Traffic holds interface statistics for one direction.
type Traffic struct {
	BytesRate    string `xml:"bytes>now"`
	BytesTotal   string `xml:"bytes>total"`
	PacketsRate  string `xml:"packets>now"`
	PacketsTotal string `xml:"packets>total"`
	ErrorsRate   string `xml:"errors>now"`
	ErrorsTotal  string `xml:"errors>total"`
}
