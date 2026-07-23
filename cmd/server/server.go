package server

import (
	"parser/internal/configs"
	log "parser/internal/logger"
	"parser/internal/parser"
)

var (
	logger = log.InitLogger()
)

type Server struct{
	cfg configs.Config
}

func New() (Server, error){
	var srv Server
	cfg, err := configs.Load()
	if err != nil{
		logger.Error().Err(err).Msg("Failed to load configs")
		return srv, err
	}
	srv = Server{
		cfg: *cfg,
	}
	return srv, nil
}

func (s *Server) Start() error{
	url := "https://v6.exchangerate-api.com/v6/"+s.cfg.API_KEY+"/latest/USD"
	if err := parser.GetData(url); err!=nil{
		return err
	}
	return nil
}