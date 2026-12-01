//go:build js

package remote

// unsupported is the error text of a fetch on this platform: the playground
// runs in a browser, which has no git and cannot reach a git server.
const unsupported = "the playground cannot fetch other repositories; markers with repo= work with the docgen command"
