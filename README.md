# Personio Calendar Filter

A Go tool that filters Personio ICS calendar feeds based on configured names and serves them via a unique UUID endpoint.

## Features

- Loads configuration from a YAML file mounted as a volume
- Generates a unique UUID endpoint on first startup
- Filters Personio ICS calendar entries by configured names
- Serves filtered calendar data via HTTP
- Dockerized for easy deployment

## Configuration

1. Copy `config.yml.example` to your config directory as `config.yml`
2. Update the configuration:
   - `personio_ics_url`: Your Personio ICS calendar URL
   - `allowed_names`: List of names to filter for in calendar entries
   - `port`: Server port (optional, defaults to 8080)

Example config.yml:
```yaml
personio_ics_url: "https://your-company.app.personio.com/calendar/ical-links/123456789"
allowed_names:
  - "John Doe"
  - "Jane Doe"
port: "8080"
```

## Usage

### Docker

Build and run with Docker:
```bash
docker build -t personio-calendar-filter .
docker run -d -p 8080:8080 -v /path/to/config:/config personio-calendar-filter
```

### Docker Compose

Create a `docker-compose.yml`:
```yaml
services:
  personio-calendar-filter:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./config:/config
    restart: unless-stopped
```

Run with:
```bash
docker-compose up -d
```

### Local Development

```bash
go mod download
go run main.go
```

## How it works

1. On first startup, the application generates a random UUID
2. The UUID is logged and saved to the config file
3. The application serves filtered ICS data at `/{uuid}.ics`
4. When the endpoint is accessed:
   - Fetches the original ICS from Personio
   - Filters events to only include those with allowed names in the SUMMARY
   - Returns the filtered ICS calendar

## Example

After startup, you'll see output like:
```
Generated new UUID: 550e8400-e29b-41d4-a716-446655440000
ICS endpoint available at: http://localhost:8080/550e8400-e29b-41d4-a716-446655440000.ics
```

You can then subscribe to this URL in your calendar application to get only the filtered events.