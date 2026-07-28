package parser

import (
	"encoding/json"
	"fmt"
	"net/http"

	log "parser/internal/logger"
	"parser/internal/models"
)

var (
	logger = log.InitLogger()
)

func GetData(url string) ([]string, error){
	resp, err := http.Get(url)
	if err != nil{
		logger.Error().Err(err).Msg("Couldn't parse url")
		return nil, err
	}
	defer resp.Body.Close()

	var (
		result []string
		ratesMap map[string]float64
		event models.Event
	)

	if err := json.NewDecoder(resp.Body).Decode(&event); err !=nil{
		logger.Err(err).Msg("Failed to decode JSON")
		return nil, err
	}
	dataCurrency, err := json.Marshal(event.Conversion); 
	if err != nil{
		return nil, err
	}
	// dataTime, err := json.Marshal(event.Time_last_update_utc); 
	// if err != nil{
	// 	return nil, err
	// }
    if err := json.Unmarshal(dataCurrency, &ratesMap); err != nil{
		return nil, err
	}
	// if err := json.Unmarshal(dataTime, &ratesMap); err != nil{
	// 	return nil, err
	// }
    for currency, rate := range ratesMap {
        result = append(result, fmt.Sprintf("%s:%.4f", currency, rate))
    }
	// fmt.Printf("Last update: %s\n", event.Time_last_update_utc.Time.Format("2006-01-02 15:04:05"))
    // fmt.Printf("Next update: %s\n", event.Time_next_update_utc.Time.Format("2006-01-02 15:04:05"))
	return result, nil
}