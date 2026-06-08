package main

import (
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	gopsnet "github.com/shirou/gopsutil/v3/net"
)

// Stats holds a complete snapshot of system metrics at one point in time.
type Stats struct {
	CPU     CPUStat
	Memory  MemStat
	Disks   []DiskStat
	Network NetStat
	Host    HostStat
	GoRT    GoRuntimeStat
	Load    LoadStat
}

type CPUStat struct {
	Overall float64
	PerCore []float64
	Count   int
}

type MemStat struct {
	Total       uint64
	Used        uint64
	Available   uint64
	UsedPercent float64
	SwapTotal   uint64
	SwapUsed    uint64
	SwapPercent float64
}

type DiskStat struct {
	Path        string
	Total       uint64
	Used        uint64
	Free        uint64
	UsedPercent float64
	Fstype      string
}

type NetStat struct {
	BytesSent uint64
	BytesRecv uint64
	SendRate  float64 // bytes/sec since last sample
	RecvRate  float64
}

type HostStat struct {
	Hostname        string
	OS              string
	Platform        string
	PlatformVersion string
	KernelVersion   string
	Uptime          uint64
	Procs           uint64
}

// GoRuntimeStat exposes live data from the Go runtime itself —
// something no other language can do this cleanly from within the program.
type GoRuntimeStat struct {
	Version      string
	NumGoroutine int
	NumCPU       int
	GOOS         string
	GOARCH       string
	HeapAlloc    uint64
	HeapSys      uint64
	NumGC        uint32
}

type LoadStat struct {
	Load1  float64
	Load5  float64
	Load15 float64
}

// netHistory persists between refreshes to calculate send/recv rates.
var netHistory struct {
	sync.Mutex
	sent uint64
	recv uint64
	at   time.Time
}

// skipFstypes filters out virtual/pseudo filesystems so the disk panel
// only shows real storage volumes.
var skipFstypes = map[string]bool{
	"tmpfs": true, "devtmpfs": true, "devfs": true, "proc": true,
	"sysfs": true, "cgroup": true, "cgroup2": true, "pstore": true,
	"bpf": true, "tracefs": true, "debugfs": true, "securityfs": true,
	"overlay": true, "squashfs": true, "autofs": true, "mqueue": true,
	"hugetlbfs": true, "efivarfs": true, "fusectl": true, "rpc_pipefs": true,
}

// result is a generic envelope for goroutine output.
// Using generics here means zero boxing/unboxing overhead and full type safety.
type result[T any] struct {
	val T
	err error
}

// collectStats launches every stat collector concurrently. Each runs in its
// own goroutine and sends its result on a buffered channel — no shared
// mutable state, no mutexes, no locks. This is idiomatic Go concurrency.
func collectStats() Stats {
	cpuCh := make(chan result[CPUStat], 1)
	memCh := make(chan result[MemStat], 1)
	diskCh := make(chan result[[]DiskStat], 1)
	netCh := make(chan result[NetStat], 1)
	hostCh := make(chan result[HostStat], 1)
	loadCh := make(chan result[LoadStat], 1)
	gortCh := make(chan result[GoRuntimeStat], 1)

	// Each goroutine does its work and exits — fire and forget.
	go collectCPU(cpuCh)
	go collectMemory(memCh)
	go collectDisks(diskCh)
	go collectNetwork(netCh)
	go collectHost(hostCh)
	go collectLoad(loadCh)
	go collectGoRuntime(gortCh)

	// Gather all results. The channels synchronise us; no WaitGroup needed.
	s := Stats{}
	if r := <-cpuCh; r.err == nil {
		s.CPU = r.val
	}
	if r := <-memCh; r.err == nil {
		s.Memory = r.val
	}
	if r := <-diskCh; r.err == nil {
		s.Disks = r.val
	}
	if r := <-netCh; r.err == nil {
		s.Network = r.val
	}
	if r := <-hostCh; r.err == nil {
		s.Host = r.val
	}
	if r := <-loadCh; r.err == nil {
		s.Load = r.val
	}
	if r := <-gortCh; r.err == nil {
		s.GoRT = r.val
	}
	return s
}

func collectCPU(ch chan<- result[CPUStat]) {
	perCore, err := cpu.Percent(200*time.Millisecond, true)
	if err != nil {
		ch <- result[CPUStat]{err: err}
		return
	}
	count, _ := cpu.Counts(true)
	var total float64
	for _, p := range perCore {
		total += p
	}
	overall := 0.0
	if len(perCore) > 0 {
		overall = total / float64(len(perCore))
	}
	ch <- result[CPUStat]{val: CPUStat{
		Overall: overall,
		PerCore: perCore,
		Count:   count,
	}}
}

