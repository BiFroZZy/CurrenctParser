package parser

import (
	"encoding/json"
	"fmt"
	"net/http"

	log "parser/internal/logger"
	"parser/internal/models"
)

var logger = log.InitLogger()

func GetData(url string) ([]string, error){
	resp, err := http.Get(url)
	if err != nil{
		logger.Error().Err(err).Msg("Couldn't parse url")
		return nil, err
	}
	defer resp.Body.Close()

	var event models.Event
	if err := json.NewDecoder(resp.Body).Decode(&event); err !=nil{
		logger.Err(err).Msg("Failed to decode JSON")
		return nil, err
	}
	result := make([]string, 0, len(event.Conversion))
    for currency, rate := range event.Conversion {
        result = append(result, fmt.Sprintf("%s:%.4f", currency, rate))
    }
	return result, nil
}