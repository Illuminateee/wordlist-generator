package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type PasswordConfig struct {
	Count       int
	MinLength   int
	MaxLength   int
	WithSymbols bool
	WithNumbers bool
	TargetName  string
	OrgTerm     string
	AddSuffixes bool
}

// Top common passwords globally and for Indonesian users
var commonIndonesianPasswords = []string{
	// Top global passwords
	"123456", "password", "12345678", "qwerty", "123456789", "12345", "1234", "111111", "1234567",
	"dragon", "123123", "baseball", "iloveyou", "trustno1", "1234567890", "superman", "qwertyuiop",
	"1qaz2wsx", "monkey", "letmein", "master", "shadow", "jennifer", "jordan", "princess",
	"starwars", "batman", "football", "welcome", "abc123", "password123", "admin", "root",
	"administrator", "toor", "passw0rd", "p@ssw0rd", "p@ssword",

	// Keyboard patterns - QWERTY
	"qwerty", "qwerty123", "qwertyuiop", "asdfghjkl", "zxcvbnm", "qwertyui", "asdfgh",
	"zxcvb", "1qaz2wsx", "1q2w3e4r", "1q2w3e4r5t", "qazwsx", "qazwsxedc", "zaq12wsx",
	"!qaz2wsx", "1qazxsw2", "qweasdzxc", "qweasd", "zxasqw12", "zxcasdqwe",

	// Indonesian specific
	"indonesia", "indonesiaku", "indonesia123", "jakarta", "jakarta123", "jakartabarat",
	"garuda", "garudaindonesia", "merahputih", "merdeka", "nkri", "nkri2024",
	"bismillah", "alhamdulillah", "masukpakeko", "sayangkamu", "akucintakamu",

	// Common Indonesian words & phrases
	"sayang", "sayang123", "cinta", "cinta123", "sayangku", "cintaku", "sayangkamu123",
	"cantik", "ganteng", "keren", "mantap", "joss", "bahagia", "senang",
	"terima", "terimakasih", "maaf", "permisi",

	// Names + common patterns (Indonesian names)
	"budi123", "ahmad123", "siti123", "dewi123", "andi123", "agus123", "rini123",
	"budiman", "ahmadyani", "sitinur", "dewipertiwi", "andika123", "rizkiaja",

	// Religious phrases
	"allahakbar", "bismillah123", "astaghfirullah", "syukur", "allahuakbar",
	"subhanallah", "mashaallah", "insyaallah", "assalamualaikum",

	// Dates and years (common birth years & Indonesian dates)
	"17081945", "17agustus", "01januari", "31desember", "010101", "010203", "123123",
	"1980", "1981", "1982", "1983", "1984", "1985", "1986", "1987", "1988", "1989",
	"1990", "1991", "1992", "1993", "1994", "1995", "1996", "1997", "1998", "1999",
	"2000", "2001", "2002", "2003", "2004", "2005", "2006", "2007", "2008", "2009", "2010",
	"2020", "2021", "2022", "2023", "2024", "2025",

	// Phone patterns (Indonesian)
	"08123456789", "081234567890", "08111111111", "081212345678",
	"0812", "0813", "0815", "0817", "0818", "0819", "0821", "0822", "0823", "0852", "0853",

	// Indonesian cities
	"bandung", "bandung123", "surabaya", "surabaya123", "medan", "medan123",
	"semarang", "makassar", "palembang", "yogyakarta", "yogya", "jogja", "bali", "bali123",
	"solo", "malang", "bogor", "depok", "tangerang", "bekasi",

	// Football teams & sports
	"persija", "persib", "persebaya", "arema", "psm", "persipura", "madura",
	"indonesia1", "garuda1", "timnas",

	// Indonesian slang & modern terms
	"anjay", "mantul", "gaspol", "cuan", "receh", "santuy", "ngab", "baper", "kepo", "goks",
	"viral", "kuy", "ggwp", "auto", "sultan", "bucin", "gercep",

	// Leetspeak variants
	"p@ssw0rd", "adm!n", "p@ssword123", "4dm1n", "r00t", "us3r", "l3tm31n",
	"p@ssw0rd!", "admin!23", "qw3rty", "p4ssw0rd", "1ndon3sia", "b!sm!llah",

	// Repeated characters
	"aaaaaa", "111111", "123123", "112233", "121212", "696969", "777777", "888888",

	// Common dictionary words
	"welcome", "welcome123", "master", "master123", "superman", "spiderman",
	"summer", "winter", "spring", "autumn", "sunshine", "freedom", "love", "happy",
}

