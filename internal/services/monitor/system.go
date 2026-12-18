package monitor

import (
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const bytesPerMB = 1024 * 1024

func collectSystem() SystemInfo {
	hostname, _ := os.Hostname()
	out := SystemInfo{
		Hostname:   hostname,
		OS:         runtime.GOOS,
		Platform:   platformName(runtime.GOOS),
		KernelArch: runtime.GOARCH,
		CPUCores:   runtime.NumCPU(),
		CPUPercent: hostCPUPercent(),
		Disks:      []DiskInfo{},
		Container:  ContainerInfo{Detected: containerDetected()},
	}
	out.PlatformVersion = platformVersion()
	if arch := cleanOutput(exec.Command("uname", "-m")); arch != "" {
		out.KernelArch = arch
	}
	out.HostUptimeSeconds = hostUptime()
	out.Load1, out.Load5, out.Load15 = loadAverage()
	out.MemTotalMb, out.MemUsedMb, out.MemAvailableMb, out.MemUsedPercent, out.SwapTotalMb, out.SwapUsedMb, out.SwapUsedPercent = memoryStats()
	out.Disks = diskStats()
	return out
}

func platformName(goos string) string {
	switch goos {
	case "darwin":
		return "macOS"
	case "linux":
		return "Linux"
	case "windows":
		return "Windows"
	default:
		return goos
	}
}

func platformVersion() string {
	if runtime.GOOS == "linux" {
		if b, err := os.ReadFile("/etc/os-release"); err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, "PRETTY_NAME=") {
					return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
				}
			}
		}
	}
	if runtime.GOOS == "darwin" {
		if v := cleanOutput(exec.Command("sw_vers", "-productVersion")); v != "" {
			return v
		}
	}
	return strings.TrimSpace(sysctlValue("kern.osrelease"))
}

func hostUptime() int64 {
	if runtime.GOOS == "linux" {
		if b, err := os.ReadFile("/proc/uptime"); err == nil {
			fields := strings.Fields(string(b))
			if len(fields) > 0 {
				if f, err := strconv.ParseFloat(fields[0], 64); err == nil {
					return int64(f)
				}
			}
		}
	}
	if runtime.GOOS == "darwin" {
		raw := sysctlValue("kern.boottime")
		if m := regexp.MustCompile(`sec\s*=\s*(\d+)`).FindStringSubmatch(raw); len(m) == 2 {
			if sec, err := strconv.ParseInt(m[1], 10, 64); err == nil && sec > 0 {
				if up := time.Now().Unix() - sec; up > 0 {
					return up
				}
			}
		}
	}
	return 0
}

func loadAverage() (float64, float64, float64) {
	if runtime.GOOS == "linux" {
		if b, err := os.ReadFile("/proc/loadavg"); err == nil {
			fields := strings.Fields(string(b))
			if len(fields) >= 3 {
				a, _ := strconv.ParseFloat(fields[0], 64)
				c, _ := strconv.ParseFloat(fields[1], 64)
				d, _ := strconv.ParseFloat(fields[2], 64)
				return a, c, d
			}
		}
	}
	if runtime.GOOS == "darwin" {
		raw := strings.Trim(sysctlValue("vm.loadavg"), "{} \t\n")
		fields := strings.Fields(raw)
		if len(fields) >= 3 {
			a, _ := strconv.ParseFloat(fields[0], 64)
			c, _ := strconv.ParseFloat(fields[1], 64)
			d, _ := strconv.ParseFloat(fields[2], 64)
			return a, c, d
		}
	}
	return 0, 0, 0
}

func memoryStats() (totalMB, usedMB, availMB, usedPct, swapTotalMB, swapUsedMB, swapUsedPct float64) {
	if runtime.GOOS == "linux" {
		if totalMB, usedMB, availMB, usedPct, swapTotalMB, swapUsedMB, swapUsedPct, ok := linuxMemoryStats(); ok {
			return totalMB, usedMB, availMB, usedPct, swapTotalMB, swapUsedMB, swapUsedPct
		}
	}
	if runtime.GOOS == "darwin" {
		return darwinMemoryStats()
	}
	return
}

func linuxMemoryStats() (totalMB, usedMB, availMB, usedPct, swapTotalMB, swapUsedMB, swapUsedPct float64, ok bool) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, 0, 0, 0, 0, 0, false
	}
	vals := map[string]float64{}
	for _, line := range strings.Split(string(b), "\n") {
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		key := strings.TrimSuffix(parts[0], ":")
		n, _ := strconv.ParseFloat(parts[1], 64)
		vals[key] = n // kB
	}
	totalKB := vals["MemTotal"]
	availKB := vals["MemAvailable"]
	if availKB == 0 {
		availKB = vals["MemFree"]
	}
	usedKB := totalKB - availKB
	if usedKB < 0 {
		usedKB = 0
	}
	totalMB = totalKB / 1024
	availMB = availKB / 1024
	usedMB = usedKB / 1024
	if totalMB > 0 {
		usedPct = usedMB * 100 / totalMB
	}
	swapTotalKB := vals["SwapTotal"]
	swapFreeKB := vals["SwapFree"]
	swapUsedKB := swapTotalKB - swapFreeKB
	if swapUsedKB < 0 {
		swapUsedKB = 0
	}
	swapTotalMB = swapTotalKB / 1024
	swapUsedMB = swapUsedKB / 1024
	if swapTotalMB > 0 {
		swapUsedPct = swapUsedMB * 100 / swapTotalMB
	}
	return totalMB, usedMB, availMB, usedPct, swapTotalMB, swapUsedMB, swapUsedPct, true
}

