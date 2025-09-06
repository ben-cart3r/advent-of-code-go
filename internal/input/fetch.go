package input

import (
	"fmt"
	"io"
	"os"
	"net/http"
)

func Fetch(year int, day int) (string, error) {
	sessionToken := os.Getenv("AOC_SESSION_TOKEN")

	if sessionToken == "" {
		return "", fmt.Errorf("AOC_SESSION_TOKEN is not set")
	}

	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Cookie", fmt.Sprintf("session=%s", sessionToken))
	req.Header.Set("User-Agent", "advent-of-code-go (github.com/ben-cart3r/advent-of-code-go)")

	client := &http.Client{}
	response, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch input: %s", response.Status)
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	return string(data), nil
}