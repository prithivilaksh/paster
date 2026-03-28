package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"golang.design/x/hotkey"
)

type Mapping struct {
	Modifiers []string `json:"modifiers"`
	Key       string   `json:"key"`
	Text      string   `json:"text"`
}

func readMappings() []Mapping {
	file, err := os.Open("mappings.json")
	if err != nil {
		log.Fatalf("failed to open mappings.json: %v", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("failed to read mappings: %v", err)
	}

	var mappings []Mapping
	if err := json.Unmarshal(data, &mappings); err != nil {
		log.Fatalf("failed to parse JSON: %v", err)
	}
	fmt.Println(mappings)
	return mappings
}

// parseModifiers maps string names like "cmd" to the packet's modifier constant
func parseModifiers(mods []string) []hotkey.Modifier {
	var result []hotkey.Modifier
	for _, m := range mods {
		switch strings.ToLower(m) {
		case "cmd", "command":
			result = append(result, hotkey.ModCmd)
		case "ctrl", "control":
			result = append(result, hotkey.ModCtrl)
		case "shift":
			result = append(result, hotkey.ModShift)
		case "alt", "option":
			result = append(result, hotkey.ModOption)
		}
	}
	return result
}

// parseKey maps a string character (like "A" or "1") to the packet's Go constant
func parseKey(k string) (hotkey.Key, error) {
	k = strings.ToUpper(k)
	keyMap := map[string]hotkey.Key{
		"A": hotkey.KeyA, "B": hotkey.KeyB, "C": hotkey.KeyC, "D": hotkey.KeyD,
		"E": hotkey.KeyE, "F": hotkey.KeyF, "G": hotkey.KeyG, "H": hotkey.KeyH,
		"I": hotkey.KeyI, "J": hotkey.KeyJ, "K": hotkey.KeyK, "L": hotkey.KeyL,
		"M": hotkey.KeyM, "N": hotkey.KeyN, "O": hotkey.KeyO, "P": hotkey.KeyP,
		"Q": hotkey.KeyQ, "R": hotkey.KeyR, "S": hotkey.KeyS, "T": hotkey.KeyT,
		"U": hotkey.KeyU, "V": hotkey.KeyV, "W": hotkey.KeyW, "X": hotkey.KeyX,
		"Y": hotkey.KeyY, "Z": hotkey.KeyZ,
		"1": hotkey.Key1, "2": hotkey.Key2, "3": hotkey.Key3, "4": hotkey.Key4,
		"5": hotkey.Key5, "6": hotkey.Key6, "7": hotkey.Key7, "8": hotkey.Key8,
		"9": hotkey.Key9, "0": hotkey.Key0,
	}

	if val, exists := keyMap[k]; exists {
		return val, nil
	}
	return 0, fmt.Errorf("unsupported key: %s", k)
}

// registerMapping takes a Mapping struct and attempts to register it to the OS
func registerMapping(m Mapping) (*hotkey.Hotkey, error) {
	mods := parseModifiers(m.Modifiers)
	k, err := parseKey(m.Key)
	if err != nil {
		return nil, err
	}
	hk := hotkey.New(mods, k)
	if err := hk.Register(); err != nil {
		fmt.Println("error", err)
		return nil, err
	}
	return hk, nil
}
