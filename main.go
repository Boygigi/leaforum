package main

import (
	"context" // Import context package
	"fmt"
)

func main() {
	fmt.Println("🍂 Welcome to Leaforum 🚀")

	// Load configuration
	if err := InitViper(); err != nil {
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

	// Initialize the dependencies
	app := InitApp()

	// Start consumers
	for _, c := range app.Consumers {
		err := c.Start(context.Background())
		if err != nil {
			panic(fmt.Errorf("failed to start consumer: %w", err))
		}
		fmt.Println("Consumer ", c, "started")
	}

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
}
