# Supported Metrics

This document describes all metrics exported by `container-resource-exporter`.

## Cgroup v2 Metrics

These metrics are based on Linux cgroup v2 and are available for each Kubernetes namespace, pod, and container. The exporter reads these files from the path configured in `paths.cgroup` (defaults to `/sys/fs/cgroup`).

The `(from ...)` in descriptions tells the source for the metric within the Linux cgroup v2 filesystem:
- Single file: `(from memory.current)` - metric is read directly from the cgroup v2 `memory.current` file.
- Field from file: `(from memory.stat:anon)` - metric is read from the `anon` field in the cgroup v2 `memory.stat` file.

### Memory Metrics

Labels: `namespace`, `pod`, `container`

| Metric Name | Type | Description |
|---|---|---|
| `cgroup_memory_current_bytes` | Gauge | Total memory currently used by the cgroup and its descendants, in bytes (from `memory.current`). |
| `cgroup_memory_peak_bytes` | Gauge | Maximum memory usage recorded for the cgroup and its descendants since creation or last reset (from `memory.peak`). |
| `cgroup_memory_low_bytes` | Gauge | Best-effort memory protection threshold below which memory is not reclaimed (from `memory.low`). |
| `cgroup_memory_high_bytes` | Gauge | Memory usage throttle limit above which processes are throttled and put under reclaim pressure (from `memory.high`). |
| `cgroup_memory_max_bytes` | Gauge | Hard memory usage limit for the cgroup; exceeding this may trigger OOM killer (from `memory.max`). |
| `cgroup_memory_stat_anon_bytes` | Gauge | Amount of memory used in anonymous mappings such as brk(), sbrk(), and mmap(MAP_ANONYMOUS) (from `memory.stat:anon`). |
| `cgroup_memory_stat_file_bytes` | Gauge | Amount of memory used to cache filesystem data, including tmpfs and shared memory (from `memory.stat:file`). |
| `cgroup_memory_stat_shmem_bytes` | Gauge | Amount of cached filesystem data that is swap-backed, such as tmpfs, shm segments, and shared anonymous mmap()s (from `memory.stat:shmem`). |
| `cgroup_memory_stat_kernel_bytes` | Gauge | Total kernel memory usage, including kernel_stack, pagetables, percpu, vmalloc, and slab (from `memory.stat:kernel`). |
| `cgroup_memory_stat_slab_bytes` | Gauge | Amount of memory used for storing in-kernel data structures (from `memory.stat:slab`). |
| `cgroup_memory_stat_slab_reclaimable_bytes` | Gauge | Part of slab memory that might be reclaimed, such as dentries and inodes (from `memory.stat:slab_reclaimable`). |
| `cgroup_memory_stat_slab_unreclaimable_bytes` | Gauge | Part of slab memory that cannot be reclaimed on memory pressure (from `memory.stat:slab_unreclaimable`). |
| `cgroup_memory_stat_pagetables_bytes` | Gauge | Amount of memory allocated for page tables (from `memory.stat:pagetables`). |
| `cgroup_memory_stat_kernel_stack_bytes` | Gauge | Amount of memory allocated to kernel stacks (from `memory.stat:kernel_stack`). |
| `cgroup_memory_stat_active_anon_bytes` | Gauge | Amount of active anonymous memory on the internal memory management lists (from `memory.stat:active_anon`). |
| `cgroup_memory_stat_inactive_anon_bytes` | Gauge | Amount of inactive anonymous memory on the internal memory management lists (from `memory.stat:inactive_anon`). |
| `cgroup_memory_stat_active_file_bytes` | Gauge | Amount of active file-backed memory on the internal memory management lists (from `memory.stat:active_file`). |
| `cgroup_memory_stat_inactive_file_bytes` | Gauge | Amount of inactive file-backed memory on the internal memory management lists (from `memory.stat:inactive_file`). |
| `cgroup_memory_stat_unevictable_bytes` | Gauge | Amount of unevictable memory (from `memory.stat:unevictable`). |
| `cgroup_memory_stat_pgfault_total` | Counter | Total number of page faults incurred by the cgroup (from `memory.stat:pgfault`). |
| `cgroup_memory_stat_pgmajfault_total` | Counter | Number of major page faults incurred by the cgroup (from `memory.stat:pgmajfault`). |

### CPU Metrics

Labels: `namespace`, `pod`, `container`

