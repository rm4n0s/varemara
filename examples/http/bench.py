"""Measure identical plain HTTP/1.1 exchanges against the example server."""

from concurrent.futures import ThreadPoolExecutor
from http.client import HTTPConnection
from statistics import median
import socket
import subprocess
import sys
import time


def measure(binary, mode, recording, workload, phase):
    server = subprocess.Popen([binary, "measure", mode, recording, phase],
                              stdin=subprocess.PIPE, stdout=subprocess.PIPE)
    clients = []

    def connection():
        c = HTTPConnection(address, timeout=12)
        clients.append(c)
        return c

    def request(c):
        begin = time.perf_counter_ns()
        c.request("GET", "/health")
        response = c.getresponse()
        assert response.status == 200 and response.read() == b"ok\n"
        return time.perf_counter_ns() - begin

    def issue(c):
        return [request(c) for _ in range(96)]

    try:
        address = server.stdout.readline().decode().strip()
        assert address.startswith("127.0.0.1:"), address
        active = [connection() for _ in range(4)]
        for c in active:
            request(c)
        held = []
        if workload == "idle":
            for _ in range(32):
                request(connection())
        elif workload in ("slow", "block"):
            for _ in range(2):
                c = connection()
                c.request("GET", "/" + workload)
                if workload == "block":
                    assert server.stdout.readline() == b"blocked\n"
                else:
                    # Wait for the first bytes, then stop reading.
                    assert c.sock.recv(1, socket.MSG_PEEK) == b"H"
                held.append(c)

        threads = int(subprocess.check_output(
            ["ps", "-o", "nlwp=", "-p", str(server.pid)], timeout=4))
        with ThreadPoolExecutor(4) as pool:
            begin = time.perf_counter_ns()
            samples = sorted(t for batch in pool.map(issue, active) for t in batch)
            elapsed = time.perf_counter_ns() - begin

        server.stdin.write(b"r")
        server.stdin.flush()
        for c in held:
            response = c.getresponse()
            want = b"done" if workload == "block" else b"x" * (4 << 20)
            assert response.status == 200 and response.read() == want
        for c in clients:
            c.close()
        output, _ = server.communicate(b"s", timeout=12)
        assert server.returncode == 0, server.returncode
        if phase == "memory":
            calls, peak, live, duplicates = map(int, output.split())
            assert (live, duplicates) == (0, 0), output
            return calls, peak
        assert not output, output
        return (threads, round(len(samples)*1e9/elapsed),
                round(median(samples)/1000), round(samples[len(samples)*99//100]/1000))
    finally:
        for c in clients:
            c.close()
        if server.poll() is None:
            server.kill()
            server.wait()


if __name__ == "__main__":

    print("workload recording mode threads req/s p50-us p99-us alloc+resize peak-bytes")
    for workload in ("short", "idle", "slow", "block"):
        for recording in ("off", "on"):
            for mode in ("default", "async"):
                params = sys.argv[1], mode, recording, workload
                trials = [measure(*params, "time") for _ in range(3)]
                timing = [median(column) for column in zip(*trials)]
                memory = measure(*params, "memory")
                print(workload, recording, mode, *timing, *memory, flush=True)
    print("Every reply matched. Tracking passes ended with no live blocks or double frees.")
