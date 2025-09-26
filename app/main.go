package main

import (
	_ "embed"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

//go:embed config.yaml
var config_file []byte

func main() {
	// логирование
	log_path := getEnv("LOG_PATH", "healthcheck.log")
	logFile, err := os.OpenFile(log_path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to open log file: %v\n", err)
		os.Exit(1)
	}
	defer logFile.Close()
	multiWriter := io.MultiWriter(os.Stderr, logFile)
	logger := log.New(multiWriter, "", log.LstdFlags)

	c, err := LoadConfig(config_file)
	if err != nil {
		logger.Fatalf("Failed to parse config.yaml: %v", err)
	}

	db, err := InitDB(c)
	if err != nil {
		logger.Fatalf("Failed to init database: %v", err)
	}

	http.HandleFunc("/show", ShowTableHandler(db))
	http.HandleFunc("/update", UpdateTableHandler(db))
	http.HandleFunc("/insert", InsertTableHandler(db))

	logger.Println("Start server")
	http.ListenAndServe(":8088", nil)
}
