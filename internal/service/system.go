package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
)

type EnvironmentReport struct {
	OS           string        `json:"os"`
	Arch         string        `json:"arch"`
	DiskInfo     []DiskInfo    `json:"disk_info"`
	Dependencies []Dependency  `json:"dependencies"`
	Workspace    WorkspaceInfo `json:"workspace"`
}

type DiskInfo struct {
	Mount   string  `json:"mount"`
	Total   uint64  `json:"total"`
	Free    uint64  `json:"free"`
	UsedPct float64 `json:"used_pct"`
}

type Dependency struct {
	Name    string `json:"name"`
	Found   bool   `json:"found"`
	Version string `json:"version"`
}

type WorkspaceInfo struct {
	Path     string `json:"path"`
	Readable bool   `json:"readable"`
	Writable bool   `json:"writable"`
}

type SystemService struct{}

func NewSystemService() *SystemService {
	return &SystemService{}
}

func (s *SystemService) CheckEnvironment() (*EnvironmentReport, error) {
	report := &EnvironmentReport{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}

	hostInfo, err := host.Info()
	if err == nil {
		report.OS = hostInfo.Platform
	}

	partitions, err := disk.Partitions(false)
	if err == nil {
		for _, p := range partitions {
			usage, err := disk.Usage(p.Mountpoint)
			if err != nil {
				continue
			}
			report.DiskInfo = append(report.DiskInfo, DiskInfo{
				Mount:   p.Mountpoint,
				Total:   usage.Total,
				Free:    usage.Free,
				UsedPct: usage.UsedPercent,
			})
		}
	}

	deps := []string{"java", "unzip", "nginx"}
	for _, dep := range deps {
		d := Dependency{Name: dep, Found: false}
		if path, err := exec.LookPath(dep); err == nil {
			d.Found = true
			if out, err := exec.Command(path, "--version").CombinedOutput(); err == nil {
				d.Version = strings.TrimSpace(string(out))
				if lines := strings.Split(d.Version, "\n"); len(lines) > 0 {
					d.Version = lines[0]
				}
			}
		}
		report.Dependencies = append(report.Dependencies, d)
	}

	workDir, err := os.Getwd()
	if err == nil {
		report.Workspace = WorkspaceInfo{
			Path:     workDir,
			Readable: true,
			Writable: checkDirWritable(workDir),
		}
	}

	return report, nil
}

func checkDirWritable(dir string) bool {
	testFile := filepath.Join(dir, ".opslite_write_test")
	f, err := os.Create(testFile)
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(testFile)
	return true
}
