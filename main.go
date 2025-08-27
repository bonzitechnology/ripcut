package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	delimiter      string
	fields         []int
	chars          []int
	bytes          []int
	complement     bool
	onlyDelimited  bool
	outputDelim    string
	zeroTerminated bool
}

type Range struct {
	start int
	end   int
}

func parseRanges(rangeStr string) ([]Range, error) {
	var ranges []Range
	parts := strings.Split(rangeStr, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if strings.Contains(part, "-") {
			dashParts := strings.Split(part, "-")
			if len(dashParts) != 2 {
				return nil, fmt.Errorf("invalid range: %s", part)
			}

			var start, end int
			var err error

			if dashParts[0] == "" {
				start = 1
			} else {
				start, err = strconv.Atoi(dashParts[0])
				if err != nil {
					return nil, fmt.Errorf("invalid range start: %s", dashParts[0])
				}
			}

			if dashParts[1] == "" {
				end = -1 // -1 means to end of line
			} else {
				end, err = strconv.Atoi(dashParts[1])
				if err != nil {
					return nil, fmt.Errorf("invalid range end: %s", dashParts[1])
				}
			}

			ranges = append(ranges, Range{start: start, end: end})
		} else {
			pos, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("invalid position: %s", part)
			}
			ranges = append(ranges, Range{start: pos, end: pos})
		}
	}

	return ranges, nil
}

func extractFields(line string, delimiter string, ranges []Range, complement bool, outputDelim string, onlyDelimited bool) string {
	var fields []string

	if delimiter == "\t" || delimiter == " " {
		fields = strings.Fields(line)
	} else {
		fields = strings.Split(line, delimiter)
	}

	// If no delimiter found and we have multiple ranges or start > 1, handle appropriately
	if len(fields) <= 1 && !strings.Contains(line, delimiter) {
		if onlyDelimited {
			return ""
		}
		// For single field without delimiter, return the line if asking for field 1
		for _, r := range ranges {
			if r.start == 1 {
				return line
			}
		}
		return ""
	}

	var selected []string
	fieldCount := len(fields)

	if complement {
		used := make(map[int]bool)
		for _, r := range ranges {
			start, end := r.start, r.end
			if end == -1 {
				end = fieldCount
			}
			for i := start; i <= end && i <= fieldCount; i++ {
				if i > 0 {
					used[i-1] = true
				}
			}
		}

		for i, field := range fields {
			if !used[i] {
				selected = append(selected, field)
			}
		}
	} else {
		// Output fields in the order specified in the command line
		for _, r := range ranges {
			start, end := r.start, r.end
			if end == -1 {
				end = fieldCount
			}
			for i := start; i <= end && i <= fieldCount; i++ {
				if i > 0 && i-1 < len(fields) {
					selected = append(selected, fields[i-1])
				}
			}
		}
	}

	return strings.Join(selected, outputDelim)
}

func extractChars(line string, ranges []Range, complement bool) string {
	runes := []rune(line)
	runeCount := len(runes)

	if complement {
		used := make(map[int]bool)
		for _, r := range ranges {
			start, end := r.start, r.end
			if end == -1 {
				end = runeCount
			}
			for i := start; i <= end && i <= runeCount; i++ {
				if i > 0 {
					used[i-1] = true
				}
			}
		}

		var result []rune
		for i, r := range runes {
			if !used[i] {
				result = append(result, r)
			}
		}
		return string(result)
	}

	var result []rune
	for _, r := range ranges {
		start, end := r.start, r.end
		if end == -1 {
			end = runeCount
		}
		for i := start; i <= end && i <= runeCount; i++ {
			if i > 0 && i-1 < len(runes) {
				result = append(result, runes[i-1])
			}
		}
	}

	return string(result)
}

