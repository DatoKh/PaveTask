## Starting Temporal

The `temporal-docker-compose.yml` file contains the configuration for running Temporal server with PostgreSQL.

### Start the Temporal stack

From the project root directory (`pave/`), run:

```bash
docker compose -f temporal-docker-compose.yml up
```

This will start two containers:
- **temporal-postgres**: PostgreSQL database for Temporal (exposed on host port 5433)
- **temporal**: Temporal server (exposed on host port 7233)

### Start the Encore app

```bash
encore run
```