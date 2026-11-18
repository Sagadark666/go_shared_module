#!/bin/bash

# Configuración de variables
DEMO_DIR="./internal/demo-db-mssql"
PRIMARY_DB_HOST=${1:-"localhost"}
PRIMARY_DB_NAME=${2:-"db_name"}
PRIMARY_DB_PASSWORD=${3:-"yourStrongPassword"}

# Ejecutar SQL Server en contenedor
if docker ps -a --format '{{.Names}}' | grep -Eq "^demo-sql-primary$"; then
  docker stop demo-sql-primary
  docker rm demo-sql-primary
fi

docker run -d --name demo-sql-primary \
  -e 'ACCEPT_EULA=Y' \
  -e "SA_PASSWORD=$PRIMARY_DB_PASSWORD" \
  -e 'MSSQL_PID=Express' \
  -p 1433:1433 \
  mcr.microsoft.com/mssql/server:2022-latest

# Esperar a que SQL Server esté listo
echo "Waiting for SQL Server to start..."
sleep 30  # En producción usaríamos un script de espera más robusto

echo "Building dbmanager-demo app..."
docker build -t dbmanager-demo -f $DEMO_DIR/DockerFile .

echo "Running dbmanager-demo app..."
docker run -it --rm \
  --link demo-sql-primary \
  -e "DB_HOST_PRIMARY=demo-sql-primary" \
  -e "DB_PASSWORD_PRIMARY=$PRIMARY_DB_PASSWORD" \
  -e "DEMO_INTERACTIVE=true" \
  dbmanager-demo

# Limpiar
docker stop demo-sql-primary

# USO:
# Ejecutar desde la raíz del módulo go_shared_module:
#   bash scripts/run-demo-db-mssql.sh [DB_HOST] [DB_NAME] [DB_PASSWORD]
# Ejemplo:
#   bash scripts/run-demo-db-mssql.sh localhost db_name yourStrongPassword