func darwinMemoryStats() (totalMB, usedMB, availMB, usedPct, swapTotalMB, swapUsedMB, swapUsedPct float64) {
	totalBytes, _ := strconv.ParseUint(strings.TrimSpace(sysctlValue("hw.memsize")), 10, 64)
	totalMB = float64(totalBytes) / bytesPerMB
	out, err := exec.Command("vm_stat").Output()
	if err == nil {
		pageSize := 4096.0
		pages := map[string]float64{}
		rePage := regexp.MustCompile(`page size of (\d+) bytes`)
		if m := rePage.FindStringSubmatch(string(out)); len(m) == 2 {
			if n, err := strconv.ParseFloat(m[1], 64); err == nil && n > 0 {
				pageSize = n
			}
		}
		for _, line := range strings.Split(string(out), "\n") {
			if idx := strings.Index(line, ":"); idx > 0 {
				key := strings.TrimSpace(line[:idx])
				val := strings.TrimSpace(strings.TrimSuffix(line[idx+1:], "."))
				if n, err := strconv.ParseFloat(val, 64); err == nil {
					pages[key] = n
				}
			}
		}
		availBytes := (pages["Pages free"] + pages["Pages inactive"] + pages["Pages speculative"]) * pageSize
		availMB = availBytes / bytesPerMB
		if availMB > totalMB {
			availMB = totalMB
		}
		usedMB = totalMB - availMB
		if usedMB < 0 {
			usedMB = 0
		}
		if totalMB > 0 {
			usedPct = usedMB * 100 / totalMB
		}
	}
	swapRaw := sysctlValue("vm.swapusage")
	reSwapTotal := regexp.MustCompile(`total\s*=\s*([0-9.]+[KMGT]?)`)
	reSwapUsed := regexp.MustCompile(`used\s*=\s*([0-9.]+[KMGT]?)`)
	if m := reSwapTotal.FindStringSubmatch(swapRaw); len(m) == 2 {
		swapTotalMB = parseSizeMB(m[1])
	}
	if m := reSwapUsed.FindStringSubmatch(swapRaw); len(m) == 2 {
		swapUsedMB = parseSizeMB(m[1])
	}
	if swapTotalMB > 0 {
		swapUsedPct = swapUsedMB * 100 / swapTotalMB
	}
	return totalMB, usedMB, availMB, usedPct, swapTotalMB, swapUsedMB, swapUsedPct
}

func parseSizeMB(raw string) float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	unit := raw[len(raw)-1]
	numPart := raw
	mult := 1.0 / bytesPerMB
	switch unit {
	case 'K', 'k':
		numPart = raw[:len(raw)-1]
	case 'M', 'm':
		numPart = raw[:len(raw)-1]
		mult = 1
	case 'G', 'g':
		numPart = raw[:len(raw)-1]
		mult = 1024
	case 'T', 't':
		numPart = raw[:len(raw)-1]
		mult = 1024 * 1024
	case 'B', 'b':
		numPart = raw[:len(raw)-1]
	default:
		unit = 0
	}
	if unit == 0 {
		numPart = raw
	}
	n, err := strconv.ParseFloat(numPart, 64)
	if err != nil {
		return 0
	}
	return n * mult
}

func diskStats() []DiskInfo {
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err != nil {
		return []DiskInfo{}
	}
	bsize := float64(st.Bsize)
	total := float64(st.Blocks) * bsize
	free := float64(st.Bavail) * bsize
	used := total - float64(st.Bfree)*bsize
	if used < 0 {
		used = 0
	}
	pct := 0.0
	if total > 0 {
		pct = used * 100 / total
	}
	return []DiskInfo{{
		Label: "/", Fstype: "", TotalMb: total / bytesPerMB, UsedMb: used / bytesPerMB,
		FreeMb: free / bytesPerMB, UsedPercent: pct, Ok: true,
	}}
}

func containerDetected() bool {
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		return true
	}
	_, err := os.Stat("/.dockerenv")
	return err == nil
}

func sysctlValue(name string) string {
	return cleanOutput(exec.Command("sysctl", "-n", name))
}

func cleanOutput(cmd *exec.Cmd) string {
	b, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
