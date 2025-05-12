package main

import (
	"context" // Import context package
	"fmt"
	"time"

	"github.com/inannan423/leaforum/ioc"
)

func main() {
	fmt.Println("Welcome to Leaforum - Starting Server")

	// Load configuration
	if err := InitViper(); err != nil {
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

	// Initialize the dependencies
	app, err := InitApp()
	if err != nil {
		panic(fmt.Errorf("failed to initialize application: %w", err))
	}

	// Initialize Elasticsearch indices
	ioc.InitializeElasticsearchIndices(app.Search)

	// Start consumers
	for _, c := range app.Consumers {
		consumer := c // Create a local copy to avoid closure issues
		go func() {
			err := consumer.Start(context.Background())
			if err != nil {
				panic(fmt.Errorf("failed to start consumer: %w", err))
			}
		}()
		fmt.Println("Consumer", consumer, "started in background")
	}

	// Start the cron jobs
	app.Cron.Start()

	logo := `
                    ___           ___           ___           ___           ___           ___           ___     
                   /\__\         /\  \         /\__\         /\  \         /\  \         /\  \         /\  \    
                  /:/ _/_       /::\  \       /:/ _/_       /::\  \       /::\  \        \:\  \       |::\  \   
                 /:/ /\__\     /:/\:\  \     /:/ /\__\     /:/\:\  \     /:/\:\__\        \:\  \      |:|:\  \  
  ___     ___   /:/ /:/ _/_   /:/ /::\  \   /:/ /:/  /    /:/  \:\  \   /:/ /:/  /    ___  \:\  \   __|:|\:\  \ 
 /\  \   /\__\ /:/_/:/ /\__\ /:/_/:/\:\__\ /:/_/:/  /    /:/__/ \:\__\ /:/_/:/__/___ /\  \  \:\__\ /::::|_\:\__\
 \:\  \ /:/  / \:\/:/ /:/  / \:\/:/  \/__/ \:\/:/  /     \:\  \ /:/  / \:\/:::::/  / \:\  \ /:/  / \:\~~\  \/__/
  \:\  /:/  /   \::/_/:/  /   \::/__/       \::/__/       \:\  /:/  /   \::/~~/~~~~   \:\  /:/  /   \:\  \      
   \:\/:/  /     \:\/:/  /     \:\  \        \:\  \        \:\/:/  /     \:\~~\        \:\/:/  /     \:\  \     
    \::/  /       \::/  /       \:\__\        \:\__\        \::/  /       \:\__\        \::/  /       \:\__\    
     \/__/         \/__/         \/__/         \/__/         \/__/         \/__/         \/__/         \/__/    
`

	fmt.Println(logo)

	// Run the server on port 8080
	if err := app.Server.Run(":8080"); err != nil {
		panic("failed to run server")
	}

	// Stop the cron jobs when the application is stopped
	ctx := app.Cron.Stop()
	tm := time.NewTimer(10 * time.Minute)

	// Wait for the cron jobs to finish or timeout
	select {
	case <-ctx.Done():
		fmt.Println("Cron jobs stopped")
	// If the timer cancel, select this case to continue
	case <-tm.C:
		fmt.Println("Cron jobs timed out")
	}
}
