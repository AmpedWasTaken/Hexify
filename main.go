package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ANSI color codes for beautiful output
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
	colorBold   = "\033[1m"

	// Unicode symbols
	symbolSuccess = "✓"
	symbolError   = "✗"
	symbolInfo    = "ℹ"
	symbolFile    = "📄"
	symbolCode    = "💻"
	symbolTime    = "⏱"
)

// TUI Functions
func printHeader() {
	fmt.Printf("\n%s%s%s Hexify %s%s%s\n", colorBold, colorCyan, symbolCode, colorReset, colorPurple, symbolCode)
	fmt.Printf("%s%s%s Converts binary files to C++ hex byte arrays %s%s%s\n\n", colorBlue, symbolInfo, colorReset, colorBlue, symbolInfo, colorReset)
}

func printFileHeader(filename string, current, total int) {
	fmt.Printf("%s[%d/%d]%s %s%s%s %s\n", colorYellow, current, total, colorReset, colorBold, symbolFile, colorReset, filename)
	fmt.Printf("%s%s%s Processing... ", colorCyan, symbolTime, colorReset)
}

func printSuccess(message string) {
	fmt.Printf("%s%s%s %s%s%s\n", colorGreen, symbolSuccess, colorReset, colorGreen, message, colorReset)
}

func printError(message string) {
	fmt.Printf("%s%s%s %s%s%s\n", colorRed, symbolError, colorReset, colorRed, message, colorReset)
}

func printInfo(message string) {
	fmt.Printf("%s%s%s %s%s%s\n", colorBlue, symbolInfo, colorReset, colorBlue, message, colorReset)
}

func printProgress(current, total int) {
	width := 30
	progress := int(float64(current) / float64(total) * float64(width))

	fmt.Printf("\r%s[", colorCyan)
	for i := 0; i < width; i++ {
		if i < progress {
			fmt.Printf("%s█", colorGreen)
		} else {
			fmt.Printf(" ")
		}
	}
	fmt.Printf("%s] %d%%%s", colorCyan, int(float64(current)/float64(total)*100), colorReset)
}

func printFooter(totalFiles int) {
	fmt.Printf("\n%s%s%s Conversion completed! %s files processed.%s\n", colorGreen, symbolSuccess, colorReset, colorBold, colorReset)
	fmt.Printf("%s%s%s Happy coding! %s%s%s\n\n", colorPurple, symbolCode, colorReset, colorPurple, symbolCode, colorReset)
}

// Utility function to format bytes in human-readable format
func formatBytes(bytes int) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func main() {
	var (
		outputFile   = flag.String("o", "", "Output file (default: auto-generated .h file)")
		varName      = flag.String("var", "", "Variable name for the hex array (default: auto-generated from filename)")
		bytesPerLine = flag.Int("bytes", 16, "Number of bytes per line in output")
		outputExt    = flag.String("ext", "h", "Output file extension (h or cpp)")
		stdout       = flag.Bool("stdout", false, "Output to stdout instead of file")
		help         = flag.Bool("h", false, "Show help")
	)
	flag.Parse()

	if *help {
		printHelp()
		return
	}

	args := flag.Args()
	if len(args) == 0 {
		printError("No input files specified")
		printHelp()
		os.Exit(1)
	}

	// Show header
	printHeader()

	// Process each input file
	totalFiles := len(args)
	for i, inputFile := range args {
		printFileHeader(inputFile, i+1, totalFiles)
		if err := convertFileToHex(inputFile, *outputFile, *varName, *bytesPerLine, *outputExt, *stdout); err != nil {
			printError(fmt.Sprintf("Error processing %s: %v", inputFile, err))
			os.Exit(1)
		}
	}

	printFooter(totalFiles)
}

func convertFileToHex(inputFile, outputFile, varName string, bytesPerLine int, outputExt string, stdout bool) error {
	startTime := time.Now()

	// Read input file
	data, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Show file info
	fileSize := len(data)
	printInfo(fmt.Sprintf("File size: %s bytes", formatBytes(fileSize)))

	// Generate variable name if not provided
	if varName == "" {
		baseName := filepath.Base(inputFile)
		ext := filepath.Ext(baseName)
		nameWithoutExt := strings.TrimSuffix(baseName, ext)
		varName = fmt.Sprintf("%s_%s_hex", strings.ToLower(nameWithoutExt), strings.TrimPrefix(ext, "."))
	}

	// Convert to hex with progress
	hexData := hex.EncodeToString(data)
	totalBytes := len(hexData) / 2

	// Format as C++ hex array
	var output strings.Builder
	output.WriteString(fmt.Sprintf("// Auto-generated from: %s\n", inputFile))
	output.WriteString(fmt.Sprintf("// File size: %d bytes\n", len(data)))
	output.WriteString(fmt.Sprintf("// Generated on: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	output.WriteString(fmt.Sprintf("const unsigned char %s[] = {\n", varName))

	// Split hex string into bytes and format with progress
	for i := 0; i < len(hexData); i += 2 {
		if i > 0 && i%(bytesPerLine*2) == 0 {
			output.WriteString("\n")
		}

		if i > 0 {
			output.WriteString(", ")
		}

		byteStr := hexData[i : i+2]
		output.WriteString(fmt.Sprintf("0x%s", byteStr))

		// Show progress every 1000 bytes
		if i%2000 == 0 && i > 0 {
			printProgress(i/2, totalBytes)
		}
	}

	output.WriteString("\n};\n")
	output.WriteString(fmt.Sprintf("const unsigned int %s_size = %d;\n", varName, len(data)))

	// Determine output file
	var finalOutputFile string
	if stdout {
		finalOutputFile = ""
	} else if outputFile != "" {
		finalOutputFile = outputFile
	} else {
		// Auto-generate output filename with same name but .h or .cpp extension
		baseName := filepath.Base(inputFile)
		nameWithoutExt := strings.TrimSuffix(baseName, filepath.Ext(baseName))
		finalOutputFile = fmt.Sprintf("%s.%s", nameWithoutExt, outputExt)
	}

	// Write output
	if finalOutputFile == "" {
		fmt.Print(output.String())
		printSuccess("Output sent to stdout")
	} else {
		if err := os.WriteFile(finalOutputFile, []byte(output.String()), 0644); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
		printSuccess(fmt.Sprintf("Saved to %s", finalOutputFile))
	}

	// Show completion info
	duration := time.Since(startTime)
	printInfo(fmt.Sprintf("Processing time: %s", duration.String()))
	printInfo(fmt.Sprintf("Variable name: %s", varName))

	return nil
}

func printHelp() {
	fmt.Println("Hexify")
	fmt.Println("Converts binary files to C++ hex byte arrays")
	fmt.Println()
	fmt.Println("Usage: hexify [options] <input_files...>")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -o <file>     Output file (default: auto-generated .h file)")
	fmt.Println("  -var <name>   Variable name for the hex array")
	fmt.Println("  -bytes <n>    Number of bytes per line (default: 16)")
	fmt.Println("  -ext <ext>    Output file extension (h or cpp, default: h)")
	fmt.Println("  -stdout       Output to stdout instead of file")
	fmt.Println("  -h            Show this help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  hexify image.png                        # Creates image.h")
	fmt.Println("  hexify -ext cpp font.ttf                # Creates font.cpp")
	fmt.Println("  hexify -o output.h image.png            # Custom output file")
	fmt.Println("  hexify -stdout image.png                # Output to stdout")
	fmt.Println("  hexify -var my_logo logo.png            # Custom variable name")
	fmt.Println("  hexify image.png font.ttf               # Creates image.h and font.h")
}
