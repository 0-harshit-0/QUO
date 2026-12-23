package settings

import (
	"browser/quo/logger"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type SettingsJson struct {
	Sync         bool `json:"sync"`
	SendNodes    bool `json:"send_nodes"`
	ReceiveNodes bool `json:"receive_nodes"`
	UseTempIP6   bool `json:"use_temp_ip6"`
}

type Store struct {
	path string
	all  SettingsJson
}

// user should not update the JSON directly. Even if they do, only refresh it on broser start
func New(configDir string) *Store {
	return &Store{
		path: filepath.Join(configDir, "settings.json"),
		all:  SettingsJson{},
	}
}

func (s *Store) Load() error {
	logger.Log.Info("Loading Settings Config File")

	data, err := os.ReadFile(s.path)
	if err != nil {
		fmt.Printf("failed to read json file: %v\n", err)
		return err
	}

	var parsed SettingsJson
	if err := json.Unmarshal(data, &parsed); err != nil {
		fmt.Printf("failed to unmarshal json data: %v\n", err)
		return err
	}

	s.all = parsed
	return nil
}

func (s *Store) Update(index int) error {
	logger.Log.Info("Updating Settings Config File")

	switch index {
	case 1:
		s.all.Sync = !s.all.Sync
	case 2:
		s.all.SendNodes = !s.all.SendNodes
	case 3:
		s.all.ReceiveNodes = !s.all.ReceiveNodes
	case 4:
		s.all.UseTempIP6 = !s.all.UseTempIP6
	default:
		fmt.Println("\nInvalid setting")
	}

	data, err := json.MarshalIndent(s.all, "", "  ")
	if err != nil {
		logger.Log.Error("Settings did not updated", "error", err)
		return err
	}

	// logger.Log.Info("Saved the Updated Settings Config File")
	return os.WriteFile(s.path, data, 0644)
}

// Count returns the number of loaded nodes.
func (s *Store) Read() SettingsJson {
	return s.all
}

// v := reflect.ValueOf(Settings)
// 				t := reflect.TypeOf(Settings)
//
// 				for i := 0; i < v.NumField(); i++ {
// 					// key := t.Field(i).Tag.Get("json")
// 					key := t.Field(i).Name
// 					value := v.Field(i).Interface()
//
// 					fmt.Printf("%d - %s --- %v\n", i+1, key, value)
// 				}
