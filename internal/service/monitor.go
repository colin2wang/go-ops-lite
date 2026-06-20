package service

import (
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

type SystemMetrics struct {
	CPU    CPUMetrics    `json:"cpu"`
	Memory MemoryMetrics `json:"memory"`
	Disk   DiskMetrics   `json:"disk"`
	Net    NetMetrics    `json:"net"`
}

type CPUMetrics struct {
	Overall float64   `json:"overall"`
	Cores   []float64 `json:"cores"`
}

type MemoryMetrics struct {
	Total     uint64  `json:"total"`
	Used      uint64  `json:"used"`
	Available uint64  `json:"available"`
	UsedPct   float64 `json:"used_pct"`
}

type DiskMetrics struct {
	Partitions []PartitionInfo `json:"partitions"`
}

type PartitionInfo struct {
	Mount   string  `json:"mount"`
	Total   uint64  `json:"total"`
	Used    uint64  `json:"used"`
	Free    uint64  `json:"free"`
	UsedPct float64 `json:"used_pct"`
}

type NetMetrics struct {
	BytesSent   uint64 `json:"bytes_sent"`
	BytesRecv   uint64 `json:"bytes_recv"`
	PacketsSent uint64 `json:"packets_sent"`
	PacketsRecv uint64 `json:"packets_recv"`
}

type MonitorService struct{}

func NewMonitorService() *MonitorService {
	return &MonitorService{}
}

func (s *MonitorService) CollectMetrics() (*SystemMetrics, error) {
	cpuPercent, err := cpu.Percent(0, true)
	if err != nil {
		return nil, err
	}

	overall, err := cpu.Percent(0, false)
	if err != nil {
		return nil, err
	}

	v, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	diskStats, err := disk.Partitions(false)
	if err != nil {
		return nil, err
	}

	var partitions []PartitionInfo
	for _, p := range diskStats {
		usage, err := disk.Usage(p.Mountpoint)
		if err != nil {
			continue
		}
		partitions = append(partitions, PartitionInfo{
			Mount:   p.Mountpoint,
			Total:   usage.Total,
			Used:    usage.Used,
			Free:    usage.Free,
			UsedPct: usage.UsedPercent,
		})
	}

	netIO, err := net.IOCounters(false)
	if err != nil {
		return nil, err
	}

	var netMetrics NetMetrics
	if len(netIO) > 0 {
		netMetrics = NetMetrics{
			BytesSent:   netIO[0].BytesSent,
			BytesRecv:   netIO[0].BytesRecv,
			PacketsSent: netIO[0].PacketsSent,
			PacketsRecv: netIO[0].PacketsRecv,
		}
	}

	overallPct := float64(0)
	if len(overall) > 0 {
		overallPct = overall[0]
	}

	return &SystemMetrics{
		CPU: CPUMetrics{
			Overall: overallPct,
			Cores:   cpuPercent,
		},
		Memory: MemoryMetrics{
			Total:     v.Total,
			Used:      v.Used,
			Available: v.Available,
			UsedPct:   v.UsedPercent,
		},
		Disk: DiskMetrics{
			Partitions: partitions,
		},
		Net: netMetrics,
	}, nil
}
