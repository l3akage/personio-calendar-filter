package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"gopkg.in/yaml.v2"
)

type Config struct {
	PersonioICSURL string   `yaml:"personio_ics_url"`
	AllowedNames   []string `yaml:"allowed_names"`
	GeneratedUUID  string   `yaml:"generated_uuid"`
	Port           string   `yaml:"port"`
}

func main() {
	configPath := flag.String("config", "/config/config.yml", "Path to the config file")
	flag.Parse()

	config, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if config.GeneratedUUID == "" {
		config.GeneratedUUID = uuid.New().String()
		if err := saveConfig(*configPath, config); err != nil {
			log.Fatalf("Failed to save config: %v", err)
		}
		log.Printf("Generated new UUID: %s", config.GeneratedUUID)
	}

	if config.Port == "" {
		config.Port = "8080"
	}

	icsURL := fmt.Sprintf("/%s.ics", config.GeneratedUUID)
	log.Printf("ICS endpoint available at: http://localhost:%s%s", config.Port, icsURL)

	http.HandleFunc(icsURL, func(w http.ResponseWriter, r *http.Request) {
		handleICSRequest(w, r, config)
	})

	log.Printf("Starting server on port %s", config.Port)
	log.Fatal(http.ListenAndServe(":"+config.Port, nil))
}

func loadConfig(path string) (*Config, error) {
	config := &Config{}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return config, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	err = yaml.Unmarshal(data, config)
	return config, err
}

func saveConfig(path string, config *Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func handleICSRequest(w http.ResponseWriter, r *http.Request, config *Config) {
	if config.PersonioICSURL == "" {
		http.Error(w, "Personio ICS URL not configured", http.StatusInternalServerError)
		return
	}

	resp, err := http.Get(config.PersonioICSURL)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch ICS: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read ICS: %v", err), http.StatusInternalServerError)
		return
	}

	filteredICS := filterICS(string(body), config.AllowedNames)

	w.Header().Set("Content-Type", "text/calendar")
	w.Header().Set("Content-Disposition", "attachment; filename=\"calendar.ics\"")
	w.Write([]byte(filteredICS))
}

func filterICS(icsContent string, allowedNames []string) string {
	if len(allowedNames) == 0 {
		return icsContent
	}

	var result strings.Builder
	scanner := bufio.NewScanner(strings.NewReader(icsContent))

	var currentEvent strings.Builder
	inEvent := false
	includeEvent := false

	for scanner.Scan() {
		line := scanner.Text()

		if line == "BEGIN:VEVENT" {
			inEvent = true
			includeEvent = false
			currentEvent.Reset()
			currentEvent.WriteString(line + "\n")
		} else if line == "END:VEVENT" {
			currentEvent.WriteString(line + "\n")
			if includeEvent {
				result.WriteString(currentEvent.String())
			}
			inEvent = false
		} else if inEvent {
			currentEvent.WriteString(line + "\n")

			if strings.HasPrefix(line, "SUMMARY:") {
				summary := strings.TrimPrefix(line, "SUMMARY:")
				for _, name := range allowedNames {
					if strings.Contains(summary, name) {
						includeEvent = true
						break
					}
				}
			}
		} else {
			result.WriteString(line + "\n")
		}
	}

	return result.String()
}