// Common Indonesian words for password combinations (dictionary words & bi-grams)
var indonesianWords = []string{
	// Cities & places
	"indonesia", "jakarta", "bandung", "surabaya", "bali", "medan", "jogja", "solo", "malang",
	"semarang", "bogor", "depok", "tangerang", "bekasi", "makassar", "palembang", "manado",

	// Emotions & adjectives
	"sayang", "cinta", "cantik", "ganteng", "baik", "indah", "keren", "bagus", "hebat",
	"senang", "bahagia", "sedih", "marah", "lucu", "pintar", "rajin",

	// National symbols
	"merdeka", "garuda", "nusantara", "merah", "putih", "pancasila", "bhinneka",

	// Numbers (words)
	"satu", "dua", "tiga", "empat", "lima", "enam", "tujuh", "delapan", "sembilan", "sepuluh",

	// Days & time
	"hari", "bulan", "tahun", "minggu", "senin", "selasa", "rabu", "kamis", "jumat", "sabtu", "ahad",
	"pagi", "siang", "sore", "malam", "waktu",

	// Months
	"januari", "februari", "maret", "april", "mei", "juni", "juli", "agustus", "september", "oktober", "november", "desember",

	// Common actions & verbs
	"masuk", "keluar", "buka", "tutup", "makan", "minum", "tidur", "bangun",

	// English dictionary words (commonly used in Indonesia)
	"love", "happy", "smile", "sweet", "cool", "super", "mega", "great",
	"power", "strong", "winner", "king", "queen", "star", "moon", "sun",

	// Bi-grams (two-word combinations)
	"akucinta", "akusayang", "sayangkamu", "cintakamu", "ayocoba", "marimakan",
	"selamatpagi", "selamatsiang", "selamatsore", "selamatmalam",
}

// Number patterns commonly used (sequential, repeated, dates)
var commonNumbers = []string{
	// Sequential patterns
	"123", "1234", "12345", "123456", "1234567", "12345678", "123456789", "1234567890",
	"321", "456", "789", "987", "654", "0123", "4567", "6789",

	// Repeated numbers
	"111", "222", "333", "444", "555", "666", "777", "888", "999", "000",
	"1111", "2222", "3333", "4444", "5555", "6666", "7777", "8888", "9999", "0000",
	"11", "22", "33", "44", "55", "66", "77", "88", "99", "00",

	// Date patterns (DDMM, MMDD)
	"01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12",
	"13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23", "24", "25",
	"26", "27", "28", "29", "30", "31",
	"0101", "0102", "0201", "0303", "0404", "0505", "0606", "0707", "0808", "0909", "1010", "1111", "1212",
	"010101", "020202", "123123", "111111", "121212", "010203",

	// Years (recent)
	"2020", "2021", "2022", "2023", "2024", "2025", "2026",

	// Years (birth years 1980-2010)
	"1980", "1981", "1982", "1983", "1984", "1985", "1986", "1987", "1988", "1989",
	"1990", "1991", "1992", "1993", "1994", "1995", "1996", "1997", "1998", "1999",
	"2000", "2001", "2002", "2003", "2004", "2005", "2006", "2007", "2008", "2009", "2010",

	// Indonesian independence
	"1945", "17081945", "1708",

	// Common lucky/special numbers
	"69", "420", "007", "911", "1337", "2468", "1357",
}

// Symbol patterns (common prefixes/suffixes)
var commonSymbols = []string{
	"!", "!!", "!!!", "@", "@@", "@@@", "#", "##", "###", "$", "$$", "$$$",
	"%", "%%", "^", "^^", "&", "&&", "*", "**",
	"!@#", "@#$", "#$%", "!@#$", "!?", "?!", "!#", "#!",
	"123!", "!123", "@123", "#123", "$123", "321!",
}

// Common suffixes for passwords (numbers, symbols, years)
var passwordSuffixes = []string{
	// Symbols
	"!", "!!", "!!!", "@", "@@", "#", "##", "$", "$$", "%", "%%", "&", "*",
	"!@", "@!", "!#", "#!", "!?", "?!",

	// Sequential numbers
	"1", "12", "123", "1234", "12345", "123456", "321", "456", "789", "987",
	"01", "02", "03", "07", "08", "09", "10", "11", "17", "21", "69", "99", "00",

	// Symbols + numbers
	"@123", "!123", "#123", "$123", "123!", "123@", "123#",
	"!1", "!12", "@1", "@12", "#1", "#12",

	// Years
	"2020", "2021", "2022", "2023", "2024", "2025", "2026",
	"20", "21", "22", "23", "24", "25",
	"1990", "1995", "2000", "2005", "2010",
	"90", "95", "96", "97", "98", "99", "00", "01", "02", "03",
}

