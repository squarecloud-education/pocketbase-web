// Starts the prebuilt PocketBase binary that ships in the release zip.
// The Square Cloud Go runtime runs this file with `go run main.go`.
package main

import (
	"os"
	"os/exec"
)

func main() {
	// Zip uploads don't always keep the executable bit
	os.Chmod("pocketbase", 0o755)

	// Creates the first superuser from the environment variables. On later
	// starts the account already exists, so PocketBase just logs an error.
	email, password := os.Getenv("PB_ADMIN_EMAIL"), os.Getenv("PB_ADMIN_PASSWORD")
	if email != "" && password != "" {
		run("superuser", "create", email, password)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}
	if err := run("serve", "--http=0.0.0.0:"+port); err != nil {
		os.Exit(1)
	}
}

func run(args ...string) error {
	cmd := exec.Command("./pocketbase", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
