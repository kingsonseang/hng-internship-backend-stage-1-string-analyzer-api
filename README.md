# String Analyzer API

A RESTful API service that analyzes strings and stores their computed properties including length, palindrome detection, character frequency, and SHA-256 hashing.

## Features

- **String Analysis**: Automatically computes length, palindrome status, unique characters, word count, SHA-256 hash, and character frequency map
- **CRUD Operations**: Create, read, and delete string analyses
- **Advanced Filtering**: Filter strings by multiple criteria
- **Natural Language Queries**: Support for plain English filter queries
- **Thread-Safe**: Concurrent request handling with mutex protection
- **In-Memory Storage**: Fast access with no database required

## Tech Stack

- **Language**: Go 1.21+
- **Storage**: In-memory map with sync.RWMutex
- **Dependencies**: 
  - `github.com/joho/godotenv` - Environment variable management

## API Endpoints

### 1. Create/Analyze String

**POST** `/strings`

Analyzes a string and stores its properties.

**Request:**
```json
{
  "value": "hello world"
}
```

**Response (201 Created):**
```json
{
  "id": "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
  "value": "hello world",
  "properties": {
    "length": 11,
    "is_palindrome": false,
    "unique_characters": 8,
    "word_count": 2,
    "sha256_hash": "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
    "character_frequency_map": {
      "h": 1,
      "e": 1,
      "l": 3,
      "o": 2,
      " ": 1,
      "w": 1,
      "r": 1,
      "d": 1
    }
  },
  "created_at": "2025-10-22T14:30:00Z"
}
```

**Error Responses:**
- `409 Conflict` - String already exists
- `400 Bad Request` - Invalid JSON or missing value field
- `422 Unprocessable Entity` - Value is not a string

### 2. Get Specific String

**GET** `/strings/{string_value}`

Retrieves a previously analyzed string by its value.

**Example:**
```bash
GET /strings/hello%20world
```

**Response (200 OK):**
```json
{
  "id": "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
  "value": "hello world",
  "properties": { ... },
  "created_at": "2025-10-22T14:30:00Z"
}
```

**Error Response:**
- `404 Not Found` - String does not exist

### 3. List All Strings with Filtering

**GET** `/strings`

Returns all stored strings with optional filtering.

**Query Parameters:**
- `is_palindrome` (boolean) - Filter by palindrome status
- `min_length` (integer) - Minimum string length
- `max_length` (integer) - Maximum string length
- `word_count` (integer) - Exact word count
- `contains_character` (string) - Must contain this character (case-sensitive)

**Example:**
```bash
GET /strings?is_palindrome=true&min_length=5
```

**Response (200 OK):**
```json
{
  "data": [
    {
      "id": "...",
      "value": "racecar",
      "properties": { ... },
      "created_at": "2025-10-22T14:30:00Z"
    }
  ],
  "count": 1,
  "filters_applied": {
    "is_palindrome": true,
    "min_length": 5
  }
}
```

### 4. Natural Language Filtering

**GET** `/strings/filter-by-natural-language?query={natural_language_query}`

Filter strings using plain English queries.

**Supported Queries:**
- `"all single word palindromic strings"` → word_count=1, is_palindrome=true
- `"strings longer than 10 characters"` → min_length=11
- `"strings containing the letter z"` → contains_character=z
- `"palindromic strings"` → is_palindrome=true
- `"palindromic strings that contain the first vowel"` → is_palindrome=true, contains_character=a

**Example:**
```bash
GET /strings/filter-by-natural-language?query=all%20single%20word%20palindromic%20strings
```

**Response (200 OK):**
```json
{
  "data": [ ... ],
  "count": 3,
  "interpreted_query": {
    "original": "all single word palindromic strings",
    "parsed_filters": {
      "word_count": 1,
      "is_palindrome": true
    }
  }
}
```

### 5. Delete String

**DELETE** `/strings/{string_value}`

Removes a string from storage.

**Response:**
- `204 No Content` - Successfully deleted
- `404 Not Found` - String does not exist

## Installation

### Prerequisites

- Go 1.21 or higher installed
- Git

