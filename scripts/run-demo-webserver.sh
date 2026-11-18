#!/bin/bash
set -e

# Configuración de variables para el demo de Webserver
DEMO_DIR="./internal/demo-webserver"

echo "Building demo-webserver app..."
docker build -t webserver-demo -f $DEMO_DIR/Dockerfile .

echo "Running demo-webserver app..."
docker run -it --rm -p 8080:8080 webserver-demo

# USO:
# Ejecutar desde la raíz del módulo go_shared_module:
#   bash scripts/run-demo-webserver.sh
