# Use official Go image
FROM golang:1.25-alpine

# Set working directory
WORKDIR /app

COPY . .

# Download dependencies and build
RUN go mod download && go build -o main .

# Expose port
EXPOSE 8080

# Run the application
CMD ["./main"]
