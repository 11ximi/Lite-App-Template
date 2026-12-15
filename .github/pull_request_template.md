## Summary
- 

## Verification
- [ ] `CGO_ENABLED=0 go test -count=1 ./...`
- [ ] `go tool mygo vet .`
- [ ] `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...`
- [ ] Changes stay scoped to a single feature/fix without unrelated refactors
