cmake_minimum_required(VERSION 3.20)
project(program LANGUAGES C)
if(NOT CMAKE_SYSTEM_NAME STREQUAL "Linux")
  message(FATAL_ERROR "Expected the Linux SDK for linux/amd64")
endif()
string(TOLOWER "${CMAKE_SYSTEM_PROCESSOR}" processor)
if(NOT processor MATCHES "^(amd64|x86_64)$")
  message(FATAL_ERROR "Expected linux/amd64")
endif()
set(CMAKE_INTERPROCEDURAL_OPTIMIZATION OFF)
find_package(Threads REQUIRED)
add_library(parts OBJECT
  "main/hello.c"
)
target_include_directories(parts PRIVATE "${CMAKE_CURRENT_SOURCE_DIR}")
set_property(SOURCE
  "main/hello.c"
  APPEND PROPERTY COMPILE_OPTIONS "-std=c11" "-Wall" "-Wextra" "-Werror" "-Wno-overflow" "-Wno-type-limits" "-Wno-tautological-compare" "-fwrapv" "-fno-strict-aliasing" "-ffp-contract=off" "-fno-math-errno" "-fno-builtin-malloc" "-fno-builtin-calloc" "-fno-builtin-realloc" "-fno-builtin-aligned_alloc" "-fno-builtin-free" "-O0" "-pthread")
add_executable(program $<TARGET_OBJECTS:parts>)
target_link_libraries(program PUBLIC Threads::Threads m)
