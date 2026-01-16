#!/bin/bash
# Wait for MinIO to be ready
sleep 5

# Create bucket using mc (MinIO client)
mc alias set local http://minio:9000 minioadmin minioadmin
mc mb local/itm-traces --ignore-existing
echo "MinIO initialized successfully"
