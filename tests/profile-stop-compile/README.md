# `profile_stop` shutdown regression

The test compiles the exact `MainWindow::profile_stop` definition and protects
the captured profile-name snapshot. It also checks that final statistics
collection is conditional, so application exit can stop a profile without
waiting for the stats RPC.

## Run

Requirements: Python 3 and a GCC/Clang-compatible C++20 driver (`CXX`, or `g++`).
`CXX` accepts shell-style words; this runner does not accept MSVC flags.

```sh
python3 tests/test_profile_stop_compile.py
```

The source checks cover the worker's value capture and the conditional final
stats update:

- The exact function definition, extracted without rewriting its body, passes
  `-std=c++20 -Wall -Wextra -Werror -fsyntax-only`.
- Focused source checks retain the snapshot from `stopping`, its position before
  worker dispatch, the worker's value capture, and its use in the log message.

The runner prints the extracted function's SHA256 and pads the temporary source
with blank lines so compiler diagnostic line numbers match the selected source
revision. Extraction requires the unique current signature and a closing brace
at column zero; a changed extraction seam needs a test update.

## Boundaries

`stubs.hpp` supplies synthetic declarations for Qt and application types. Only
the generic `connect` template needs an empty definition. There is no `main`,
linking, or execution: the check does not run a stop operation, a worker, GUI
events, RPC, a profile, or a VPN. Its source assertions describe bindings rather
than demonstrating runtime behavior.

This is not a native Qt/MSVC application build and does not establish thread
safety, object lifetime, shutdown timing, or full CI status.
