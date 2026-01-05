package main

import "fmt"

// ---------- VALIDATION FUNCTIONS ----------

func isValidWeightUnit(unit string) bool {
	return unit == "mg" || unit == "g" || unit == "kg"
}

func isValidVolumeUnit(unit string) bool {
	return unit == "ml" || unit == "l" || unit == "kl"
}

// ---------- CONVERSION FUNCTIONS ----------

// Weight → Volume (1g = 1ml)
func convertWeightToVolume(weight float64, weightUnit string, volumeUnit string) float64 {
	if weightUnit == "mg" {
		weight = weight / 1000
	} else if weightUnit == "kg" {
		weight = weight * 1000
	}

	ml := weight

	if volumeUnit == "l" {
		return ml / 1000
	} else if volumeUnit == "kl" {
		return ml / 1000000
	}

	return ml
}

// Volume → Weight (1ml = 1g)
func convertVolumeToWeight(volume float64, volumeUnit string, weightUnit string) float64 {
	if volumeUnit == "l" {
		volume = volume * 1000
	} else if volumeUnit == "kl" {
		volume = volume * 1000000
	}

	grams := volume

	if weightUnit == "mg" {
		return grams * 1000
	} else if weightUnit == "kg" {
		return grams / 1000
	}

	return grams
}

// Weight → Weight
func convertWeightToWeight(weight float64, from string, to string) float64 {
	if from == "mg" {
		weight = weight / 1000
	} else if from == "kg" {
		weight = weight * 1000
	}

	if to == "mg" {
		return weight * 1000
	} else if to == "kg" {
		return weight / 1000
	}

	return weight
}

// Volume → Volume
func convertVolumeToVolume(volume float64, from string, to string) float64 {
	if from == "l" {
		volume = volume * 1000
	} else if from == "kl" {
		volume = volume * 1000000
	}

	if to == "l" {
		return volume / 1000
	} else if to == "kl" {
		return volume / 1000000
	}

	return volume
}

// ---------- MAIN PROGRAM ----------

func main() {
	for {
		var choice int

		fmt.Println("\n=== UNIT CONVERTER ===")
		fmt.Println("1. Weight → Weight")
		fmt.Println("2. Volume → Volume")
		fmt.Println("3. Weight → Volume")
		fmt.Println("4. Volume → Weight")
		fmt.Print("Enter choice (1–4): ")
		fmt.Scan(&choice)

		if choice < 1 || choice > 4 {
			fmt.Println(" Invalid choice. Try again.")
			continue
		}

		if choice == 1 {
			var value float64
			var from, to string

			fmt.Print("Enter weight value: ")
			fmt.Scan(&value)

			fmt.Print("Enter from weight unit (mg / g / kg): ")
			fmt.Scan(&from)

			fmt.Print("Enter to weight unit (mg / g / kg): ")
			fmt.Scan(&to)

			if !isValidWeightUnit(from) || !isValidWeightUnit(to) {
				fmt.Println(" Invalid weight unit. Try again.")
				continue
			}

			result := convertWeightToWeight(value, from, to)
			fmt.Printf(" Result: %.g %s\n", result, to)

		} else if choice == 2 {
			var value float64
			var from, to string

			fmt.Print("Enter volume value: ")
			fmt.Scan(&value)

			fmt.Print("Enter from volume unit (ml / l / kl): ")
			fmt.Scan(&from)

			fmt.Print("Enter to volume unit (ml / l / kl): ")
			fmt.Scan(&to)

			if !isValidVolumeUnit(from) || !isValidVolumeUnit(to) {
				fmt.Println(" Invalid volume unit. Try again.")
				continue
			}

			result := convertVolumeToVolume(value, from, to)
			fmt.Printf(" Result: %.3f %s\n", result, to)

		} else if choice == 3 {
			var value float64
			var weightUnit, volumeUnit string

			fmt.Print("Enter weight value: ")
			fmt.Scan(&value)

			fmt.Print("Enter weight unit (mg / g / kg): ")
			fmt.Scan(&weightUnit)

			fmt.Print("Enter volume unit (ml / l / kl): ")
			fmt.Scan(&volumeUnit)

			if !isValidWeightUnit(weightUnit) || !isValidVolumeUnit(volumeUnit) {
				fmt.Println(" Invalid unit. Try again.")
				continue
			}

			result := convertWeightToVolume(value, weightUnit, volumeUnit)
			fmt.Printf(" Result: %.3f %s\n", result, volumeUnit)

		} else if choice == 4 {
			var value float64
			var volumeUnit, weightUnit string

			fmt.Print("Enter volume value: ")
			fmt.Scan(&value)

			fmt.Print("Enter volume unit (ml / l / kl): ")
			fmt.Scan(&volumeUnit)

			fmt.Print("Enter weight unit (mg / g / kg): ")
			fmt.Scan(&weightUnit)

			if !isValidVolumeUnit(volumeUnit) || !isValidWeightUnit(weightUnit) {
				fmt.Println(" Invalid unit. Try again.")
				continue
			}

			result := convertVolumeToWeight(value, volumeUnit, weightUnit)
			fmt.Printf(" Result: %.3f %s\n", result, weightUnit)

		} else {
			fmt.Println("Invalid choice.")
		}
	}
}
