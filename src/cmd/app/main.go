// Package main provides the startpoint to execute the application.
package main

import "github.com/marciojalber/gobasics/audit"

// Main function
func main() {
	audit.SetVersion("alpha")
	audit.Info("Some info")
	audit.Warning("Some warning")
	audit.Error("Some error")
}
