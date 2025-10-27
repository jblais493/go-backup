package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("=== Inspecting Backup Program ===")

	// Step 1: See your environment
	fmt.Println("STEP 1: Environment")
	fmt.Printf("  USER: %s\n", os.Getenv("USER"))
	fmt.Printf("  HOME: %s\n", os.Getenv("HOME"))
	fmt.Printf("  PWD: %s\n", os.Getenv("PWD"))

	// Step 2: Test destination scanning
	fmt.Println("\nSTEP 2: Scan for destinations")
	destinations := scanDestinations()
	fmt.Printf("  Found %d destination(s)\n", len(destinations))

	if len(destinations) == 0 {
		fmt.Println("  ⚠️  No destinations found!")
		fmt.Println("  Try mounting a drive first:")
		fmt.Println("     udisksctl mount -b /dev/sdX1")
		os.Exit(0)
	}

	for i, dest := range destinations {
		fmt.Printf("\n  Destination %d:\n", i+1)
		fmt.Printf("    Name:  %s\n", dest.Name)
		fmt.Printf("    Path:  %s\n", dest.Path)
		fmt.Printf("    Label: %s\n", dest.Label)

		// Check if path actually exists and is readable
		info, err := os.Stat(dest.Path)
		if err != nil {
			fmt.Printf("    ❌ Error accessing: %v\n", err)
		} else {
			fmt.Printf("    ✓ Accessible (IsDir: %v)\n", info.IsDir())
		}
	}

	// Step 3: Test with first destination
	if len(destinations) > 0 {
		fmt.Println("\nSTEP 3: Test backup path construction")
		dest := destinations[0]

		testSources := []BackupSource{
			{Name: "Revere", Path: "/home/joshua/Revere"},
		}

		for _, src := range testSources {
			destPath := dest.Path + "/" + src.Name
			fmt.Printf("  %s → %s\n", src.Path, destPath)

			// Check if source exists
			if info, err := os.Stat(src.Path); err != nil {
				fmt.Printf("    ⚠️  Source doesn't exist: %v\n", err)
			} else {
				fmt.Printf("    ✓ Source exists (size: %d bytes)\n", info.Size())
			}
		}
	}

	fmt.Println("\n=== Inspection Complete ===")
}
