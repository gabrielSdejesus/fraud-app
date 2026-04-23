package main

import (
	"net/http"
	"time"
)

func CheckOllama(url string) bool {
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url + "/api/tags")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
