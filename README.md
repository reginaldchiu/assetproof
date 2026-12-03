# AssetProof

Digital Copyright & Licensing Platform.

AssetProof is a blockchain-based digital copyright
registration, verification, and licensing platform.

# Technology Stack

- Go
- Ethereum
- Solidity
- PostgreSQL
- MinIO / S3
- React + TypeScript

# Development

### Requirements

- Go 1.27.4
- mise
- Git
- Docker Engine
- Docker Compose

### Setup

Clone the repository and enter the project directory.

```bash
git clone https://github.com/reginaldchiu/assetproof.git
cd assetproof
```

Install the project Go version:

```bash
mise install
```

Create the local environment file:

```base
make env
```

Start PostgreSQL:

```bash
make dev-up
```

Check the database status:

```bash
make dev-ps
```

Start the API:

```bash
make run
```

Check the health endpoint:

```bash
curl http://localhost:8080/health
```

### Development Commands

| Command | Description |
| --- | --- |
| `make env` | Create local environment file |
| `make dev-up` | Start PostgreSQL |
| `make dev-down` | Stop PostgreSQL |
| `make dev-logs` | Follow PostgreSQL logs |
| `make dev-ps` | Show container status |
| `make dev-shell` | Open PostgreSQL shell |
| `make run` | Run API |
| `make build` | Build API |
| `make test` | Run tests |
| `make test-race` | Run race detector |
| `make fmt` | Format Go source |
| `make vet` | Run go vet |
| `make clean` | Remove build artifacts |

### Database

PostgreSQL runs locally through Dokcer Compose.

Default connection settings:

- Host: `localhost`
- Port: `5432`
- Database: `assetproof`
- User: `assetproof`

Database settings can be customized through `.env`.
