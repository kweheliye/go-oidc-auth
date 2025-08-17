# Go OIDC Auth

A Go application that implements OpenID Connect (OIDC) authentication with Amazon Cognito.

## Prerequisites

- Go 1.24 or later
- Amazon Cognito account (or other OIDC provider)
- Docker (optional, for containerized deployment)
- Kubernetes (optional, for Kubernetes deployment)

## Installation

### Clone the Repository

```bash
git clone https://github.com/yourusername/go-oidc-auth.git
cd go-oidc-auth
```

### Install Dependencies

```bash
go mod download
```

## Configuration

The application supports configuration through environment variables, which allows it to run both locally and in Kubernetes without code changes.

### Environment Variables

The following environment variables are used to configure the application:

| Variable | Description | Default Value |
|----------|-------------|---------------|
| CLIENT_ID | OIDC Client ID | your_client_id |
| CLIENT_SECRET | OIDC Client Secret | your_client_secret |
| REDIRECT_URL | OIDC Redirect URL | http://localhost:8080/callback |
| ISSUER_URL | OIDC Issuer URL | https://your-cognito-domain.auth.region.amazoncognito.com/your-user-pool-id |
| BASE_PATH | Base URL path for the application | / |

### Local Development

For local development, you can set these environment variables directly in your shell or create a `.env` file based on the provided `.env.template`.

1. Copy the template to create your `.env` file:
   ```bash
   cp .env.template .env
   ```

2. Edit the `.env` file to set your configuration values:
   ```
   # OIDC Configuration
   CLIENT_ID=your_client_id
   CLIENT_SECRET=your_client_secret
   REDIRECT_URL=your_redirect_url
   ISSUER_URL=your_OIDC_issuer_url
   
   # Application Configuration
   # BASE_PATH=/ # Default for local development
   # BASE_PATH=/sandbox/ # For sandbox environment
   # BASE_PATH=/prod/ # For production environment
   ```

3. Run the application:
   ```bash
   go run main.go
   ```

## Usage

Once the application is running, you can access it at http://localhost:8080.

### Authentication Flow

1. Visit the homepage at http://localhost:8080
2. Click the "Login" button to initiate the OIDC authentication flow
3. You will be redirected to your identity provider (e.g., Amazon Cognito)
4. After successful authentication, you will be redirected back to the application
5. Your authentication details and token claims will be displayed

### Accessing Protected Resources

The application includes a protected endpoint at `/secure` that requires authentication:

```bash
# Using curl with the ID token from the authentication flow
curl -H "Authorization: Bearer YOUR_ID_TOKEN" http://localhost:8080/secure
```

## Docker Deployment

You can build and run the application using Docker:

```bash
# Build the Docker image
docker build -t go-oidc-auth .

# Run the container
docker run -p 8080:8080 \
  -e CLIENT_ID=your_client_id \
  -e CLIENT_SECRET=your_client_secret \
  -e REDIRECT_URL=http://localhost:8080/callback \
  -e ISSUER_URL=your_issuer_url \
  -e BASE_PATH=/sandbox/ \
  go-oidc-auth
```

## Kubernetes Deployment

For Kubernetes deployment, the application uses ConfigMap and Secret resources to manage configuration:

1. The `k8s-config.yaml` file contains:
   - ConfigMap with non-sensitive configuration (REDIRECT_URL, ISSUER_URL)
   - Secret with sensitive configuration (CLIENT_ID, CLIENT_SECRET)

2. Apply the configuration:
   ```bash
   kubectl apply -f k8s-config.yaml
   ```

3. Deploy the application:
   ```bash
   kubectl apply -f deployment.yaml
   ```

The deployment is configured to automatically load the environment variables from the ConfigMap and Secret.





## Security Considerations

- **IMPORTANT**: Never commit real credentials to your repository. The placeholder values in this tutorial should be replaced with your own credentials.
- Always use your own CLIENT_ID and CLIENT_SECRET from your Amazon Cognito user pool.
- Store sensitive information like CLIENT_SECRET securely using environment variables or Kubernetes Secrets.
- Consider implementing proper token validation and verification in production environments.
- Use HTTPS in production to secure communication between the client and server.
- When following this tutorial, replace all placeholder values with your actual Amazon Cognito configuration.