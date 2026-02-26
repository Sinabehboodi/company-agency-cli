package main

import (
	"bufio"
	"company-agency-cli/entities"
	"company-agency-cli/storage"
	"company-agency-cli/utils"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	fmt.Println("Welcome to the Company Agency app.")
	fmt.Println("=================================")

	command := flag.String("command", "", "list | create | edit | ...")
	region := flag.String("region", "", "tehran | shiraz | mashhad | ...")

	flag.Parse()

	for {
		runCommand(*command, *region)
		scanner := bufio.NewScanner(os.Stdin)
		fmt.Println("Please enter another command")
		scanner.Scan()
		*command = scanner.Text()
	}

}

func runCommand(command, region string) {
	if err := utils.ValidateInputs(command, region); err != nil {
		fmt.Println("Error:", err)
		return
	}
	executeCommand(command, region)
}

func executeCommand(command, region string) {
	switch command {
	case "list", "l":
		listOfAgencies(region)

	case "get", "g":
		id, err := utils.GetIDFromUser("Enter Agency ID: ")
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		getOfAgency(region, id)

	case "create", "c":
		createOfAgency(region)

	case "edit", "e":
		id, err := utils.GetIDFromUser("Enter Agency ID to edit: ")
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		editOfAgency(region, id)

	case "status", "s":
		statusOfAgency(region)

	case "exit", "0":
		fmt.Println("Bye!")
		os.Exit(0)

	default:
		fmt.Printf("Invalid command: '%s'\n", command)
		fmt.Println("Available commands: list, get, create, edit, status, exit")
	}
}

func listOfAgencies(region string) {
	agencies, err := utils.GetAgenciesByRegion(region)

	if err != nil {
		fmt.Printf("Error reading data: %v\n", err)
		return
	}

	if len(agencies) == 0 {
		fmt.Printf("No agencies found in %s\n", region)
		return
	}

	fmt.Printf("\n=== Agencies in %s ===\n", region)
	fmt.Printf("%-10s %-20s %-15s %-10s\n", "ID", "Name", "Phone", "Employees")
	fmt.Println("----------------------------------------")

	for _, agency := range agencies {
		fmt.Printf("%-10s %-20s %-15s %-10d\n",
			agency.Id,
			agency.Name,
			agency.PhoneNumber,
			agency.CountOfEmployee)
	}
	fmt.Println()
}

func getOfAgency(region, id string) {
	validID, err := utils.ValidateAgencyID(id)

	if err != nil {
		fmt.Printf("Invalid ID: %v\n", err)
		return
	}

	agency, err := utils.FindAgencyByID(region, validID)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("AGENCY DETAILS")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("ID: %s\n", agency.Id)
	fmt.Printf("Name: %s\n", agency.Name)
	fmt.Printf("Address: %s\n", agency.Address)
	fmt.Printf("Phone: %s\n", agency.PhoneNumber)
	fmt.Printf("Membership Date: %s\n", agency.DateofMembership)
	fmt.Printf("Employees: %d\n", agency.CountOfEmployee)
	fmt.Printf("Region: %s\n", agency.Region)
	fmt.Println(strings.Repeat("=", 50) + "\n")
}

func createOfAgency(region string) {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Enter Agency Name: ")
	scanner.Scan()
	name := scanner.Text()

	if name == "" {
		fmt.Println("Name cannot be empty!")
		return
	}

	fmt.Print("Enter Address: ")
	scanner.Scan()
	address := scanner.Text()

	fmt.Print("Enter Phone Number: ")
	scanner.Scan()
	phone := scanner.Text()

	fmt.Print("Enter Employee Count: ")
	scanner.Scan()
	var empCount uint16
	fmt.Sscanf(scanner.Text(), "%d", &empCount)

	newId := utils.GenerateID()

	newAgency := entities.Agency{
		Id:               newId,
		Name:             name,
		Address:          address,
		PhoneNumber:      phone,
		DateofMembership: time.Now().Format("2006-01-02"),
		CountOfEmployee:  empCount,
		Region:           region,
	}

	agencies, err := storage.ReadAgenciesFromFile()

	if err != nil {
		fmt.Printf("Error reading data: %v\n", err)
		return
	}

	agencies = append(agencies, newAgency)

	err = storage.WriteAgenciesToFile(agencies)

	if err != nil {
		fmt.Printf("Error saving data: %v\n", err)
		return
	}

	fmt.Printf("Agency created successfully with ID: %s\n", newAgency.Id)
}

