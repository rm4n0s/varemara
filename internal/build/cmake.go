package build

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// cmQuote protects a single literal argument. The variable expansions
// in the recipe are our own.
func cmQuote(s string) string {
	return "\"" + strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "$", "\\$", ";", "\\;").Replace(s) + "\""
}

func (t *cTree) cmake(i sourceIndex) string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	line("cmake_minimum_required(VERSION 3.20)")
	system := map[string]string{"darwin": "Darwin", "linux": "Linux", "android": "Android", "windows": "Windows"}[t.target.System]
	if hasFrameworks(t.target) {
		oldest := oldestMacOS
		if t.target.ios() {
			oldest = oldestIOS
			system = "iOS"
			line("set(CMAKE_SYSTEM_NAME iOS)")
			sdk := "iphoneos"
			if t.target.String() == TargetSimulator {
				sdk = "iphonesimulator"
			}
			line("set(CMAKE_OSX_SYSROOT %s CACHE STRING \"Apple SDK\")", sdk)
		}
		minimum := i.MinOS
		if minimum == "" {
			minimum = strconv.Itoa(oldest) + ".0"
		}
		line("set(CMAKE_OSX_DEPLOYMENT_TARGET %s CACHE STRING \"Oldest supported system\" FORCE)", cmQuote(minimum))
		line("set(CMAKE_OSX_ARCHITECTURES %s CACHE STRING \"Project processor\" FORCE)", machArch[t.target.Processor])
		line(`if(IS_ABSOLUTE "${CMAKE_OSX_SYSROOT}" AND NOT IS_DIRECTORY "${CMAKE_OSX_SYSROOT}")`)
		line(`  message(FATAL_ERROR "Missing Apple SDK ${CMAKE_OSX_SYSROOT}")`)
		line("endif()")
	}
	if i.AndroidAPI != 0 {
		line("set(ANDROID_PLATFORM android-%d CACHE STRING \"Minimum API\" FORCE)", i.AndroidAPI)
	}
	languages := "C"
	if slices.ContainsFunc(i.Units, func(u cUnit) bool { return u.Kind == "assembly" }) {
		languages += " ASM"
	}
	line("project(program LANGUAGES %s)", languages)
	line("if(NOT CMAKE_SYSTEM_NAME STREQUAL %s)", cmQuote(system))
	line("  message(FATAL_ERROR \"Expected the %s SDK for %s\")", system, i.Target)
	line("endif()")
	if !hasFrameworks(t.target) {
		arch := map[string]string{"arm64": "aarch64|arm64", "amd64": "amd64|x86_64", "riscv64": "riscv64"}[t.target.Processor]
		line(`string(TOLOWER "${CMAKE_SYSTEM_PROCESSOR}" processor)`)
		line("if(NOT processor MATCHES \"^(%s)$\")", arch)
		line("  message(FATAL_ERROR \"Expected %s\")", i.Target)
		line("endif()")
	}
	line("set(CMAKE_INTERPROCEDURAL_OPTIMIZATION OFF)")
	line("find_package(Threads REQUIRED)")
	if len(i.Headers) > 0 {
		line("include(CheckIncludeFile)")
		for j, h := range i.Headers {
			line("check_include_file(%s HAVE_HEADER_%d)", cmQuote(h), j)
			line("if(NOT HAVE_HEADER_%d)", j)
			line("  message(FATAL_ERROR %s)", cmQuote("Missing required header "+h))
			line("endif()")
		}
	}
	libs := []string{"Threads::Threads"}
	for j, flag := range i.Link {
		if flag == "-pthread" || flag == frameworkFlag {
			continue
		}
		name := strings.TrimPrefix(flag, "-l")
		if name == "m" {
			libs = append(libs, "m")
			continue
		}
		line("find_library(LIB_%d NAMES %s REQUIRED)", j, cmQuote(name))
		libs = append(libs, fmt.Sprintf(`"${LIB_%d}"`, j))
	}
	if i.LTO {
		flag := ltoFlag(t.target)
		line(`set(probe_dir "${CMAKE_CURRENT_BINARY_DIR}/CMakeFiles/varemara-lto")`)
		line(`file(MAKE_DIRECTORY "${probe_dir}")`)
		line(`file(WRITE "${probe_dir}/probe.c" "%s")`, ltoDefinition)
		line(`file(WRITE "${probe_dir}/caller.c" "%s")`, ltoCaller)
		line("set(CMAKE_TRY_COMPILE_TARGET_TYPE EXECUTABLE)")
		line(`try_compile(HAS_C_LTO_LINK "${probe_dir}/build" SOURCES "${probe_dir}/probe.c" "${probe_dir}/caller.c" COMPILE_DEFINITIONS -O2 -Werror %s LINK_OPTIONS %s)`, flag, flag)
		line("if(NOT HAS_C_LTO_LINK)")
		line("  message(FATAL_ERROR \"This project requires a C compiler and linker supporting -flto\")")
		line("endif()")
	}
	line("add_library(parts OBJECT")
	for _, u := range i.Units {
		line("  %s", cmQuote(u.Path))
	}
	line(")")
	line(`target_include_directories(parts PRIVATE "${CMAKE_CURRENT_SOURCE_DIR}")`)
	needFiniteLoopFlag := slices.ContainsFunc(i.Units, func(unit cUnit) bool {
		return slices.Contains(unit.Optional, noFiniteLoops)
	})
	windows := t.target.System == systemWindows
	if i.Release || needFiniteLoopFlag || windows {
		line("include(CheckCCompilerFlag)")
	}
	if needFiniteLoopFlag {
		line("check_c_compiler_flag(%s HAS_FINITE_LOOPS)", cmQuote(noFiniteLoops))
	}
	if windows {
		line("check_c_compiler_flag(%s HAS_NO_ADDRSIG)", cmQuote(noAddressSection))
		line("check_c_compiler_flag(%s HAS_UNALIGNED_VECTORS)", cmQuote(unalignedVectors))
	}
	if i.Release {
		line("check_c_compiler_flag(%s HAS_TRAPPING)", cmQuote(noTrappingMath))
		line("check_c_compiler_flag(%s HAS_CRC)", cmQuote(noCRCLoops))
		line("check_c_compiler_flag(%s HAS_LOOP_BOUNDS)", cmQuote(noAggressiveLoops))
	}
	groups := map[string][]string{}
	for _, u := range i.Units {
		var options []string
		for _, f := range u.Flags {
			options = append(options, cmQuote(f))
		}
		for _, f := range u.Optional {
			test := "HAS_TRAPPING"
			switch f {
			case noFiniteLoops:
				test = "HAS_FINITE_LOOPS"
			case noCRCLoops:
				test = "HAS_CRC"
			case noAggressiveLoops:
				test = "HAS_LOOP_BOUNDS"
			case noAddressSection:
				test = "HAS_NO_ADDRSIG"
			case unalignedVectors:
				test = "HAS_UNALIGNED_VECTORS"
			}
			options = append(options, fmt.Sprintf(`"$<$<BOOL:${%s}>:%s>"`, test, f))
		}
		if u.Include != "" {
			line(`set_property(SOURCE %s APPEND PROPERTY INCLUDE_DIRECTORIES "${CMAKE_CURRENT_SOURCE_DIR}/%s")`, cmQuote(u.Path), u.Include)
		}
		key := strings.Join(options, " ")
		if key != "" {
			groups[key] = append(groups[key], u.Path)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		line("set_property(SOURCE")
		for _, file := range groups[key] {
			line("  %s", cmQuote(file))
		}
		line("  APPEND PROPERTY COMPILE_OPTIONS %s)", key)
	}
	switch i.Library {
	case LibStatic:
		// Put the constructor and the exported entry points in one archive
		// member, so linking just one public function runs initialization.
		flags := "-nostdlib -no-pie -r"
		if hasFrameworks(t.target) {
			flags = `-nostdlib -r -arch ${CMAKE_OSX_ARCHITECTURES} -Xlinker -exported_symbols_list -Xlinker "${CMAKE_CURRENT_SOURCE_DIR}/support/exports.txt"`
		}
		line(`add_custom_command(OUTPUT combined.o COMMAND "${CMAKE_C_COMPILER}" %s $<TARGET_OBJECTS:parts> -o combined.o`, flags)
		line("  DEPENDS parts $<TARGET_OBJECTS:parts> support/exports.txt COMMAND_EXPAND_LISTS VERBATIM)")
		line("add_library(program STATIC combined.o)")
		line("set_target_properties(program PROPERTIES LINKER_LANGUAGE C)")
	case LibShared:
		line("add_library(program SHARED $<TARGET_OBJECTS:parts>)")
		if hasFrameworks(t.target) {
			line(`target_link_options(program PRIVATE "LINKER:-exported_symbols_list,${CMAKE_CURRENT_SOURCE_DIR}/support/exports.txt")`)
		} else if t.target.System != systemWindows {
			line(`target_link_options(program PRIVATE "LINKER:--version-script=${CMAKE_CURRENT_SOURCE_DIR}/support/exports.txt")`)
		}
	default:
		line("add_executable(program $<TARGET_OBJECTS:parts>)")
	}
	if i.LTO {
		line("target_link_options(program PRIVATE %s)", ltoFlag(t.target))
	}
	line("target_link_libraries(program PUBLIC %s)", strings.Join(libs, " "))
	if i.Library != "" {
		line(`target_include_directories(program PUBLIC "${CMAKE_CURRENT_SOURCE_DIR}/include")`)
	}
	return b.String()
}
