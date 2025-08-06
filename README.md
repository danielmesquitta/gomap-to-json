# gomap-to-json

A fast and simple CLI tool to convert Go map string representations to JSON format.

## Overview

`gomap-to-json` parses Go map strings (like those you see in debug output or logs) and converts them to properly formatted JSON. It handles type conversion automatically, recognizing booleans, numbers, null values, and strings.

## Installation

### From Source

```bash
git clone https://github.com/danielmesquitta/gomap-to-json.git
cd gomap-to-json
go build -o gomap-to-json .
```

### Using Go Install

```bash
go install github.com/danielmesquitta/gomap-to-json@latest
```

## Usage

### Basic Examples

```bash
# Convert a simple map
gomap-to-json "map[name:John age:30 active:true]"
# Output: {"active":true,"age":30,"name":"John"}

# Pretty print the JSON
gomap-to-json "map[name:John age:30 active:true]" --pretty
# Output:
# {
#   "active": true,
#   "age": 30,
#   "name": "John"
# }
```

### Complex Map Example

```bash
gomap-to-json "map[after:<nil> filter:OVERVIEW first:8 includeAwards:true includeHidden:false name:ManagementIcy3608 sort:NEW]" --pretty
```

Output:
```json
{
  "after": null,
  "filter": "OVERVIEW",
  "first": 8,
  "includeAwards": true,
  "includeHidden": false,
  "name": "ManagementIcy3608",
  "sort": "NEW"
}
```

### Input Methods

#### Command Line Argument
```bash
gomap-to-json "map[key:value another:123]"
```

#### From Standard Input
```bash
echo "map[key:value]" | gomap-to-json
```

#### From File
```bash
gomap-to-json --input map_data.txt
```

### Output Options

#### Save to File
```bash
gomap-to-json "map[key:value]" --output result.json
```

#### Pretty Print
```bash
gomap-to-json "map[key:value]" --pretty
```

#### Combine Options
```bash
gomap-to-json --input data.txt --output result.json --pretty
```

## Command Line Options

| Flag | Short | Description |
|------|-------|-------------|
| `--input` | `-i` | Input file containing map string |
| `--output` | `-o` | Output file for JSON result |
| `--pretty` | `-p` | Pretty print JSON output |
| `--help` | `-h` | Show help message |

## Type Conversion

The tool automatically converts Go values to appropriate JSON types:

| Go Value | JSON Type | Example |
|----------|-----------|---------|
| `<nil>` | `null` | `<nil>` → `null` |
| `true`/`false` | `boolean` | `true` → `true` |
| Numbers | `number` | `123` → `123`, `3.14` → `3.14` |
| Quoted strings | `string` | `"hello"` → `"hello"` |
| Unquoted values | `string` | `hello` → `"hello"` |

## Supported Map Formats

The tool parses Go map string representations in the format:
```
map[key1:value1 key2:value2 ...]
```

It handles:
- ✅ Nested values with `<>` brackets (like `<nil>`)
- ✅ Boolean values (`true`, `false`)
- ✅ Numeric values (integers and floats)
- ✅ Quoted and unquoted strings
- ✅ Complex key names with special characters
- ✅ Maps with many key-value pairs

## Examples in Practice

### Debug Output Conversion
When you have Go debug output like:
```go
fmt.Printf("%+v", myMap)
// Output: map[userId:12345 isActive:true lastLogin:<nil> permissions:[read write]]
```

Convert it to JSON:
```bash
gomap-to-json "map[userId:12345 isActive:true lastLogin:<nil>]" --pretty
```

### Log Processing
Process map strings from log files:
```bash
grep "map\[" application.log | gomap-to-json --pretty
```

### API Response Formatting
Convert Go map representations to JSON for API documentation:
```bash
gomap-to-json "map[status:success data:response_data count:42]" --output api_example.json --pretty
```

## Requirements

- Go 1.24.5 or later

## Dependencies

- [Cobra](https://github.com/spf13/cobra) - CLI framework

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the terms found in the [LICENSE](LICENSE) file.

## Author

[Daniel Mesquita](https://github.com/danielmesquitta)