func extractBytes(line string, ranges []Range, complement bool) string {
	bytes := []byte(line)
	byteCount := len(bytes)

	if complement {
		used := make(map[int]bool)
		for _, r := range ranges {
			start, end := r.start, r.end
			if end == -1 {
				end = byteCount
			}
			for i := start; i <= end && i <= byteCount; i++ {
				if i > 0 {
					used[i-1] = true
				}
			}
		}

		var result []byte
		for i, b := range bytes {
			if !used[i] {
				result = append(result, b)
			}
		}
		return string(result)
	}

	var result []byte
	for _, r := range ranges {
		start, end := r.start, r.end
		if end == -1 {
			end = byteCount
		}
		for i := start; i <= end && i <= byteCount; i++ {
			if i > 0 && i-1 < len(bytes) {
				result = append(result, bytes[i-1])
			}
		}
	}

	return string(result)
}

func processInputWithRanges(reader io.Reader, config Config, fieldRanges, charRanges, byteRanges []Range) error {
	scanner := bufio.NewScanner(reader)

	// Handle zero-terminated lines
	if config.zeroTerminated {
		scanner.Split(func(data []byte, atEOF bool) (advance int, token []byte, err error) {
			if atEOF && len(data) == 0 {
				return 0, nil, nil
			}
			if i := strings.IndexByte(string(data), 0); i >= 0 {
				return i + 1, data[0:i], nil
			}
			if atEOF {
				return len(data), data, nil
			}
			return 0, nil, nil
		})
	}

	for scanner.Scan() {
		line := scanner.Text()

		if len(fieldRanges) > 0 {
			result := extractFields(line, config.delimiter, fieldRanges, config.complement, config.outputDelim, config.onlyDelimited)
			if result != "" {
				if config.zeroTerminated {
					fmt.Print(result + "\x00")
				} else {
					fmt.Println(result)
				}
			} else if !config.onlyDelimited && !strings.Contains(line, config.delimiter) {
				// Print lines without delimiters unless -s is specified
				if config.zeroTerminated {
					fmt.Print(line + "\x00")
				} else {
					fmt.Println(line)
				}
			}
		} else if len(charRanges) > 0 {
			result := extractChars(line, charRanges, config.complement)
			if config.zeroTerminated {
				fmt.Print(result + "\x00")
			} else {
				fmt.Println(result)
			}
		} else if len(byteRanges) > 0 {
			result := extractBytes(line, byteRanges, config.complement)
			if config.zeroTerminated {
				fmt.Print(result + "\x00")
			} else {
				fmt.Println(result)
			}
		}
	}

	return scanner.Err()
}

