package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"regexp"
	"time"
)

const (
	signinURL   = "http://localhost:7540/api/signin"
	passwordEnv = "TODO_PASSWORD"
	settingsGo  = "../tests/settings.go"
)

type signinResp struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

func main() {
	// get password from environment variable
	pass := os.Getenv(passwordEnv)
	if pass == "" {
		fmt.Println("Error: environment variable TODO_PASSWORD is not set")
		os.Exit(1)
	}

	// prepare request body
	body := []byte(fmt.Sprintf(`{"password":"%s"}`, pass))
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, signinURL, bytes.NewBuffer(body))
	if err != nil {
		fmt.Println("Error: failed to create HTTP request:", err)
		os.Exit(1)
	}
	req.Header.Set("Content-Type", "application/json")

	// create client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error: HTTP request failed:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	// check HTTP status code
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := ioutil.ReadAll(resp.Body)
		fmt.Printf("Error: unexpected status code %d: %s\n", resp.StatusCode, string(bodyBytes))
		os.Exit(1)
	}

	// decode response
	var sr signinResp
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		fmt.Println("Error: failed to decode JSON response:", err)
		os.Exit(1)
	}

	if sr.Error != "" {
		fmt.Println("Authentication failed:", sr.Error)
		os.Exit(1)
	}

	fmt.Println("Token received:", sr.Token)

	// read settings.go
	data, err := os.ReadFile(settingsGo)
	if err != nil {
		fmt.Println("Error: failed to read settings.go:", err)
		os.Exit(1)
	}

	// replace token
	re := regexp.MustCompile(`var Token = .*`)
	newLine := fmt.Sprintf("var Token = `%s`", sr.Token)
	newData := re.ReplaceAll(data, []byte(newLine))

	// write updated file
	if err := os.WriteFile(settingsGo, newData, 0644); err != nil {
		fmt.Println("Error: failed to write settings.go:", err)
		os.Exit(1)
	}

	fmt.Println("settings.go successfully updated")
}
