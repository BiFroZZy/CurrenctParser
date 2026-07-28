package models

import (
	"time"
	"encoding/json"
)

const timeFormat = "Mon, 02 Jan 2006 15:04:05 -0700"

type Conversion_rates struct {
	USD float64 `json:"USD"`
	EUR float64 `json:"EUR"`
	GBP float64 `json:"GBP"`
	JPY float64 `json:"JPY"`
	CHF float64 `json:"CHF"`
	CAD float64 `json:"CAD"`
	AUD float64 `json:"AUD"`
	NZD float64 `json:"NZD"`
	CNY float64 `json:"CNY"`
	CNH float64 `json:"CNH"`
	HKD float64 `json:"HKD"`
	SGD float64 `json:"SGD"`
	KRW float64 `json:"KRW"`
	INR float64 `json:"INR"`
	BRL float64 `json:"BRL"`
	MXN float64 `json:"MXN"`
	RUB float64 `json:"RUB"`
	ZAR float64 `json:"ZAR"`
	TRY float64 `json:"TRY"`
	SEK float64 `json:"SEK"`
	NOK float64 `json:"NOK"`
	DKK float64 `json:"DKK"`
	PLN float64 `json:"PLN"`
	CZK float64 `json:"CZK"`
	HUF float64 `json:"HUF"`
	RON float64 `json:"RON"`
	BGN float64 `json:"BGN"`
	ISK float64 `json:"ISK"`
	HRK float64 `json:"HRK"`
	RSD float64 `json:"RSD"`
	ALL float64 `json:"ALL"`
	MKD float64 `json:"MKD"`
	MDL float64 `json:"MDL"`
	UAH float64 `json:"UAH"`
	BYN float64 `json:"BYN"`
	GEL float64 `json:"GEL"`
	AMD float64 `json:"AMD"`
	AZN float64 `json:"AZN"`
	KZT float64 `json:"KZT"`
	UZS float64 `json:"UZS"`
	AED float64 `json:"AED"`
	SAR float64 `json:"SAR"`
	QAR float64 `json:"QAR"`
	KWD float64 `json:"KWD"`
	BHD float64 `json:"BHD"`
	OMR float64 `json:"OMR"`
	JOD float64 `json:"JOD"`
	ILS float64 `json:"ILS"`
	EGP float64 `json:"EGP"`
	MAD float64 `json:"MAD"`
	TND float64 `json:"TND"`
	DZD float64 `json:"DZD"`
	LYD float64 `json:"LYD"`
	NGN float64 `json:"NGN"`
	KES float64 `json:"KES"`
	GHS float64 `json:"GHS"`
	ZMW float64 `json:"ZMW"`
	MUR float64 `json:"MUR"`
	CLP float64 `json:"CLP"`
	COP float64 `json:"COP"`
	PEN float64 `json:"PEN"`
	ARS float64 `json:"ARS"`
	UYU float64 `json:"UYU"`
	PYG float64 `json:"PYG"`
	BOB float64 `json:"BOB"`
	CRC float64 `json:"CRC"`
	DOP float64 `json:"DOP"`
	GTQ float64 `json:"GTQ"`
	HNL float64 `json:"HNL"`
	PAB float64 `json:"PAB"`
	BBD float64 `json:"BBD"`
	BSD float64 `json:"BSD"`
	BMD float64 `json:"BMD"`
	KYD float64 `json:"KYD"`
	AWG float64 `json:"AWG"`
	XCD float64 `json:"XCD"`
	TTD float64 `json:"TTD"`
	JMD float64 `json:"JMD"`
	PHP float64 `json:"PHP"`
}

type ExchangeTime struct {
    time.Time
}

func (et *ExchangeTime) UnmarshalJSON(data []byte) error {
    var s string
    if err := json.Unmarshal(data, &s); err != nil {
        return err
    }
    t, err := time.Parse(timeFormat, s)
    if err != nil {
        return err
    }
    et.Time = t
    return nil
}

func (et ExchangeTime) MarshalJSON() ([]byte, error) {
    return json.Marshal(et.Time.Format(timeFormat))
}

type Event struct {
	Time_last_update_utc 	ExchangeTime 			`json:"time_last_update_utc"`
	Time_next_update_utc 	ExchangeTime			`json:"time_next_update_utc"`
	Conversion 				Conversion_rates 		`json:"conversion_rates"`
}