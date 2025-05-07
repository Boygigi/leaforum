# LeaForum API Postman Collection

This directory contains Postman collection files for testing the LeaForum API.

## Files

- `leaforum_collection.json`: The Postman collection with all API endpoints
- `leaforum_environment.json`: Environment variables for the collection

## Collection Overview

The collection is organized into the following sections:

- **Users**: User management endpoints (registration, login, profile management)
- **Articles**: Article management endpoints (creation, editing, publishing)
- **Comments**: Comment management endpoints
- **Follow**: User follow/unfollow functionality
- **WeChat**: WeChat integration endpoints

## Importing the Collection

1. Open Postman
2. Click on "Import" button in the top left
3. Select the file `leaforum_collection.json` from this directory
4. Click "Import"

## Environment Setup

The collection uses the following variables that are set up in the Postman environment file:

- `baseUrl`: The base URL of your API (default: http://localhost:8080)
- `jwt_token`: JWT token received after successful login

### Importing the Environment

1. In Postman, click on "Import" button in the top left
2. Select the file `leaforum_environment.json` from this directory
3. Click "Import"
4. Select the environment "LeaForum Local" from the dropdown in the top right corner

Alternatively, you can manually create the environment:

1. In Postman, click on "Environments" in the sidebar
2. Click "Create Environment"
3. Name it "LeaForum Local"
4. Add the variables:
   - `baseUrl` with initial value `http://localhost:8080`
   - `jwt_token` (leave empty initially)
5. Click "Save"
6. Select the environment from the dropdown in the top right corner

## Testing Authentication

The JWT token is automatically stored after login:

1. Send the "Login (JWT)" request with valid credentials
2. The response will include an `x-jwt-token` header
3. The collection includes a script to automatically extract and store this token in the `jwt_token` environment variable

## Testing Workflow

Basic testing workflow:

1. Register a new user using "Register User"
2. Login with the user credentials using "Login (JWT)"
3. Create content (articles, comments) using the respective endpoints
4. Test interactions (likes, follows, etc.)

## Notes

- All API requests and responses use JSON format
- Most endpoints require authentication via JWT
- For WeChat-related endpoints, you'll need valid WeChat OAuth codes 