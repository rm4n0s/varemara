package build

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"
)

const (
	tagLTOOptions     = "LTOOptions"
	tagLTOStack       = "LTOStackUnavailable"
	tagLTOUnsupported = "LTOUnsupported"
)

// Apple's full LTO linker can fail to retain definitions referenced
// through runtime tables. ThinLTO keeps the individual object partitions.
func ltoFlag(t Target) string {
	if hasFrameworks(t) {
		return "-flto=thin"
	}
	return "-flto"
}

const ltoDefinition = "int f(int x) {return x+1;} int (*table[])(int)={f};"
const ltoCaller = "extern int (*table[])(int); int main(void) {return table[0](1)!=2;}"

// Static archives are a relocatable link. Their consumer may use an
// entirely different linker or have no plugin for the producer's IR.
func (o *Options) checkLTO(target Target) error {
	if !o.LTO {
		return nil
	}
	var reason string
	switch {
	case o.Checked:
		reason = "checked builds require independently compiled objects"
	case o.StrictC:
		reason = "strict C requires separate optimization boundaries"
	case o.Backend == BackendNative:
		reason = "the native backend does not invoke a C optimizer"
	case !o.Release:
		reason = "specify -release"
	case o.Sanitize || o.Threads:
		reason = "sanitizers use a separate optimization policy"
	case o.Lib == LibStatic:
		reason = "a static archive has no final link, use a shared library"
	case target.isWasm() || target.System == systemFree:
		reason = "use a hosted target"
	}
	if reason != "" {
		return errors.New(tagLTOOptions, "-lto: "+reason)
	}
	if o.asksStack() || o.Flow != "" || o.Profile != "" {
		return errors.New(tagLTOStack, "-lto cannot provide final per-function stack reports for -stack, -stack-limit, -flow or a safety profile")
	}
	return nil
}

// Probe the exact target driver for both halves of LTO. Some toolchains
// can write bitcode but cannot load their linker plugin. Never execute a
// cross-built probe or infer support from the name of the compiler.
func (o *Options) probeLTO(cc Compiler, target Target, work string) error {
	ctx := o.context()
	flag := ltoFlag(target)
	compile := func(out string) []string { return []string{"-Werror", flag, "-O2", "-c", "-x", "c", "-", "-o", out} }
	link := []string{"-Werror", flag, "-O2", "probe.o", "caller.o", "-o", "probe"}
	if o.Lib == LibShared {
		if hasFrameworks(target) {
			link = append(link, "-dynamiclib")
		} else {
			link = append(link, "-shared")
		}
	}
	for _, part := range []struct {
		name, out, text string
		args            []string
	}{
		{"compile", "probe.o", ltoDefinition, compile("probe.o")},
		{"compile", "caller.o", ltoCaller, compile("caller.o")},
		{"link", "probe", "", link},
	} {
		cmd := cc.tool(ctx, part.args...)
		cmd.Dir = work
		cmd.Env = ccEnv(cmd, work)
		cmd.Stdin = strings.NewReader(part.text)
		output, err := toolSaid(ctx, cmd)
		if stopped := goOn(ctx); stopped != nil {
			return stopped
		}
		info, statErr := os.Stat(filepath.Join(work, part.out))
		if err == nil {
			err = statErr
		}
		if err != nil {
			return errors.NewErr(tagLTOUnsupported, err).SetMetadata("cc", cc.Path, "target", target.String(), "stage", part.name, "output", "-lto: failed the "+part.name+" probe\n"+output)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return errors.New(tagLTOUnsupported, "-lto: empty "+part.name+" probe output", "cc", cc.Path, "target", target.String(), "stage", part.name)
		}
	}
	return nil
}
