package main

import (
	"browser/quo/logger"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
)

type settingsJson struct {
	Receiver  bool `json:"receiver"`
	AllowSync bool `json:"allow_sync"`
}

var Settings settingsJson

func ReadJson[T any](path string) (T, error) {
	var data T

	jsonData, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("failed to read json file: %v\n", err)
		return data, err
	}

	// Unmarshal the byte slice into the Response struct
	if err := json.Unmarshal(jsonData, &data); err != nil {
		fmt.Printf("failed to unmarshal json data: %v\n", err)
		return data, err
	}

	return data, nil
}

func LoadSettings() {
	logger.Log.Info("Loading Settings Config File")

	var err error
	Settings, err = ReadJson[settingsJson](ConfigDir + "/settings.json")
	if err != nil {
		logger.Log.Error("Cannot load settings file", "error", err)
		return
	}
}

func ListSettings() {
	// add a restart flag, this way if user has not restarted we can safely ignore calling other functions or restart automatically
	fmt.Println("Restart the browser after updating the settings")

	v := reflect.ValueOf(Settings)
	t := reflect.TypeOf(Settings)

	for i := 0; i < v.NumField(); i++ {
		// key := t.Field(i).Tag.Get("json")
		key := strings.ToLower(t.Field(i).Name)
		value := v.Field(i).Interface()

		fmt.Printf("%d - %s --- %v\n", i+1, key, value)
	}

	// fmt.Print(v)
	// fmt.Print(t)
	// PrintInRows(3, settings)
}

func UpdateSetting(id int) error {
	switch id {
	case 1:
		Settings.Receiver = !Settings.Receiver
	case 2:
		Settings.AllowSync = !Settings.AllowSync
	default:
		fmt.Println("\nInvalid setting")
	}

	logger.Log.Info("Updating Settings Config File")

	data, err := json.MarshalIndent(Settings, "", "  ")
	if err != nil {
		logger.Log.Error("Settings did not updated", "error", err)
		return err
	}

	return os.WriteFile(ConfigDir+"/settings.json", data, 0644)
}
