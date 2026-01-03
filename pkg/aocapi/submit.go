package aocapi

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// SubmitResult represents the result of a submission.
type SubmitResult struct {
	Success  bool
	Message  string
	TooSoon  bool
	WaitTime string
}

// SubmitAnswer submits an answer to Advent of Code.
func SubmitAnswer(year, day, part int, answer string) (*SubmitResult, error) {
	session, err := GetSession()
	if err != nil {
		return nil, err
	}

	submitURL := fmt.Sprintf("%s/%d/day/%d/answer", baseURL, year, day)

	data := url.Values{}
	data.Set("level", fmt.Sprintf("%d", part))
	data.Set("answer", answer)

	req, err := http.NewRequest("POST", submitURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.AddCookie(&http.Cookie{
		Name:  "session",
		Value: session,
	})
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "github.com/your-username/advent-of-code (Go AOC CLI)")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to submit answer: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return parseSubmitResponse(string(body)), nil
}

// parseSubmitResponse parses the HTML response from AOC.
func parseSubmitResponse(html string) *SubmitResult {
	result := &SubmitResult{}

	// Extract the main message from <article> tag
	articleRe := regexp.MustCompile(`<article><p>(.*?)</p></article>`)
	match := articleRe.FindStringSubmatch(html)
	if len(match) > 1 {
		// Strip HTML tags from message
		tagRe := regexp.MustCompile(`<[^>]*>`)
		result.Message = tagRe.ReplaceAllString(match[1], "")
	}

	htmlLower := strings.ToLower(html)

	// Check for success
	if strings.Contains(htmlLower, "that's the right answer") {
		result.Success = true
		result.Message = "Correct! " + result.Message
		return result
	}

	// Check for wrong answer
	if strings.Contains(htmlLower, "that's not the right answer") {
		result.Success = false
		if result.Message == "" {
			result.Message = "That's not the right answer."
		}

		// Check if too high or too low
		if strings.Contains(htmlLower, "too high") {
			result.Message += " (Your answer is too high)"
		} else if strings.Contains(htmlLower, "too low") {
			result.Message += " (Your answer is too low)"
		}
		return result
	}

	// Check for rate limiting
	if strings.Contains(htmlLower, "you gave an answer too recently") {
		result.TooSoon = true
		result.Success = false

		// Try to extract wait time
		waitRe := regexp.MustCompile(`(?i)you have (\d+m?\s*\d*s?) left to wait`)
		waitMatch := waitRe.FindStringSubmatch(html)
		if len(waitMatch) > 1 {
			result.WaitTime = waitMatch[1]
			result.Message = fmt.Sprintf("Please wait %s before submitting again.", result.WaitTime)
		} else {
			result.Message = "You gave an answer too recently. Please wait before trying again."
		}
		return result
	}

	// Check if already answered
	if strings.Contains(htmlLower, "you don't seem to be solving the right level") {
		result.Success = false
		result.Message = "You don't seem to be solving the right level. Did you already complete this part?"
		return result
	}

	// Check if puzzle not yet available
	if strings.Contains(htmlLower, "please don't repeatedly request this endpoint") {
		result.Success = false
		result.Message = "This puzzle is not yet available."
		return result
	}

	// Unknown response
	if result.Message == "" {
		result.Message = "Unknown response from server. Check the AOC website directly."
	}

	return result
}

// FormatAnswer formats various answer types to string.
func FormatAnswer(answer any) string {
	switch v := answer.(type) {
	case string:
		return v
	case int:
		return fmt.Sprintf("%d", v)
	case int64:
		return fmt.Sprintf("%d", v)
	case float64:
		// Check if it's a whole number
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v))
		}
		return fmt.Sprintf("%g", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}
