package service

import (
	"log"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"go-ops-lite/internal/database"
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
	db          *database.DB
	mu          sync.RWMutex
	cachedCores []float64
	running     bool
	stopCh      chan struct{}
}

func NewMonitorService(db *database.DB) *MonitorService {
	s := &MonitorService{
		db:     db,
		stopCh: make(chan struct{}),
	}
	go s.collectCoresLoop()
	return s
}

func (s *MonitorService) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return
	}
	s.running = true
	go s.metricsSamplingLoop()
	log.Println("[INFO] Monitor metrics sampling started")
}

func (s *MonitorService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	s.running = false
	close(s.stopCh)
	log.Println("[INFO] Monitor metrics sampling stopped")
}

func (s *MonitorService) metricsSamplingLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.sampleAndSaveMetrics()
		}
	}
}

func (s *MonitorService) sampleAndSaveMetrics() {
	metrics, err := s.CollectMetrics()
	if err != nil {
		return
	}

	var diskUsage float64
	if len(metrics.Disk.Partitions) > 0 {
		diskUsage = metrics.Disk.Partitions[0].UsedPct
	}

	if err := s.db.SaveMetrics(
		metrics.CPU.Overall,
		metrics.Memory.UsedPct,
		diskUsage,
		int64(metrics.Net.BytesSent),
		int64(metrics.Net.BytesRecv),
	); err != nil {
		log.Printf("[ERROR] Failed to save metrics: %v", err)
	}
}

func (s *MonitorService) GetMetricsHistory(hours int) ([]map[string]interface{}, error) {
	return s.db.GetMetricsHistory(hours)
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