func main() {
	var config Config
	var fieldStr, charStr, byteStr string
	var showHelp, showVersion bool
	var ignoredN bool

	// Short options
	flag.StringVar(&config.delimiter, "d", "\t", "use DELIM instead of TAB for field delimiter")
	flag.StringVar(&fieldStr, "f", "", "select only these fields")
	flag.StringVar(&charStr, "c", "", "select only these characters")
	flag.StringVar(&byteStr, "b", "", "select only these bytes")
	flag.BoolVar(&config.onlyDelimited, "s", false, "do not print lines not containing delimiters")
	flag.BoolVar(&config.zeroTerminated, "z", false, "line delimiter is NUL, not newline")
	flag.BoolVar(&ignoredN, "n", false, "(ignored)")

	// Long options
	flag.StringVar(&config.delimiter, "delimiter", "\t", "use DELIM instead of TAB for field delimiter")
	flag.StringVar(&fieldStr, "fields", "", "select only these fields")
	flag.StringVar(&charStr, "characters", "", "select only these characters")
	flag.StringVar(&byteStr, "bytes", "", "select only these bytes")
	flag.BoolVar(&config.onlyDelimited, "only-delimited", false, "do not print lines not containing delimiters")
	flag.BoolVar(&config.zeroTerminated, "zero-terminated", false, "line delimiter is NUL, not newline")
	flag.BoolVar(&config.complement, "complement", false, "complement the set of selected bytes, characters or fields")
	flag.StringVar(&config.outputDelim, "output-delimiter", "", "use STRING as the output delimiter")
	flag.BoolVar(&showHelp, "help", false, "display this help and exit")
	flag.BoolVar(&showVersion, "version", false, "output version information and exit")

	flag.Parse()

	if showHelp {
		fmt.Printf("Usage: %s OPTION... [FILE]...\n", os.Args[0])
		fmt.Println("Print selected parts of lines from each FILE to standard output.")
		fmt.Println()
		fmt.Println("With no FILE, or when FILE is -, read standard input.")
		fmt.Println()
		fmt.Println("Mandatory arguments to long options are mandatory for short options too.")
		fmt.Println()
		flag.PrintDefaults()
		fmt.Println()
		fmt.Println("Use one, and only one of -b, -c or -f. Each LIST is made up of")
		fmt.Println("one range, or many ranges separated by commas. Selected input is")
		fmt.Println("written in the same order that it is read, and is written exactly")
		fmt.Println("once. Each range is one of:")
		fmt.Println()
		fmt.Println("  N      N'th byte, character or field, counted from 1")
		fmt.Println("  N-     from N'th byte, character or field, to end of line")
		fmt.Println("  N-M    from N'th to M'th (included) byte, character or field")
		fmt.Println("  -M     from first to M'th (included) byte, character or field")
		os.Exit(0)
	}

	if showVersion {
		fmt.Println("ripcut 1.0.0")
		fmt.Println("A fast drop-in replacement for cut with multi-character delimiter support")
		os.Exit(0)
	}

	if config.outputDelim == "" {
		config.outputDelim = config.delimiter
	}

	// Parse field, character, and byte specifications
	var fieldRanges, charRanges, byteRanges []Range
	var err error

	if fieldStr != "" {
		fieldRanges, err = parseRanges(fieldStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ripcut: %v\n", err)
			os.Exit(1)
		}
	}

	if charStr != "" {
		charRanges, err = parseRanges(charStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ripcut: %v\n", err)
			os.Exit(1)
		}
	}

	if byteStr != "" {
		byteRanges, err = parseRanges(byteStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ripcut: %v\n", err)
			os.Exit(1)
		}
	}

	// Check that exactly one of -f, -c, -b is specified
	specified := 0
	if len(fieldRanges) > 0 {
		specified++
	}
	if len(charRanges) > 0 {
		specified++
	}
	if len(byteRanges) > 0 {
		specified++
	}

	if specified == 0 {
		fmt.Fprintf(os.Stderr, "ripcut: you must specify one of -f, -c, or -b\n")
		fmt.Fprintf(os.Stderr, "Try 'ripcut --help' for more information.\n")
		os.Exit(1)
	} else if specified > 1 {
		fmt.Fprintf(os.Stderr, "ripcut: cannot use -f, -c, or -b together\n")
		fmt.Fprintf(os.Stderr, "Try 'ripcut --help' for more information.\n")
		os.Exit(1)
	}

	// Process files or stdin
	args := flag.Args()
	if len(args) == 0 {
		if err := processInputWithRanges(os.Stdin, config, fieldRanges, charRanges, byteRanges); err != nil {
			fmt.Fprintf(os.Stderr, "ripcut: %v\n", err)
			os.Exit(1)
		}
	} else {
		for _, filename := range args {
			if filename == "-" {
				if err := processInputWithRanges(os.Stdin, config, fieldRanges, charRanges, byteRanges); err != nil {
					fmt.Fprintf(os.Stderr, "ripcut: %v\n", err)
					os.Exit(1)
				}
			} else {
				file, err := os.Open(filename)
				if err != nil {
					fmt.Fprintf(os.Stderr, "ripcut: %s: %v\n", filename, err)
					continue
				}

				if err := processInputWithRanges(file, config, fieldRanges, charRanges, byteRanges); err != nil {
					fmt.Fprintf(os.Stderr, "ripcut: %s: %v\n", filename, err)
				}

				file.Close()
			}
		}
	}
}
