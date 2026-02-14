package main

import (
	"encoding/json"
	"fmt"
	"os"
	"scraper/cmd"
)

func main() {
	fmt.Println("Starting Scraper...")

	content, err := cmd.ReadAllCSVContent("./data/")
	if err != nil {
		fmt.Printf("Error reading CSVs: %v\n", err)
		return
	}

	jsonData, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling to JSON: %v\n", err)
		return
	}

	err = os.WriteFile("./output/faculty.json", jsonData, 0644)
	if err != nil {
		fmt.Printf("Error writing JSON file: %v\n", err)
		return
	}

	fmt.Printf("Successfully saved %d faculty members to faculty.json\n", len(content))
}
