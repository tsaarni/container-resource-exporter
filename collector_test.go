package main

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

const testPID = "4242"

// newTestCollector creates fake cgroup and proc trees for one container and returns a collector
// whose discovery returns that container.
func newTestCollector(t *testing.T) (*Collector, Container) {
	t.Helper()
	root := t.TempDir()

	files := map[string]string{
		"cgroup/kubepods/cri-containerd-abc123.scope/memory.current": "1048576\n",
		"cgroup/kubepods/cri-containerd-abc123.scope/cpu.stat":       "usage_usec 2500000\nuser_usec 2000000\nsystem_usec 500000\n",
		"cgroup/kubepods/cri-containerd-abc123.scope/cpu.max":        "max 100000\n",
		"cgroup/kubepods/cri-containerd-abc123.scope/io.stat":        "8:0 rbytes=10 wbytes=20 rios=1 wios=2 dbytes=0 dios=0\n",
		"proc/" + testPID + "/smaps":                                 "00400000-00401000 r-xp 00000000 00:01 123 /bin/app\nSize: 4 kB\nRss: 4 kB\n",
		"proc/" + testPID + "/io":                                    "rchar: 100\nwchar: 200\nsyscr: 1\nsyscw: 2\nread_bytes: 0\nwrite_bytes: 0\n",
		"proc/" + testPID + "/mountinfo":                             "36 25 0:32 / /data rw,relatime shared:1 - ext4 /dev/sda1 rw\n",
		"proc/" + testPID + "/root/data/file.txt":                    "hello",
		// CPU pressure and cpuset.
		"cgroup/kubepods/cri-containerd-abc123.scope/cpu.pressure":          "some avg10=0.00 avg60=0.00 avg300=0.00 total=2500000\nfull avg10=0.00 avg60=0.00 avg300=0.00 total=1000000\n",
		"cgroup/kubepods/cri-containerd-abc123.scope/cpuset.cpus.effective": "2-5\n",
		// Main thread, not matched by the thread pattern.
		"proc/" + testPID + "/task/4242/comm":      "app\n",
		"proc/" + testPID + "/task/4242/schedstat": "9000000000 9000000000 900\n",
		"proc/" + testPID + "/task/4242/sched":     "app (4242, #threads: 5)\n---\nse.nr_migrations : 90\n",
		// Worker with all files.
		"proc/" + testPID + "/task/4243/comm":      "wrk:worker_0\n",
		"proc/" + testPID + "/task/4243/schedstat": "1500000000 250000000 100\n",
		"proc/" + testPID + "/task/4243/sched": "wrk:worker_0 (4243, #threads: 5)\n" +
			"-------------------------------------------------------------------\n" +
			"se.exec_start                                :    2947869677.946568\n" +
			"se.nr_migrations                             :                    1\n" +
			"nr_switches                                  :                47357\n",
		// Worker without the sched file (kernel without CONFIG_SCHED_DEBUG).
		"proc/" + testPID + "/task/4244/comm":      "wrk:worker_1\n",
		"proc/" + testPID + "/task/4244/schedstat": "2000000000 0 50\n",
		// Two threads with the same name are summed.
		"proc/" + testPID + "/task/4245/comm":      "wrk:pool\n",
		"proc/" + testPID + "/task/4245/schedstat": "1000000000 100000000 10\n",
		"proc/" + testPID + "/task/4245/sched":     "se.nr_migrations : 3\n",
		"proc/" + testPID + "/task/4246/comm":      "wrk:pool\n",
		"proc/" + testPID + "/task/4246/schedstat": "500000000 50000000 5\n",
		"proc/" + testPID + "/task/4246/sched":     "se.nr_migrations : 4\n",
		// Same-name group where only one thread has the sched file: no migrations series for the group.
		"proc/" + testPID + "/task/4247/comm":      "wrk:mixed\n",
		"proc/" + testPID + "/task/4247/schedstat": "100000000 10000000 1\n",
		"proc/" + testPID + "/task/4247/sched":     "se.nr_migrations : 5\n",
		"proc/" + testPID + "/task/4248/comm":      "wrk:mixed\n",
		"proc/" + testPID + "/task/4248/schedstat": "100000000 10000000 1\n",
		// Unparsable schedstat: the thread is skipped.
		"proc/" + testPID + "/task/4249/comm":      "wrk:bad\n",
		"proc/" + testPID + "/task/4249/schedstat": "garbage\n",
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	config := &Config{Paths: PathsConfig{
		Cgroup: filepath.Join(root, "cgroup"),
		Proc:   filepath.Join(root, "proc"),
	}}
	container := Container{
		ID:              "abc123",
		Namespace:       "default",
		Pod:             "app-pod",
		Container:       "app",
		PIDs:            []ProcessInfo{{PID: 4242, NSPID: 1, Comm: "app"}},
		MountpointPaths: []string{"/data"},
		FileMetricPaths: []string{"/data/*.txt"},
		ThreadPatterns:  []string{"wrk:*"},
	}
	discover := func(context.Context) ([]Container, error) { return []Container{container}, nil }
	return NewCollector(config, discover), container
}

// gather registers the collector with a pedantic registry, which also verifies that every
// collected metric matches a descriptor returned by Describe.
func gather(t *testing.T, c *Collector) ([]*dto.MetricFamily, error) {
	t.Helper()
	reg := prometheus.NewPedanticRegistry()
	if err := reg.Register(c); err != nil {
		t.Fatal(err)
	}
	return reg.Gather()
}

func findFamily(mfs []*dto.MetricFamily, name string) *dto.MetricFamily {
	for _, mf := range mfs {
		if mf.GetName() == name {
			return mf
		}
	}
	return nil
}

func TestCollect(t *testing.T) {
	c, _ := newTestCollector(t)
	mfs, err := gather(t, c)
	if err != nil {
		t.Fatalf("gather failed: %v", err)
	}

	tests := []struct {
		name  string
		typ   dto.MetricType
		value float64
	}{
		{"cgroup_memory_current_bytes", dto.MetricType_GAUGE, 1048576},
		{"cgroup_cpu_usage_seconds_total", dto.MetricType_COUNTER, 2.5},
		{"cgroup_cpu_max_quota_microseconds", dto.MetricType_GAUGE, -1},
		{"cgroup_io_read_bytes", dto.MetricType_GAUGE, 10},
		{"process_smaps_rss_bytes", dto.MetricType_GAUGE, 4096},
		{"process_io_rchar_bytes", dto.MetricType_GAUGE, 100},
		{"container_file_size_bytes", dto.MetricType_GAUGE, 5},
		{"cgroup_cpu_pressure_some_seconds_total", dto.MetricType_COUNTER, 2.5},
		{"cgroup_cpu_pressure_full_seconds_total", dto.MetricType_COUNTER, 1},
		{"cgroup_cpuset_cpus_effective_info", dto.MetricType_GAUGE, 1},
	}
	for _, tt := range tests {
		mf := findFamily(mfs, tt.name)
		if mf == nil {
			t.Errorf("%s: missing", tt.name)
			continue
		}
		if mf.GetType() != tt.typ {
			t.Errorf("%s: type %v, want %v", tt.name, mf.GetType(), tt.typ)
		}
		m := mf.GetMetric()[0]
		got := m.GetGauge().GetValue()
		if tt.typ == dto.MetricType_COUNTER {
			got = m.GetCounter().GetValue()
		}
		if got != tt.value {
			t.Errorf("%s: value %v, want %v", tt.name, got, tt.value)
		}
	}

	if findFamily(mfs, "container_mountpoint_capacity_bytes") == nil {
		t.Error("container_mountpoint_capacity_bytes: missing")
	}

	if got := labelValue(findFamily(mfs, "cgroup_cpuset_cpus_effective_info").GetMetric()[0], "cpus"); got != "2-5" {
		t.Errorf("cgroup_cpuset_cpus_effective_info: cpus label %q, want %q", got, "2-5")
	}
}

func labelValue(m *dto.Metric, name string) string {
	for _, l := range m.GetLabel() {
		if l.GetName() == name {
			return l.GetValue()
		}
	}
	return ""
}

// counterByThread returns the counter values of a metric family keyed by the thread label.
func counterByThread(mf *dto.MetricFamily) map[string]float64 {
	values := make(map[string]float64)
	for _, m := range mf.GetMetric() {
		values[labelValue(m, "thread")] = m.GetCounter().GetValue()
	}
	return values
}

func TestCollectThreads(t *testing.T) {
	c, _ := newTestCollector(t)
	mfs, err := gather(t, c)
	if err != nil {
		t.Fatalf("gather failed: %v", err)
	}

	tests := []struct {
		name string
		want map[string]float64
	}{
		{"process_thread_cpu_seconds_total", map[string]float64{"wrk:worker_0": 1.5, "wrk:worker_1": 2, "wrk:pool": 1.5, "wrk:mixed": 0.2}},
		{"process_thread_cpu_wait_seconds_total", map[string]float64{"wrk:worker_0": 0.25, "wrk:worker_1": 0, "wrk:pool": 0.15, "wrk:mixed": 0.02}},
		// wrk:worker_1 has no sched file, and only one thread of wrk:mixed has it, so neither has a migrations series.
		{"process_thread_cpu_migrations_total", map[string]float64{"wrk:worker_0": 1, "wrk:pool": 7}},
	}
	for _, tt := range tests {
		mf := findFamily(mfs, tt.name)
		if mf == nil {
			t.Errorf("%s: missing", tt.name)
			continue
		}
		if mf.GetType() != dto.MetricType_COUNTER {
			t.Errorf("%s: type %v, want counter", tt.name, mf.GetType())
		}
		got := counterByThread(mf)
		if len(got) != len(tt.want) {
			t.Errorf("%s: got series %v, want %v", tt.name, got, tt.want)
		}
		for thread, want := range tt.want {
			if v, ok := got[thread]; !ok || math.Abs(v-want) > 1e-9 {
				t.Errorf("%s{thread=%q}: got %v (present %v), want %v", tt.name, thread, v, ok, want)
			}
		}
	}
}

func TestCollectThreadsNotConfigured(t *testing.T) {
	c, container := newTestCollector(t)
	container.ThreadPatterns = nil
	c.discover = func(context.Context) ([]Container, error) { return []Container{container}, nil }

	mfs, err := gather(t, c)
	if err != nil {
		t.Fatalf("gather failed: %v", err)
	}
	for _, name := range []string{"process_thread_cpu_seconds_total", "process_thread_cpu_wait_seconds_total", "process_thread_cpu_migrations_total"} {
		if findFamily(mfs, name) != nil {
			t.Errorf("%s: present without collect.threads", name)
		}
	}
}

func TestParseSchedstat(t *testing.T) {
	run, wait, err := ParseSchedstat(strings.NewReader("3199444923 802119725 47357\n"))
	if err != nil || run != 3199444923 || wait != 802119725 {
		t.Errorf("got run=%d wait=%d err=%v", run, wait, err)
	}

	for _, input := range []string{"", "123\n", "abc 1 2\n"} {
		if _, _, err := ParseSchedstat(strings.NewReader(input)); err == nil {
			t.Errorf("input %q: expected error", input)
		}
	}
}

func TestParseSchedMigrations(t *testing.T) {
	if _, err := ParseSchedMigrations(strings.NewReader("se.exec_start : 1.0\nnr_switches : 5\n")); err == nil {
		t.Error("expected error when se.nr_migrations is missing")
	}
}

func TestReadPressureTotalsWithoutFull(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "cpu.pressure"), []byte("some avg10=0.00 avg60=0.00 avg300=0.00 total=42\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	totals, err := (&CGroup{path: dir}).ReadPressureTotals("cpu.pressure")
	if err != nil {
		t.Fatal(err)
	}
	if totals.Some != 42 || totals.HasFull {
		t.Errorf("got %+v, want Some=42 and no full", totals)
	}
}

func TestCollectDropsDisappearedContainers(t *testing.T) {
	c, container := newTestCollector(t)
	present := true
	c.discover = func(context.Context) ([]Container, error) {
		if present {
			return []Container{container}, nil
		}
		return nil, nil
	}

	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(c)

	mfs, err := reg.Gather()
	if err != nil || findFamily(mfs, "cgroup_memory_current_bytes") == nil {
		t.Fatalf("expected series while container exists, err=%v", err)
	}

	present = false
	mfs, err = reg.Gather()
	if err != nil {
		t.Fatalf("gather failed: %v", err)
	}
	if len(mfs) != 0 {
		t.Errorf("expected no series after container disappeared, got %d families", len(mfs))
	}
}

func TestCollectDiscoveryErrorFailsScrape(t *testing.T) {
	c, _ := newTestCollector(t)
	c.discover = func(context.Context) ([]Container, error) { return nil, errors.New("cri unavailable") }

	if _, err := gather(t, c); err == nil {
		t.Fatal("expected gather to fail when discovery fails")
	}
}

func TestThreadPatternsMergedFromFilters(t *testing.T) {
	config := &Config{Filters: []ContainerFilter{
		{Namespace: "ns", Pod: "*", Container: "*", Command: "*", Collect: CollectConfig{Threads: []string{"wrk:*"}}},
		{Namespace: "ns", Pod: "envoy-*", Container: "envoy", Command: "*", Collect: CollectConfig{Threads: []string{"dog:*"}}},
		{Namespace: "other", Pod: "*", Container: "*", Command: "*", Collect: CollectConfig{Threads: []string{"other:*"}}},
	}}

	got := config.ThreadPatterns("ns", "envoy-1", "envoy")
	if want := []string{"wrk:*", "dog:*"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestValidatePatterns(t *testing.T) {
	valid := &Config{Filters: []ContainerFilter{
		{Namespace: "*", Pod: "envoy-*", Container: "envoy", Command: "envoy", Collect: CollectConfig{Threads: []string{"wrk:*", "dog:[a-z]*"}}},
	}}
	if err := valid.validatePatterns(); err != nil {
		t.Errorf("valid config: unexpected error %v", err)
	}

	tests := []struct {
		name   string
		filter ContainerFilter
		want   string
	}{
		{"namespace", ContainerFilter{Namespace: "ns[", Pod: "*", Container: "*", Command: "*"}, "filters[0].namespace"},
		{"pod", ContainerFilter{Namespace: "*", Pod: "[a-", Container: "*", Command: "*"}, "filters[0].pod"},
		{"command", ContainerFilter{Namespace: "*", Pod: "*", Container: "*", Command: "envoy\\"}, "filters[0].command"},
		{"threads", ContainerFilter{Namespace: "*", Pod: "*", Container: "*", Command: "*", Collect: CollectConfig{Threads: []string{"wrk:*", "wrk:["}}}, "filters[0].collect.threads"},
	}
	for _, tt := range tests {
		err := (&Config{Filters: []ContainerFilter{tt.filter}}).validatePatterns()
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got error %v, want one mentioning %q", tt.name, err, tt.want)
		}
	}
}
