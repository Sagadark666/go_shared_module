#!/bin/bash
set -e

# Configuración de variables para el demo de httpclient
DEMO_DIR="./internal/demo-httpclient"

echo "Building demo-httpclient app..."
docker build -t httpclient-demo -f $DEMO_DIR/Dockerfile .

echo "Running demo-httpclient app..."
docker run -it --rm httpclient-demo

# USO:
# Ejecutar desde la raíz del módulo go_shared_module:
#   bash scripts/run-demo-httpclient.sh
