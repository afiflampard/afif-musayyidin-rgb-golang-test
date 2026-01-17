# Rolling Glory Test Project

This repository contains the backend service for the Rolling Glory Test project, built with Go and the Hertz framework. It follows a Domain-Driven Design (DDD) architecture and includes a complete setup for local development and deployment.

## Tech Specs & Libraries

*   **Language**: Go 1.24.2
*   **Web Framework**: [Hertz](https://github.com/cloudwego/hertz) (CloudWeGo)
*   **Database**:
    *   PostgreSQL 15 (Primary & Replica)
*   **ORM / Data Access**:
    *   [GORM](https://gorm.io/)
    *   [pgx](https://github.com/jackc/pgx)
    *   [sqlx](https://github.com/jmoiron/sqlx)
*   **Authentication**: JWT ([golang-jwt](https://github.com/golang-jwt/jwt))
*   **Key Libraries**:
    *   `google/uuid`: UUID generation
    *   `joho/godotenv` & `kelseyhightower/envconfig`: Configuration management
    *   `swaggo`: API Documentation
*   **Infrastructure**: Docker, Kubernetes, Jenkins, ArgoCD

## Architecture / Modularity

The project adopts a **Domain-Driven Design (DDD)** approach to ensure modularity and maintainability.

### Directory Structure

*   **`api/`**: Contains the HTTP layer (Handlers, Routers) and Application Services.
*   **`domain/`**: The core of the application. Organized by business domains (e.g., `users`, `gifts`). Each domain contains:
    *   Business Logic
    *   Repository / Data Layer
    *   Database Migrations & Configuration
*   **`infra/`**: Infrastructure-related code and configurations.
*   **`config/`**: Application configuration struct and loading logic.
*   **`middleware/`**: HTTP middlewares (Auth, Logging, etc.).
*   **`k8s/`**: Kubernetes manifests for deployment.

## Local Environment Setup

Follow these steps to set up the project locally.

### Prerequisites

*   Go 1.24+
*   Docker & Docker Compose
*   Make

### Installation Steps

1.  **Clone the Repository**
    ```bash
    git clone <repository-url>
    cd gift
    ```

2.  **Configure Environment Variables**
    Copy the example environment file and adjust if necessary.
    ```bash
    cp .env.example .env
    ```

3.  **Start Infrastructure**
    Use Docker Compose to start PostgreSQL, Elasticsearch, and other services.
    ```bash
    docker-compose up -d
    ```

4.  **Run Database Migrations**
    Apply database migrations for all domains.
    ```bash
    make migrate-all
    ```

5.  **Run the Application**
    Start the development server.
    ```bash
    make dev
    ```
    The server will start on port `8080` (or as defined in `.env`).

### Useful Commands

*   `make dev`: Run the application.
*   `make swagger`: Generate API documentation.
*   `make migrate-all`: Run all migrations.
*   `make migrate-[domain]`: Run migrations for a specific domain (e.g., `make migrate-users`).
*   `make rollback-[domain]`: Rollback migrations for a specific domain.

## Automated Testing

> [!NOTE]
> Currently, there are no automated tests configured in this repository.

To implement tests in the future, it is recommended to add unit within the `domain` packages and integration tests in the `api` layer.

## Deployment Setup

The project is designed to be deployed using Kubernetes with a CI/CD pipeline managed by Jenkins and ArgoCD.

*   **Docker**: A `Dockerfile` is included in the root directory for building the application image.
*   **Kubernetes**: Manifests are located in the `k8s/` directory:
    *   `deployment.yaml`, `service.yaml`, `configmap.yaml`, `secret.yaml`.
    *   Environment-specific deployments: `deployment-prod.yaml`, `deployment-staging.yaml`.
*   **CI/CD**:
    *   `Jenkinsfile`: Defines the build pipeline.
    *   `argocd-app.yaml`: Application definition for ArgoCD.

To deploy manualy to a cluster:
```bash
kubectl apply -f k8s/
```
