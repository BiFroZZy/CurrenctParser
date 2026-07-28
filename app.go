package main

import (
	"context"

	"parser/internal/parser"
	"parser/internal/configs"
)

type App struct {
	ctx context.Context
	cfg configs.Config
}

func New() *App {
	var app *App
	
	cfg, err := configs.Load()
	if err != nil{
		logger.Error().Err(err).Msg("Failed to load configs")
		return app
	}
	return &App{
		cfg: *cfg,
		ctx: context.Background(),
	}
}

func (a *App) GetData() ([]string, error){
	result, err := parser.GetData("https://v6.exchangerate-api.com/v6/"+a.cfg.API_KEY+"/latest/USD")
	if err != nil{
		logger.Err(err).Msg("Failed to get data from API")
		return nil, err
	}
	return result, nil
}