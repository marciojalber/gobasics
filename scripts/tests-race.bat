:: Apply the race condition tests

cls
set CGO_ENABLED=1
go test -race ./src/helpers
