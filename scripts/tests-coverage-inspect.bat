:: Gets the tests coverage and inspects deeply

cls
go test -coverprofile=coverage.log ./src/helpers
go tool cover -html=coverage.log