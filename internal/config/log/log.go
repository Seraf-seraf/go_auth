package log

import (
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"io"
	"log"
	"os"
)

var logFile *os.File

func SetUp() {
	var err error
	logFile, err = os.OpenFile(utils.GetPathFromProjectRoot("internal/storage/logs/app.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal(err)
	}

	multiWriter := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multiWriter)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
}

func CloseLogFile() {
	if logFile != nil {
		logFile.Close()
		return
	}
	log.Println("Лог файл не был закрыт")
}
