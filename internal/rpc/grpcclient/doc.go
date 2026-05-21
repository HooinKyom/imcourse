// Package grpcclient contains the interface-first RPC boundary used when the
// course evolves from a modular monolith to multi-process services.
//
// Learning order:
//  1. Define interfaces in application code.
//  2. Implement them locally in-process.
//  3. Add .proto contracts.
//  4. Generate gRPC stubs.
//  5. Replace local calls with gRPC adapters.
package grpcclient
