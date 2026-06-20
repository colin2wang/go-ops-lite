package service

import (
	"sync"
	"time"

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

type MonitorService struct {
	mu          sync.RWMutex
	cachedCores []float64
}

func NewMonitorService() *MonitorService {
	s := &MonitorService{}
	go s.collectCoresLoop()
	return s
}

func (s *MonitorService) collectCoresLoop() {
	for {
		cores, err := cpu.Percent(time.Second, true)
		if err == nil && len(cores) > 0 {
			s.mu.Lock()
			s.cachedCores = cores
			s.mu.Unlock()
		} else {
			time.Sleep(3 * time.Second)
		}
	}
}

func (s *MonitorService) getCachedCores() []float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cachedCores == nil {
		return []float64{}
	}
	return s.cachedCores
}

func (s *MonitorService) CollectMetrics() (*SystemMetrics, error) {
	overall, err := cpu.Percent(0, false)
	if err != nil {
		overall = []float64{0}
	}

	v, err := mem.VirtualMemory()
	if err != nil {
		v = &mem.VirtualMemoryStat{}
	}

	diskStats, err := disk.Partitions(false)
	if err != nil {
		diskStats = []disk.PartitionStat{}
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
		netIO = []net.IOCountersStat{}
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
			Cores:   s.getCachedCores(),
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
