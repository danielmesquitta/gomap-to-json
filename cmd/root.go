/*
Copyright © 2025 Daniel Mesquita <danielmesquitta123@gmail.com>
*/
package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var (
	inputFile  string
	outputFile string
	pretty     bool
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gomap-to-json [map-string]",
	Short: "Convert Go map string representations to JSON",
	Long: `A CLI tool to convert Go map string representations to JSON format.

This tool can parse Go map strings like:
map[key1:value1 key2:value2 ...]

And convert them to properly formatted JSON output.

Examples:
  # Convert map from command line argument
  gomap-to-json "map[name:John age:30 active:true]"
  
  # Convert map from stdin
  echo "map[name:John age:30]" | gomap-to-json
  
  # Convert map from file
  gomap-to-json -i input.txt
  
  # Save output to file with pretty formatting
  gomap-to-json -i input.txt -o output.json -p`,
	RunE: runConvert,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&inputFile, "input", "i", "", "Input file containing map string")
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file for JSON result")
	rootCmd.Flags().BoolVarP(&pretty, "pretty", "p", false, "Pretty print JSON output")
}

func runConvert(cmd *cobra.Command, args []string) error {
	var input string
	var err error

	// Determine input source
	if inputFile != "" {
		// Read from file
		content, err := os.ReadFile(inputFile)
		if err != nil {
			return fmt.Errorf("error reading input file: %w", err)
		}
		input = string(content)
	} else if len(args) > 0 {
		// Use command line argument
		input = args[0]
	} else {
		// Read from stdin
		input, err = readFromStdin()
		if err != nil {
			return fmt.Errorf("error reading from stdin: %w", err)
		}
	}

	// Clean up input
	input = strings.TrimSpace(input)
	if input == "" {
		return fmt.Errorf("no input provided")
	}

	// Parse the map string
	result, err := parseGoMapString(input)
	if err != nil {
		return fmt.Errorf("error parsing map string: %w", err)
	}

	// Convert to JSON
	var jsonData []byte
	if pretty {
		jsonData, err = json.MarshalIndent(result, "", "  ")
	} else {
		jsonData, err = json.Marshal(result)
	}
	if err != nil {
		return fmt.Errorf("error marshaling to JSON: %w", err)
	}

	// Output result
	if outputFile != "" {
		err = os.WriteFile(outputFile, jsonData, 0644)
		if err != nil {
			return fmt.Errorf("error writing output file: %w", err)
		}
		fmt.Printf("JSON output written to %s\n", outputFile)
	} else {
		fmt.Println(string(jsonData))
	}

	return nil
}

func readFromStdin() (string, error) {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return "", err
	}

	if (stat.Mode() & os.ModeCharDevice) != 0 {
		return "", fmt.Errorf("no input provided via stdin")
	}

	reader := bufio.NewReader(os.Stdin)
	var lines []string
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				if line != "" {
					lines = append(lines, line)
				}
				break
			}
			return "", err
		}
		lines = append(lines, line)
	}

	return strings.Join(lines, ""), nil
}

