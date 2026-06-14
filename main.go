package main

import (
  "log"
  "time"

  "github.com/getsentry/sentry-go"
)

func main() {
  err := sentry.Init(sentry.ClientOptions{
    Dsn: "",
		Debug: true,
    // Enable logs to be sent to Sentry
    EnableLogs: true,
    // Set TracesSampleRate to 1.0 to capture 100%
    // of transactions for tracing.
    // We recommend adjusting this value in production,
    TracesSampleRate: 1.0,
  })
  if err != nil {
    log.Fatalf("sentry.Init: %s", err)
  }

	sentry.CaptureMessage("It works!")
	sentry.Flush(5 * time.Second)

	// Проверь, было ли событие отправлено
	if sentry.LastEventID() != "" {
			log.Println("Event sent successfully, ID:", sentry.LastEventID())
	} else {
			log.Println("Event was NOT sent!")
	}

  // // Flush buffered events before the program terminates.
  // defer sentry.Flush(5 * time.Second)

  // sentry.CaptureMessage("It works!")
}
