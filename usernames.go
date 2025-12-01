package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type UsernameConfig struct {
	Count       int
	TargetName  string
	OrgTerm     string
	AddSuffixes bool
}

// Base Indonesian usernames commonly used
var baseUsernames = []string{
	// Admin related
	"admin", "administrator", "root", "superadmin", "sysadmin",
	"adminserver", "webadmin", "dbadmin", "netadmin",

	// Generic Indonesian usernames
	"user", "guest", "pengguna", "tamu", "operator",

	// Common Indonesian names
	"budi", "ahmad", "siti", "nur", "andi", "dewi", "sri", "eko",
	"agus", "rini", "hendra", "yanto", "yanti", "bambang", "wati",
	"dedi", "iwan", "rita", "tono", "joni", "joko", "made", "putu",
	"wayan", "kadek", "ketut", "komang", "nyoman",

	// Professional roles
	"manager", "supervisor", "staff", "karyawan", "pegawai",
	"direktur", "kepala", "wakil", "sekretaris", "bendahara",
	"kasir", "akuntan", "hrd", "marketing", "sales",

	// Department related
	"it", "finance", "accounting", "hr", "ga", "purchasing",
	"produksi", "gudang", "logistik", "warehouse", "security",

	// Indonesian government/organization related
	"petugas", "pns", "asn", "camat", "lurah", "rt", "rw",
	"kelurahan", "kecamatan", "desa", "dinas",

	// Education related
	"guru", "dosen", "mahasiswa", "siswa", "teacher", "student",
	"kepalaSekolah", "wakilKepala", "bk", "tataUsaha",

	// Technology related
	"developer", "programmer", "support", "helpdesk", "teknisi",
	"webmaster", "database", "network", "system",

	// Common combinations
	"adminbaru", "usertest", "testing", "test", "demo",
	"backup", "temp", "temporary", "public", "private",
}

// Common Indonesian name components (first names, last names, nicknames)
var indonesianNames = []string{
	// Common first names
	"abdul", "abdullah", "achmad", "adhitya", "adi", "aditya", "agung",
	"ahmad", "aji", "alam", "alif", "amin", "andi", "andika", "andre",
	"angga", "arif", "aris", "aryo", "asep", "bagas", "bagus", "bambang",
	"bima", "budi", "bunga", "cahya", "candra", "citra", "dani", "david",
	"dedy", "deni", "desi", "dewa", "dewi", "dian", "dika", "dimas",
	"dina", "doni", "dwi", "edi", "eka", "eko", "ela", "elia",
	"endah", "eri", "erik", "erna", "esti", "eva", "evi", "eza",
	"fahmi", "fajar", "fani", "farhan", "fatimah", "fauzi", "febri", "feni",
	"fikri", "fitra", "galih", "gita", "hafiz", "hani", "haris", "hasan",
	"hendra", "hendro", "heri", "herman", "heru", "huda", "husni", "ibrahim",
	"ida", "ika", "ilham", "imam", "ina", "indah", "indi", "indra",
	"ines", "ira", "irfan", "irma", "irvan", "ismail", "ita", "ivan",
	"iwan", "jaka", "jamil", "jaya", "jihan", "joko", "joni", "juli",
	"juna", "kadek", "kartika", "kevin", "komang", "kurnia", "laila", "lala",
	"lestari", "lilis", "linda", "lisa", "lita", "luna", "made", "mahar",
	"mahesa", "majid", "mala", "malik", "maya", "mega", "mira", "muhamad",
	"muhammad", "mulyadi", "nabila", "nadia", "naila", "nasir", "nata", "naufal",
	"nia", "nindi", "nina", "nisa", "novi", "novita", "nugroho", "nuh",
	"nur", "nurul", "nyoman", "oka", "oki", "olivia", "omar", "pandu",
	"petra", "pratama", "priyadi", "putra", "putri", "putu", "rachmat", "rade",
	"raf", "rafli", "rahma", "rahman", "raka", "rama", "rani", "ratna",
	"raya", "reza", "rian", "ridho", "riki", "rina", "rini", "rio",
	"risma", "rita", "rizal", "rizki", "robert", "roni", "rosa", "rossi",
	"roy", "rudi", "ryan", "sabrina", "safira", "salsabila", "salwa", "samuel",
	"sandy", "sari", "setia", "setiawan", "shinta", "siska", "siti", "sofia",
	"sri", "sudirman", "sugi", "sugih", "suharto", "sukma", "sulastri", "sulis",
	"sumardi", "sumarno", "suryadi", "susan", "susanti", "sutrisno", "tania", "taufik",
	"teguh", "tia", "tika", "tina", "tito", "tono", "tri", "umar",
	"usman", "vera", "vina", "wati", "wayan", "widi", "widya", "wiji",
	"winda", "wulan", "yanti", "yanto", "yogi", "yoga", "yudha", "yudi",
	"yusuf", "zahra", "zainal", "zaki", "zulfa", "zulfikar",
}

