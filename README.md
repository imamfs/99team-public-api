# 99team-public-api
This repo is use for online test challenge


**99team-public-api** is a backend application built using **Golang
(v1.25.1)** and **PostgreSQL (v18)**.\
This service have role as entry gate to manage access other services that running in behind

The repository already includes a compiled executable
(`99team-public-api.exe`), allowing the application to run directly
without rebuilding the source code.

------------------------------------------------------------------------

## Tech Stack

-   **Golang** v1.25.1
-   **PostgreSQL** v18

------------------------------------------------------------------------

## Database Setup

This repository includes a database backup file:

    99team_app_2026_04_08_backup.sql

Before running the application, restore the database using the following
command:

``` bash
psql -U postgres -d 99team_app -f 99team_app_2026_04_08_backup.sql
```

This command restores the database without prompting for a password
(assuming PostgreSQL is configured to allow local connections without
password authentication).

If the database does not exist yet, create it first:

``` bash
createdb -U postgres 99team_app
```

------------------------------------------------------------------------

## How to Run the Application

1.  Ensure **PostgreSQL** is installed and running.
2.  Restore the database using the provided backup file.
3.  Configure environment variables or `.env` file if required.
4.  Run the executable:

``` bash
./99team-public-api.exe
```

------------------------------------------------------------------------

## Notes

-   The executable file is already built, so the application can be run
    directly.
-   Ensure the database configuration matches your local PostgreSQL
    setup before starting the service.
