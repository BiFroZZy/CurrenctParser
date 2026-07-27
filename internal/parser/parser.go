package parser

import (
	"encoding/json"
	"fmt"
	"net/http"

	log "parser/internal/logger"
	"parser/internal/models"
)

var logger = log.InitLogger()
var emptyRes models.Conversion_rates

func GetData(url string) (models.Conversion_rates, error){
	resp, err := http.Get(url)
	if err != nil{
		logger.Error().Err(err).Msg("Couldn't parse url")
		return emptyRes, err
	}
	defer resp.Body.Close()

	var event models.Event
	
	if err := json.NewDecoder(resp.Body).Decode(&event); err !=nil{
		logger.Err(err).Msg("Failed to decode JSON")
		return emptyRes,err
	}
	fmt.Printf("Rates: %+v\n", event.Conversion)
	
	// fmt.Printf("Last update: %s\n", event.Time_last_update_utc.Format("2006-01-02 15:04:05"))
    // fmt.Printf("Next update: %s\n", event.Time_next_update_utc.Format("2006-01-02 15:04:05"))
	return event.Conversion, nil
}