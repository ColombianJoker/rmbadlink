package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

// A few constants for default values.
const (
	defaultBlockSize = 10
	defaultRowSize   = 10
	defaultDigits    = 6
)

// The configuration for the program, parsed from the command line.
type Config struct {
	do        bool
	recursive bool
	verbose   bool
	blockSize int
	rowSize   int
	digits    int
	paths     []string
}

// Global variables to keep track of the progress.
var (
	count      int
	blockCount int
	rowCount   int
	config     Config
)

func main() {
	// Parse the command line arguments.
	if err := parseArgs(); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing arguments: %v\n", err)
		os.Exit(1)
	}

	// If no paths were provided, use the current directory.
	if len(config.paths) == 0 {
		config.paths = []string{"."}
	}

	// Process each path provided by the user.
	for _, path := range config.paths {
		if err := processPath(path); err != nil {
			fmt.Fprintf(os.Stderr, "Error processing path %s: %v\n", path, err)
		}
	}
	fmt.Println()
}

// `parseArgs` parses the command-line arguments and populates the `config` struct.
// `parseArgs` parses the command-line arguments and populates the `config` struct.
func parseArgs() error {
	config = Config{
		blockSize: defaultBlockSize,
		rowSize:   defaultRowSize,
		digits:    defaultDigits,
	}
	// Iterate through the arguments.
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		switch arg {
		case "--help":
			printHelp()
			os.Exit(0)
		case "--do":
			config.do = true
		case "-r", "--recursive":
			config.recursive = true
		case "-v", "--verbose":
			config.verbose = true
		case "--blockSize":
			i++
			if i >= len(os.Args) {
				return fmt.Errorf("missing value for --blockSize")
			}
			val, err := strconv.Atoi(os.Args[i])
			if err != nil {
				return fmt.Errorf("invalid value for --blockSize: %v", err)
			}
			config.blockSize = val
		case "--rowSize":
			i++
			if i >= len(os.Args) {
				return fmt.Errorf("missing value for --rowSize")
			}
			val, err := strconv.Atoi(os.Args[i])
			if err != nil {
				return fmt.Errorf("invalid value for --rowSize: %v", err)
			}
			config.rowSize = val
		case "--digits":
			i++
			if i >= len(os.Args) {
				return fmt.Errorf("missing value for --digits")
			}
			val, err := strconv.Atoi(os.Args[i])
			if err != nil {
				return fmt.Errorf("invalid value for --digits: %v", err)
			}
			config.digits = val
		default:
			config.paths = append(config.paths, arg)
		}
	}
	return nil
}

// `processPath` starts the processing of a given path. It uses `filepath.WalkDir` if the recursive option is set.
func processPath(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.IsDir() && config.recursive {
		// If the path is a directory and we are in recursive mode, walk the directory tree.
		return filepath.WalkDir(path, walkDirFunc)
	} else {
		// Otherwise, just process the single item.
		processEntry(path, info)
	}
	return nil
}

// `walkDirFunc` is the callback function for `filepath.WalkDir`.
func walkDirFunc(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	info, err := d.Info()
	if err != nil {
		return err
	}
	processEntry(path, info)
	return nil
}

// `processEntry` checks a single file or directory.
func processEntry(path string, info os.FileInfo) {
	// Check if the file is a symbolic link.
	if info.Mode()&os.ModeSymlink != 0 {
		_, err := os.Stat(path)
		if err != nil {
			// The link is bad (points to a non-existent file).
			if os.IsNotExist(err) {
				handleBadLink(path)
			}
		} else {
			// The link is good.
			if config.verbose {
				printProgress('.')
			}
		}
	}
}

// `handleBadLink` handles a bad symbolic link.
func handleBadLink(path string) {
	if config.do {
		// If --do is given, remove the link.
		err := os.Remove(path)
		if err != nil {
			// Failed to remove the link.
			if config.verbose {
				printProgress('!')
			}
		} else {
			// Successfully removed the link.
			if config.verbose {
				printProgress('+')
			}
		}
	} else {
		// If --do is not given, print the command to remove it.
		if config.verbose {
			printProgress('+')
		}
		fmt.Printf("\nrm '%s'\n", path)
	}
}

// `printProgress` prints the progress markers.
func printProgress(marker rune) {
	fmt.Printf("%c", marker)
	count++
	if count%config.blockSize == 0 {
		fmt.Printf(" ")
		blockCount++
		if blockCount%config.rowSize == 0 {
			fmt.Printf("[%0*d]\n", config.digits, count)
			blockCount = 0
		}
	}
}

// `printHelp` prints the help message for the program.
func printHelp() {
	fmt.Printf("Usage: %s [OPTIONS] [PATH...]\n\n", os.Args[0])
	fmt.Println("Find and optionally remove bad symbolic links.")
	fmt.Println("\nOptions:")
	fmt.Println("  --do               Remove bad links. If not given, prints the 'rm' command.")
	fmt.Println("  -r, --recursive    Navigate arguments and their subdirectories recursively.")
	fmt.Println("  -v, --verbose      Show progress with markers.")
	fmt.Println("  --blockSize N      Set the number of markers per block (default: 10).")
	fmt.Println("  --rowSize N        Set the number of blocks per row (default: 10).")
	fmt.Println("  --digits N         Set the number of digits for the progress count (default: 6).")
	fmt.Println("  --help             Display this help message and exit.")
}