| Metric Name | Type | Description |
|---|---|---|
| `cgroup_cpu_usage_seconds_total` | Counter | Total CPU time consumed by all processes in the cgroup, in seconds (from `cpu.stat:usage_usec`). |
| `cgroup_cpu_user_seconds_total` | Counter | Total user mode CPU time consumed by the cgroup, in seconds (from `cpu.stat:user_usec`). |
| `cgroup_cpu_system_seconds_total` | Counter | Total system (kernel) mode CPU time consumed by the cgroup, in seconds (from `cpu.stat:system_usec`). |
| `cgroup_cpu_nr_periods_total` | Counter | Number of enforcement intervals (periods) for CPU bandwidth (from `cpu.stat:nr_periods`). |
| `cgroup_cpu_nr_throttled_total` | Counter | Number of periods in which the cgroup was throttled due to CPU quota (from `cpu.stat:nr_throttled`). |
| `cgroup_cpu_throttled_seconds_total` | Counter | Total time duration in seconds that the cgroup was throttled due to CPU quota (from `cpu.stat:throttled_usec`). |
| `cgroup_cpu_max_quota_microseconds` | Gauge | CPU time in microseconds that the cgroup can consume per period; -1 means no limit (from `cpu.max`). |
| `cgroup_cpu_max_period_microseconds` | Gauge | Length of the CPU bandwidth period in microseconds (from `cpu.max`). |

> **Note:** Quota ÷ period = CPU limit in cores. For example, quota 200000 with period 100000 means a 2-core limit. These values reflect the Kubernetes `resources.limits.cpu` setting.

### CPU Pressure and Cpuset Metrics

Labels: `namespace`, `pod`, `container`, and additionally `cpus` for `cgroup_cpuset_cpus_effective_info`

| Metric Name | Type | Description |
|---|---|---|
| `cgroup_cpu_pressure_some_seconds_total` | Counter | Time in seconds during which at least one process in the container was ready to run but had to wait for a CPU (from `cpu.pressure:some`). |
| `cgroup_cpu_pressure_full_seconds_total` | Counter | Time in seconds during which all processes in the container that had work to do were waiting for a CPU, so the container made no progress (from `cpu.pressure:full`). |
| `cgroup_cpuset_cpus_effective_info` | Gauge | Always 1. The `cpus` label lists the CPUs the container may run on, for example `2-5` (from `cpuset.cpus.effective`). |

> **Note:** CPU pressure grows both when the node's CPUs are busy with other work and when the container reaches its CPU limit. Compare it with `cgroup_cpu_throttled_seconds_total` to see which. The `cpus` label shows whether the container has CPUs of its own: with the Kubernetes CPU Manager `static` policy, Guaranteed pods that request whole CPUs get CPUs that no other pod uses.

### PID Metrics

Labels: `namespace`, `pod`, `container`

| Metric Name | Type | Description |
|---|---|---|
| `cgroup_pids_current` | Gauge | Number of processes currently in the cgroup and its descendants (from `pids.current`). |
| `cgroup_pids_max` | Gauge | Hard limit on the number of processes allowed in the cgroup (from `pids.max`). |
| `cgroup_pids_peak` | Gauge | Maximum number of processes ever present in the cgroup and its descendants (from `pids.peak`). |

### I/O Metrics

Labels: `namespace`, `pod`, `container`, `major`, `minor`

These metrics are read from the cgroup v2 `io.stat` file, which provides per-device block I/O statistics. The `major` and `minor` labels identify the block device.

| Metric Name | Type | Description |
|---|---|---|
| `cgroup_io_read_bytes` | Gauge | Total number of bytes read from the block device by the cgroup (from `io.stat:rbytes`). |
| `cgroup_io_write_bytes` | Gauge | Total number of bytes written to the block device by the cgroup (from `io.stat:wbytes`). |
| `cgroup_io_read_ops` | Gauge | Total number of read I/O operations issued to the block device by the cgroup (from `io.stat:rios`). |
| `cgroup_io_write_ops` | Gauge | Total number of write I/O operations issued to the block device by the cgroup (from `io.stat:wios`). |
| `cgroup_io_discard_bytes` | Gauge | Total number of bytes discarded (TRIM) on the block device by the cgroup (from `io.stat:dbytes`). |
| `cgroup_io_discard_ops` | Gauge | Total number of discard I/O operations issued to the block device by the cgroup (from `io.stat:dios`). |

