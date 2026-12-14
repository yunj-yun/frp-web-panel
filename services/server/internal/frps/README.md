This directory contains the three root Go files from github.com/fatedier/frp/server v0.65.0 (Apache 2.0, see LICENSE). The rest of FRP, including all subpackages, still comes from go.mod. The package depends on private fields across these three files.

Only service.go is modified. The panel restarts frps in-process, so it must own and release the standalone HTTP listener, clean up on partial initialization, and allow Close before Run or more than once. Compare with the original on each FRP bump. Switch back to the upstream package when it supports this lifecycle and passes the reload tests.
