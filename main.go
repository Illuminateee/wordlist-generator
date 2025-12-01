package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	// Define command-line flags
	generateUsernames := flag.Bool("usernames", false, "Generate usernames wordlist")
	generatePasswords := flag.Bool("passwords", false, "Generate passwords wordlist")

	// Password options
	minLength := flag.Int("min-length", 0, "Minimum password length (default: no minimum)")
	withSymbols := flag.Bool("symbols", false, "Include symbols in passwords")
	withNumbers := flag.Bool("numbers", false, "Include numbers in passwords")
	maxLength := flag.Int("max-length", 0, "Maximum password length (default: no maximum)")

	// Targeted options
	targetName := flag.String("name", "", "Add variations with specific name")
	orgTerm := flag.String("org", "", "Add variations with organization-specific term")
	addSuffixes := flag.Bool("suffixes", false, "Add common suffixes (123, 2023, etc.)")

	// Output size
	count := flag.Int("count", 100000, "Number of entries to generate (default: 100000)")

	flag.Parse()

	if !*generateUsernames && !*generatePasswords {
		fmt.Println("Wordlist Generator for Indonesian Citizens")
		fmt.Println("==========================================")
		fmt.Println("\nUsage:")
		fmt.Println("  -usernames           Generate usernames wordlist")
		fmt.Println("  -passwords           Generate passwords wordlist")
		fmt.Println("\nPassword Options:")
		fmt.Println("  -min-length int      Minimum password length")
		fmt.Println("  -max-length int      Maximum password length")
		fmt.Println("  -symbols             Include symbols in passwords")
		fmt.Println("  -numbers             Include numbers in passwords")
		fmt.Println("\nTargeted Options:")
		fmt.Println("  -name string         Add variations with specific name")
		fmt.Println("  -org string          Add variations with organization-specific term")
		fmt.Println("  -suffixes            Add common suffixes (123, 2024, etc.)")
		fmt.Println("\nOther Options:")
		fmt.Println("  -count int           Number of entries to generate (default: 100000)")
		fmt.Println("\nExamples:")
		fmt.Println("  wordlist-generator -usernames")
		fmt.Println("  wordlist-generator -passwords")
		fmt.Println("  wordlist-generator -passwords -min-length 8 -symbols -numbers")
		fmt.Println("  wordlist-generator -usernames -name \"ahmad\" -org \"pertamina\" -suffixes")
		os.Exit(0)
	}

	if *generateUsernames {
		config := UsernameConfig{
			Count:       *count,
			TargetName:  *targetName,
			OrgTerm:     *orgTerm,
			AddSuffixes: *addSuffixes,
		}
		err := GenerateUsernames(config)
		if err != nil {
			fmt.Printf("Error generating usernames: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✓ Usernames wordlist generated: usernames_wordlist.txt")
	}

	if *generatePasswords {
		config := PasswordConfig{
			Count:       *count,
			MinLength:   *minLength,
			MaxLength:   *maxLength,
			WithSymbols: *withSymbols,
			WithNumbers: *withNumbers,
			TargetName:  *targetName,
			OrgTerm:     *orgTerm,
			AddSuffixes: *addSuffixes,
		}
		err := GeneratePasswords(config)
		if err != nil {
			fmt.Printf("Error generating passwords: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✓ Passwords wordlist generated: passwords_wordlist.txt")
	}
}