### Setup

1. **Clone the repository**
```bash
git clone <repo-url>
cd hng-internship-backend-stage-1-string-analyzer-api
```

2. **Install dependencies**
```bash
go mod download
```

3. **Create `.env` file (optional)**
```bash
touch .env
```

Add environment variables:
```env
PORT=8080
```

4. **Run the application**
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## Running Locally

```bash
# Start the server
go run main.go

# Or build and run
go build -o string-analyzer
./string-analyzer
```

## Testing

```bash
# Run all tests
go test -v

# Run with coverage
go test -v -cover

# Run specific test
go test -v -run TestCreateString
```

## Example Usage

### Using curl

```bash
# Create a string
curl -X POST http://localhost:8080/strings \
  -H "Content-Type: application/json" \
  -d '{"value":"racecar"}'

# Get a string
curl http://localhost:8080/strings/racecar

# List all strings
curl http://localhost:8080/strings

# Filter palindromes
curl "http://localhost:8080/strings?is_palindrome=true"

# Natural language query
curl "http://localhost:8080/strings/filter-by-natural-language?query=palindromic%20strings"

# Delete a string
curl -X DELETE http://localhost:8080/strings/racecar
```

## Property Calculations

### Length
Total number of characters including spaces and punctuation.

### Is Palindrome
Case-insensitive check if string reads the same forwards and backwards. Includes spaces and punctuation.

### Unique Characters
Count of distinct characters in the string (includes spaces).

### Word Count
Number of words separated by whitespace. Multiple spaces are collapsed.

### SHA-256 Hash
Lowercase hexadecimal digest of the SHA-256 hash of the string's UTF-8 bytes.

### Character Frequency Map
Dictionary mapping each character to its occurrence count (includes spaces and punctuation).

## Deployment

**Railway**

1. Connect your GitHub repository to Railway
2. Set environment variable: `PORT` (Railway provides this automatically)
3. Deploy

**Using Docker (recommended):**

Build and run:
```bash
# Build image
docker build -t string-analyzer-api .

# Run container
docker run -p 8080:8080 \
  -e PORT=8080 \
  string-analyzer-api
```

**Or use docker-compose:**

Run:
```bash
docker-compose up -d
```

## Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| PORT     | Server port | 8080    | No       |

## Architecture

### Data Storage
- **In-memory map**: `map[string]*StringAnalysis`
- **Thread-safety**: `sync.RWMutex` for concurrent access
- **Key**: Original string value (for fast duplicate detection and retrieval)

### Concurrency
- Read operations use `RLock()` (multiple simultaneous readers)
- Write operations use `Lock()` (exclusive access)

### String Analysis Pipeline
1. Receive string value
2. Check for duplicates (409 if exists)
3. Compute all properties in parallel
4. Store with mutex protection
5. Return analysis result

## Error Handling

All endpoints return appropriate HTTP status codes:

- `200 OK` - Successful GET request
- `201 Created` - Successful POST request
- `204 No Content` - Successful DELETE request
- `400 Bad Request` - Invalid request format or parameters
- `404 Not Found` - Resource does not exist
- `409 Conflict` - Duplicate resource
- `422 Unprocessable Entity` - Invalid data type

Error responses include a JSON body:
```json
{
  "error": "Description of the error"
}
```

## Project Structure

```
.
├── main.go              # Main application file
├── main_test.go         # Test suite
├── go.mod               # Go module dependencies
├── go.sum               # Dependency checksums
├── .env                 # Environment variables (not committed)
├── .gitignore           # Git ignore rules
├── README.md            # This file
└── Dockerfile           # Docker configuration (optional)
```

## Performance Considerations

- In-memory storage provides O(1) lookups
- Thread-safe concurrent request handling
- No database overhead
- Suitable for moderate data volumes (< 100K strings)

## Limitations

- Data is not persisted across server restarts
- Memory usage grows with number of stored strings
- No pagination on list endpoints
- Single instance deployment (no distributed storage)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

MIT

## Author

Solomon Momoh - HNG Internship Stage 1

## Links

- **API Documentation**: []
- **Deployed API**: []