func editOfAgency(region, id string) {
	validID, err := utils.ValidateAgencyID(id)

	if err != nil {
		fmt.Printf("Invalid ID: %v\n", err)
		return
	}

	agencies, err := storage.ReadAgenciesFromFile()

	if err != nil {
		fmt.Printf("Error reading data: %v\n", err)
		return
	}

	var index = -1

	for i, agency := range agencies {
		if agency.Id == validID && agency.Region == region {
			index = i
			break
		}
	}

	if index == -1 {
		fmt.Printf("Error: Agency with ID '%s' not found in %s\n", id, region)
		return
	}

	fmt.Println("\n" + strings.Repeat("-", 40))
	fmt.Println("Current Agency Information:")
	fmt.Println(strings.Repeat("-", 40))
	fmt.Printf("Name: %s\n", agencies[index].Name)
	fmt.Printf("Address: %s\n", agencies[index].Address)
	fmt.Printf("Phone: %s\n", agencies[index].PhoneNumber)
	fmt.Printf("Employees: %d\n", agencies[index].CountOfEmployee)
	fmt.Println(strings.Repeat("-", 40))
	fmt.Println("(Press Enter to keep current value)")

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Printf("New Name [%s]: ", agencies[index].Name)
	scanner.Scan()
	if name := strings.TrimSpace(scanner.Text()); name != "" {
		agencies[index].Name = name
	}

	fmt.Printf("New Address [%s]: ", agencies[index].Address)
	scanner.Scan()
	if address := strings.TrimSpace(scanner.Text()); address != "" {
		agencies[index].Address = address
	}

	fmt.Printf("New Phone [%s]: ", agencies[index].PhoneNumber)
	scanner.Scan()
	if phone := strings.TrimSpace(scanner.Text()); phone != "" {
		agencies[index].PhoneNumber = phone
	}

	fmt.Printf("New Employee Count [%d]: ", agencies[index].CountOfEmployee)
	scanner.Scan()
	if empStr := strings.TrimSpace(scanner.Text()); empStr != "" {
		var empCount uint16
		_, err := fmt.Sscanf(empStr, "%d", &empCount)
		if err == nil && empCount > 0 {
			agencies[index].CountOfEmployee = empCount
		} else {
			fmt.Println("Invalid input. Keeping current value.")
		}
	}

	err = storage.WriteAgenciesToFile(agencies)

	if err != nil {
		fmt.Printf("Error saving changes: %v\n", err)
		return
	}

	fmt.Println("\nAgency information updated successfully!")
}

func statusOfAgency(region string) {
	agencies, err := storage.ReadAgenciesFromFile()

	if err != nil {
		fmt.Printf("Error reading data: %v\n", err)
		return
	}

	var regionAgencies []entities.Agency

	for _, agency := range agencies {
		if agency.Region == region {
			regionAgencies = append(regionAgencies, agency)
		}
	}

	totalAgencies := len(regionAgencies)

	totalEmployees := 0

	for _, agency := range regionAgencies {
		totalEmployees += int(agency.CountOfEmployee)
	}

	fmt.Println("\n" + strings.Repeat("=", 45))
	fmt.Printf("STATUS REPORT: %s\n", strings.ToUpper(region))
	fmt.Println(strings.Repeat("=", 45))
	fmt.Printf("Total Agencies: %d\n", totalAgencies)
	fmt.Printf("Total Employees: %d\n", totalEmployees)

	if totalAgencies > 0 {
		avgEmployees := float64(totalEmployees) / float64(totalAgencies)
		fmt.Printf("Average Employees per Agency: %.2f\n", avgEmployees)

		max := 0

		min := int(regionAgencies[0].CountOfEmployee)

		for _, agency := range regionAgencies {
			if int(agency.CountOfEmployee) > max {
				max = int(agency.CountOfEmployee)
			}
			if int(agency.CountOfEmployee) < min {
				min = int(agency.CountOfEmployee)
			}
		}
		fmt.Printf("Employee Range: %d - %d\n", min, max)
	}

	fmt.Println(strings.Repeat("=", 45) + "\n")
}
