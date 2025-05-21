package log

import (
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"io"
	"log"
	"os"
)

var logFile *os.File

func SetUp() *log.Logger {
	var err error

	logFilePath, err := utils.GetPathFromProjectRoot("internal/storage/logs/app.log")
	if err != nil {
		log.Fatal(err)
	}

	logFile, err = os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal(err)
	}

	multiWriter := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multiWriter)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	return log.New(multiWriter, "", log.Ldate|log.Ltime|log.Lshortfile)
}

func CloseLogFile() {
	if logFile != nil {
		logFile.Close()
		return
	}
	log.Println("Лог файл не был закрыт")
}
