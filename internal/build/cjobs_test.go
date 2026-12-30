package build

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/errors"
)

// covers: VR-3495
func TestCWorkerBounds(t *testing.T) {
	for _, tt := range []struct {
		cpus           int
		ram            int64
		jobs           int
		shared, memory string
		want           int
	}{
		{8, 24576, 0, "", "", 8},
		{8, 24576, 3, "", "", 3},
		{8, 1024, 8, "", "", 1},
		{8, 24576, 8, "2", "", 2},
		{8, 24576, 8, "4", "1200", 2},
		{8, 24576, 8, "bad", "", 1},
		{8, 24576, 8, "0", "", 1},
		{8, 24576, 8, "", "bad", 1},
		{1, 0, 9, "", "", 1},
	} {
		n := workerLimit(tt.cpus, tt.ram, tt.jobs, tt.shared, tt.memory)
		if n != tt.want {
			t.Fatalf("%+v => %d", tt, n)
		}
		var active, peak, calls atomic.Int32
		gate := make(chan struct{})
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		err := runCJobs(ctx, 32, n, func(ctx context.Context, _ int) error {
			now := active.Add(1)
			defer active.Add(-1)
			for old := peak.Load(); old < now && !peak.CompareAndSwap(old, now); old = peak.Load() {
			}
			if int(calls.Add(1)) == n {
				close(gate)
			}
			select {
			case <-gate:
			case <-ctx.Done():
			}
			return goOn(ctx)
		})
		cancel()
		if err != nil || int(peak.Load()) != n || active.Load() != 0 || calls.Load() != 32 {
			t.Fatalf("%+v: %d active, peak %d, %d calls: %v", tt, active.Load(), peak.Load(), calls.Load(), err)
		}
	}
	if runtime.GOOS == "darwin" && hostMiB() < 1024 {
		t.Fatalf("memory probe: %d MiB", hostMiB())
	}
	t.Logf("host %d MiB, %d CPUs, planner allows %d compiler jobs", hostMiB(), runtime.GOMAXPROCS(0), Options{}.CWorkers())
}

func TestCWorkerErrors(t *testing.T) {
	for _, n := range []int{1, 2, 5} {
		ready := make(chan struct{})
		ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
		err := runCJobs(ctx, 30, n, func(ctx context.Context, i int) error {
			switch i {
			case 0:
				if n > 1 {
					select {
					case <-ready:
					case <-ctx.Done():
					}
				}
			case 1:
				close(ready)
			default:
				<-ctx.Done()
				return goOn(ctx)
			}
			return errors.New(TagCCFailed, "failure", "index", i)
		})
		cancel()
		meta := wantError(t, err, TagCCFailed, ".CCFailed")
		if meta["index"] != 0 {
			t.Fatal(meta)
		}
	}
	var log cOutput
	data := bytes.Repeat([]byte("d"), maxCCOutput*10)
	for range 4 {
		if n, err := log.Write(data); n != len(data) || err != nil {
			t.Fatal(n, err)
		}
	}
	if len(log.String()) != maxCCOutput+1 {
		t.Fatalf("retained %d", len(log.String()))
	}
}

func TestCWorkerCancel(t *testing.T) {
	o := driveC(t, "../../testdata/standalone/small")
	o.Jobs = 3
	t.Setenv("VAREMARA_C_JOBS", "3")
	pidFile := filepath.Join(t.TempDir(), "pids")
	t.Setenv("PIDS", pidFile)
	inspectCC(t, &o, `case " $* " in
 *" -c "*" ./"*) echo $$ >>"$PIDS"; exec sleep 60;;
esac`)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	o.Context = ctx
	done := make(chan struct{})
	go func() {
		defer close(done)
		for ctx.Err() == nil {
			if b, err := os.ReadFile(pidFile); err == nil && len(strings.Fields(string(b))) >= o.CWorkers() {
				cancel()
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	_, err := Build(o)
	cancel()
	<-done
	wantError(t, err, TagStopped, "goOn.Stopped")
	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	pids := strings.Fields(string(data))
	if len(pids) != o.CWorkers() {
		t.Fatalf("%d children, expected %d", len(pids), o.CWorkers())
	}
	for _, pid := range pids {
		n, e := strconv.Atoi(pid)
		if e != nil {
			t.Fatal(e)
		}
		if err := syscall.Kill(n, 0); err != syscall.ESRCH {
			t.Errorf("%s still active: %v", pid, err)
		}
	}
	if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
		t.Fatal("cancelled output", err)
	}
}

func TestCWorkerReproducible(t *testing.T) {
	t.Setenv("VAREMARA_C_JOBS", "4")
	o := driveC(t, "../../testdata/standalone/small")
	var files map[string]string
	var binary []byte
	for _, n := range []int{1, 4} {
		o.Jobs = n
		runDriver(t, o)
		runTreeProgram(t, o.Output, "42\n")
		b, err := os.ReadFile(o.Output)
		if err != nil {
			t.Fatal(err)
		}
		if files != nil {
			if len(files) != len(o.units.tree.files) || !bytes.Equal(b, binary) {
				t.Fatal("artifacts changed with -j")
			}
			for file, data := range files {
				if o.units.tree.files[file] != data {
					t.Fatal(file)
				}
			}
		}
		files, binary = o.units.tree.files, b
	}
}