func GeneratePasswords(config PasswordConfig) error {
	file, err := os.Create("passwords_wordlist.txt")
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	passwordSet := make(map[string]bool)
	var passwords []string

	// If no specific requirements, generate common passwords
	if config.MinLength == 0 && !config.WithSymbols && !config.WithNumbers {
		// Add all common Indonesian passwords
		for _, pwd := range commonIndonesianPasswords {
			if !passwordSet[pwd] {
				passwordSet[pwd] = true
				passwords = append(passwords, pwd)
			}
		}

		// Generate combinations of Indonesian words + numbers
		for _, word := range indonesianWords {
			for _, num := range commonNumbers {
				combinations := []string{
					word + num,
					strings.Title(word) + num,
					strings.ToUpper(word) + num,
					num + word,
				}
				for _, pwd := range combinations {
					if !passwordSet[pwd] {
						passwordSet[pwd] = true
						passwords = append(passwords, pwd)
					}
				}
			}
		}

		// Generate name-based passwords with manglings
		for _, name := range indonesianNames[:100] {
			// Add name variations with manglings
			manglings := applyManglings(name)
			for _, mangled := range manglings {
				if !passwordSet[mangled] {
					passwordSet[mangled] = true
					passwords = append(passwords, mangled)
				}
			}

			for _, num := range commonNumbers[:20] {
				combinations := []string{
					name + num,
					strings.Title(name) + num,
					strings.ToUpper(name) + num,
				}
				for _, pwd := range combinations {
					if !passwordSet[pwd] {
						passwordSet[pwd] = true
						passwords = append(passwords, pwd)
					}
				}
			}
		}

		// Add leetspeak and mangled versions of common passwords
		for _, pwd := range commonIndonesianPasswords[:50] {
			manglings := applyManglings(pwd)
			for _, mangled := range manglings {
				if !passwordSet[mangled] {
					passwordSet[mangled] = true
					passwords = append(passwords, mangled)
				}
			}
		}
	}

	// Generate passwords with specific requirements
	if config.WithNumbers || config.WithSymbols || config.MinLength > 0 {
		for _, base := range append(commonIndonesianPasswords, indonesianWords...) {
			variations := generatePasswordVariations(base, config)
			for _, pwd := range variations {
				if meetsRequirements(pwd, config) && !passwordSet[pwd] {
					passwordSet[pwd] = true
					passwords = append(passwords, pwd)
				}
			}
		}

		// Add name-based variations
		for _, name := range indonesianNames[:150] {
			variations := generatePasswordVariations(name, config)
			for _, pwd := range variations {
				if meetsRequirements(pwd, config) && !passwordSet[pwd] {
					passwordSet[pwd] = true
					passwords = append(passwords, pwd)
				}
			}
		}
	}

	// Add targeted variations
	if config.TargetName != "" {
		targetPasswords := generateTargetedPasswords(config.TargetName, config)
		for _, pwd := range targetPasswords {
			if meetsRequirements(pwd, config) && !passwordSet[pwd] {
				passwordSet[pwd] = true
				passwords = append(passwords, pwd)
			}
		}
	}

	if config.OrgTerm != "" {
		orgPasswords := generateOrgSpecificPasswords(config.OrgTerm, config)
		for _, pwd := range orgPasswords {
			if meetsRequirements(pwd, config) && !passwordSet[pwd] {
				passwordSet[pwd] = true
				passwords = append(passwords, pwd)
			}
		}
	}

	// Generate more combinations to reach target count
	for len(passwords) < config.Count {
		// Combine words with suffixes
		for _, word := range indonesianWords {
			for _, suffix := range passwordSuffixes {
				pwd := word + suffix
				if meetsRequirements(pwd, config) && !passwordSet[pwd] {
					passwordSet[pwd] = true
					passwords = append(passwords, pwd)
				}

				// Title case
				pwd = strings.Title(word) + suffix
				if meetsRequirements(pwd, config) && !passwordSet[pwd] {
					passwordSet[pwd] = true
					passwords = append(passwords, pwd)
				}

				if len(passwords) >= config.Count {
					break
				}
			}
			if len(passwords) >= config.Count {
				break
			}
		}

		// Generate more complex combinations
		if len(passwords) < config.Count {
			for i, word1 := range indonesianWords {
				for j, word2 := range indonesianWords {
					if i != j {
						for _, num := range commonNumbers[:15] {
							combinations := []string{
								word1 + word2 + num,
								strings.Title(word1) + word2 + num,
								word1 + strings.Title(word2) + num,
								strings.Title(word1) + strings.Title(word2) + num,
							}

							if config.WithSymbols {
								for _, sym := range commonSymbols[:5] {
									combinations = append(combinations, word1+word2+num+sym)
									combinations = append(combinations, word1+sym+word2+num)
								}
							}

							for _, pwd := range combinations {
								if meetsRequirements(pwd, config) && !passwordSet[pwd] {
									passwordSet[pwd] = true
									passwords = append(passwords, pwd)
								}
								if len(passwords) >= config.Count {
									break
								}
							}
							if len(passwords) >= config.Count {
								break
							}
						}
					}
					if len(passwords) >= config.Count {
						break
					}
				}
				if len(passwords) >= config.Count {
					break
				}
			}
		}

		// Safety break
		if len(passwords) >= config.Count || len(passwordSet) == len(passwords) {
			break
		}
	}

	// Write to file
	count := 0
	for _, password := range passwords {
		if count >= config.Count {
			break
		}
		fmt.Fprintln(writer, password)
		count++
	}

	return nil
}

