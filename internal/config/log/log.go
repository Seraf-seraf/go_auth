package log

import (
	"log"
	"os"
)

func SetUp() *log.Logger {
	return log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lshortfile)
}
