#!/bin/bash

# Configuración de variables para el demo de Redis
DEMO_DIR="./internal/demo-db-redis"
REDIS_CONTAINER_NAME="demo-redis"
REDIS_PASSWORD=${1:-""}
REDIS_PORT=${2:-6379}

# Ejecutar Redis en contenedor
# Si ya existe, lo elimina primero
if docker ps -a --format '{{.Names}}' | grep -Eq "^${REDIS_CONTAINER_NAME}$"; then
  docker stop $REDIS_CONTAINER_NAME
  docker rm $REDIS_CONTAINER_NAME
fi

docker run -d --name $REDIS_CONTAINER_NAME \
  -p $REDIS_PORT:6379 \
  redis:7-alpine

# Esperar a que Redis esté listo
sleep 5

echo "Building demo-redis app..."
docker build -t redis-demo -f $DEMO_DIR/Dockerfile .

echo "Running demo-redis app..."
docker run -it --rm \
  --link $REDIS_CONTAINER_NAME \
  -e "REDIS_ADDRESS=$REDIS_CONTAINER_NAME:6379" \
  -e "REDIS_PASSWORD=$REDIS_PASSWORD" \
  -e "DEMO_INTERACTIVE=true" \
  redis-demo

# Limpiar
docker stop $REDIS_CONTAINER_NAME
