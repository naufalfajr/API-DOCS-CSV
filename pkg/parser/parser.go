package parser

import (
	"fmt"
	"net/url"
	"strings"
)

func ExtractServiceName(rawUrl string) (string, error) {
	parsedUrl, err := url.Parse(rawUrl)

	if err != nil {
		return "", fmt.Errorf("error parsing URL: %w", err)
	}

	serviceName := strings.Split(parsedUrl.Hostname(),".")[0] // getting the service name only
	return strings.TrimSuffix(serviceName, "-svc"), nil
}