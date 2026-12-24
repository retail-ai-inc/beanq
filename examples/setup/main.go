// Generates private development credentials shared by Compose and Make.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
)

func writeEnvironment(filename string) error {
	values := map[string]string{"BEANQ_UI_ROOT_USERNAME": "admin", "BEANQ_UI_HOST": "127.0.0.1", "BEANQ_MONGO_USERNAME": "beanq"}
	keys := []string{"BEANQ_UI_ROOT_USERNAME", "BEANQ_UI_HOST", "BEANQ_MONGO_USERNAME", "BEANQ_UI_ROOT_PASSWORD", "BEANQ_UI_JWT_KEY", "BEANQ_REDIS_PASSWORD", "BEANQ_MONGO_PASSWORD", "BEANQ_MONGO_ROOT_PASSWORD"}
	for _, key := range keys {
		if values[key] == "" {
			var secret [32]byte
			if _, err := rand.Read(secret[:]); err != nil {
				return err
			}
			values[key] = hex.EncodeToString(secret[:])
		}
	}
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if _, err := fmt.Fprintf(file, "%s=%s\n", key, values[key]); err != nil {
			_ = file.Close()
			return err
		}
	}
	return file.Close()
}

func main() {
	filename := flag.String("output", ".env", "destination for generated private credentials")
	flag.Parse()
	if err := writeEnvironment(*filename); err != nil {
		fmt.Fprintln(os.Stderr, "Unable to create .env (existing files are never overwritten):", err)
		os.Exit(1)
	}
	fmt.Println("Created private .env credentials. Make loads them automatically; keep this file out of version control.")
}
