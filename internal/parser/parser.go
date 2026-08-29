package parser

import (
	"encoding/json"
	"fmt"
	"net/http"
	"context"

	log "parser/internal/logger"
	"parser/internal/models"
)

var logger = log.InitLogger()

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Parser struct {
	client HTTPClient
	url string
}

func CreateParser(url string) *Parser {
	return &Parser{
		client: &http.Client{},
		url:    url,
	}
}

func NewParserWithClient(client HTTPClient, url string) *Parser {
	return &Parser{
		client: client,
		url:    url,
	}
}

func (p *Parser) GetData(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url, nil)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to create request")
		return nil, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		logger.Error().Err(err).Msg("Couldn't parse url")
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.Error().Int("status_code", resp.StatusCode).Msg("Unexpected status code")
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var event models.Event
	if err := json.NewDecoder(resp.Body).Decode(&event); err != nil {
		logger.Err(err).Msg("Failed to decode JSON")
		return nil, err
	}

	result := make([]string, 0, len(event.Conversion))
	for currency, rate := range event.Conversion {
		result = append(result, fmt.Sprintf("%s:%.4f", currency, rate))
	}

	return result, nil
}