// Common Indonesian last names
var indonesianLastNames = []string{
	"santoso", "wijaya", "kusuma", "pratama", "putra", "putri", "wati",
	"setiawan", "gunawan", "hermawan", "kurniawan", "sutanto", "hartono",
	"lestari", "sari", "permana", "nugraha", "saputra", "saputri",
	"rahman", "hidayat", "ramadan", "hakim", "mahendra", "pranata",
	"firmansyah", "syahputra", "syahputri", "maulana", "firdaus",
}

// Common Indonesian nicknames
var indonesianNicknames = []string{
	// Short/cute nicknames
	"bud", "mad", "sit", "dew", "and", "eko", "rin", "yan", "ton", "jon",
	"adi", "aji", "dik", "mas", "mba", "kak", "dek", "bro", "sis",

	// Endearing terms
	"sayang", "cinta", "cantik", "ganteng", "imut", "manis", "lucu",

	// Common nickname patterns
	"boy", "girl", "babe", "baby", "honey", "dear", "love",

	// Indonesian specific
	"koko", "cece", "gege", "didi", "nana", "papa", "mama",
}

// Common prefixes and suffixes
var usernamePrefixes = []string{"", "user", "admin", "staff", "dev", "test"}
var usernameSuffixes = []string{
	"", "123", "456", "789", "2020", "2021", "2022", "2023", "2024", "2025",
	"01", "02", "03", "admin", "user", "id", "indo", "jkt", "bdg", "sby",
	"official", "real", "asli", "baru", "new", "old", "lama",
}

// Organization-specific terms commonly used in Indonesia
var orgTerms = []string{
	"pertamina", "telkom", "bni", "bri", "mandiri", "bca", "pln", "garuda",
	"bjb", "btn", "cimb", "danamon", "permata", "mega", "bukopin",
	"kemendikbud", "kemenkes", "polri", "tni", "pemda", "setda",
	"bappeda", "bkd", "dprd", "kpu", "bawaslu", "kejaksaan", "pengadilan",
	"rs", "rsud", "puskesmas", "dinas", "kantor", "instansi",
	"universitas", "institut", "sekolah", "smk", "sma", "smp", "sd",
	"perusahaan", "pt", "cv", "firma", "koperasi", "yayasan",
}

