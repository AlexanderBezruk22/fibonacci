package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	METRICS_PORT    string
	MAX_INDEX       int
	RPS_LIMIT       int
	REDIS_TTL       int
	GRPC_PORT       string
	CONTEXT_TIMEOUT int
)

func LoadENV() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	var err error
	MAX_INDEX, err = strconv.Atoi(os.Getenv("MAX_INDEX"))
	if err != nil {
		log.Fatal("Error loading MAX_INDEX")
	}

	METRICS_PORT = os.Getenv("METRICS_PORT")
	if METRICS_PORT == "" {
		log.Fatal("Error loading METRICS_PORT")
	}

	rps := os.Getenv("RPS_LIMIT")
	if rps == "" {
		log.Fatal("rps_limit parameter is empty")
	}

	ttl := os.Getenv("TTL")
	if ttl == "" {
		log.Fatal("ttl parameter is empty")
	}

	REDIS_TTL, err = strconv.Atoi(ttl)
	if err != nil {
		log.Fatal("ttl parameter is invalid")
	}

	RPS_LIMIT, err = strconv.Atoi(rps)
	if err != nil {
		log.Fatal("rps limit parameter is invalid")
	}

	GRPC_PORT = os.Getenv("GRPC_PORT")
	if GRPC_PORT == "" {
		log.Fatal("port parameter is empty")
	}

	CONTEXT_TIMEOUT, err = strconv.Atoi(os.Getenv("CONTEXT_TIMEOUT"))
	if err != nil {
		log.Fatal("CONTEXT_TIMEOUT parameter is invalid")
	}

}
