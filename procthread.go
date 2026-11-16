package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ThreadStats holds the scheduler statistics of one thread, or the sum over threads with the same name.
type ThreadStats struct {
	RunNs  uint64 // Time spent on a CPU, in nanoseconds.
	WaitNs uint64 // Time spent runnable on a run queue, waiting for a CPU, in nanoseconds.

	// Migrations is the number of times the thread was moved to another CPU.
	// HasMigrations is false if /proc/[pid]/task/[tid]/sched is not available (kernel without CONFIG_SCHED_DEBUG).
	Migrations    uint64
	HasMigrations bool
}

// ParseSchedstat parses the contents of a /proc/[pid]/task/[tid]/schedstat file.
// Format: "<run ns> <run queue wait ns> <timeslices>"
func ParseSchedstat(r io.Reader) (runNs, waitNs uint64, err error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, 0, fmt.Errorf("read error: %w", err)
	}

	fields := strings.Fields(string(data))
	if len(fields) < 2 {
		return 0, 0, fmt.Errorf("unexpected schedstat format: %q", strings.TrimSpace(string(data)))
	}

	if runNs, err = strconv.ParseUint(fields[0], 10, 64); err != nil {
		return 0, 0, fmt.Errorf("invalid run time: %w", err)
	}
	if waitNs, err = strconv.ParseUint(fields[1], 10, 64); err != nil {
		return 0, 0, fmt.Errorf("invalid wait time: %w", err)
	}

	return runNs, waitNs, nil
}

// ParseSchedMigrations returns the se.nr_migrations value from a /proc/[pid]/task/[tid]/sched file.
// The file is scheduler debug output without a stable format, so only this one line is parsed.
// Format of the line:
//
//	se.nr_migrations                             :                    1
func ParseSchedMigrations(r io.Reader) (uint64, error) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		key, value, found := strings.Cut(scanner.Text(), ":")
		if !found || strings.TrimSpace(key) != "se.nr_migrations" {
			continue
		}
		migrations, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid se.nr_migrations: %w", err)
		}
		return migrations, nil
	}

	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("scan error: %w", err)
	}

	return 0, fmt.Errorf("se.nr_migrations not found")
}

// ReadThreadStats reads scheduler statistics of the threads of a process whose name matches any of the
// patterns. Threads with the same name are summed, and the result is keyed by thread name.
func ReadThreadStats(procPath string, pid int, patterns []string) (map[string]*ThreadStats, error) {
	taskDir := filepath.Join(procPath, strconv.Itoa(pid), "task")
	entries, err := os.ReadDir(taskDir)
	if err != nil {
		return nil, err
	}

	result := make(map[string]*ThreadStats)
	// Number of threads per name, and how many of them had the migrations counter.
	threads := make(map[string]int)
	withMigrations := make(map[string]int)

	for _, entry := range entries {
		tidDir := filepath.Join(taskDir, entry.Name())

		// Threads can exit at any time, so read errors skip the thread.
		commData, err := os.ReadFile(filepath.Join(tidDir, "comm"))
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(commData))
		if !matchesAny(patterns, name) {
			continue
		}

		f, err := os.Open(filepath.Join(tidDir, "schedstat"))
		if err != nil {
			continue
		}
		runNs, waitNs, err := ParseSchedstat(f)
		_ = f.Close()
		if err != nil {
			continue
		}

		stats, ok := result[name]
		if !ok {
			stats = &ThreadStats{}
			result[name] = stats
		}
		stats.RunNs += runNs
		stats.WaitNs += waitNs
		threads[name]++

		if f, err := os.Open(filepath.Join(tidDir, "sched")); err == nil {
			migrations, err := ParseSchedMigrations(f)
			_ = f.Close()
			if err == nil {
				stats.Migrations += migrations
				withMigrations[name]++
			}
		}
	}

	// Report migrations only if every thread in the group had the counter, so a partial sum is not exported.
	for name, stats := range result {
		stats.HasMigrations = withMigrations[name] == threads[name]
	}

	return result, nil
}

// matchesAny reports whether the value matches any of the patterns.
func matchesAny(patterns []string, value string) bool {
	for _, pattern := range patterns {
		if matchPattern(pattern, value) {
			return true
		}
	}
	return false
}
