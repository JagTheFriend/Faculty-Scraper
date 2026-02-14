package main

import (
	"encoding/json"
	"fmt"
	"os"
	"scraper/cmd"
)

func main() {
	fmt.Println("Starting Scraper...")

	// 1. Retrieve all faculty from the CSV files in the /data folder
	content, err := cmd.ReadAllCSVContent("./data/")
	if err != nil {
		fmt.Printf("Error reading CSVs: %v\n", err)
		return
	}

	// 2. Marshal the slice of Faculty objects into indented JSON
	jsonData, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling to JSON: %v\n", err)
		return
	}

	// 3. Write the JSON data to a file
	err = os.WriteFile("faculty.json", jsonData, 0644)
	if err != nil {
		fmt.Printf("Error writing JSON file: %v\n", err)
		return
	}

	fmt.Printf("Successfully saved %d faculty members to faculty.json\n", len(content))
}
