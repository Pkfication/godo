package logger

import (
	"log"
	"os"
)

var (
	Info  *log.Logger
	Error *log.Logger
	Debug *log.Logger
)

// Init initializes the logger
func Init(level string) {
	Info = log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	Error = log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
	
	if level == "debug" {
		Debug = log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile)
	} else {
		Debug = log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile)
		Debug.SetOutput(os.Stderr) // Disable debug by default
	}
}

// Info logs info level messages
func InfoLog(message string) {
	Info.Println(message)
}

// Error logs error level messages
func ErrorLog(message string) {
	Error.Println(message)
}

// Debug logs debug level messages
func DebugLog(message string) {
	Debug.Println(message)
}