func parseGoMapString(input string) (map[string]interface{}, error) {
	// Remove outer map[] wrapper
	re := regexp.MustCompile(`^map\[(.*)\]$`)
	matches := re.FindStringSubmatch(strings.TrimSpace(input))
	if len(matches) != 2 {
		return nil, fmt.Errorf("input does not match Go map format: expected map[...], got: %s", input)
	}

	content := matches[1]
	if content == "" {
		return make(map[string]interface{}), nil
	}

	result := make(map[string]interface{})

	// Parse key:value pairs
	pairs, err := parseKeyValuePairs(content)
	if err != nil {
		return nil, err
	}

	for _, pair := range pairs {
		parts := strings.SplitN(pair, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid key:value pair: %s", pair)
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Convert value to appropriate type
		convertedValue := convertValue(value)
		result[key] = convertedValue
	}

	return result, nil
}

func parseKeyValuePairs(content string) ([]string, error) {
	var pairs []string
	var current strings.Builder
	var depth int
	var inQuotes bool
	var quoteChar rune

	runes := []rune(content)

	for i, char := range runes {
		switch char {
		case '"', '\'':
			if !inQuotes {
				inQuotes = true
				quoteChar = char
			} else if char == quoteChar {
				inQuotes = false
			}
			current.WriteRune(char)
		case '[', '<', '(':
			if !inQuotes {
				depth++
			}
			current.WriteRune(char)
		case ']', '>', ')':
			if !inQuotes {
				depth--
			}
			current.WriteRune(char)
		case ' ':
			if !inQuotes && depth == 0 {
				// Look ahead to see if the next non-space content starts with a valid key
				if isStartOfNewKeyValuePair(runes, i) {
					// This space separates key:value pairs
					currentStr := strings.TrimSpace(current.String())
					if currentStr != "" {
						pairs = append(pairs, currentStr)
						current.Reset()
					}
				} else {
					current.WriteRune(char)
				}
			} else {
				current.WriteRune(char)
			}
		default:
			current.WriteRune(char)
		}
	}

	// Add the last pair
	currentStr := strings.TrimSpace(current.String())
	if currentStr != "" {
		pairs = append(pairs, currentStr)
	}

	return pairs, nil
}

// isStartOfNewKeyValuePair checks if the content after the current position starts a new key:value pair
func isStartOfNewKeyValuePair(runes []rune, currentIndex int) bool {
	// Skip spaces
	i := currentIndex + 1
	for i < len(runes) && runes[i] == ' ' {
		i++
	}

	if i >= len(runes) {
		return false
	}

	// Look for a pattern like "key:" (identifier followed by colon)
	// Read until we find a colon, space, or special character
	j := i
	foundColon := false
	for j < len(runes) {
		r := runes[j]
		if r == ':' {
			foundColon = true
			break
		}
		if r == ' ' || r == '[' || r == ']' || r == '(' || r == ')' || r == '<' || r == '>' {
			break
		}
		j++
	}

	return foundColon && j > i // We found a colon and there was at least one character before it
}

func convertValue(value string) interface{} {
	// Handle nil
	if value == "<nil>" {
		return nil
	}

	// Handle nested maps (recursively parse them)
	if strings.HasPrefix(value, "map[") && strings.HasSuffix(value, "]") {
		nestedMap, err := parseGoMapString(value)
		if err == nil {
			return nestedMap
		}
		// If parsing fails, fall through to treat as string
	}

	// Handle arrays/slices
	if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		arrayValue, err := parseGoArrayString(value)
		if err == nil {
			return arrayValue
		}
		// If parsing fails, fall through to treat as string
	}

	// Handle booleans
	if value == "true" {
		return true
	}
	if value == "false" {
		return false
	}

	// Handle quoted strings
	if (strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) ||
		(strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) {
		return value[1 : len(value)-1]
	}

	// Try to parse as integer
	if intVal, err := strconv.ParseInt(value, 10, 64); err == nil {
		return intVal
	}

	// Try to parse as float
	if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
		return floatVal
	}

	// Default to string
	return value
}

// parseGoArrayString parses a Go array/slice string representation
func parseGoArrayString(input string) ([]interface{}, error) {
	// Remove outer [ ] wrapper
	if !strings.HasPrefix(input, "[") || !strings.HasSuffix(input, "]") {
		return nil, fmt.Errorf("input does not match Go array format: expected [...], got: %s", input)
	}

	content := input[1 : len(input)-1]
	content = strings.TrimSpace(content)

	if content == "" {
		return []interface{}{}, nil
	}

	// Parse array elements
	elements, err := parseArrayElements(content)
	if err != nil {
		return nil, err
	}

	result := make([]interface{}, len(elements))
	for i, element := range elements {
		result[i] = convertValue(strings.TrimSpace(element))
	}

	return result, nil
}

// parseArrayElements parses elements within an array, handling nested structures
func parseArrayElements(content string) ([]string, error) {
	var elements []string
	var current strings.Builder
	var depth int
	var inQuotes bool
	var quoteChar rune

	for _, char := range content {
		switch char {
		case '"', '\'':
			if !inQuotes {
				inQuotes = true
				quoteChar = char
			} else if char == quoteChar {
				inQuotes = false
			}
			current.WriteRune(char)
		case '[', '<', '(':
			if !inQuotes {
				depth++
			}
			current.WriteRune(char)
		case ']', '>', ')':
			if !inQuotes {
				depth--
			}
			current.WriteRune(char)
		case ' ':
			if !inQuotes && depth == 0 {
				// Space separates array elements
				currentStr := strings.TrimSpace(current.String())
				if currentStr != "" {
					elements = append(elements, currentStr)
					current.Reset()
				}
			} else {
				current.WriteRune(char)
			}
		default:
			current.WriteRune(char)
		}
	}

	// Add the last element
	currentStr := strings.TrimSpace(current.String())
	if currentStr != "" {
		elements = append(elements, currentStr)
	}

	return elements, nil
}
