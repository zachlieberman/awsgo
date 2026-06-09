# awsgo

A CLI tool for managing AWS S3 buckets and objects, built with Go.

## Prerequisites

- Go 1.21+
- AWS credentials configured (`~/.aws/credentials` or environment variables)

## Build

```bash
go build -o awsgo .
```

## Usage

### Buckets

```bash
# Create a bucket
./awsgo create-bucket my-bucket-name

# List all buckets
./awsgo list-buckets

# Delete a bucket
./awsgo delete-bucket my-bucket-name
```

### Objects

```bash
# Upload a file
./awsgo upload-object <bucket> <object-key> <file-path>
./awsgo upload-object my-bucket hello.txt files/test.txt

# List objects in a bucket
./awsgo list-objects my-bucket

# Download a file
./awsgo download-object <bucket> <object-key> <destination-path>
./awsgo download-object my-bucket hello.txt files/downloaded.txt

# Delete an object
./awsgo delete-object my-bucket hello.txt
```

## Project Structure

```
awsgo/
├── main.go      # CLI commands (cobra)
├── s3.go        # S3 functions
└── files/       # Sample files for upload/download testing
```