func GenerateUsernames(config UsernameConfig) error {
	file, err := os.Create("usernames_wordlist.txt")
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	usernameSet := make(map[string]bool)
	var usernames []string

	// Generate base usernames
	for _, username := range baseUsernames {
		if !usernameSet[username] {
			usernameSet[username] = true
			usernames = append(usernames, username)
		}
	}

	// Generate Indonesian name-based usernames
	for _, name := range indonesianNames {
		variations := []string{
			name,
			strings.ToLower(name),
			strings.Title(name),
		}

		for _, v := range variations {
			if !usernameSet[v] && len(v) > 2 {
				usernameSet[v] = true
				usernames = append(usernames, v)
			}
		}
	}

	// Generate combinations with prefixes and suffixes
	for _, base := range baseUsernames[:30] { // Limit to avoid too many combinations
		for _, suffix := range usernameSuffixes {
			combined := base + suffix
			if !usernameSet[combined] && combined != base {
				usernameSet[combined] = true
				usernames = append(usernames, combined)
			}
		}
	}

	// Generate name + number combinations
	for _, name := range indonesianNames[:100] {
		for i := 1; i <= 99; i++ {
			combined := fmt.Sprintf("%s%d", name, i)
			if !usernameSet[combined] {
				usernameSet[combined] = true
				usernames = append(usernames, combined)
			}
			if len(usernames) >= config.Count {
				break
			}
		}
		if len(usernames) >= config.Count {
			break
		}
	}

	// Add organization-specific variations
	for _, org := range orgTerms {
		variations := []string{
			org,
			"admin" + org,
			org + "admin",
			"user" + org,
			org + "user",
		}
		for _, v := range variations {
			if !usernameSet[v] {
				usernameSet[v] = true
				usernames = append(usernames, v)
			}
		}
	}

	// Add nickname-based usernames
	for _, nickname := range indonesianNicknames {
		variations := []string{
			nickname,
			strings.ToLower(nickname),
			strings.Title(nickname),
		}
		for _, v := range variations {
			if !usernameSet[v] && len(v) > 2 {
				usernameSet[v] = true
				usernames = append(usernames, v)
			}
		}

		// Nickname + numbers
		for _, num := range []string{"123", "456", "789", "01", "99", "2024"} {
			combined := nickname + num
			if !usernameSet[combined] {
				usernameSet[combined] = true
				usernames = append(usernames, combined)
			}
		}
	}

	// Add first name + last name combinations
	for i, firstName := range indonesianNames[:30] {
		for j, lastName := range indonesianLastNames {
			if i != j {
				variations := []string{
					firstName + lastName,
					firstName + "." + lastName,
					firstName + "_" + lastName,
					string(firstName[0]) + lastName, // first initial + last name
					firstName + string(lastName[0]), // first name + last initial
				}
				for _, v := range variations {
					if !usernameSet[v] {
						usernameSet[v] = true
						usernames = append(usernames, v)
					}
				}
			}
		}
	}

	// Add targeted variations if specified
	if config.TargetName != "" {
		targetVariations := generateTargetedUsernames(config.TargetName, config.AddSuffixes)
		for _, v := range targetVariations {
			if !usernameSet[v] {
				usernameSet[v] = true
				usernames = append(usernames, v)
			}
		}
	}

	if config.OrgTerm != "" {
		orgVariations := generateOrgSpecificUsernames(config.OrgTerm, config.AddSuffixes)
		for _, v := range orgVariations {
			if !usernameSet[v] {
				usernameSet[v] = true
				usernames = append(usernames, v)
			}
		}
	}

	// Generate more combinations until we reach the target count
	for len(usernames) < config.Count {
		// Combine Indonesian names with org terms
		for _, name := range indonesianNames {
			for _, org := range orgTerms {
				variations := []string{
					name + "." + org,
					name + "_" + org,
					org + "." + name,
					org + "_" + name,
				}
				for _, v := range variations {
					if !usernameSet[v] {
						usernameSet[v] = true
						usernames = append(usernames, v)
					}
					if len(usernames) >= config.Count {
						break
					}
				}
				if len(usernames) >= config.Count {
					break
				}
			}
			if len(usernames) >= config.Count {
				break
			}
		}

		// If we still need more, add more number variations
		if len(usernames) < config.Count {
			for _, name := range indonesianNames {
				for i := 100; i <= 9999; i++ {
					combined := fmt.Sprintf("%s%d", name, i)
					if !usernameSet[combined] {
						usernameSet[combined] = true
						usernames = append(usernames, combined)
					}
					if len(usernames) >= config.Count {
						break
					}
				}
				if len(usernames) >= config.Count {
					break
				}
			}
		}

		// Safety break to avoid infinite loop
		if len(usernames) >= config.Count || len(usernameSet) == len(usernames) {
			break
		}
	}

	// Write to file
	count := 0
	for _, username := range usernames {
		if count >= config.Count {
			break
		}
		fmt.Fprintln(writer, username)
		count++
	}

	return nil
}

func generateTargetedUsernames(name string, addSuffixes bool) []string {
	var results []string
	name = strings.ToLower(name)

	variations := []string{
		name,
		"admin" + name,
		name + "admin",
		"user" + name,
		name + "user",
		name + ".admin",
		name + "_admin",
		"admin." + name,
		"admin_" + name,
	}

	if addSuffixes {
		for _, base := range variations {
			for _, suffix := range usernameSuffixes {
				if suffix != "" {
					results = append(results, base+suffix)
				}
			}
		}
	}

	results = append(results, variations...)
	return results
}

func generateOrgSpecificUsernames(org string, addSuffixes bool) []string {
	var results []string
	org = strings.ToLower(org)

	variations := []string{
		org,
		"admin" + org,
		org + "admin",
		"user" + org,
		org + "user",
		org + ".admin",
		org + "_admin",
		"admin." + org,
		"admin_" + org,
		"it" + org,
		org + "it",
		"support" + org,
		org + "support",
	}

	if addSuffixes {
		for _, base := range variations {
			for _, suffix := range usernameSuffixes {
				if suffix != "" {
					results = append(results, base+suffix)
				}
			}
		}
	}

	results = append(results, variations...)
	return results
}