## Smaps Metrics

These metrics provide detailed per-process memory mapping information for all containers being monitored.
Smaps metrics are read from the Linux `/proc/<pid>/smaps` file, using the path configured in `paths.proc` (defaults to `/proc`).

The `(from ...)` in descriptions tells the source of the metric within the `smaps` file.

The `path` label in smaps metrics refers to the file path associated with each memory mapping in a process.
It can contain:
- A real file path (e.g., `/usr/lib/x86_64-linux-gnu/libc.so.6`) - the file backing the memory mapping
- `[anon]` - for anonymous memory mappings (heap, stack, mmap with MAP_ANONYMOUS)

This label allows you to break down memory usage by the files or memory types being used. For example, you can see metrics showing how much memory a shared library is consuming or how much memory is allocated to the heap.

Labels: `namespace`, `pod`, `container`, `host_pid`, `ns_pid`, `comm`, `path`

| Metric Name | Type | Description |
|---|---|---|
| `process_smaps_size_bytes` | Gauge | Total size of the memory mapping in bytes (from `Size`). |
| `process_smaps_rss_bytes` | Gauge | Resident Set Size: amount of the mapping currently resident in RAM in bytes (from `Rss`). |
| `process_smaps_pss_bytes` | Gauge | Proportional Set Size: mapping's share of RAM, divided by number of processes sharing each page in bytes (from `Pss`). |
| `process_smaps_pss_dirty_bytes` | Gauge | Proportional Set Size of dirty pages in the mapping in bytes (from `Pss_Dirty`). |
| `process_smaps_shared_clean_bytes` | Gauge | Amount of clean shared pages in the mapping in bytes (from `Shared_Clean`). |
| `process_smaps_shared_dirty_bytes` | Gauge | Amount of dirty shared pages in the mapping in bytes (from `Shared_Dirty`). |
| `process_smaps_private_clean_bytes` | Gauge | Amount of clean private pages in the mapping in bytes (from `Private_Clean`). |
| `process_smaps_private_dirty_bytes` | Gauge | Amount of dirty private pages in the mapping in bytes (from `Private_Dirty`). |
| `process_smaps_referenced_bytes` | Gauge | Amount of memory in the mapping currently marked as referenced or accessed in bytes (from `Referenced`). |
| `process_smaps_anonymous_bytes` | Gauge | Amount of memory in the mapping that does not belong to any file in bytes (from `Anonymous`). |
| `process_smaps_lazyfree_bytes` | Gauge | Amount of memory in the mapping marked by madvise(MADV_FREE), to be freed under memory pressure in bytes (from `LazyFree`). |
| `process_smaps_anon_hugepages_bytes` | Gauge | Amount of memory in the mapping backed by transparent hugepages in bytes (from `AnonHugePages`). |
| `process_smaps_shmem_pmdmapped_bytes` | Gauge | Amount of shared (shmem/tmpfs) memory in the mapping backed by huge pages in bytes (from `ShmemPmdMapped`). |
| `process_smaps_shared_hugetlb_bytes` | Gauge | Amount of memory in the mapping backed by hugetlbfs pages and shared in bytes (from `Shared_Hugetlb`). |
| `process_smaps_private_hugetlb_bytes` | Gauge | Amount of memory in the mapping backed by hugetlbfs pages and private in bytes (from `Private_Hugetlb`). |
| `process_smaps_swap_bytes` | Gauge | Amount of would-be-anonymous memory in the mapping that is swapped out in bytes (from `Swap`). |
| `process_smaps_swap_pss_bytes` | Gauge | Proportional share of swap space used by the mapping in bytes (from `SwapPss`). |
| `process_smaps_kernel_page_size_bytes` | Gauge | Kernel page size used for the mapping in bytes (from `KernelPageSize`). |
| `process_smaps_mmu_page_size_bytes` | Gauge | MMU page size used for the mapping in bytes (from `MMUPageSize`). |
| `process_smaps_locked_bytes` | Gauge | Amount of memory in the mapping that is locked in RAM in bytes (from `Locked`). |

## Process I/O Metrics

These metrics provide per-process I/O statistics for all containers being monitored.
Process I/O metrics are read from `/proc/<pid>/io`, using the path configured in `paths.proc` (defaults to `/proc`).

