package utils

import (
	"bufio"
	"company-agency-cli/entities"
	"company-agency-cli/storage"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var cities = []string{
	"tehran",
	"isfahan",
	"shiraz",
	"mashhad",
	"tabriz",
	"kish",
	"rasht",
	"ahvaz",
	"kerman",
	"yazd",
	"hamedan",
	"qom",
	"karaj",
	"urmia",
	"zanjan",
	"sari",
	"gorgan",
	"ardabil",
	"kermanshah",
	"ilam",
	"khorramabad",
	"sanandaj",
	"qazvin",
	"semnan",
	"birjand",
	"bojnord",
	"zahedan",
	"bandarabbas",
	"bushehr",
	"yasuj",
	"shahrekord",
	"arak",
}

func ValidateRegion(region string) bool {
	for _, city := range cities {
		if city == region {
			return true
		}
	}
	return false
}

func PrintValidCities() {
	for _, city := range cities {
		fmt.Printf("  - %s\n", city)
	}
}

func ValidateAgencyID(id string) (string, error) {
	id = strings.TrimSpace(id)

	if id == "" {
		return "", fmt.Errorf("ID cannot be empty")
	}

	num, err := strconv.Atoi(id)

	if err != nil {
		return "", fmt.Errorf("ID must be a number")
	}

	if num < 1 {
		return "", fmt.Errorf("ID must be positive")
	}

	return id, nil
}

func GetIDFromUser(prompt string) (string, error) {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print(prompt)
	scanner.Scan()

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("error reading input: %v", err)
	}

	id := strings.TrimSpace(scanner.Text())
	if id == "" {
		return "", fmt.Errorf("ID cannot be empty")
	}

	return id, nil
}

func GenerateID() string {
	agencies, err := storage.ReadAgenciesFromFile()

	if err != nil {
		return "1"
	}

	maxID := 0

	for _, agency := range agencies {
		id, _ := strconv.Atoi(agency.Id)
		if id > maxID {
			maxID = id
		}
	}

	newID := strconv.Itoa(maxID + 1)

	return newID
}

func GetAgenciesByRegion(region string) ([]entities.Agency, error) {
	allAgencies, err := storage.ReadAgenciesFromFile()

	if err != nil {
		return nil, err
	}

	var regionAgencies []entities.Agency

	for _, agency := range allAgencies {
		if agency.Region == region {
			regionAgencies = append(regionAgencies, agency)
		}
	}

	return regionAgencies, nil
}

func FindAgencyByID(region, id string) (*entities.Agency, error) {
	agencies, err := storage.ReadAgenciesFromFile()

	if err != nil {
		return nil, fmt.Errorf("error reading data: %v", err)
	}

	for i, agency := range agencies {
		if agency.Id == id && agency.Region == region {
			return &agencies[i], nil
		}
	}

	return nil, fmt.Errorf("agency with ID '%s' not found in %s", id, region)
}

func ValidateInputs(command, region string) error {
	if command == "" {
		return fmt.Errorf("command is required")
	}

	if region == "" {
		return fmt.Errorf("region is required")
	}

	if !ValidateRegion(region) {
		fmt.Println("Valid cities :")
		PrintValidCities()
		return fmt.Errorf("invalid region: %s", region)
	}

	return nil
}
