// Package objc is what every Objective-C binding table built with
// cmd/objcgen shares: the table types the generator emits, their resolution
// and verification against the running system, helpers for strings, data,
// blocks and autorelease pools, and classes created at run time.
//
// It sits on top of github.com/ebitengine/purego/objc and does not replace
// it: messages are still sent with purego's Send. ID, Class, SEL and Protocol
// are aliases of purego's types, so a generated table only needs this
// package.
//
// On other systems than macOS the package is empty.
package objc
