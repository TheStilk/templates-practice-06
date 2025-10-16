package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"prac06/contex"
	"prac06/strategy"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	trasportContex := &contex.TraverBookingContex{}

	fmt.Printf("Choise trasport:\n1 - Airplane\n2 - Train\n3 - Car\n4 - Bus\n")
	trasport, _ := reader.ReadString('\n')
	trasport = strings.TrimSpace(trasport)

	switch trasport {
	case "1":
		trasportContex.SetCategory(strategy.AirplaneStrategy{})
	case "2":
		trasportContex.SetCategory(strategy.TrainStrategy{})
	case "3":
		trasportContex.SetCategory(strategy.CarStrategy{})
	case "4":
		trasportContex.SetCategory(strategy.BusStrategy{})
	default:
		fmt.Printf("Uncorrect choise of transport")
		return
	}

	fmt.Print("Distance (km): ")
	distStr, _ := reader.ReadString('\n')
	distance, err := strconv.ParseFloat(strings.TrimSpace(distStr), 64)
	if err != nil || distance <= 0 {
		fmt.Println("Uncorrect distance")
		return
	}

	fmt.Print("Count of passengers: ")
	passStr, _ := reader.ReadString('\n')
	passengers, err := strconv.Atoi(strings.TrimSpace(passStr))
	if err != nil || passengers <= 0 {
		fmt.Println("Uncorrect count of passengers")
		return
	}

	fmt.Print("Service class (economy/business): ")
	class, _ := reader.ReadString('\n')
	class = strings.ToLower(strings.TrimSpace(class))
	if class != "economy" && class != "business" {
		class = "economy"
	}

	fmt.Print("Have any luggage? (y/n): ")
	luggage, _ := reader.ReadString('\n')
	hasLuggage := strings.ToLower(strings.TrimSpace(luggage)) == "y"

	fmt.Print("Have kids? (y/n): ")
	child, _ := reader.ReadString('\n')
	isChild := strings.ToLower(strings.TrimSpace(child)) == "y"

	fmt.Print("Have seniors? (y/n): ")
	senior, _ := reader.ReadString('\n')
	isSenior := strings.ToLower(strings.TrimSpace(senior)) == "y"

	if isChild && isSenior {
		fmt.Println("You can not be child and senior :(")
		return
	}

	req := strategy.BookingRequest{
		Distance:     distance,
		Passagers:    passengers,
		HasLuggage:   hasLuggage,
		IsChild:      isChild,
		IsSenior:     isSenior,
		ServiceClass: class,
	}

	total, err := trasportContex.CalculateCost(req)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	fmt.Printf("Total cost of trip: %.2f ₸\n", total)
}