func generatePasswordVariations(base string, config PasswordConfig) []string {
	var variations []string

	// Base variations
	variations = append(variations, base)
	variations = append(variations, strings.Title(base))
	variations = append(variations, strings.ToUpper(base))

	if config.WithNumbers {
		for _, num := range commonNumbers {
			variations = append(variations, base+num)
			variations = append(variations, num+base)
			variations = append(variations, strings.Title(base)+num)
			variations = append(variations, num+strings.Title(base))
		}
	}

	if config.WithSymbols {
		for _, sym := range commonSymbols {
			variations = append(variations, base+sym)
			variations = append(variations, sym+base)
			variations = append(variations, strings.Title(base)+sym)

			if config.WithNumbers {
				for _, num := range commonNumbers[:10] {
					variations = append(variations, base+num+sym)
					variations = append(variations, base+sym+num)
					variations = append(variations, strings.Title(base)+num+sym)
				}
			}
		}
	}

	if config.AddSuffixes {
		for _, suffix := range passwordSuffixes {
			variations = append(variations, base+suffix)
			variations = append(variations, strings.Title(base)+suffix)
		}
	}

	return variations
}

func generateTargetedPasswords(name string, config PasswordConfig) []string {
	var results []string
	name = strings.ToLower(name)

	variations := []string{name, strings.Title(name)}

	for _, base := range variations {
		results = append(results, base)

		for _, num := range commonNumbers {
			results = append(results, base+num)
			results = append(results, num+base)
		}

		if config.WithSymbols {
			for _, sym := range commonSymbols {
				results = append(results, base+sym)
				for _, num := range commonNumbers[:10] {
					results = append(results, base+num+sym)
					results = append(results, base+sym+num)
				}
			}
		}
	}

	return results
}

func generateOrgSpecificPasswords(org string, config PasswordConfig) []string {
	var results []string
	org = strings.ToLower(org)

	variations := []string{org, strings.Title(org), strings.ToUpper(org)}

	for _, base := range variations {
		results = append(results, base)

		for _, num := range commonNumbers {
			results = append(results, base+num)
			results = append(results, num+base)
		}

		if config.WithSymbols {
			for _, sym := range commonSymbols {
				results = append(results, base+sym)
				for _, num := range commonNumbers[:10] {
					results = append(results, base+num+sym)
					results = append(results, base+sym+num)
				}
			}
		}

		// Combine with common words
		commonWords := []string{"admin", "user", "staff", "2024", "2025", "123"}
		for _, word := range commonWords {
			results = append(results, base+word)
			results = append(results, word+base)
		}
	}

	return results
}

func meetsRequirements(password string, config PasswordConfig) bool {
	length := len(password)

	// Check minimum length
	if config.MinLength > 0 && length < config.MinLength {
		return false
	}

	// Check maximum length
	if config.MaxLength > 0 && length > config.MaxLength {
		return false
	}

	// Check if symbols are required
	if config.WithSymbols {
		hasSymbol := false
		symbols := "!@#$%^&*()_+-=[]{}|;:,.<>?"
		for _, char := range password {
			if strings.ContainsRune(symbols, char) {
				hasSymbol = true
				break
			}
		}
		if !hasSymbol {
			return false
		}
	}

	// Check if numbers are required
	if config.WithNumbers {
		hasNumber := false
		for _, char := range password {
			if char >= '0' && char <= '9' {
				hasNumber = true
				break
			}
		}
		if !hasNumber {
			return false
		}
	}

	return true
}

