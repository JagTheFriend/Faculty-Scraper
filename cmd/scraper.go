package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ReadAllCSVContent(dir string) ([]Faculty, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var allFaculty []Faculty

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".csv" {
			continue
		}

		fullPath := filepath.Join(dir, file.Name())
		records, err := GetFileContent(fullPath)
		if err != nil {
			fmt.Printf("Error reading %s: %v\n", file.Name(), err)
			continue
		}

		if len(records) < 2 {
			continue
		}

		headers := records[0]
		for _, row := range records[1:] {
			if isEmptyRow(row) {
				continue
			}

			// Some files (like ksrm.csv) have multiple faculty per row (name, name 2, etc.)
			// We handle the primary mapping here.
			faculty := MapRecordToFaculty(headers, row, file.Name())
			if faculty.Name != "" {
				allFaculty = append(allFaculty, faculty)
			}

			// Handle secondary faculty in the same row if they exist (ksrm layout)
			if contains(headers, "person-name 2") {
				f2 := MapSecondary(headers, row, " 2")
				if f2.Name != "" {
					allFaculty = append(allFaculty, f2)
				}
			}
		}
	}
	return allFaculty, nil
}

func MapRecordToFaculty(headers []string, record []string, fileName string) Faculty {
	f := Faculty{SocialLinks: []string{}}
	isKSOL := strings.Contains(fileName, "ksol")

	for i, header := range headers {
		if i >= len(record) {
			break
		}
		val := strings.TrimSpace(record[i])
		if val == "" {
			continue
		}

		switch {
		// Name Logic
		case header == "wph_element", header == "person-name", header == "fusion-title-heading":
			f.Name = val
		case header == "fusion-text 2" && isKSOL: // KSOL specific
			f.Name = val
		case header == "fusion-text" && !contains(headers, "fusion-title-heading") && !isKSOL:
			f.Name = val
		case header == "tablescraper-selected-row" && !strings.Contains(val, "Professor"):
			f.Name = val

		// Designation Logic
		case header == "wph_element 5", header == "person-title", header == "fusion-text 2" && !isKSOL:
			f.Designation = val
		case header == "fusion-text 3" && isKSOL:
			f.Designation = val
		case header == "fusion-text" && contains(headers, "fusion-title-heading"):
			f.Designation = val
		case strings.Contains(header, "row 2") || (header == "tablescraper-selected-row" && strings.Contains(val, "Professor")):
			f.Designation = val

		// Meta Logic
		case header == "wph_element 3" || header == "fusion-text 7":
			f.Email = strings.TrimPrefix(val, "mailto:")
		case header == "wph_element 6" || header == "person-content" || header == "fusion-text 4":
			f.Bio = val
		case strings.Contains(header, "src"):
			f.Image = val
		case strings.Contains(header, "href") || strings.Contains(header, "profile"):
			if strings.Contains(val, "mailto:") {
				f.Email = strings.TrimPrefix(val, "mailto:")
			} else if strings.Contains(val, "/profiles/") || strings.Contains(val, "/staff/") || strings.Contains(val, "faculty.kiit") {
				f.ProfileURL = val
			} else {
				f.SocialLinks = append(f.SocialLinks, val)
			}
		}
	}
	return f
}

// MapSecondary handles grid-style CSVs where columns are duplicated (name, name 2, etc.)
func MapSecondary(headers []string, record []string, suffix string) Faculty {
	f := Faculty{SocialLinks: []string{}}
	for i, h := range headers {
		if strings.HasSuffix(h, suffix) {
			val := record[i]
			if strings.Contains(h, "name") {
				f.Name = val
			}
			if strings.Contains(h, "title") {
				f.Designation = val
			}
			if strings.Contains(h, "content") {
				f.Bio = val
			}
			if strings.Contains(h, "src") {
				f.Image = val
			}
		}
	}
	return f
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}
	return false
}

func isEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}
