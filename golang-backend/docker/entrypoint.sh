#!/bin/bash

/opt/mssql/bin/sqlservr &
MSSQL_PID=$!

echo "Waiting for SQL Server to accept connections..."
for i in $(seq 1 30); do
    if /opt/mssql-tools18/bin/sqlcmd -S localhost -U sa -P "$SA_PASSWORD" -Q "SELECT 1" -b -No > /dev/null 2>&1; then
        echo "SQL Server is ready"
        break
    fi
    echo "Attempt $i/30..."
    sleep 5
done

echo "Creating database golang_backend..."
/opt/mssql-tools18/bin/sqlcmd -S localhost -U sa -P "$SA_PASSWORD" -No -Q "
IF NOT EXISTS (SELECT name FROM sys.databases WHERE name = 'golang_backend')
    CREATE DATABASE golang_backend;
"

echo "Creating login and user Jasdakorn..."
/opt/mssql-tools18/bin/sqlcmd -S localhost -U sa -P "$SA_PASSWORD" -d golang_backend -No -Q "
IF NOT EXISTS (SELECT name FROM sys.server_principals WHERE name = 'Jasdakorn')
    CREATE LOGIN Jasdakorn WITH PASSWORD = 'tha1land', CHECK_POLICY = OFF;
IF NOT EXISTS (SELECT name FROM sys.database_principals WHERE name = 'Jasdakorn')
BEGIN
    CREATE USER Jasdakorn FOR LOGIN Jasdakorn;
    ALTER ROLE db_owner ADD MEMBER Jasdakorn;
END
"

echo "Database initialization complete!"

wait $MSSQL_PID
