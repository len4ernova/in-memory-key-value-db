package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"time"

	"in-memory-key-value-db/internal/network"

	"go.uber.org/zap"
)

type config struct {
	port int
	env  string
	time struct {
		Minute time.Duration
	}
}
type application struct {
	config config
	logger *zap.Logger
}

const version = 1.0

func main() {
	var cfg config
	flag.IntVar(&cfg.port, "addr", 3223, "API address of the spider")
	idleTimeout := flag.Duration("idle_timeout", time.Minute, "Idle timeout for connection")

	displayVersion := flag.Bool("version", false, "Display version and exit")
	flag.Parse()

	// если указан флаг версии, то вывести только номер версии
	if *displayVersion {
		fmt.Println("Version:\t", version)
		os.Exit(0)
	}

	// Настройка логгера: вывода логов в консоль в формате JSON
	// configZap := zap.Config{
	// 	Encoding:         "json", // формат вывода
	// 	Level:            zap.NewAtomicLevelAt(zapcore.DebugLevel),
	// 	OutputPaths:      []string{"stdout"}, // вывод в консоль
	// 	ErrorOutputPaths: []string{"stderr"},
	// 	EncoderConfig:    zap.NewProductionEncoderConfig(),
	// }
	// logger, _ := configZap.Build()
	// defer logger.Sync()

	logger, _ := zap.NewProduction()

	reader := bufio.NewReader(os.Stdin)

	client, err := network.NewTCPClient(fmt.Sprintf(":%d", cfg.port), *idleTimeout)
	if err != nil {
		logger.Fatal("failed to connect with server", zap.Error(err))
	}

	for {
		fmt.Print("[spider] > ")
		request, err := reader.ReadString('\n')
		if err != nil {
			logger.Error("failed to read user query", zap.Error(err))
		}
		response, err := client.Send([]byte(request))
		if err != nil {
			logger.Error("failed to send response", zap.Error(err))
		}
		fmt.Println(string(response))
	}

}