// applyManglings - Apply various password mangling techniques
func applyManglings(word string) []string {
	var results []string

	// Original
	results = append(results, word)

	// Capitalization variations
	results = append(results, strings.ToLower(word))
	results = append(results, strings.ToUpper(word))
	results = append(results, strings.Title(word))

	// First letter uppercase, rest lowercase
	if len(word) > 0 {
		results = append(results, strings.ToUpper(string(word[0]))+strings.ToLower(word[1:]))
	}

	// Leetspeak variations
	leetVariants := applyLeetspeak(word)
	results = append(results, leetVariants...)

	// Reversed word
	results = append(results, reverseString(word))
	results = append(results, reverseString(strings.Title(word)))

	// Repeated characters (double last char, double all)
	if len(word) > 0 {
		results = append(results, word+string(word[len(word)-1]))
		results = append(results, word+word)
	}

	// Append common numbers
	for _, num := range []string{"1", "12", "123", "1234", "321", "69", "99", "00", "01"} {
		results = append(results, word+num)
		results = append(results, strings.Title(word)+num)
	}

	// Append common symbols
	for _, sym := range []string{"!", "!!", "@", "#", "$", "!@", "!#"} {
		results = append(results, word+sym)
		results = append(results, strings.Title(word)+sym)
	}

	// Append years
	for _, year := range []string{"2023", "2024", "2025", "2020", "1990", "2000"} {
		results = append(results, word+year)
		results = append(results, strings.Title(word)+year)
	}

	// Common rule transforms (capitalize first + number)
	if len(word) > 0 {
		capitalized := strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
		for _, num := range []string{"1", "123", "2024"} {
			results = append(results, capitalized+num)
			results = append(results, capitalized+num+"!")
		}
	}

	return results
}

// applyLeetspeak - Convert characters to leetspeak variations
func applyLeetspeak(word string) []string {
	var results []string

	// Basic leetspeak (most common substitutions)
	leet1 := strings.ReplaceAll(word, "a", "@")
	leet1 = strings.ReplaceAll(leet1, "A", "@")
	leet1 = strings.ReplaceAll(leet1, "e", "3")
	leet1 = strings.ReplaceAll(leet1, "E", "3")
	leet1 = strings.ReplaceAll(leet1, "i", "!")
	leet1 = strings.ReplaceAll(leet1, "I", "!")
	leet1 = strings.ReplaceAll(leet1, "o", "0")
	leet1 = strings.ReplaceAll(leet1, "O", "0")
	if leet1 != word {
		results = append(results, leet1)
	}

	// Alternative leetspeak
	leet2 := strings.ReplaceAll(word, "a", "4")
	leet2 = strings.ReplaceAll(leet2, "A", "4")
	leet2 = strings.ReplaceAll(leet2, "e", "3")
	leet2 = strings.ReplaceAll(leet2, "E", "3")
	leet2 = strings.ReplaceAll(leet2, "i", "1")
	leet2 = strings.ReplaceAll(leet2, "I", "1")
	leet2 = strings.ReplaceAll(leet2, "o", "0")
	leet2 = strings.ReplaceAll(leet2, "O", "0")
	leet2 = strings.ReplaceAll(leet2, "s", "$")
	leet2 = strings.ReplaceAll(leet2, "S", "$")
	if leet2 != word && leet2 != leet1 {
		results = append(results, leet2)
	}

	// Partial leetspeak (only vowels)
	leet3 := strings.ReplaceAll(word, "a", "@")
	leet3 = strings.ReplaceAll(leet3, "o", "0")
	if leet3 != word && leet3 != leet1 && leet3 != leet2 {
		results = append(results, leet3)
	}

	// Common word-specific patterns
	lowerWord := strings.ToLower(word)
	switch lowerWord {
	case "admin":
		results = append(results, "adm!n", "4dm1n", "@dmin", "4dmin")
	case "password":
		results = append(results, "p@ssw0rd", "p@ssword", "passw0rd", "p4ssw0rd")
	case "user":
		results = append(results, "us3r", "u$er", "us@r")
	case "root":
		results = append(results, "r00t", "r0ot")
	case "love":
		results = append(results, "l0ve", "lov3", "l0v3")
	case "indonesia":
		results = append(results, "1nd0n3sia", "!ndonesia", "ind0nesia")
	case "sayang":
		results = append(results, "s@yang", "sayang", "$ayang")
	}

	return results
}

// reverseString - Reverse a string
func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
