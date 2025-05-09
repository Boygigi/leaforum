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
- **Search**: Search functionality endpoints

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

## Search API Testing

The collection includes search-related endpoints that allow you to test the Elasticsearch functionality:

### Search Users
- Endpoint: GET `/search/users`
- Query Parameters:
  - `query`: 搜索关键词 (必填)
  - `page`: 页码，默认为1
  - `page_size`: 每页条数，默认为10
- 功能: 支持按用户名、邮箱、手机号搜索用户

### Search Articles
- Endpoint: GET `/search/articles`
- Query Parameters:
  - `query`: 搜索关键词 (必填)
  - `page`: 页码，默认为1
  - `page_size`: 每页条数，默认为10
- 功能: 支持按标题、内容、摘要、作者名搜索文章，默认只返回已发布的文章

### Search Articles By Author
- Endpoint: GET `/search/articles/author/{id}`
- URL Parameters:
  - `id`: 作者ID
- Query Parameters:
  - `query`: 搜索关键词 (必填)
  - `page`: 页码，默认为1
  - `page_size`: 每页条数，默认为10
- 功能: 按作者ID筛选文章，同时支持按标题、内容、摘要搜索

### 测试步骤
1. 确保Elasticsearch服务已启动并配置正确（服务端配置文件中elasticsearch部分应指向正确的ES实例地址）
2. 登录系统获取JWT令牌
3. 使用搜索API执行查询，观察返回结果
4. 测试不同的搜索词和参数组合，验证搜索结果的相关性和分页功能 