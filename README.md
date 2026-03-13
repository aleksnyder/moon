# Moon Phases
Very simple CLI app to list the next 4 moon phases and when they start.  Every phase start time
does not adjust for the user's timezone.  It uses UTC to check against the API.  All moon data comes
from the U.S. Navy's [Astronomical Applications API](https://aa.usno.navy.mil/data/api).

## Usage
Run the application:
```shell
moon
```

List the next 4 moon phases:
```shell
moon phases
```

## Project Structure
```shell
moon/
├── cmd
│   ├── phases.go
│   └── root.go
├── go.mod
├── go.sum
├── internal
│   └── api
│   └── client.go
├── LICENSE
├── main.go
└── README.md
```

## License
MIT - as original project.