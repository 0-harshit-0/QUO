package main

// "github.com/joho/godotenv"

type Config struct {
	JsonConfigsDir string
	CacheDir       string
}

var Configs = Config{
	JsonConfigsDir: "json_configs",
	CacheDir:       "cache",
}
