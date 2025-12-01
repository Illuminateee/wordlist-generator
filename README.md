# Indonesian Wordlist Generator

A powerful Go-based wordlist generator specifically designed for Indonesian usernames and passwords. This tool generates realistic wordlists based on common patterns used by Indonesian citizens, with advanced mangling techniques.

## 🚀 Features

### Password Generation
- ✅ **Top common passwords** (123456, password, qwerty, etc.)
- ✅ **Keyboard patterns** (qwertyuiop, asdfghjkl, 1qaz2wsx)
- ✅ **Indonesian-specific passwords** (indonesia123, bismillah, jakarta123)
- ✅ **Name-based passwords** (200+ Indonesian names)
- ✅ **Leetspeak variants** (p@ssw0rd, adm!n, us3r, 1nd0n3sia)
- ✅ **Years & date patterns** (1990, 2024, 010101, 17081945)
- ✅ **Common suffixes/prefixes** (!, @, #, 123, 2024)
- ✅ **Dictionary words & bi-grams** (sayang, akucinta, sayangkamu)
- ✅ **Organization terms** (pertamina, telkom, bni, garuda)
- ✅ **Advanced manglings**:
  - Capitalization variations
  - Reversed words
  - Repeated characters
  - Appended numbers/symbols/years
  - Common rule transforms

### Username Generation
- ✅ **Common Indonesian usernames** (admin, user, guest, etc.)
- ✅ **200+ Indonesian first names** (budi, ahmad, siti, dewi, etc.)
- ✅ **30+ Indonesian last names** (santoso, wijaya, kusuma, etc.)
- ✅ **40+ Indonesian nicknames** (sayang, koko, cece, etc.)
- ✅ **Professional roles** (manager, supervisor, direktur, etc.)
- ✅ **Departments** (it, finance, hr, marketing, etc.)
- ✅ **Organization-specific** (adminpertamina, telkomuser, etc.)
- ✅ **Name combinations** (budisantoso, ahmad.wijaya, etc.)
- ✅ **Customizable output** (100k - 1M+ entries)

### Advanced Options
- 🎯 **Targeted guessing** with specific names
- 🏢 **Organization-specific** terms
- 🔢 **Common suffixes** (123, 2024, etc.)
- 📏 **Length filtering** (min/max)
- 🔣 **Symbol requirements**
- 🔢 **Number requirements**

## 📦 Installation

### Method 1: Build from Source
```powershell
# Clone or navigate to the project directory
cd c:\Users\ariqa\Projects\wordlist-generator

# Build using PowerShell
.\build.ps1

# Or build using Command Prompt
build.bat

# Or build manually
go build -o wordlist-generator.exe
```

### Method 2: Direct Go Build
```powershell
go build -o wordlist-generator.exe
```

## 🎯 Usage

### Show Help
```powershell
.\wordlist-generator.exe
```

### Basic Usage

#### Generate Usernames
```powershell
# Generate 100k usernames
.\wordlist-generator.exe -usernames

# Generate 500k usernames
.\wordlist-generator.exe -usernames -count 500000

# Generate 1M usernames
.\wordlist-generator.exe -usernames -count 1000000
```

#### Generate Passwords
```powershell
# Generate 100k passwords (all patterns)
.\wordlist-generator.exe -passwords

# Generate 1M passwords
.\wordlist-generator.exe -passwords -count 1000000
```

### Advanced Password Generation

#### With Length Constraints
```powershell
# Minimum 8 characters
.\wordlist-generator.exe -passwords -min-length 8

# Between 8-12 characters
.\wordlist-generator.exe -passwords -min-length 8 -max-length 12

# Minimum 10 characters with numbers
.\wordlist-generator.exe -passwords -min-length 10 -numbers
```

#### With Symbols
```powershell
# Include symbols (!, @, #, $, etc.)
.\wordlist-generator.exe -passwords -symbols

# Symbols and numbers
.\wordlist-generator.exe -passwords -symbols -numbers

# Min 8 chars with symbols
.\wordlist-generator.exe -passwords -min-length 8 -symbols
```

#### With Numbers
```powershell
# Include numbers
.\wordlist-generator.exe -passwords -numbers

# Min 8 chars with numbers
.\wordlist-generator.exe -passwords -min-length 8 -numbers
```

#### Complete Requirements
```powershell
# Passwords: min 8 chars, symbols, and numbers
.\wordlist-generator.exe -passwords -min-length 8 -symbols -numbers

# Passwords: 8-16 chars, symbols, and numbers
.\wordlist-generator.exe -passwords -min-length 8 -max-length 16 -symbols -numbers
```

### Targeted Generation

#### Target Specific Person
```powershell
# Generate passwords for "budisantoso"
.\wordlist-generator.exe -passwords -name "budisantoso"

# With numbers
.\wordlist-generator.exe -passwords -name "budisantoso" -numbers

# With suffixes
.\wordlist-generator.exe -passwords -name "ahmad" -suffixes

# Complete targeted
.\wordlist-generator.exe -passwords -name "siti" -numbers -symbols -suffixes
```

#### Target Organization
```powershell
# Generate for "pertamina"
.\wordlist-generator.exe -passwords -org "pertamina"

# With suffixes
.\wordlist-generator.exe -passwords -org "telkom" -suffixes

# Complete
.\wordlist-generator.exe -passwords -org "bni" -numbers -symbols -suffixes
```

#### Combined Targeted Attack
```powershell
# Usernames and passwords for specific person/org
.\wordlist-generator.exe -usernames -passwords -name "ahmad" -org "pertamina" -suffixes

# With 500k count
.\wordlist-generator.exe -usernames -passwords -name "budi" -org "telkom" -suffixes -count 500000

# Complete social engineering wordlist
.\wordlist-generator.exe -usernames -passwords -name "sitidewi" -org "bni" -suffixes -numbers -count 250000
```

### Generate Both Usernames & Passwords
```powershell
# Both with default settings
.\wordlist-generator.exe -usernames -passwords

# Both with 500k count
.\wordlist-generator.exe -usernames -passwords -count 500000

# Both with organization
.\wordlist-generator.exe -usernames -passwords -org "garuda"
```

## 📊 Output Files

The tool generates the following files in the current directory:

- **`usernames_wordlist.txt`** - Generated usernames (one per line)
- **`passwords_wordlist.txt`** - Generated passwords (one per line)

File format example:
```
admin
administrator
budi
budi123
budisantoso
ahmad.wijaya
...
```

## 🎨 Pattern Examples

### Password Patterns

**Top Common**:
```
123456, password, qwerty, 12345678, admin
```

**Keyboard Patterns**:
```
qwertyuiop, asdfghjkl, 1qaz2wsx, 1q2w3e4r
```

**Indonesian Specific**:
```
indonesia123, jakarta123, bismillah, allahuakbar, sayangkamu
```

**Leetspeak**:
```
p@ssw0rd, adm!n, us3r, 1nd0n3sia, s@yang
```

**Mangled**:
```
Password123!, p@ssw0rd2024, Admin!23, Sayang@123
```

**Names**:
```
budi123, ahmadwijaya, sitidewi, Rizki2024
```

### Username Patterns

**Basic**:
```
admin, user, root, superadmin, operator
```

**Names**:
```
budi, ahmad, siti, dewi, rizki
```

**Name Combinations**:
```
budisantoso, ahmad.wijaya, siti_kusuma, bsantoso
```

**Organization**:
```
adminpertamina, telkomuser, bni.admin, ittelkom
```

## 🔧 Command-Line Options

### Main Options
| Flag | Description |
|------|-------------|
| `-usernames` | Generate usernames wordlist |
| `-passwords` | Generate passwords wordlist |

### Password-Specific Options
| Flag | Type | Description |
|------|------|-------------|
| `-min-length` | int | Minimum password length |
| `-max-length` | int | Maximum password length |
| `-symbols` | bool | Include symbols in passwords |
| `-numbers` | bool | Include numbers in passwords |

### Targeted Options
| Flag | Type | Description |
|------|------|-------------|
| `-name` | string | Add variations with specific name |
| `-org` | string | Add variations with organization term |
| `-suffixes` | bool | Add common suffixes (123, 2024, etc.) |

### Other Options
| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `-count` | int | 100000 | Number of entries to generate |

## 📈 Pattern Coverage

✅ **200+ base passwords** (global + Indonesian)  
✅ **200+ Indonesian first names**  
✅ **30+ Indonesian last names**  
✅ **40+ Indonesian nicknames**  
✅ **50+ organization terms**  
✅ **20+ keyboard patterns**  
✅ **80+ year/date combinations**  
✅ **60+ suffixes/prefixes**  
✅ **Leetspeak transformations** (15+ rules)  
✅ **Capitalization variations** (4+ per word)  
✅ **Reversed words**  
✅ **Repeated characters**  
✅ **Bi-gram phrases**  

**Total unique combinations: 100,000 - 1,000,000+**

## 🎓 Use Cases

### Penetration Testing Scenarios

```powershell
# General Indonesian username testing
.\wordlist-generator.exe -usernames -count 500000

# Targeted attack on specific organization
.\wordlist-generator.exe -usernames -passwords -org "pertamina" -suffixes -count 250000

# Password policy compliant (min 8 chars, numbers, symbols)
.\wordlist-generator.exe -passwords -min-length 8 -numbers -symbols -count 1000000

# Social engineering based on employee name
.\wordlist-generator.exe -usernames -passwords -name "budisantoso" -org "telkom" -suffixes
```

## ⚠️ Security Notice

**This tool is intended for:**
- ✅ Penetration testing with proper authorization
- ✅ Security auditing
- ✅ Password strength analysis
- ✅ Educational purposes

**Do NOT use this tool for:**
- ❌ Unauthorized access attempts
- ❌ Illegal activities
- ❌ Malicious purposes

**⚠️ Always ensure you have proper authorization before conducting security testing.**

## 📚 Documentation

- **[FEATURES.md](FEATURES.md)** - Complete list of all patterns and features
- **[QUICK_REFERENCE.md](QUICK_REFERENCE.md)** - Quick examples and command reference

## 🔨 Building

### Requirements
- Go 1.25.1 or higher

### Build Commands
```powershell
# PowerShell
.\build.ps1

# Command Prompt
build.bat

# Manual
go build -o wordlist-generator.exe
```

## 📝 License

This tool is provided for educational and authorized security testing purposes only.

## 👥 Contributing

Contributions are welcome! Feel free to:
- Add more Indonesian patterns
- Improve generation algorithms
- Optimize performance
- Add new features
- Report bugs

## 🎯 Author

Created for Indonesian cybersecurity professionals and penetration testers.

---

**Remember: Use responsibly and only with proper authorization!**
