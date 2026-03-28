package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/go-vgo/robotgo"
	"golang.design/x/hotkey"
	"golang.design/x/hotkey/mainthread"
)

func main() {
	mainthread.Init(appMain)
}

func appMain() {
	fmt.Println("Initializing Paster")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	// 2. Register all hotkeys dynamically from the file
	var registeredHotkeys []*hotkey.Hotkey
	for _, m := range readMappings() {
		fmt.Printf("Registering shortcut for key %s...\n", m.Key)
		hk, err := registerMapping(m)
		if err != nil {
			log.Printf("Warning: failed to register shortcut %s: %v", m.Key, err)
			continue
		}
		registeredHotkeys = append(registeredHotkeys, hk)

		// 3. Launch a goroutine to listen to this specific shortcut forever
		go func(h *hotkey.Hotkey, textToType string) {
			for {
				select {
				case <-h.Keyup():
					fmt.Printf("Shortcut triggered! Typing: %s\n", textToType)
					if err := typeStringProgrammatically(textToType); err != nil {
						fmt.Printf("Failed to type: %v\n", err)
					}
				case <-ctx.Done():
					return
				}
			}
		}(hk, m.Text)
	}

	defer func() {
		for _, hk := range registeredHotkeys {
			hk.Unregister()
		}
	}()

	fmt.Printf("Successfully loaded %d shortcuts. Running in background... (Press Ctrl+C to exit)\n", len(registeredHotkeys))

	<-ctx.Done()
	fmt.Println("\nExiting Paster...")
	os.Exit(0)
}

func typeStringProgrammatically(text string) error {
	// Let's give a full 600ms before typing. This ensures you have completely
	// lifted your fingers off Ctrl, Shift, and Option!
	time.Sleep(200 * time.Millisecond)
	robotgo.Type(text)
	return nil
}
