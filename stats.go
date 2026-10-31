package xrayclient

import (
	"context"
	"fmt"

	statsCommand "github.com/xtls/xray-core/app/stats/command"
)

type UsageStats struct {
	Download int64
	Upload   int64
}

type StatEntry struct {
	Name  string
	Value int64
}

type SysStats struct {
	NumGoroutine uint32
	NumGC        uint32
	Alloc        uint64
	TotalAlloc   uint64
	Sys          uint64
	Mallocs      uint64
	Frees        uint64
	LiveObjects  uint64
	PauseTotalNs uint64
	Uptime       uint32
}

func (c *XrayClient) GetUserUsage(email string, reset bool) (*UsageStats, error) {
	stub := statsCommand.NewStatsServiceClient(c.conn)

	download, err := stub.GetStats(context.Background(), &statsCommand.GetStatsRequest{
		Name:   fmt.Sprintf("user>>>%s>>>traffic>>>downlink", email),
		Reset_: reset,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}

	upload, err := stub.GetStats(context.Background(), &statsCommand.GetStatsRequest{
		Name:   fmt.Sprintf("user>>>%s>>>traffic>>>uplink", email),
		Reset_: reset,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}

	return &UsageStats{
		Download: download.Stat.Value,
		Upload:   upload.Stat.Value,
	}, nil
}

func (c *XrayClient) QueryStats(pattern string, reset bool) ([]StatEntry, error) {
	stub := statsCommand.NewStatsServiceClient(c.conn)
	resp, err := stub.QueryStats(context.Background(), &statsCommand.QueryStatsRequest{
		Pattern: pattern,
		Reset_:  reset,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}

	entries := make([]StatEntry, len(resp.Stat))
	for i, stat := range resp.Stat {
		entries[i] = StatEntry{Name: stat.Name, Value: stat.Value}
	}
	return entries, nil
}

func (c *XrayClient) GetSysStats() (*SysStats, error) {
	stub := statsCommand.NewStatsServiceClient(c.conn)
	resp, err := stub.GetSysStats(context.Background(), &statsCommand.SysStatsRequest{})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return &SysStats{
		NumGoroutine: resp.NumGoroutine,
		NumGC:        resp.NumGC,
		Alloc:        resp.Alloc,
		TotalAlloc:   resp.TotalAlloc,
		Sys:          resp.Sys,
		Mallocs:      resp.Mallocs,
		Frees:        resp.Frees,
		LiveObjects:  resp.LiveObjects,
		PauseTotalNs: resp.PauseTotalNs,
		Uptime:       resp.Uptime,
	}, nil
}
