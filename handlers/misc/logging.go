package misc

import (
	"io"
	"log"
	"os"
)

func LogError(message string, data interface{}) {
	file, err := os.OpenFile("error.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer file.Close()
	log.SetOutput(file)

	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Printf("Error: %s\n", message)
	log.Printf("Detail: %+v\n", data)
}

func LogData(data interface{}) {
	file, err := os.OpenFile("debug.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer file.Close()

	multiWriter := io.MultiWriter(os.Stdout, file)
	log.SetOutput(multiWriter)

	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Printf("Logged Data: %+v\n", data)
}
