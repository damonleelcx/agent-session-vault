// Package netpolicy is the default-off network boundary.
// T-1.1 ships with an empty allowlist: the binary does not dial out.
package netpolicy

// Allowlist is the set of hostnames a future explicit connector may use.
// Empty means the process has no reason to open a socket.
var Allowlist = []string{}
