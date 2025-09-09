#!/bin/bash

# error handling function
handle_error() {
  echo "error occured in sript at line: $1"
  exit 1
}

# Trap any error and call the handle_error function
trap 'handle_error $LINENO' ERR

# Declare an associative array to map proto directories 
# to their corresponding pb directories
declare -A dir_map=(
  ["internal/proto"]="internal/pb"
)

# Loop through the associative array and generate Go code
# for each proto dir
for proto_dir in "${!dir_map[@]}"; do
  pb_dir="${dir_map[$proto_dir]}"

  # Check if the pb directory exists, if not, create it
  if [ ! -d "$pb_dir" ]; then
    mkdir -p "$pb_dir"
    echo "Directory $pb_dir created."
  else 
    echo "Directory $pb_dir already exists."
  fi

  # Process each .proto file in the proto directory
  for proto_file in "$proto_dir"/*.proto; do
    # Ensure the proto file exists
    if [ -f "$proto_file" ]; then
      # Generate Go code for the current proto file
      protoc --proto_path="$proto_dir" \
        --go_out="$pb_dir" \
        --go-grpc_out="$pb_dir" \
        "$proto_file"
      echo "Generate Go code for $proto_file"
    else
      echo "No .proto files found in $proto_dir"
    fi
  done
done