#!/bin/bash

# Configuración de variables para el demo de Queue
DEMO_DIR="./internal/demo-db-queue"
REDIS_CONTAINER_NAME="demo-redis"
REDIS_PASSWORD=${1:-""}
REDIS_PORT=${2:-6379}

# Ejecutar Redis en contenedor
if docker ps -a --format '{{.Names}}' | grep -Eq "^${REDIS_CONTAINER_NAME}$"; then
  docker stop $REDIS_CONTAINER_NAME
  docker rm $REDIS_CONTAINER_NAME
fi

docker run -d --name $REDIS_CONTAINER_NAME \
  -p $REDIS_PORT:6379 \
  redis:7-alpine

# Esperar a que Redis esté listo
sleep 5

echo "Building demo-queue app..."
docker build -t queue-demo -f $DEMO_DIR/Dockerfile .

echo "Running demo-queue app..."
docker run -it --rm \
  --link $REDIS_CONTAINER_NAME \
  -e "REDIS_ADDRESS=$REDIS_CONTAINER_NAME:6379" \
  -e "REDIS_PASSWORD=$REDIS_PASSWORD" \
  -e "DEMO_INTERACTIVE=true" \
  queue-demo

# Limpiar
docker stop $REDIS_CONTAINER_NAME

# USO:
# Ejecutar desde la raíz del módulo go_shared_module:
#   bash scripts/run-demo-queue.sh [REDIS_PASSWORD] [REDIS_PORT]
# Ejemplo:
#   bash scripts/run-demo-queue.sh "" 6379
