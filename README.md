# KIIT Faculty Scraper

A robust Go-based utility designed to aggregate, normalize, and export faculty data from various KIIT University school departments. This tool handles heterogeneous CSV structures—ranging from standard lists to complex grid layouts—and consolidates them into a unified, strictly-typed JSON database.

## Features

* **Multi-Schema Support**: Intelligently parses 18+ different CSV header formats (e.g., fusion-text, wph_element, tablescraper-selected-row).
* **Grid Layout Processing**: Specifically handles "Multi-Person" rows (found in schools like KSRM) where multiple faculty profiles are stored horizontally in a single CSV record.
* **Data Normalization**:
* Automatically strips mailto: prefixes from email strings.
* Differentiates between Profile URLs and Social Media links.
* Filters out asset URLs (images/icons) from social link arrays.


* **Strict Typing**: Ensures all output matches the Go Faculty struct for seamless integration with frontend applications or databases.

## Project Structure

```text
.
├── main.go               # Entry point: Orchestrates scraping and JSON encoding
├── data/                 # Source directory containing .csv files from various schools
├── faculty.json          # Generated output file
└── cmd/
    ├── scraper.go        # Core logic: File traversal and header mapping
    └── type.go           # Data models and JSON tags

```

## Data Model

The scraper maps all incoming data to the following Faculty struct:

```go
type Faculty struct {
    Name        string   `json:"name"`
    Image       string   `json:"image"`
    Email       string   `json:"email"`
    Designation string   `json:"designation"`
    Bio         string   `json:"bio"`
    ProfileURL  string   `json:"profile_url"`
    SocialLinks []string `json:"social_links"`
}

```

## Getting Started

### Prerequisites

* Go (1.23 or higher recommended)

### Installation and Usage

1. **Prepare Data**: Place all school-specific CSV files (e.g., cse.csv, ksrm.csv, biotech.csv) into the ./data/ directory.
2. **Initialize Module** (if not already done):

```bash
go mod init scraper

```

3. **Run the Scraper**:

```bash
go run main.go

```

## Mapping Logic

Because different schools use different CMS plugins, the scraper employs a Contextual Mapping strategy:

1. **Standard Mapping**: Detects common patterns like wph_element or person-name.
2. **Collision Handling**: In files where the same header (e.g., fusion-text) is used for different fields across different schools, the scraper inspects the sibling headers to determine if the field represents a Name or a Designation.
3. **Grid Detection**: For files like ksrm.csv, the scraper looks for numerical suffixes (e.g., person-name 2, person-name 3) to extract multiple faculty members from a single row.

## Output Example

The generated faculty.json will be formatted as follows:

```json
[
  {
    "name": "Dr. Nisha Tiwari",
    "image": "https://ksol.kiit.ac.in/wp-content/uploads/2024/10/Nisha-Tiwari.jpeg",
    "email": "nisha.tiwarifls@kiit.ac.in",
    "designation": "Assistant Professor (French)",
    "bio": "Dr. Nisha Tiwari is an Assistant Professor of French at the Department of Language...",
    "profile_url": "https://ksol.kiit.ac.in/profiles/nisha-tiwari/",
    "social_links": []
  }
]

```

