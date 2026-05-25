# Subscription API in GO

A  Go service for managing user subscriptions.
Built with Chi, PostgreSQL, and Docker and Swagger documentation.

#  Run with Docker
    docker run --name subscriptions-db \
    -e POSTGRES_PASSWORD=postgres \
    -e POSTGRES_DB=subscriptions \
    -p 5432:5432 \
    -d postgres

check if it's running using:

    docker ps
# Run locally
    uncommnet line 32 in main.go
    use 'go run main.go'
The API will start on:

    http://localhost:8080

#### Swagger documentation
you can find the swagger documentation on:

    http://localhost:8080/swagger/index.html
