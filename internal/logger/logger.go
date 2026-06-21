package logger

import (
	"log"
	"os"
)

var Log *log.Logger

func InitLogger() error {

	file, err := os.OpenFile(
		"logs/app.log",
		os.O_CREATE|
			os.O_WRONLY|
			os.O_APPEND,
		0666,
	)

	if err != nil {
		return err
	}

	Log = log.New(
		file,
		"",
		log.Ldate|log.Ltime,
	)

	return nil
}
