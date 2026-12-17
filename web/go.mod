// Placeholder module: it stops the root Go module (go test ./..., go vet ./...)
// from walking into web/node_modules, where some npm packages ship stray .go files.
// The frontend itself has no Go code.
module budgeteate.local/web-frontend