The `(from ...)` in descriptions tells the source of the metric within the `/proc/[pid]/io` file.

Labels: `namespace`, `pod`, `container`, `host_pid`, `ns_pid`, `comm`

| Metric Name | Type | Description |
|---|---|---|
| `process_io_rchar_bytes` | Gauge | Total bytes read via read-like syscalls, including those served from page cache (from `rchar`). |
| `process_io_wchar_bytes` | Gauge | Total bytes written via write-like syscalls, including those that do not hit storage (from `wchar`). |
| `process_io_syscr` | Gauge | Total number of read I/O syscalls (from `syscr`). |
| `process_io_syscw` | Gauge | Total number of write I/O syscalls (from `syscw`). |
| `process_io_read_bytes` | Gauge | Total bytes that actually resulted in block device I/O for reads (from `read_bytes`). |
| `process_io_write_bytes` | Gauge | Total bytes that actually resulted in block device I/O for writes (from `write_bytes`). |

## Thread CPU Metrics

These metrics show how the threads of a multi-threaded process use the CPUs, for example whether the worker threads of Envoy get equal CPU time, have to wait for a CPU, or keep moving between CPUs.
They are read from `/proc/<pid>/task/<tid>/`, using the path configured in `paths.proc` (defaults to `/proc`).

Configured via the optional `filters[].collect.threads` field, a list of thread name patterns.
The `thread` label is the thread name, at most 15 characters.
Threads of one process that have the same name are added together into one series.

Labels: `namespace`, `pod`, `container`, `host_pid`, `ns_pid`, `comm`, `thread`

| Metric Name | Type | Description |
|---|---|---|
| `process_thread_cpu_seconds_total` | Counter | Time in seconds the thread ran on a CPU (from `schedstat` field 1). |
| `process_thread_cpu_wait_seconds_total` | Counter | Time in seconds the thread was ready to run but waited for a CPU, including time the container was held back by its CPU limit (from `schedstat` field 2). |
| `process_thread_cpu_migrations_total` | Counter | Number of times the kernel moved the thread to another CPU. Does not increase for a thread pinned to one CPU (from `sched:se.nr_migrations`). |

> **Note:** Use patterns that match only the threads you need, such as `wrk:*` for Envoy workers, because each matching thread name adds series. If one thread of a same-name group exits, the summed value drops, and `rate()` shows a false spike. `process_thread_cpu_migrations_total` is not available on some older kernels.

## Disk (Filesystem) Metrics

These metrics provide filesystem space usage for each mountpoint visible to the container.
The data is obtained by parsing `/proc/<pid>/mountinfo` (using the path configured in `paths.proc`, which defaults to `/proc`) and calling `statfs` on each mount.

Configured via the optional `filters[].collect.mountpoints` field on each filter entry.


Labels: `namespace`, `pod`, `container`, `mountpoint`, `fstype`, `device`

| Metric Name | Type | Description |
|---|---|---|
| `container_mountpoint_capacity_bytes` | Gauge | Total capacity of the filesystem at the mountpoint in bytes (`f_blocks * f_bsize`). |
| `container_mountpoint_available_bytes` | Gauge | Available space on the filesystem at the mountpoint in bytes (`f_bavail * f_bsize`). |
| `container_mountpoint_used_bytes` | Gauge | Used space on the filesystem at the mountpoint in bytes (`capacity - available`). |

## File Size Metrics

These metrics track file sizes within containers.
Configured via the optional `filters[].collect.files` field on each filter entry.
Supports wildcards. The data is obtained by calling `stat` on each matching file via `/proc/<pid>/root/` (using the path configured in `paths.proc`, which defaults to `/proc`).

When a wildcard matches multiple files, the metric value is the **sum** of all matching files.
The `path` label contains the configured pattern (not the resolved file paths).

Labels: `namespace`, `pod`, `container`, `path`

| Metric Name | Type | Description |
|---|---|---|
| `container_file_size_bytes` | Gauge | Total apparent size of files matching the pattern in bytes (`st_size` from stat). |
| `container_file_disk_usage_bytes` | Gauge | Total actual disk space used by files matching the pattern in bytes (`st_blocks * 512` from stat). |

## References

- [Linux cgroup v2 documentation](https://docs.kernel.org/admin-guide/cgroup-v2.html)
- [Linux /proc filesystem documentation](https://docs.kernel.org/filesystems/proc.html)