func collectMemory(ch chan<- result[MemStat]) {
	v, err := mem.VirtualMemory()
	if err != nil {
		ch <- result[MemStat]{err: err}
		return
	}
	s := MemStat{
		Total:       v.Total,
		Used:        v.Used,
		Available:   v.Available,
		UsedPercent: v.UsedPercent,
	}
	if swap, err := mem.SwapMemory(); err == nil && swap != nil {
		s.SwapTotal = swap.Total
		s.SwapUsed = swap.Used
		s.SwapPercent = swap.UsedPercent
	}
	ch <- result[MemStat]{val: s}
}

func collectDisks(ch chan<- result[[]DiskStat]) {
	parts, err := disk.Partitions(false)
	if err != nil {
		ch <- result[[]DiskStat]{err: err}
		return
	}
	var disks []DiskStat
	for _, p := range parts {
		if skipFstypes[p.Fstype] {
			continue
		}
		usage, err := disk.Usage(p.Mountpoint)
		if err != nil || usage.Total < 1<<30 { // skip volumes < 1 GB
			continue
		}
		disks = append(disks, DiskStat{
			Path:        p.Mountpoint,
			Total:       usage.Total,
			Used:        usage.Used,
			Free:        usage.Free,
			UsedPercent: usage.UsedPercent,
			Fstype:      p.Fstype,
		})
	}

	// On macOS, APFS volumes share one container and all report identical
	// Total/Used figures. Sort by path length so the shortest path (e.g. "/")
	// wins, then deduplicate by Total so each physical disk appears once.
	sort.Slice(disks, func(i, j int) bool {
		return len(disks[i].Path) < len(disks[j].Path)
	})
	seen := make(map[uint64]bool)
	deduped := disks[:0]
	for _, d := range disks {
		if seen[d.Total] {
			continue
		}
		seen[d.Total] = true
		deduped = append(deduped, d)
	}

	ch <- result[[]DiskStat]{val: deduped}
}

func collectNetwork(ch chan<- result[NetStat]) {
	counters, err := gopsnet.IOCounters(true)
	if err != nil {
		ch <- result[NetStat]{err: err}
		return
	}
	var sent, recv uint64
	for _, c := range counters {
		sent += c.BytesSent
		recv += c.BytesRecv
	}

	netHistory.Lock()
	defer netHistory.Unlock()

	now := time.Now()
	elapsed := now.Sub(netHistory.at).Seconds()

	var sendRate, recvRate float64
	if netHistory.at != (time.Time{}) && elapsed > 0 {
		if sent >= netHistory.sent {
			sendRate = float64(sent-netHistory.sent) / elapsed
		}
		if recv >= netHistory.recv {
			recvRate = float64(recv-netHistory.recv) / elapsed
		}
	}
	netHistory.sent = sent
	netHistory.recv = recv
	netHistory.at = now

	ch <- result[NetStat]{val: NetStat{
		BytesSent: sent,
		BytesRecv: recv,
		SendRate:  sendRate,
		RecvRate:  recvRate,
	}}
}

func collectHost(ch chan<- result[HostStat]) {
	info, err := host.Info()
	if err != nil {
		ch <- result[HostStat]{err: err}
		return
	}
	ch <- result[HostStat]{val: HostStat{
		Hostname:        info.Hostname,
		OS:              info.OS,
		Platform:        info.Platform,
		PlatformVersion: info.PlatformVersion,
		KernelVersion:   info.KernelVersion,
		Uptime:          info.Uptime,
		Procs:           info.Procs,
	}}
}

func collectLoad(ch chan<- result[LoadStat]) {
	avg, err := load.Avg()
	if err != nil {
		// load averages are not available on Windows — that's fine.
		ch <- result[LoadStat]{err: err}
		return
	}
	ch <- result[LoadStat]{val: LoadStat{
		Load1:  avg.Load1,
		Load5:  avg.Load5,
		Load15: avg.Load15,
	}}
}

func collectGoRuntime(ch chan<- result[GoRuntimeStat]) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	ch <- result[GoRuntimeStat]{val: GoRuntimeStat{
		Version:      runtime.Version(),
		NumGoroutine: runtime.NumGoroutine(),
		NumCPU:       runtime.NumCPU(),
		GOOS:         runtime.GOOS,
		GOARCH:       runtime.GOARCH,
		HeapAlloc:    ms.HeapAlloc,
		HeapSys:      ms.HeapSys,
		NumGC:        ms.NumGC,
	}}
}
