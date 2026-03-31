package main

import (
	"fmt"
	"time"

	"github.com/alfarizi/feature-flag/sdk"
)

func main() {
	client := sdk.NewClient("http://localhost:8085")

	userID := "user-123"
	attributes := map[string]interface{}{
		"email": "dev@example.com",
	}

	for {
		if client.IsEnabled("global-feat", userID, attributes) {
			fmt.Println("Feature 'global-feat' is ENABLED for", userID)
		} else {
			fmt.Println("Feature 'global-feat' is DISABLED for", userID)
		}

		time.Sleep(2 * time.Second)
	}
}
