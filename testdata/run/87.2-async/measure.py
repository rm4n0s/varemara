"""One loopback connection with 64 warmups and a separate cold request."""
import ctypes
import os
from pathlib import Path
import statistics as stats
import subprocess
import sys
import time

root = Path(sys.argv[1])
cpus = sorted(os.sched_getaffinity(0))[:2]
assert len(cpus) == 2
print("CPUs", cpus, "4096 exchanges per run, 5 interleaved runs")
print("H1 has 6 silent peers. H2 has one TLS connection. MaxConns=16.")
print("CPU and RSS include client and server. Threads sampled after warmup.")
print("Allocations count allocations and growing resizes on Server.Memory or the explicit DB, pool and loop allocator.")
print("Medians per column. CV is population standard deviation / mean throughput.")
print("build mode payload setup_us cold_us req/s p50_us p99_us CPU_us/op RSS_KiB alloc/op threads failures CV_pct")


def trial(build, mode, size):
    exe = root / (("old-" if mode == "prior" else "new-") + build)
    if size in ("sql", "stream"):
        exe = root / ("mixed-" + build)
    cmd = ["taskset", "-c", ",".join(map(str, cpus)), "/usr/bin/time", "-o", str(root / "rss"), "-f", "%M", str(exe),
           "sync" if mode == "sync" else "async", size]
    with subprocess.Popen(cmd, stdin=subprocess.PIPE, stdout=subprocess.PIPE) as child:
        try:
            ready, pid, setup, cold = child.stdout.readline().split()
            assert ready == b"ready"
            threads = int(subprocess.check_output(
                ["ps", "-o", "nlwp=", "-p", str(int(pid))], timeout=5))
            clk = ctypes.c_int()
            assert ctypes.CDLL(None).clock_getcpuclockid(int(pid), ctypes.byref(clk)) == 0
            before = time.clock_gettime_ns(clk.value)
            child.stdin.write(b"1")
            child.stdin.flush()
            done, elapsed, allocations = child.stdout.readline().split()
            cpu = time.clock_gettime_ns(clk.value) - before
            assert done == b"done"
            child.stdin.write(b"2")
            child.stdin.flush()
            latencies = sorted(map(int, child.stdout))
            _, status, _ = os.wait4(child.pid, 0)
            child.returncode = os.waitstatus_to_exitcode(status)
            n = len(latencies)
            assert child.returncode == 0 and n == 4096 and int(elapsed) > 0
        except BaseException:
            child.kill()
            child.wait()
            raise
    return (int(setup)/1000, int(cold)/1000, n*1e9/int(elapsed),
            stats.median(latencies)/1000, latencies[99*n//100]/1000,
            cpu/n/1000, int((root / "rss").read_text()), int(allocations)/n, threads, 0)


for build in ["native", "gcc", "clang"]:
    for size in ["small", "large", "h2", "sql", "stream"]:
        modes = ["sync", "async"] + ([] if size in ("h2","sql","stream") else ["prior"])
        rows = {name: [] for name in modes}
        for _ in range(5):
            for mode in modes:
                rows[mode].append(trial(build, mode, size))
            modes = modes[1:] + modes[:1]
        for mode, data in rows.items():
            rate = [row[2] for row in data]
            print(build, mode, size, *(round(stats.median(col), 3) for col in zip(*data)),
                  round(100*stats.pstdev(rate)/stats.mean(rate), 2), flush=True)
